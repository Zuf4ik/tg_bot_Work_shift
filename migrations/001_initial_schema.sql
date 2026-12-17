--
-- PostgreSQL database dump
--

\restrict s1WyOr17Cc3t59565siHqsLBafHJ0j98xw8YZBcBgECfOuo8fcG3iBRjkxDJ1Mc

-- Dumped from database version 16.16 (Ubuntu 16.16-0ubuntu0.24.04.1)
-- Dumped by pg_dump version 16.16 (Ubuntu 16.16-0ubuntu0.24.04.1)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: public; Type: SCHEMA; Schema: -; Owner: -
--

-- *not* creating schema, since initdb creates it


--
-- Name: btree_gist; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS btree_gist WITH SCHEMA public;


--
-- Name: EXTENSION btree_gist; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON EXTENSION btree_gist IS 'support for indexing common datatypes in GiST';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: production_calendar; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.production_calendar (
    year integer NOT NULL,
    month integer NOT NULL,
    norm_hours numeric(6,2) NOT NULL,
    CONSTRAINT production_calendar_month_check CHECK (((month >= 1) AND (month <= 12))),
    CONSTRAINT production_calendar_norm_hours_check CHECK ((norm_hours > (0)::numeric))
);


--
-- Name: shift_extras; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.shift_extras (
    id bigint NOT NULL,
    shift_id integer NOT NULL,
    extra_type character varying(30) NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT shift_extras_extra_type_check CHECK (((extra_type)::text = ANY ((ARRAY['unloading'::character varying, 'trash'::character varying, 'delivery'::character varying])::text[])))
);


--
-- Name: shift_extras_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.shift_extras_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: shift_extras_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.shift_extras_id_seq OWNED BY public.shift_extras.id;


--
-- Name: shifts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.shifts (
    id integer NOT NULL,
    telegram_id bigint NOT NULL,
    start_time timestamp with time zone NOT NULL,
    end_time timestamp with time zone NOT NULL,
    break_minutes integer DEFAULT 0 NOT NULL,
    hourly_rate double precision NOT NULL,
    CONSTRAINT shifts_break_duration_check CHECK ((((break_minutes)::double precision * '00:01:00'::interval) < (end_time - start_time))),
    CONSTRAINT shifts_break_minutes_check CHECK (((break_minutes >= 0) AND (break_minutes <= 360))),
    CONSTRAINT shifts_date_range_check CHECK (((start_time >= '2019-12-31 22:00:00+03'::timestamp with time zone) AND (end_time < '2036-12-31 22:00:00+03'::timestamp with time zone))),
    CONSTRAINT shifts_duration_check CHECK ((((end_time - start_time) >= '00:01:00'::interval) AND ((end_time - start_time) <= '24:00:00'::interval))),
    CONSTRAINT shifts_hourly_rate_check CHECK (((hourly_rate >= (0)::double precision) AND (hourly_rate <= (10000)::double precision))),
    CONSTRAINT shifts_telegram_id_check CHECK ((telegram_id > 0))
);


--
-- Name: shifts_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.shifts_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: shifts_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.shifts_id_seq OWNED BY public.shifts.id;


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    telegram_id bigint NOT NULL,
    hourly_rate double precision DEFAULT 0 NOT NULL,
    CONSTRAINT users_hourly_rate_check CHECK (((hourly_rate >= (0)::double precision) AND (hourly_rate <= (10000)::double precision))),
    CONSTRAINT users_telegram_id_check CHECK ((telegram_id > 0))
);


--
-- Name: shift_extras id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_extras ALTER COLUMN id SET DEFAULT nextval('public.shift_extras_id_seq'::regclass);


--
-- Name: shifts id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shifts ALTER COLUMN id SET DEFAULT nextval('public.shifts_id_seq'::regclass);


--
-- Name: production_calendar production_calendar_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.production_calendar
    ADD CONSTRAINT production_calendar_pkey PRIMARY KEY (year, month);


--
-- Name: shift_extras shift_extras_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_extras
    ADD CONSTRAINT shift_extras_pkey PRIMARY KEY (id);


--
-- Name: shift_extras shift_extras_shift_id_extra_type_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_extras
    ADD CONSTRAINT shift_extras_shift_id_extra_type_key UNIQUE (shift_id, extra_type);


--
-- Name: shifts shifts_no_overlap; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shifts
    ADD CONSTRAINT shifts_no_overlap EXCLUDE USING gist (telegram_id WITH =, tstzrange(start_time, end_time, '[)'::text) WITH &&);


--
-- Name: shifts shifts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shifts
    ADD CONSTRAINT shifts_pkey PRIMARY KEY (id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (telegram_id);


--
-- Name: idx_shift_extras_shift_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_shift_extras_shift_id ON public.shift_extras USING btree (shift_id);


--
-- Name: idx_shifts_telegram_id_start_time; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_shifts_telegram_id_start_time ON public.shifts USING btree (telegram_id, start_time);


--
-- Name: shift_extras shift_extras_shift_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.shift_extras
    ADD CONSTRAINT shift_extras_shift_id_fkey FOREIGN KEY (shift_id) REFERENCES public.shifts(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict s1WyOr17Cc3t59565siHqsLBafHJ0j98xw8YZBcBgECfOuo8fcG3iBRjkxDJ1Mc

