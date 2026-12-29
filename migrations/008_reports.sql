BEGIN;
SET LOCAL lock_timeout='5s';
CREATE TABLE public.workshift_reports (
 telegram_id bigint PRIMARY KEY CHECK(telegram_id>0),
 weekly boolean NOT NULL,
 monthly boolean NOT NULL,
 week_day integer NOT NULL CHECK(week_day BETWEEN 1 AND 7),
 month_day integer NOT NULL CHECK(month_day BETWEEN 1 AND 28),
 week_hour integer NOT NULL CHECK(week_hour BETWEEN 0 AND 23),
 month_hour integer NOT NULL CHECK(month_hour BETWEEN 0 AND 23),
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 changed_at timestamptz NOT NULL DEFAULT now()
);
CREATE TABLE public.workshift_report_log (
 telegram_id bigint NOT NULL REFERENCES public.workshift_reports ON DELETE CASCADE,
 kind text NOT NULL CHECK(kind IN ('week','month')),
 period_end date NOT NULL,
 claimed_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(telegram_id,kind,period_end)
);
DO $$
BEGIN
 IF EXISTS(SELECT 1 FROM pg_roles WHERE rolname='shiftbot') THEN
   GRANT SELECT,INSERT,UPDATE ON public.workshift_reports TO shiftbot;
   GRANT SELECT,INSERT ON public.workshift_report_log TO shiftbot;
 END IF;
END $$;
COMMIT;
