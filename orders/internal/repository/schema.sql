CREATE TABLE IF NOT EXISTS orders (
    id          BIGSERIAL PRIMARY KEY,
    user_id     TEXT NOT NULL,
    amount      NUMERIC(18, 2) NOT NULL,
    description TEXT NOT NULL,
    status      TEXT NOT NULL
);

-- Transactional Outbox: задачи на оплату, которые ещё нужно отправить в Kafka.
CREATE TABLE IF NOT EXISTS outbox (
    id          BIGSERIAL PRIMARY KEY,
    message_key TEXT NOT NULL,
    payload     JSONB NOT NULL,
    sent_at     TIMESTAMPTZ
);
