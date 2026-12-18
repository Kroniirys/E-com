DO $$ BEGIN
 IF EXISTS (SELECT 1 FROM cart_sessions) OR EXISTS (SELECT 1 FROM coupons WHERE campaign <> '') OR EXISTS (SELECT 1 FROM product_views)
 THEN RAISE EXCEPTION 'Refusing to discard campaign, conversion or view data'; END IF;
END $$;
DROP TRIGGER reviews_generation ON reviews;
DROP TABLE cart_sessions;
DROP TABLE product_views;
ALTER TABLE coupons DROP COLUMN campaign;
