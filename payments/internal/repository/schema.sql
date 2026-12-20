CREATE TABLE IF NOT EXISTS accounts (
    user_id TEXT PRIMARY KEY,
    balance NUMERIC(18, 2) NOT NULL DEFAULT 0 CHECK (balance >= 0)
);

-- Transactional Inbox: order_id — первичный ключ, поэтому дубль задачи не вставится.
CREATE TABLE IF NOT EXISTS inbox (
    order_id     BIGINT PRIMARY KEY,
    user_id      TEXT NOT NULL,
    amount       NUMERIC(18, 2) NOT NULL,
    processed_at TIMESTAMPTZ
);

-- Transactional Outbox: результаты оплаты, которые ещё нужно отправить в Kafka.
CREATE TABLE IF NOT EXISTS outbox (
    id          BIGSERIAL PRIMARY KEY,
    message_key TEXT NOT NULL,
    payload     JSONB NOT NULL,
    sent_at     TIMESTAMPTZ
);
