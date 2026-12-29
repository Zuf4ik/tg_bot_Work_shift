BEGIN;
SET LOCAL lock_timeout='5s';
CREATE TABLE public.workshift_reminders (
 telegram_id bigint PRIMARY KEY CHECK(telegram_id>0),
 lead_minutes integer NOT NULL CHECK(lead_minutes IN (0,30,60,120,180)),
 evening_hour integer NOT NULL CHECK(evening_hour IN (0,18,19,20,21,22)),
 after_shift boolean NOT NULL,
 revision bigint NOT NULL DEFAULT 1 CHECK(revision>0),
 changed_at timestamptz NOT NULL DEFAULT now()
);
-- Один запрос на отправку для каждого события. Удаление смены очищает журнал.
CREATE TABLE public.workshift_reminder_log (
 shift_id integer NOT NULL REFERENCES public.shifts(id) ON DELETE CASCADE,
 event_at timestamptz NOT NULL,
 claimed_at timestamptz NOT NULL DEFAULT now(),
 PRIMARY KEY(shift_id,event_at)
);
DO $$
BEGIN
 IF EXISTS(SELECT 1 FROM pg_roles WHERE rolname='shiftbot') THEN
   GRANT SELECT,INSERT,UPDATE ON public.workshift_reminders TO shiftbot;
   GRANT SELECT,INSERT ON public.workshift_reminder_log TO shiftbot;
 END IF;
END $$;
COMMIT;
