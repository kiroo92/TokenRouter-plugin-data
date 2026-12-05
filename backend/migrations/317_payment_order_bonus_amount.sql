-- 317_payment_order_bonus_amount.sql records free credit inside each payment
-- order's total entitlement. Existing rows receive zero so their historical
-- rebate bases remain unchanged. New checkout writes the benefit snapshot before
-- provider initiation, and fulfillment reads it independently of later settings.
ALTER TABLE payment_orders
    ADD COLUMN IF NOT EXISTS bonus_amount DECIMAL(20,2) NOT NULL DEFAULT 0;

COMMENT ON COLUMN payment_orders.bonus_amount IS
    'Free credit included in amount; excluded from balance recharge affiliate rebates.';
