package payment

import (
	"encoding/json"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/shopspring/decimal"

	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
)

// recharge_bonus.go applies Sub2API's recharge tier and bonus/discount rules to
// TokenRouter checkout. The highest threshold reached by the original purchase
// amount determines the percentage. Bonus mode increases credited units while
// discount mode reduces payment principal; both record the free portion inside
// the credited total. Account-specific multipliers still replace the global rate.
//
// Settings retain the upstream keys and permissive historical parsing, while
// submitted tiers are validated as a complete collection. An optional deadline
// stops benefits for new orders. Checkout captures one clock observation and
// persists both total and free credit before contacting the provider, so later
// settings changes cannot alter fulfillment, rebate bases, or proportional refunds.
// Reference: github.com/Wei-Shaw/sub2api, payment_recharge_bonus.go.

// Recharge settings preserve upstream names; EndsAt adds an optional timestamp
// whose empty value leaves the campaign active until its tiers are cleared.
const (
	SettingRechargeBonusTiers   = "RECHARGE_BONUS_TIERS"
	SettingRechargeBonusMode    = "RECHARGE_BONUS_MODE"
	SettingRechargeBonusNotice  = "RECHARGE_BONUS_NOTICE"
	SettingRechargeBonusEndsAt  = "RECHARGE_BONUS_ENDS_AT"
	RechargeBonusModeBonus      = "bonus"    // additional credited balance mode
	RechargeBonusModeDiscount   = "discount" // reduced payment principal mode
	maxRechargeBonusTiers       = 20
	maxRechargeBonusPercent     = 1000
	maxRechargeBonusNoticeRunes = 10000
	rechargeBonusAmountEpsilon  = 1e-9
)

// RechargeBonusTier specifies an original-payment threshold and its benefit percentage.
type RechargeBonusTier struct {
	MinAmount    float64 `json:"min_amount"`    // threshold in payment currency
	BonusPercent float64 `json:"bonus_percent"` // bonus or discount percentage
}

// RechargeBonusQuote separates collected principal, total credit, and its free portion.
type RechargeBonusQuote struct {
	// PayBase uses payment currency before fees. Credited and Bonus use balance
	// units, with Bonus already included in Credited and Percent identifying the
	// effective benefit after rounding.
	PayBase  float64 // principal before channel fees
	Credited float64 // total credited balance units
	Bonus    float64 // free portion of credited units
	Percent  float64 // effective tier percentage points
}

// NormalizeRechargeBonusMode accepts upstream mode names and reports input validity.
// Blank settings select bonus mode for compatibility; unknown text returns the
// same default with false so writes can reject it while reads remain usable.
func NormalizeRechargeBonusMode(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", RechargeBonusModeBonus:
		return RechargeBonusModeBonus, true
	case RechargeBonusModeDiscount:
		return RechargeBonusModeDiscount, true
	default:
		return RechargeBonusModeBonus, false
	}
}

// NormalizeRechargeBonusTiers validates all submitted rows and sorts a detached copy.
// Empty tiers disable benefits. Thresholds must be unique, values finite and
// nonnegative, and decimal precision limited to two places as in Sub2API.
func NormalizeRechargeBonusTiers(raw []RechargeBonusTier) ([]RechargeBonusTier, error) {
	if len(raw) > maxRechargeBonusTiers {
		return nil, apperror.BadRequest("INVALID_RECHARGE_BONUS_TIERS", "recharge tiers cannot exceed 20 rows")
	}
	out := make([]RechargeBonusTier, 0, len(raw))
	seen := make(map[float64]bool, len(raw))
	for _, tier := range raw {
		if !rechargeBonusValueValid(tier.MinAmount, math.MaxFloat64) ||
			!rechargeBonusValueValid(tier.BonusPercent, maxRechargeBonusPercent) || seen[tier.MinAmount] {
			return nil, apperror.BadRequest("INVALID_RECHARGE_BONUS_TIERS", "tiers require unique nonnegative thresholds and percentages from 0 to 1000, with at most 2 decimal places")
		}
		seen[tier.MinAmount] = true
		out = append(out, tier)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].MinAmount < out[j].MinAmount })
	return out, nil
}

