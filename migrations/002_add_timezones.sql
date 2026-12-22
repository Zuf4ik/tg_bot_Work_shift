BEGIN;

ALTER TABLE public.users
    ADD COLUMN timezone TEXT NOT NULL
    DEFAULT 'Asia/Yekaterinburg',
    ADD CONSTRAINT users_timezone_length_check
        CHECK (length(timezone) BETWEEN 1 AND 128);

ALTER TABLE public.shifts
    ADD COLUMN timezone TEXT NOT NULL
    DEFAULT 'Asia/Yekaterinburg',
    ADD CONSTRAINT shifts_timezone_length_check
        CHECK (length(timezone) BETWEEN 1 AND 128);

COMMIT;