package payment

import (
	"context"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
)

// subscription_discounts.go manages reusable subscription discount codes and
// produces checkout quotes without changing purchased subscription rights.
// Percent is the percentage paid, so 88 means an 88-percent payment, or 8.8 zhe.
// Conversion into gateway currency precedes the discount, and channel fees use
// the discounted principal. Balance recharges cannot use these codes.
//
// Preview does not reserve capacity. Order persistence locks the code and checks
// its current terms and usage before creating the reservation in the same
// transaction. Paid orders remain counted after refunds, while unpaid cancelled
// or expired orders release their reservations. A delayed genuine payment still
// receives its saved rights and becomes a counted use even after a release.

// Subscription codes use normalized ASCII identifiers so casing and surrounding
// whitespace cannot create distinct usage histories for the same advertised code.
var subscriptionDiscountPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{2,31}$`)

// SubscriptionDiscountInput contains the complete administrator-editable code policy.
type SubscriptionDiscountInput struct {
	Code           string     `json:"code"`              // immutable normalized public identifier
	PayPercent     float64    `json:"pay_percent"`       // percentage of principal paid
	Enabled        bool       `json:"enabled"`           // new reservation enable switch
	MaxUses        int        `json:"max_uses"`          // total uses; zero unlimited
	MaxUsesPerUser int        `json:"max_uses_per_user"` // per-user uses; zero unlimited
	PlanIDs        []int64    `json:"plan_ids"`          // eligible plans; empty means all
	ExpiresAt      *time.Time `json:"expires_at"`        // exclusive deadline; null means ongoing
}

// SubscriptionDiscount includes persisted identity and current reservation/use totals.
type SubscriptionDiscount struct {
	SubscriptionDiscountInput       // complete editable code policy
	ID                        int64 `json:"id"`             // persisted code numeric identity
	UsedCount                 int   `json:"used_count"`     // orders with confirmed payment
	ReservedCount             int   `json:"reserved_count"` // unpaid orders holding capacity
}

// SubscriptionDiscountStore persists immutable identifiers and observes order-backed usage.
type SubscriptionDiscountStore interface {
	// ListDiscountCodes returns all configured codes and their observed usage.
	ListDiscountCodes(context.Context) ([]SubscriptionDiscount, error)
	// SaveDiscountCode creates when id is zero or replaces an existing policy.
	// Updates preserve the original code and all historical orders; duplicate codes
	// or changed identifiers return a conflict without altering existing usage.
	SaveDiscountCode(context.Context, int64, SubscriptionDiscountInput) (*SubscriptionDiscount, error)
	// FindDiscountCode reads one normalized code and observes total/user usage.
	// This observation does not reserve a use; checkout must revalidate inside
	// its creation transaction before committing the discounted order.
	FindDiscountCode(context.Context, string, int64) (*SubscriptionDiscount, int, error)
}

// SubscriptionDiscounts binds code administration and preview validation to its store.
type SubscriptionDiscounts struct {
	store SubscriptionDiscountStore // policy and usage persistence
}

// SubscriptionDiscountQuote records the payable percentage and currency-rounded totals.
type SubscriptionDiscountQuote struct {
	Code           string  `json:"code"`            // normalized discount code used
	PayPercent     float64 `json:"pay_percent"`     // percentage of original principal paid
	OriginalAmount float64 `json:"original_amount"` // original gateway currency principal
	DiscountAmount float64 `json:"discount_amount"` // gateway currency principal reduction
	FeeAmount      float64 `json:"fee_amount"`      // channel fees after discount
	PayAmount      float64 `json:"pay_amount"`      // final payment including fees
	Currency       string  `json:"currency"`        // selected gateway ISO currency
}

// NewSubscriptionDiscounts retains the store shared with transactional order creation.
func NewSubscriptionDiscounts(store SubscriptionDiscountStore) *SubscriptionDiscounts {
	return &SubscriptionDiscounts{store: store}
}

// ListDiscountCodes returns administrator policies with used and reserved counts.
func (s *SubscriptionDiscounts) ListDiscountCodes(ctx context.Context) ([]SubscriptionDiscount, error) {
	return s.store.ListDiscountCodes(ctx)
}

// SaveDiscountCode validates a complete policy before storing its create or update.
// Code text is normalized, duplicate plan IDs are rejected, and expiration can be
// nil. Existing policies can be disabled without losing their usage records.
func (s *SubscriptionDiscounts) SaveDiscountCode(ctx context.Context, id int64, input SubscriptionDiscountInput) (*SubscriptionDiscount, error) {
	input.Code = strings.ToUpper(strings.TrimSpace(input.Code))
	if !subscriptionDiscountPattern.MatchString(input.Code) || math.IsNaN(input.PayPercent) || math.IsInf(input.PayPercent, 0) || input.PayPercent <= 0 || input.PayPercent >= 100 {
		return nil, apperror.BadRequest("INVALID_SUBSCRIPTION_DISCOUNT", "code must contain 3 to 32 letters, digits, underscores or hyphens; payable percentage must be greater than 0 and less than 100")
	}
	percent := decimal.NewFromFloat(input.PayPercent)
	// Hundredth-percent precision keeps the editable rate and snapshots consistent.
	if !percent.Equal(percent.Round(2)) || input.MaxUses < 0 || input.MaxUses > math.MaxInt32 || input.MaxUsesPerUser < 0 || input.MaxUsesPerUser > math.MaxInt32 || len(input.PlanIDs) > 100 {
		return nil, apperror.BadRequest("INVALID_SUBSCRIPTION_DISCOUNT", "percentage allows two decimals; limits must be nonnegative and at most 100 plans may be selected")
	}
	seen := map[int64]bool{}
	for _, id := range input.PlanIDs {
		if id <= 0 || seen[id] {
			return nil, apperror.BadRequest("INVALID_SUBSCRIPTION_DISCOUNT", "eligible plan identifiers must be positive and unique")
		}
		seen[id] = true
	}
	if input.PlanIDs == nil {
		input.PlanIDs = []int64{}
	}
	return s.store.SaveDiscountCode(ctx, id, input)
}

// Resolve checks a code's availability for one buyer and sale plan.
// It does not consume capacity. The order store repeats these checks under a row
// lock, and a missing runtime refuses the discount instead of charging full price.
func (s *SubscriptionDiscounts) Resolve(ctx context.Context, code string, userID, planID int64, now time.Time) (*SubscriptionDiscount, error) {
	if s == nil {
		return nil, apperror.ServiceUnavailable("SUBSCRIPTION_DISCOUNT_UNAVAILABLE", "subscription discounts are unavailable")
	}
	code = strings.ToUpper(strings.TrimSpace(code))
	if !subscriptionDiscountPattern.MatchString(code) {
		return nil, apperror.BadRequest("SUBSCRIPTION_DISCOUNT_INVALID", "discount code is invalid")
	}
	discount, userUses, err := s.store.FindDiscountCode(ctx, code, userID)
	if err != nil {
		return nil, err
	}
	if err := ValidateSubscriptionDiscount(discount, userUses, planID, now); err != nil {
		return nil, err
	}
	return discount, nil
}

// ValidateSubscriptionDiscount checks policy and observed capacity for a sale plan.
// The supplied user count includes paid and reserved orders. Zero limits are
// unlimited; the expiration instant itself and disabled codes reject new orders.
//
// Availability is checked before capacity so an expired or ineligible policy
// cannot be presented as merely sold out. Total capacity combines confirmed uses
// with open reservations, while the buyer count applies its independent limit.
// Persistence supplies these observations under the code lock during admission;
// preview callers supply an unlocked observation and cannot promise a slot.
// @project-doc docs/domains/payments_and_entitlements.md#subscription_discount_codes
func ValidateSubscriptionDiscount(code *SubscriptionDiscount, userUses int, planID int64, now time.Time) error {
	if code == nil || !code.Enabled || (code.ExpiresAt != nil && !now.Before(*code.ExpiresAt)) {
		return apperror.BadRequest("SUBSCRIPTION_DISCOUNT_INVALID", "discount code is invalid, disabled or expired")
	}
	if len(code.PlanIDs) > 0 && !slices.Contains(code.PlanIDs, planID) {
		return apperror.BadRequest("SUBSCRIPTION_DISCOUNT_PLAN", "discount code does not apply to this subscription")
	}
	if code.MaxUses > 0 && code.UsedCount+code.ReservedCount >= code.MaxUses {
		return apperror.Conflict("SUBSCRIPTION_DISCOUNT_EXHAUSTED", "discount code has no remaining uses")
	}
	if code.MaxUsesPerUser > 0 && userUses >= code.MaxUsesPerUser {
		return apperror.Conflict("SUBSCRIPTION_DISCOUNT_USER_LIMIT", "you have reached this discount code's usage limit")
	}
	return nil
}

// SubscriptionDiscountPayment reduces converted principal and then calculates fees.
// A percentage is the amount paid, not the amount removed. A rounded zero payment
// is rejected so external providers never receive a free-order checkout request.
//
// The original sale price remains separately stored on the order for entitlement
// display and proportional refunds. Decimal multiplication rounds the discounted
// base in gateway precision before percentage fees are calculated. Both preview
// and creation call this function so fee ordering and currency rounding agree.
func SubscriptionDiscountPayment(original, percent float64, fee FeeConfig, currency string) (FeeBreakdown, float64, error) {
	if math.IsNaN(percent) || math.IsInf(percent, 0) || percent <= 0 || percent >= 100 {
		return FeeBreakdown{}, 0, apperror.BadRequest("INVALID_SUBSCRIPTION_DISCOUNT", "invalid subscription discount percentage")
	}
	// Round in the provider currency before charging its fixed or percentage fee.
	base := decimal.NewFromFloat(original).Mul(decimal.NewFromFloat(percent)).Div(decimal.NewFromInt(100)).Round(int32(CurrencyMaxFractionDigits(currency)))
	if !base.IsPositive() {
		return FeeBreakdown{}, 0, apperror.BadRequest("SUBSCRIPTION_DISCOUNT_TOO_SMALL", "discounted payment is below the currency minimum")
	}
	discount := decimal.NewFromFloat(original).Sub(base).Round(int32(CurrencyMaxFractionDigits(currency))).InexactFloat64()
	if discount <= 0 {
		// Do not consume a limited code when currency rounding erases its entire
		// benefit; the buyer must receive a measurable reduction for the reserved use.
		return FeeBreakdown{}, 0, apperror.BadRequest("SUBSCRIPTION_DISCOUNT_TOO_SMALL", "discount is below the currency minimum")
	}
	return CalculatePayAmountWithFeeForCurrency(base.InexactFloat64(), fee, currency), discount, nil
}

// QuoteSubscriptionDiscount validates a buyer's code and returns current payment totals.
// No usage is consumed. Order creation rereads the policy and reserves its capacity
// transactionally, so the preview can expire or sell out before submission.
func (s *Checkout) QuoteSubscriptionDiscount(ctx context.Context, userID, planID int64, method, code string) (*SubscriptionDiscountQuote, error) {
	cfg, err := s.configService.GetPaymentConfig(ctx)
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled {
		return nil, apperror.Forbidden("PAYMENT_DISABLED", "payment system is disabled")
	}
	plan, err := s.ValidateSubOrder(ctx, CreateOrderRequest{PlanID: planID})
	if err != nil {
		return nil, err
	}
	discount, err := s.runtime.Discounts.Resolve(ctx, code, userID, planID, s.runtime.Now())
	if err != nil {
		return nil, err
	}
	method = NormalizeVisibleMethod(method)
	currency, err := s.configService.ValidateMethodCurrencyConsistency(ctx, method)
	if err != nil {
		return nil, err
	}
	pricingCurrency, err := ResolveOrderPricingCurrency(OrderTypeSubscription, plan, cfg)
	if err != nil {
		return nil, apperror.BadRequest("INVALID_AMOUNT", err.Error())
	}
	original, _, _, err := CalculateOrderSettlementAmounts(plan.Price, pricingCurrency, FeeConfig{}, currency, cfg)
	if err != nil {
		return nil, err
	}
	fee, reduction, err := SubscriptionDiscountPayment(original.BaseAmount, discount.PayPercent, cfg.EffectiveMethodFee(method), currency)
	if err != nil {
		return nil, err
	}
	return &SubscriptionDiscountQuote{Code: discount.Code, PayPercent: discount.PayPercent, OriginalAmount: original.BaseAmount, DiscountAmount: reduction, FeeAmount: fee.FeeAmount, PayAmount: fee.PayAmount, Currency: currency}, nil
}