// rechargeBonusValueValid checks finite nonnegative decimal values against a ceiling.
func rechargeBonusValueValid(value, maximum float64) bool {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 || value > maximum {
		return false
	}
	d := decimal.NewFromFloat(value)
	// Upstream editable amounts and percentages retain hundredth precision.
	return d.Equal(d.Round(2))
}

// ParseRechargeBonusTiers reads historical settings using Sub2API's tolerant rules.
// Invalid rows are discarded, duplicate thresholds keep their first entry, and
// malformed JSON returns an empty array. Write validation remains strict.
func ParseRechargeBonusTiers(raw string) []RechargeBonusTier {
	out := make([]RechargeBonusTier, 0)
	var tiers []RechargeBonusTier
	if err := json.Unmarshal([]byte(raw), &tiers); err != nil {
		// Historical missing or malformed settings disable benefits, matching the
		// upstream read contract without letting an invalid row create free credit.
		return out
	}
	seen := make(map[float64]bool, len(tiers))
	for _, tier := range tiers {
		if !rechargeBonusValueValid(tier.MinAmount, math.MaxFloat64) ||
			!rechargeBonusValueValid(tier.BonusPercent, maxRechargeBonusPercent) || seen[tier.MinAmount] {
			// Preserve the first usable row at each threshold; invalid historical
			// entries do not suppress other independently valid upstream campaign tiers.
			continue
		}
		seen[tier.MinAmount] = true
		out = append(out, tier)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].MinAmount < out[j].MinAmount })
	return out
}

// prepareRechargeBonusSettings validates supplied campaign fields against saved values.
// Omitted fields stay unchanged; an empty tier array clears benefits. Mode-only
// updates validate existing tiers, and tier-only updates use the saved mode.
//
// Cross-validation happens before any setting is written so a bonus percentage
// of one hundred or more cannot become a discount through a partial update.
// Notice and deadline updates remain independent of mode and tier omission.
// The caller supplies one settings observation and persists the returned map
// together with the other validated payment settings.
func prepareRechargeBonusSettings(req UpdatePaymentConfigRequest, stored map[string]string) (map[string]string, error) {
	values := make(map[string]string)
	if req.RechargeBonusTiers != nil || req.RechargeBonusMode != nil {
		mode, _ := NormalizeRechargeBonusMode(stored[SettingRechargeBonusMode])
		if req.RechargeBonusMode != nil {
			var valid bool
			mode, valid = NormalizeRechargeBonusMode(*req.RechargeBonusMode)
			if !valid {
				return nil, apperror.BadRequest("INVALID_RECHARGE_BONUS_MODE", "recharge mode must be bonus or discount")
			}
			values[SettingRechargeBonusMode] = mode
		}
		tiers := ParseRechargeBonusTiers(stored[SettingRechargeBonusTiers])
		if req.RechargeBonusTiers != nil {
			var err error
			tiers, err = NormalizeRechargeBonusTiers(*req.RechargeBonusTiers)
			if err != nil {
				return nil, err
			}
			encoded, err := json.Marshal(tiers)
			if err != nil {
				return nil, err
			}
			values[SettingRechargeBonusTiers] = string(encoded)
		}
		if mode == RechargeBonusModeDiscount {
			for _, tier := range tiers {
				if tier.BonusPercent >= 100 {
					return nil, apperror.BadRequest("INVALID_RECHARGE_BONUS_TIERS", "discount percentages must be less than 100")
				}
			}
		}
	}
	if req.RechargeBonusNotice != nil {
		if utf8.RuneCountInString(*req.RechargeBonusNotice) > maxRechargeBonusNoticeRunes {
			return nil, apperror.BadRequest("INVALID_RECHARGE_BONUS_NOTICE", "recharge notice cannot exceed 10000 characters")
		}
		values[SettingRechargeBonusNotice] = *req.RechargeBonusNotice
	}
	if req.RechargeBonusEndsAt != nil {
		value := strings.TrimSpace(*req.RechargeBonusEndsAt)
		if value != "" {
			deadline, err := time.Parse(time.RFC3339, value)
			if err != nil {
				return nil, apperror.BadRequest("INVALID_RECHARGE_BONUS_ENDS_AT", "recharge deadline must include an RFC3339 date, time and timezone")
			}
			value = deadline.UTC().Format(time.RFC3339)
		}
		values[SettingRechargeBonusEndsAt] = value
	}
	return values, nil
}

