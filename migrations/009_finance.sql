BEGIN;
SET LOCAL lock_timeout='5s';
CREATE TABLE public.workshift_finance (
 telegram_id bigint NOT NULL CHECK(telegram_id>0),
 month_key text NOT NULL CHECK(month_key ~ '^20(2[0-9]|3[0-6])-(0[1-9]|1[0-2])$'),
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 goal bigint NOT NULL CHECK(goal BETWEEN 0 AND 10000000000),
 alert_enabled boolean NOT NULL CHECK(NOT alert_enabled OR goal>0),
 payments jsonb NOT NULL CHECK(jsonb_typeof(payments)='array' AND jsonb_array_length(payments)<=200),
 notified boolean NOT NULL DEFAULT false,
 PRIMARY KEY(telegram_id,month_key)
);
CREATE INDEX workshift_pending_goals ON public.workshift_finance(telegram_id,month_key)
 WHERE alert_enabled AND NOT notified;
DO $$
BEGIN
 IF EXISTS(SELECT 1 FROM pg_roles WHERE rolname='shiftbot') THEN
   GRANT SELECT,INSERT,UPDATE ON public.workshift_finance TO shiftbot;
 END IF;
END $$;
COMMIT;
