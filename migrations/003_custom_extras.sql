BEGIN;
SET LOCAL lock_timeout = '5s';

-- Общие правила шаблона и копии в смене. Время может служить только для учёта.
CREATE FUNCTION public.workshift_extra_valid(
    kind text, price numeric, minutes integer, rate numeric,
    qty numeric, unit_name text, pct numeric
) RETURNS boolean LANGUAGE sql IMMUTABLE AS $$
 SELECT
    (price IS NULL OR price BETWEEN 0.01 AND 100000)
    AND (minutes IS NULL OR minutes BETWEEN 1 AND 1440)
    AND (rate IS NULL OR rate BETWEEN 0.01 AND 10000)
    AND (qty IS NULL OR qty BETWEEN 0.001 AND 10000)
    AND (unit_name IS NULL OR length(btrim(unit_name)) > 0)
    AND (pct IS NULL OR pct BETWEEN 0.01 AND 1000)
    AND CASE kind
        WHEN 'fixed_amount' THEN price IS NOT NULL AND rate IS NULL AND qty IS NULL AND unit_name IS NULL AND pct IS NULL
        WHEN 'paid_minutes' THEN minutes IS NOT NULL AND price IS NULL AND qty IS NULL AND unit_name IS NULL AND pct IS NULL
        WHEN 'unit_price' THEN price IS NOT NULL AND qty IS NOT NULL AND rate IS NULL AND pct IS NULL
        WHEN 'base_percent' THEN pct IS NOT NULL AND price IS NULL AND rate IS NULL AND qty IS NULL AND unit_name IS NULL
        ELSE false
    END
$$;

CREATE TABLE public.user_extra_types (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    telegram_id bigint NOT NULL CHECK (telegram_id > 0),
    legacy_code varchar(30) CHECK (legacy_code IN ('unloading','trash','delivery')),
    name varchar(80) NOT NULL CHECK (length(btrim(name)) > 0),
    calculation_type varchar(30) NOT NULL,
    amount numeric(12,2),
    duration_minutes integer,
    hourly_rate numeric(12,2),
    quantity numeric(12,3),
    unit_label varchar(20),
    percent numeric(7,2),
    note varchar(500),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (telegram_id, id),
    UNIQUE (telegram_id, legacy_code),
    CHECK (public.workshift_extra_valid(calculation_type,amount,duration_minutes,hourly_rate,quantity,unit_label,percent))
);

CREATE FUNCTION public.workshift_extra_defaults(owner_id bigint)
RETURNS void LANGUAGE sql AS $$
    INSERT INTO public.user_extra_types
        (telegram_id, legacy_code, name, calculation_type, duration_minutes, percent)
    VALUES
        (owner_id,'unloading','Разгрузка','paid_minutes',120,NULL),
        (owner_id,'trash','Вынос мусора','paid_minutes',15,NULL),
        (owner_id,'delivery','Доставка','base_percent',NULL,50)
    ON CONFLICT (telegram_id,legacy_code) DO NOTHING
$$;

ALTER TABLE public.shifts ADD CONSTRAINT shifts_extra_owner_key UNIQUE (id,telegram_id);
ALTER TABLE public.shift_extras
    ALTER COLUMN extra_type DROP NOT NULL,
    ADD COLUMN telegram_id bigint,
    ADD COLUMN extra_definition_id bigint,
    ADD COLUMN extra_name varchar(80),
    ADD COLUMN calculation_type varchar(30),
    ADD COLUMN amount numeric(12,2),
    ADD COLUMN duration_minutes integer,
    ADD COLUMN hourly_rate numeric(12,2),
    ADD COLUMN quantity numeric(12,3),
    ADD COLUMN unit_label varchar(20),
    ADD COLUMN percent numeric(7,2),
    ADD COLUMN note varchar(500);

DO $$
DECLARE owner_id bigint;
BEGIN
  FOR owner_id IN SELECT telegram_id FROM public.users UNION SELECT telegram_id FROM public.shifts
  LOOP
    PERFORM public.workshift_extra_defaults(owner_id);
  END LOOP;
