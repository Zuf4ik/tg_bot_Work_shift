BEGIN;
SET LOCAL lock_timeout='5s';
-- Одно право отмены на пользователя. Храним только номера и версии строк.
CREATE TABLE public.workshift_batches (
 telegram_id bigint PRIMARY KEY CHECK(telegram_id>0),
 ticket uuid NOT NULL DEFAULT gen_random_uuid(),
 shift_ids integer[] NOT NULL CHECK(cardinality(shift_ids) BETWEEN 1 AND 93),
 versions jsonb NOT NULL,
 first_day date NOT NULL,
 last_day date NOT NULL CHECK(last_day>=first_day)
);
DO $$
BEGIN
 IF EXISTS (SELECT 1 FROM pg_roles WHERE rolname='shiftbot') THEN
   GRANT SELECT, INSERT, UPDATE, DELETE ON public.workshift_batches TO shiftbot;
 END IF;
END $$;
COMMIT;
