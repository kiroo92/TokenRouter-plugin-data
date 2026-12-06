package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	dbent "github.com/TokenFlux/TokenRouter/ent"
	"github.com/TokenFlux/TokenRouter/internal/payment"
	"github.com/TokenFlux/TokenRouter/internal/pkg/apperror"
)

// subscription_discounts.go stores subscription code policies and counts their
// uses from payment orders. Each order is one reservation until it is paid,
// cancelled or expired. Confirmed payments always count, including refunded
// orders and genuine late payments received after local cancellation or expiry.
// Unpaid initiation failures release capacity; a later genuine payment still
// counts, just as one received after local cancellation or expiration does.
//
// Checkout locks the code row before counting usage and keeps that lock until
// the order is inserted and committed. Concurrent reservations for the same code
// therefore cannot both claim its final available slot. Administrative updates
// use the same row lock through UPDATE, while code identifiers stay immutable.
// Policy changes invalidate an in-flight quote instead of silently changing its
// discount during order persistence. No external provider is contacted in this
// transaction; later payment state changes determine current usage automatically.

// Discount queries select the immutable policy columns consistently; active usage
// includes paid history plus every unpaid order whose closure has not completed.
const (
	discountColumns = `id, code, pay_percent, enabled, max_uses, max_uses_per_user, plan_ids, expires_at`
	discountUsage   = `SELECT COUNT(*) FILTER (WHERE paid_at IS NOT NULL),
 COUNT(*) FILTER (WHERE paid_at IS NULL AND status NOT IN ('CANCELLED','EXPIRED','FAILED')),
 COUNT(*) FILTER (WHERE user_id=$2 AND (paid_at IS NOT NULL OR status NOT IN ('CANCELLED','EXPIRED','FAILED')))
 FROM payment_orders WHERE subscription_discount_code=$1`
)

// readDiscount scans one policy using the caller's client or transaction.
// A lock suffix is permitted only on a transaction-bound client. Missing codes
// return a public invalid-code error, while storage and JSON errors remain visible.
func readDiscount(ctx context.Context, client *dbent.Client, code string, lock bool) (*payment.SubscriptionDiscount, error) {
	query := "SELECT " + discountColumns + " FROM subscription_discount_codes WHERE code=$1"
	if lock {
		query += " FOR UPDATE"
	}
	rows, err := client.QueryContext(ctx, query, code)
	if err != nil {
		return nil, err
	}
	// Release query resources before the next statement; the caller's transaction
	// retains any row lock until its separate order commit or rollback completes.
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, apperror.BadRequest("SUBSCRIPTION_DISCOUNT_INVALID", "discount code is invalid")
	}
	var value payment.SubscriptionDiscount
	var plans []byte
	if err := rows.Scan(&value.ID, &value.Code, &value.PayPercent, &value.Enabled, &value.MaxUses, &value.MaxUsesPerUser, &plans, &value.ExpiresAt); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(plans, &value.PlanIDs); err != nil {
		return nil, err
	}
	return &value, nil
}

// discountCounts reads paid, reserved and buyer-specific uses from order state.
// Call it after locking the code for admission decisions; preview calls may use
// an unlocked client because they do not promise or consume capacity.
func discountCounts(ctx context.Context, client *dbent.Client, code *payment.SubscriptionDiscount, userID int64) (int, error) {
	rows, err := client.QueryContext(ctx, discountUsage, code.Code, userID)
	if err != nil {
		return 0, err
	}
	// Close the aggregate cursor before any order insert while keeping its
	// enclosing transaction and discount policy lock alive for the admission decision.
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return 0, err
		}
		return 0, fmt.Errorf("discount usage query returned no aggregate row")
	}
	var userUses int
	if err := rows.Scan(&code.UsedCount, &code.ReservedCount, &userUses); err != nil {
		return 0, err
	}
	return userUses, rows.Err()
}

// FindDiscountCode returns the current policy and observational usage for a buyer.
// No lock or reservation survives this call. CreateCheckout repeats the same
// checks with a row lock before persisting an order that holds capacity.
func (s *OrderStore) FindDiscountCode(ctx context.Context, code string, userID int64) (*payment.SubscriptionDiscount, int, error) {
	value, err := readDiscount(ctx, s.client, code, false)
	if err != nil {
		return nil, 0, err
	}
	uses, err := discountCounts(ctx, s.client, value, userID)
	return value, uses, err
}

