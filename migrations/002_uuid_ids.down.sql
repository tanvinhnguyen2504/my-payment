-- Revert orders.id: UUID -> TEXT
ALTER TABLE orders ALTER COLUMN id DROP DEFAULT;
ALTER TABLE orders ALTER COLUMN id TYPE TEXT;

-- Revert payments
ALTER TABLE payments DROP CONSTRAINT payments_order_id_fkey;
ALTER TABLE payments ALTER COLUMN id DROP DEFAULT;
ALTER TABLE payments ALTER COLUMN id TYPE TEXT;
ALTER TABLE payments ALTER COLUMN order_id TYPE TEXT;
ALTER TABLE payments ADD CONSTRAINT payments_order_id_fkey FOREIGN KEY (order_id) REFERENCES orders(id);

-- Revert webhook_events.id: UUID -> BIGINT with a new sequence
ALTER TABLE webhook_events ALTER COLUMN id DROP DEFAULT;
ALTER TABLE webhook_events ALTER COLUMN id TYPE BIGINT USING 0;
CREATE SEQUENCE webhook_events_id_seq;
ALTER TABLE webhook_events ALTER COLUMN id SET DEFAULT nextval('webhook_events_id_seq');
ALTER SEQUENCE webhook_events_id_seq OWNED BY webhook_events.id;
