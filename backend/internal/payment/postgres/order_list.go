package postgres

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"

	dbent "github.com/TokenFlux/TokenRouter/ent"
	"github.com/TokenFlux/TokenRouter/ent/paymentorder"
	"github.com/TokenFlux/TokenRouter/internal/payment"
)

// order_list.go queries buyer and administrator payment-order pages with their
// matching record counts.
// Payment list counts and pages use the same requested predicates but execute
// as separate queries, so concurrent order updates can change membership
// between them. User queries fix ownership, while administrator queries can
// retain all users or select a positive user ID and stored merchant/profile
// keyword.
//
// Page sizes and numbers use the shared normalization helper before offset
// calculation. Returned orders are sorted by creation time descending and
// converted through OrderFromEntity. Buyer pages break timestamp ties by ID so
// cross-page invoice collection follows a deterministic order. Buyer pages also
// observe active invoice claims in one batch so reserved sources cannot be
// selected again. Count, page or claim errors
// abort that query result, while the bound client's own transaction context
// determines any stronger snapshot guarantees. The repository does not apply
// HTTP authentication to an administrator list call.

// GetUserOrders returns the supplied user's matching order count and
// creation-descending page. Nonempty status, order type, and method filters
// compare their supplied strings directly; pagination uses QueryPagination
// defaults and cap.
//
// The count and page are separate queries without a shared snapshot
// established here, so concurrent updates can change page membership after
// counting. Count failure returns before the page query, and page failure
// returns an error instead of a partial list. Converted orders use
// OrderFromEntity ownership rules; buyer timestamp ties sort by descending ID.
// InvoiceEligible applies purchase, refund, currency and active-claim filters
// before counting and paging, so selection mode receives complete eligible pages.
// A batch claim read marks sources already reserved for invoicing; a failed claim
// read fails the list instead of presenting those purchases as selectable.
func (s *OrderStore) GetUserOrders(ctx context.Context, userID int64, p payment.OrderListParams) ([]*payment.Order, int, error) {
	q := s.client.PaymentOrder.Query().Where(paymentorder.UserIDEQ(userID))
	if p.InvoiceEligible {
		q = q.Where(
			paymentorder.StatusEQ(payment.OrderStatusCompleted),
			paymentorder.PaidAtNotNil(),
			paymentorder.OrderTypeIn(payment.OrderTypeBalance, payment.OrderTypeSubscription),
			paymentorder.RefundAmountEQ(0),
			paymentorder.RefundRequestedAtIsNil(),
			paymentorder.PayAmountGT(0),
			paymentorder.PayAmountLT(1e12),
			func(selector *sql.Selector) {
				// Match the saved currency's syntax and legacy CNY fallback before pagination;
				// filtering returned rows would leave partial pages and incorrect eligible counts.
				snapshot := selector.C(paymentorder.FieldProviderSnapshot)
				currency := "UPPER(REGEXP_REPLACE(" + snapshot + "->>'currency', '^[[:space:]]+|[[:space:]]+$', '', 'g'))"
				selector.Where(sql.ExprP("(CASE WHEN jsonb_typeof(" + snapshot + "->'currency')='string' AND " +
					currency + " ~ '^[A-Z]{3}$' THEN " + currency + " ELSE 'CNY' END) = 'CNY'"))
				selector.Where(sql.ExprP("NOT EXISTS (SELECT 1" + invoiceClaimTables +
					"WHERE c.order_id=" + selector.C(paymentorder.FieldID) + " AND " + invoiceActiveClaim + ")"))
			},
		)
	}
	if p.Status != "" {
		q = q.Where(paymentorder.StatusEQ(p.Status))
	}
	if p.OrderType != "" {
		q = q.Where(paymentorder.OrderTypeEQ(p.OrderType))
	}
	if p.PaymentType != "" {
		q = q.Where(paymentorder.PaymentTypeEQ(p.PaymentType))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count user orders: %w", err)
	}
	ps, pg := payment.QueryPagination(p.PageSize, p.Page)
	orders, err := q.Order(dbent.Desc(paymentorder.FieldCreatedAt), dbent.Desc(paymentorder.FieldID)).Limit(ps).Offset((pg - 1) * ps).All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("query user orders: %w", err)
	}
	values := orderValues(orders)
	if err := s.populateInvoiceClaims(ctx, values); err != nil {
		return nil, 0, fmt.Errorf("query user invoice claims: %w", err)
	}
	return values, total, nil
}

// AdminListOrders returns the administrator-selected count and
// creation-descending page, narrowing to a user only when userID is positive.
// Nonempty status/type/method fields and merchant/email/name keyword
// predicates apply before counting.
//
// Count and page reads remain separate observations, with normalized page size
// and offset used for the latter. Concurrent writes can alter the selected
// page after count, and equal creation timestamps have no additional tie key.
// This method does not establish administrator authentication; its HTTP caller
// applies access checks before invoking the query.
func (s *OrderStore) AdminListOrders(ctx context.Context, userID int64, p payment.OrderListParams) ([]*payment.Order, int, error) {
	q := s.client.PaymentOrder.Query()
	if userID > 0 {
		q = q.Where(paymentorder.UserIDEQ(userID))
	}
	if p.Status != "" {
		q = q.Where(paymentorder.StatusEQ(p.Status))
	}
	if p.OrderType != "" {
		q = q.Where(paymentorder.OrderTypeEQ(p.OrderType))
	}
	if p.PaymentType != "" {
		q = q.Where(paymentorder.PaymentTypeEQ(p.PaymentType))
	}
	if p.Keyword != "" {
		q = q.Where(paymentorder.Or(
			paymentorder.OutTradeNoContainsFold(p.Keyword),
			paymentorder.UserEmailContainsFold(p.Keyword),
			paymentorder.UserNameContainsFold(p.Keyword),
		))
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count admin orders: %w", err)
	}
	ps, pg := payment.QueryPagination(p.PageSize, p.Page)
	orders, err := q.Order(dbent.Desc(paymentorder.FieldCreatedAt)).Limit(ps).Offset((pg - 1) * ps).All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("query admin orders: %w", err)
	}
	return orderValues(orders), total, nil
}
