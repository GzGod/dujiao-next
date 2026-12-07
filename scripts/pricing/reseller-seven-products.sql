-- Production catalog IDs. Level prices are the same records used for agent quotes.
BEGIN;
CREATE OR REPLACE FUNCTION aishop_reseller_seven_supply() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
  ids bigint[] := ARRAY[31,32,36,37,38,39,40];
  cfg jsonb := coalesce(NEW.supply_pricing::jsonb,'{}');
  previous jsonb;
  rules jsonb;
  grade text := coalesce(nullif(cfg->>'grade',''),'basic');
  activating boolean;
  item record;
  kept jsonb;
BEGIN
  IF NEW.status <> 'active' OR NEW.deleted_at IS NOT NULL THEN RETURN NEW; END IF;
  activating := TG_OP='INSERT' OR OLD.status IS DISTINCT FROM 'active';
  IF NOT activating AND grade IS NOT DISTINCT FROM coalesce(OLD.supply_pricing->>'grade','basic') THEN RETURN NEW; END IF;
  previous := coalesce(OLD.supply_pricing::jsonb,'{}');
  SELECT coalesce(jsonb_agg(v),'[]') INTO rules FROM jsonb_array_elements(coalesce(cfg->'overrides','[]')) v
    WHERE NOT ((v->>'product_id')::bigint = ANY(ids));
  FOR item IN SELECT unnest(ids) AS id LOOP
    kept := NULL;
    -- Lin's six pre-existing custom SKU quotes. Residential IP follows grade.
    IF NEW.id=22 AND item.id<>38 THEN
      SELECT jsonb_agg(v) INTO kept FROM jsonb_array_elements(coalesce(previous->'overrides','[]')) v WHERE (v->>'product_id')::bigint=item.id;
    END IF;
    IF kept IS NULL THEN
      SELECT jsonb_build_array(jsonb_build_object('mode','fixed','product_id',item.id,'sku_id',0,'value',m.price_amount::text)) INTO kept
        FROM member_level_prices m JOIN member_levels l ON l.id=m.member_level_id
        WHERE m.product_id=item.id AND m.sku_id=0 AND m.deleted_at IS NULL AND m.price_amount>0
        AND l.is_active AND l.deleted_at IS NULL AND l.slug=CASE grade WHEN 'basic' THEN 'dealer' WHEN 'intermediate' THEN 'dealer-pro' WHEN 'advanced' THEN 'dealer-elite' END;
      IF kept IS NULL THEN RAISE EXCEPTION 'Missing grade price for % / %',grade,item.id; END IF;
    END IF;
    rules := rules || kept;
  END LOOP;
  cfg := jsonb_set(cfg,'{overrides}',rules);
  IF activating THEN
    IF jsonb_typeof(cfg->'allowed_product_ids')='array' THEN
      cfg := jsonb_set(cfg,'{allowed_product_ids}',(SELECT jsonb_agg(id ORDER BY id) FROM
        (SELECT value::bigint id FROM jsonb_array_elements_text(cfg->'allowed_product_ids') UNION SELECT unnest(ids)) a));
    END IF;
    IF jsonb_typeof(cfg->'blocked_product_ids')='array' THEN
      cfg := jsonb_set(cfg,'{blocked_product_ids}',(SELECT coalesce(jsonb_agg(v),'[]') FROM jsonb_array_elements(cfg->'blocked_product_ids') v WHERE NOT(v::text::bigint=ANY(ids))));
    END IF;
  END IF;
  NEW.supply_pricing := cfg;
  RETURN NEW;
END $$;

CREATE OR REPLACE FUNCTION aishop_reseller_seven_list() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
  IF NEW.status <> 'active' OR NEW.deleted_at IS NOT NULL OR (TG_OP='UPDATE' AND OLD.status='active') THEN RETURN NEW; END IF;
  INSERT INTO reseller_product_settings(reseller_id,product_id,sku_id,is_listed,pricing_mode,fixed_price_amount,created_at,updated_at)
    SELECT NEW.id,p.id,s.id,true,'fixed_price',s.price,now(),now() FROM products p CROSS JOIN LATERAL
      (SELECT 0::bigint id,p.price_amount price UNION ALL SELECT k.id,k.price_amount FROM product_skus k WHERE k.product_id=p.id AND k.deleted_at IS NULL AND k.is_active) s
    WHERE p.id IN (31,32,36,37,38,39,40) AND p.deleted_at IS NULL AND p.is_active
  ON CONFLICT(reseller_id,product_id,sku_id) WHERE deleted_at IS NULL DO UPDATE SET is_listed=true,
    pricing_mode=CASE WHEN NEW.id=22 THEN reseller_product_settings.pricing_mode ELSE excluded.pricing_mode END,
    fixed_price_amount=CASE WHEN NEW.id=22 THEN reseller_product_settings.fixed_price_amount ELSE excluded.fixed_price_amount END, updated_at=now();
  RETURN NEW;
END $$;
CREATE OR REPLACE TRIGGER aishop_reseller_seven_supply BEFORE INSERT OR UPDATE OF status,supply_pricing ON reseller_profiles FOR EACH ROW EXECUTE FUNCTION aishop_reseller_seven_supply();
CREATE OR REPLACE TRIGGER aishop_reseller_seven_list AFTER INSERT OR UPDATE OF status ON reseller_profiles FOR EACH ROW EXECUTE FUNCTION aishop_reseller_seven_list();
COMMIT;
