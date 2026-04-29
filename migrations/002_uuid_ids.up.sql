-- Drop FK before touching the referenced column (orders.id)
ALTER TABLE payments DROP CONSTRAINT payments_order_id_fkey;

-- orders.id: TEXT -> UUID (values are already UUID strings, cast is safe)
ALTER TABLE orders ALTER COLUMN id TYPE UUID USING id::UUID;
ALTER TABLE orders ALTER COLUMN id SET DEFAULT gen_random_uuid();

-- payments: alter both columns, restore FK
ALTER TABLE payments ALTER COLUMN id TYPE UUID USING id::UUID;
ALTER TABLE payments ALTER COLUMN id SET DEFAULT gen_random_uuid();
ALTER TABLE payments ALTER COLUMN order_id TYPE UUID USING order_id::UUID;
ALTER TABLE payments ADD CONSTRAINT payments_order_id_fkey FOREIGN KEY (order_id) REFERENCES orders(id);

-- webhook_events.id: BIGSERIAL -> UUID
-- Integer rows get new random UUIDs; deduplication still relies on UNIQUE(provider, event_id)
ALTER TABLE webhook_events ALTER COLUMN id DROP DEFAULT;
DROP SEQUENCE IF EXISTS webhook_events_id_seq;
ALTER TABLE webhook_events ALTER COLUMN id TYPE UUID USING gen_random_uuid();
ALTER TABLE webhook_events ALTER COLUMN id SET DEFAULT gen_random_uuid();
