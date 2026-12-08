-- 319_invoice_requests.sql stores manual invoice applications, their source-order
-- claims, and administrator-issued private documents. The dedicated fee payment
-- remains an ordinary payment order, while unique source claims prevent repeated
-- applications and database backups retain the delivered invoice with its identity.
CREATE TABLE IF NOT EXISTS invoice_requests (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    fee_order_id BIGINT NOT NULL UNIQUE REFERENCES payment_orders(id),
    order_ids JSONB NOT NULL,
    amount NUMERIC(20,2) NOT NULL CHECK (amount > 0),
    service_fee NUMERIC(20,2) NOT NULL CHECK (service_fee > 0),
    total NUMERIC(20,2) NOT NULL CHECK (total = amount + service_fee),
    tax_number VARCHAR(20) NOT NULL,
    title VARCHAR(200) NOT NULL,
    email VARCHAR(254) NOT NULL,
    remark VARCHAR(1000) NOT NULL DEFAULT '',
    locale VARCHAR(20) NOT NULL DEFAULT 'zh-Hans',
    status VARCHAR(30) NOT NULL DEFAULT 'awaiting_payment'
        CHECK (status IN ('awaiting_payment','pending','issued','needs_review')),
    filename VARCHAR(255) NOT NULL DEFAULT '',
    content_type VARCHAR(100) NOT NULL DEFAULT '',
    file_data BYTEA,
    email_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (email_status IN ('pending','sending','sent','failed')),
    email_attempts INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    issued_at TIMESTAMPTZ,
    CHECK (file_data IS NULL OR octet_length(file_data) <= 10485760)
);
CREATE INDEX IF NOT EXISTS invoice_requests_user_created ON invoice_requests(user_id, id DESC);
CREATE TABLE IF NOT EXISTS invoice_request_orders (
    order_id BIGINT NOT NULL REFERENCES payment_orders(id),
    request_id BIGINT NOT NULL REFERENCES invoice_requests(id) ON DELETE CASCADE,
    PRIMARY KEY (order_id, request_id)
);
CREATE INDEX IF NOT EXISTS invoice_request_orders_request ON invoice_request_orders(request_id);