END; $$;

UPDATE public.shift_extras AS se SET
    telegram_id=s.telegram_id, extra_definition_id=t.id, extra_name=t.name,
    calculation_type=t.calculation_type, amount=t.amount, duration_minutes=t.duration_minutes,
    hourly_rate=t.hourly_rate, quantity=t.quantity, unit_label=t.unit_label, percent=t.percent, note=t.note
FROM public.shifts s JOIN public.user_extra_types t ON t.telegram_id=s.telegram_id
WHERE s.id=se.shift_id AND se.extra_type=t.legacy_code;

ALTER TABLE public.shift_extras
    ALTER COLUMN telegram_id SET NOT NULL,
    ALTER COLUMN extra_name SET NOT NULL,
    ALTER COLUMN calculation_type SET NOT NULL,
    ADD CONSTRAINT extras_named CHECK (length(btrim(extra_name))>0),
    ADD CONSTRAINT extras_valid CHECK (public.workshift_extra_valid(calculation_type,amount,duration_minutes,hourly_rate,quantity,unit_label,percent)),
    ADD CONSTRAINT extras_shift_owner FOREIGN KEY (shift_id,telegram_id) REFERENCES public.shifts(id,telegram_id) ON DELETE CASCADE,
    ADD CONSTRAINT extras_template_owner FOREIGN KEY (telegram_id,extra_definition_id) REFERENCES public.user_extra_types(telegram_id,id) ON DELETE RESTRICT,
    ADD CONSTRAINT extras_one_per_template UNIQUE (shift_id,extra_definition_id),
    ADD CONSTRAINT extras_code_template CHECK (extra_type IS NULL OR extra_definition_id IS NOT NULL);

CREATE INDEX extras_owner_template ON public.shift_extras (telegram_id, extra_definition_id);

-- Старые кнопки бота передают только shift_id и extra_type.
-- Для шаблонов в обоих клиентах копирование выполняется в том же INSERT.
CREATE FUNCTION public.workshift_copy_extra() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    t public.user_extra_types%ROWTYPE;
    owner_id bigint;
BEGIN
    SELECT telegram_id INTO STRICT owner_id FROM public.shifts WHERE id=NEW.shift_id;
    IF NEW.telegram_id IS NOT NULL AND owner_id<>NEW.telegram_id THEN
        RAISE EXCEPTION 'extra owner mismatch' USING ERRCODE='23503';
    END IF;
    NEW.telegram_id:=owner_id;
    IF NEW.extra_definition_id IS NULL AND NEW.extra_type IS NULL THEN
        RETURN NEW;
    END IF;
    IF NEW.extra_definition_id IS NULL THEN
        PERFORM public.workshift_extra_defaults(owner_id);
        SELECT * INTO t FROM public.user_extra_types
            WHERE telegram_id=owner_id AND legacy_code=NEW.extra_type AND is_active FOR SHARE;
    ELSE
        SELECT * INTO t FROM public.user_extra_types
            WHERE telegram_id=owner_id AND id=NEW.extra_definition_id AND is_active FOR SHARE;
    END IF;
    IF t.id IS NULL THEN
        RAISE EXCEPTION 'extra template unavailable' USING ERRCODE='23503';
    END IF;
    NEW.extra_definition_id:=t.id;
    NEW.extra_type:=t.legacy_code;
    NEW.extra_name:=t.name;
    NEW.calculation_type:=t.calculation_type;
    NEW.amount:=t.amount;
    NEW.duration_minutes:=t.duration_minutes;
    NEW.hourly_rate:=t.hourly_rate;
    NEW.quantity:=t.quantity;
    NEW.unit_label:=t.unit_label;
    NEW.percent:=t.percent;
    NEW.note:=t.note;
    RETURN NEW;
END; $$;
CREATE TRIGGER workshift_extra_snapshot BEFORE INSERT ON public.shift_extras
    FOR EACH ROW EXECUTE FUNCTION public.workshift_copy_extra();

COMMIT;
