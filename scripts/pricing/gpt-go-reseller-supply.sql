-- Run together with the storefront price migration, in the same transaction.
CREATE OR REPLACE FUNCTION public.aishop_go_reseller_rule()
RETURNS trigger LANGUAGE plpgsql AS $body$
DECLARE
  cfg jsonb := coalesce(nullif(NEW.supply_pricing::jsonb, 'null'), '{}');
  rules jsonb;
BEGIN
  SELECT coalesce(jsonb_agg(rule ORDER BY ord), '[]') INTO rules
  FROM jsonb_array_elements(coalesce(nullif(cfg->'overrides', 'null'), '[]'))
       WITH ORDINALITY AS entry(rule, ord)
  WHERE rule->>'product_id' IS DISTINCT FROM '27';
  NEW.supply_pricing := jsonb_set(cfg, '{overrides}', rules ||
      '[{"product_id":27,"sku_id":0,"mode":"fixed","value":"30"}]'::jsonb);
  RETURN NEW;
END $body$;
CREATE OR REPLACE TRIGGER aishop_zz_go_reseller_supply
BEFORE INSERT OR UPDATE OF supply_pricing ON public.reseller_profiles
FOR EACH ROW EXECUTE FUNCTION public.aishop_go_reseller_rule();
UPDATE reseller_profiles SET supply_pricing=supply_pricing, updated_at=now()
WHERE deleted_at IS NULL;