// ListDiscountCodes returns administrator policies and aggregate usage in one query.
// Codes are ordered newest first, and historical paid orders stay visible even
// after a policy is disabled or its expiration has passed.
func (s *OrderStore) ListDiscountCodes(ctx context.Context) ([]payment.SubscriptionDiscount, error) {
	rows, err := s.client.QueryContext(ctx, `SELECT c.id,c.code,c.pay_percent,c.enabled,c.max_uses,c.max_uses_per_user,c.plan_ids,c.expires_at,
 COUNT(o.id) FILTER (WHERE o.paid_at IS NOT NULL),
 COUNT(o.id) FILTER (WHERE o.paid_at IS NULL AND o.status NOT IN ('CANCELLED','EXPIRED','FAILED'))
 FROM subscription_discount_codes c LEFT JOIN payment_orders o ON o.subscription_discount_code=c.code
 GROUP BY c.id ORDER BY c.id DESC`)
	if err != nil {
		return nil, err
	}
	// Release the complete listing cursor after all policies and their counts
	// are copied, so the response owns no live database resources during encoding.
	defer func() { _ = rows.Close() }()
	result := []payment.SubscriptionDiscount{}
	for rows.Next() {
		var value payment.SubscriptionDiscount
		var plans []byte
		if err := rows.Scan(&value.ID, &value.Code, &value.PayPercent, &value.Enabled, &value.MaxUses, &value.MaxUsesPerUser, &plans, &value.ExpiresAt, &value.UsedCount, &value.ReservedCount); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(plans, &value.PlanIDs); err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, rows.Err()
}

// SaveDiscountCode persists a validated policy without rewriting its identity.
// Zero id creates a code with conflict detection; updates require the original
// code string. Order history remains attached when limits or enablement change.
//
// The write completes before a separate policy and usage read produces the
// response, so a failed read does not roll back an accepted update. Another
// administrator can update the policy before that read and the response then
// reflects the current saved terms. Creating the same identifier again returns
// conflict, preventing an uncertain response from resetting its accumulated uses.
func (s *OrderStore) SaveDiscountCode(ctx context.Context, id int64, input payment.SubscriptionDiscountInput) (*payment.SubscriptionDiscount, error) {
	plans, err := json.Marshal(input.PlanIDs)
	if err != nil {
		return nil, err
	}
	query := `INSERT INTO subscription_discount_codes (code,pay_percent,enabled,max_uses,max_uses_per_user,plan_ids,expires_at)
 VALUES ($1,$2,$3,$4,$5,$6::jsonb,$7) ON CONFLICT (code) DO NOTHING RETURNING id`
	args := []any{input.Code, input.PayPercent, input.Enabled, input.MaxUses, input.MaxUsesPerUser, string(plans), input.ExpiresAt}
	if id > 0 {
		query = `UPDATE subscription_discount_codes SET pay_percent=$2,enabled=$3,max_uses=$4,max_uses_per_user=$5,plan_ids=$6::jsonb,expires_at=$7,updated_at=NOW() WHERE code=$1 AND id=$8 RETURNING id`
		args = append(args, id)
	}
	rows, err := s.client.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	// Finish the policy write before reading usage, releasing its implicit row
	// lock so subsequent checkouts can observe the newly committed administrator terms.
	if !rows.Next() {
		err := rows.Err()
		_ = rows.Close()
		if err != nil {
			return nil, err
		}
		return nil, apperror.Conflict("SUBSCRIPTION_DISCOUNT_CONFLICT", "discount code already exists, or the requested identifier changed")
	}
	var savedID int64
	err = rows.Scan(&savedID)
	closeErr := rows.Close()
	if err != nil {
		return nil, err
	}
	if closeErr != nil {
		return nil, closeErr
	}
	value, _, err := s.FindDiscountCode(ctx, input.Code, 0)
	return value, err
}

// reserveSubscriptionDiscount validates a draft under the policy's transaction lock.
// The caller inserts the order before committing this transaction; that persisted
// order is the reservation and rolls back with every other checkout write.
//
// The lock serializes capacity reads against other discounted checkouts and
// administrator edits. A rate changed since preview rejects the draft before
// provider initiation rather than changing its charge. Cancellation and expiry
// release only unpaid orders, and refunds preserve confirmed usage. Genuine late
// payments remain accepted and can raise observed uses above an exhausted limit.
func reserveSubscriptionDiscount(ctx context.Context, tx *dbent.Tx, order *payment.Order) error {
	if order.SubscriptionDiscountCode == "" {
		return nil
	}
	if order.OrderType != payment.OrderTypeSubscription || order.PlanID == nil {
		return apperror.BadRequest("SUBSCRIPTION_DISCOUNT_PLAN", "discount codes require a subscription order")
	}
	code, err := readDiscount(ctx, tx.Client(), order.SubscriptionDiscountCode, true)
	if err != nil {
		return err
	}
	uses, err := discountCounts(ctx, tx.Client(), code, order.UserID)
	if err != nil {
		return err
	}
	if err := payment.ValidateSubscriptionDiscount(code, uses, *order.PlanID, time.Now()); err != nil {
		return err
	}
	if code.PayPercent != order.SubscriptionDiscountPercent {
		return apperror.Conflict("SUBSCRIPTION_DISCOUNT_CHANGED", "discount terms changed; apply the code again")
	}
	return nil
}