// QuoteRechargeBonus applies the upstream bonus or discount formula for one purchase.
// Callers supply a validated amount, ascending normalized tiers, and effective
// account multiplier; the currency
// controls discounted principal rounding, while balance credit retains two decimals.
//
// The highest eligible threshold wins, including Sub2API's small comparison
// tolerance. Disabled, expired, or nonproductive tiers leave ordinary terms intact.
// Discount mode preserves total credit and identifies its unpaid portion after
// rounding paid credit; bonus mode adds the rounded bonus to ordinary credit.
// The returned bonus is already included in Credited and must never be granted twice.
//
// @project-doc docs/domains/payments_and_entitlements.md#recharge_bonus_tiers
func QuoteRechargeBonus(cfg *PaymentConfig, amount, multiplier float64, currency string, now time.Time) RechargeBonusQuote {
	base := CalculateCreditedBalance(amount, multiplier)
	quote := RechargeBonusQuote{PayBase: amount, Credited: base}
	if cfg == nil {
		return quote
	}
	if cfg.RechargeBonusEndsAt != "" {
		deadline, err := time.Parse(time.RFC3339, cfg.RechargeBonusEndsAt)
		if err != nil || !now.Before(deadline) {
			// An invalid or elapsed deadline disables campaign benefits while ordinary
			// recharge remains available at the original principal and account multiplier.
			return quote
		}
	}
	var percent float64
	for _, tier := range cfg.RechargeBonusTiers {
		// Preserve upstream tolerance for numeric input near a tier boundary.
		if amount+rechargeBonusAmountEpsilon < tier.MinAmount {
			break
		}
		percent = tier.BonusPercent
	}
	if percent <= 0 {
		return quote
	}
	mode, _ := NormalizeRechargeBonusMode(cfg.RechargeBonusMode)
	if mode == RechargeBonusModeDiscount {
		if percent >= 100 {
			// Historical invalid discounts retain the ordinary quote, matching upstream
			// behavior without turning malformed configuration into a free external payment.
			return quote
		}
		// Gateway principal rounds to currency precision before any channel fees.
		payBase := decimal.NewFromFloat(amount).
			Mul(decimal.NewFromInt(100).Sub(decimal.NewFromFloat(percent))).
			Div(decimal.NewFromInt(100)).Round(int32(CurrencyMaxFractionDigits(currency))).InexactFloat64()
		if payBase <= 0 || payBase >= amount {
			// Currency rounding can remove the benefit or the entire charge. Upstream
			// retains ordinary terms in either case rather than creating a free payment.
			return quote
		}
		paidCredit := CalculateCreditedBalance(payBase, multiplier)
		quote.PayBase = payBase
		quote.Bonus = math.Max(0, decimal.NewFromFloat(base).Sub(decimal.NewFromFloat(paidCredit)).Round(2).InexactFloat64())
	} else {
		// Bonus credit uses the same two-decimal precision as wallet grants.
		bonus := decimal.NewFromFloat(base).Mul(decimal.NewFromFloat(percent)).Div(decimal.NewFromInt(100)).Round(2)
		if !bonus.IsPositive() {
			return quote
		}
		quote.Bonus = bonus.InexactFloat64()
		quote.Credited = decimal.NewFromFloat(base).Add(bonus).Round(2).InexactFloat64()
	}
	quote.Percent = percent
	return quote
}
