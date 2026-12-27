BEGIN;
SET LOCAL lock_timeout='5s';
CREATE TABLE public.workshift_templates (
 telegram_id bigint PRIMARY KEY CHECK(telegram_id>0),
 revision bigint NOT NULL CHECK(revision>0),
 items jsonb NOT NULL CHECK(jsonb_typeof(items)='array' AND jsonb_array_length(items)<=100)
);
DO $$
BEGIN
 IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname='shiftbot') THEN
   GRANT SELECT, INSERT, UPDATE ON public.workshift_templates TO shiftbot;
 END IF;
END $$;
COMMIT;
