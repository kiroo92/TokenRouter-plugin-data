package httpapi

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/TokenFlux/TokenRouter/internal/identity/httpapi/authctx"
	"github.com/TokenFlux/TokenRouter/internal/payment"
	response "github.com/TokenFlux/TokenRouter/internal/server/httpx"
)

// subscription_discounts.go exposes subscription code management and authenticated
// checkout previews. Administrator endpoints replace complete policies and retain
// immutable code identities. Buyer previews use the authenticated user for usage
// limits and accept only a plan, payment method and code, never a supplied price.

// SubscriptionDiscountQuoteRequest selects a sale plan and code for a payment method.
type SubscriptionDiscountQuoteRequest struct {
	PlanID      int64  `json:"plan_id" binding:"required,gt=0"` // selected sale plan identity
	PaymentType string `json:"payment_type" binding:"required"` // selected visible payment method
	Code        string `json:"code" binding:"required,max=32"`  // entered subscription discount code
}

// QuoteSubscriptionDiscount returns current totals without reserving a code use.
// Authentication supplies the buyer identity; submitted prices and user identities
// are not accepted. Checkout independently revalidates capacity when creating the order.
func (h *PaymentHandler) QuoteSubscriptionDiscount(c *gin.Context) {
	subject, ok := authctx.GetAuthSubjectFromContext(c)
	if !ok {
		response.Unauthorized(c, "User not authenticated")
		return
	}
	var req SubscriptionDiscountQuoteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid discount quote request")
		return
	}
	quote, err := h.paymentService.QuoteSubscriptionDiscount(c.Request.Context(), subject.UserID, req.PlanID, req.PaymentType, req.Code)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, quote)
}

// ListSubscriptionDiscounts returns administrator policies with paid and reserved usage.
func (h *AdminHandler) ListSubscriptionDiscounts(c *gin.Context) {
	values, err := h.paymentService.ListDiscountCodes(c.Request.Context())
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, values)
}

// SaveSubscriptionDiscount creates or replaces a complete administrator policy.
// An absent route id creates a code; positive ids update an existing immutable
// identifier. Invalid input or conflicting identities leave the stored policy unchanged.
func (h *AdminHandler) SaveSubscriptionDiscount(c *gin.Context) {
	var id int64
	if raw := c.Param("id"); raw != "" {
		var err error
		id, err = strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			response.BadRequest(c, "Invalid discount identifier")
			return
		}
	}
	var req payment.SubscriptionDiscountInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid discount policy")
		return
	}
	value, err := h.paymentService.SaveDiscountCode(c.Request.Context(), id, req)
	if err != nil {
		response.ErrorFrom(c, err)
		return
	}
	response.Success(c, value)
}
