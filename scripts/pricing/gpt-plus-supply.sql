-- AIshop production catalog: verify identity before installing the product-specific policy.
BEGIN;
SET LOCAL lock_timeout = '5s';
LOCK TABLE products, product_skus, member_levels, member_level_prices, reseller_profiles IN SHARE ROW EXCLUSIVE MODE;
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM products WHERE id=19 AND slug='upstream-1-3-1793979782658' AND deleted_at IS NULL)
     OR NOT EXISTS (SELECT 1 FROM product_skus WHERE product_id=19 AND cost_price_amount>0 AND deleted_at IS NULL) THEN
    RAISE EXCEPTION 'GPT Plus mapping or cost missing';
  END IF;
END $$;

CREATE OR REPLACE FUNCTION aishop_sync_plus_level_prices() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  INSERT INTO member_level_prices(member_level_id,product_id,sku_id,price_amount,created_at,updated_at)
  SELECT l.id,19,c.sku_id,ceil(c.cost*101)/100,now(),now()
  FROM member_levels l CROSS JOIN (
    SELECT 0 AS sku_id,cost_price_amount AS cost FROM products WHERE id=19
    UNION ALL SELECT id,cost_price_amount FROM product_skus WHERE product_id=19 AND deleted_at IS NULL
  ) c
  WHERE l.deleted_at IS NULL AND l.slug IN ('dealer','dealer-pro','dealer-elite') AND c.cost>0
  ON CONFLICT (member_level_id,product_id,sku_id) DO UPDATE SET
    price_amount=excluded.price_amount, price_rate=NULL, deleted_at=NULL, updated_at=now()
  WHERE member_level_prices.price_amount IS DISTINCT FROM excluded.price_amount
     OR member_level_prices.price_rate IS NOT NULL OR member_level_prices.deleted_at IS NOT NULL;
  RETURN NULL;
END $$;
CREATE OR REPLACE TRIGGER aishop_plus_product_price AFTER INSERT OR UPDATE OF cost_price_amount ON products
  FOR EACH ROW WHEN (NEW.id=19) EXECUTE FUNCTION aishop_sync_plus_level_prices();
CREATE OR REPLACE TRIGGER aishop_plus_sku_price AFTER INSERT OR UPDATE OF cost_price_amount ON product_skus
  FOR EACH ROW WHEN (NEW.product_id=19) EXECUTE FUNCTION aishop_sync_plus_level_prices();
CREATE OR REPLACE TRIGGER aishop_plus_agent_grade AFTER INSERT OR UPDATE OF slug ON member_levels
  FOR EACH ROW WHEN (NEW.slug IN ('dealer','dealer-pro','dealer-elite')) EXECUTE FUNCTION aishop_sync_plus_level_prices();

-- Preserve all permissions and other products' rules, including their original order.
CREATE OR REPLACE FUNCTION aishop_plus_reseller_rule() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  settings jsonb := coalesce(nullif(NEW.supply_pricing::jsonb,'null'::jsonb),'{}'::jsonb);
  rules jsonb;
BEGIN
  SELECT coalesce(jsonb_agg(rule ORDER BY pos),'[]'::jsonb) INTO rules
    FROM jsonb_array_elements(coalesce(nullif(settings->'overrides','null'::jsonb),'[]'::jsonb))
         WITH ORDINALITY AS r(rule,pos)
    WHERE rule->>'product_id' IS DISTINCT FROM '19';
  NEW.supply_pricing := jsonb_set(settings,'{overrides}',rules ||
    '[{"product_id":19,"sku_id":0,"mode":"cost_markup","value":"1"}]'::jsonb)::json;
  RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER aishop_plus_reseller_price BEFORE INSERT OR UPDATE OF supply_pricing ON reseller_profiles
  FOR EACH ROW EXECUTE FUNCTION aishop_plus_reseller_rule();
UPDATE products SET cost_price_amount=cost_price_amount WHERE id=19;
UPDATE reseller_profiles SET supply_pricing=supply_pricing WHERE deleted_at IS NULL;
COMMIT;
