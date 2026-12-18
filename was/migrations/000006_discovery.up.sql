ALTER TABLE coupons ADD COLUMN campaign text NOT NULL DEFAULT '' CHECK (campaign IN ('','flash','combo'));
CREATE CONSTRAINT TRIGGER reviews_generation AFTER INSERT OR UPDATE OR DELETE ON reviews DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION bump_catalog_generation();
CREATE TABLE product_views (
    product_id uuid NOT NULL REFERENCES products(id) ON DELETE CASCADE,
    day date NOT NULL,
    views bigint NOT NULL CHECK (views > 0),
    PRIMARY KEY (day, product_id)
);

CREATE TABLE cart_sessions (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    cart_id uuid NOT NULL REFERENCES carts(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    ended_at timestamptz,
    order_id uuid UNIQUE REFERENCES orders(id)
);
CREATE UNIQUE INDEX cart_sessions_open ON cart_sessions(cart_id) WHERE ended_at IS NULL;
CREATE INDEX cart_sessions_created ON cart_sessions(created_at);
