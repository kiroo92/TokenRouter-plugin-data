-- 318_subscription_discount_codes.sql stores reusable subscription discount policies
-- and immutable order pricing snapshots. Existing orders keep an empty code and
-- zero discount. Uses are derived from paid and reserved orders, so no separate
-- counter can drift when a callback is replayed or an unpaid order closes.
CREATE TABLE IF NOT EXISTS subscription_discount_codes (
    id BIGSERIAL PRIMARY KEY,
    code VARCHAR(32) NOT NULL UNIQUE,
    pay_percent NUMERIC(5,2) NOT NULL CHECK (pay_percent > 0 AND pay_percent < 100),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    max_uses INTEGER NOT NULL DEFAULT 0 CHECK (max_uses >= 0),
    max_uses_per_user INTEGER NOT NULL DEFAULT 1 CHECK (max_uses_per_user >= 0),
    plan_ids JSONB NOT NULL DEFAULT '[]'::jsonb,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

ALTER TABLE payment_orders
    ADD COLUMN IF NOT EXISTS subscription_discount_code VARCHAR(32) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS subscription_discount_percent NUMERIC(5,2) NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS subscription_discount_amount NUMERIC(20,3) NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS payment_orders_subscription_discount_usage
    ON payment_orders (subscription_discount_code, user_id)
    WHERE subscription_discount_code <> '';
