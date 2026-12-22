BEGIN;
SET LOCAL lock_timeout='5s';
CREATE TABLE public.workshift_payroll (
 telegram_id bigint NOT NULL CHECK(telegram_id>0),
 month_key text NOT NULL CHECK(month_key ~ '^20(2[0-9]|3[0-6])-(0[1-9]|1[0-2])$'),
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 rules jsonb NOT NULL CHECK(jsonb_typeof(rules)='object' AND jsonb_typeof(rules->'Bands')='array'),
 PRIMARY KEY(telegram_id,month_key)
);
-- NULL у старых смен означает прежнюю формулу. [] отключает все надбавки.
ALTER TABLE public.shifts ADD COLUMN pay_bands jsonb CHECK(jsonb_typeof(pay_bands)='array');
CREATE FUNCTION public.workshift_pay_snapshot() RETURNS trigger LANGUAGE plpgsql
SET search_path=pg_catalog AS $$
BEGIN
 IF TG_OP='UPDATE' THEN
   NEW.pay_bands:=OLD.pay_bands;
 ELSE
   SELECT p.rules->'Bands' INTO NEW.pay_bands FROM public.workshift_payroll p
   WHERE p.telegram_id=NEW.telegram_id AND p.month_key<=to_char(NEW.start_time AT TIME ZONE NEW.timezone,'YYYY-MM')
   ORDER BY p.month_key DESC LIMIT 1;
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER workshift_pay_snapshot BEFORE INSERT OR UPDATE OF pay_bands ON public.shifts
 FOR EACH ROW EXECUTE FUNCTION public.workshift_pay_snapshot();
COMMIT;
