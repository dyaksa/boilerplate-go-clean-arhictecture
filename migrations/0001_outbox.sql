BEGIN;

-- UUID generator (for optional default usage in app-side)
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Status enum untuk outbox
DO $$ BEGIN
   CREATE TYPE outbox_status AS ENUM ('pending','published','failed');
EXCEPTION
   WHEN duplicate_object THEN NULL;
END $$;

-- Tabel outbox terpartisi harian berdasarkan created_at
CREATE TABLE IF NOT EXISTS outbox_events (
    id              uuid PRIMARY KEY,
    aggregate_type  text        NOT NULL,
    aggregate_id    text        NOT NULL,
    event_type      text        NOT NULL,
    schema_version  int         NOT NULL,
    key             bytea,
    payload         bytea       NOT NULL,
    headers         jsonb       NOT NULL DEFAULT '{}'::jsonb,
    status          outbox_status NOT NULL DEFAULT 'pending',
    retry_count     int         NOT NULL DEFAULT 0,
    next_retry_at   timestamptz NOT NULL DEFAULT now(),
    created_at      timestamptz NOT NULL DEFAULT now(),
    available_at    timestamptz NOT NULL DEFAULT now()
) PARTITION BY RANGE (created_at);

-- Default partition agar tetap menerima data saat partisi harian belum tersedia
CREATE TABLE IF NOT EXISTS outbox_events_default
    PARTITION OF outbox_events DEFAULT;

-- Index pada parent table (akan propagate ke partisi)
CREATE INDEX IF NOT EXISTS idx_outbox_status_next_retry_at
    ON outbox_events (status, next_retry_at);

CREATE INDEX IF NOT EXISTS idx_outbox_status_created_at
    ON outbox_events (status, created_at);

CREATE INDEX IF NOT EXISTS idx_outbox_aggregate
    ON outbox_events (aggregate_type, aggregate_id);

-- BRIN index untuk sweep sesuai waktu
CREATE INDEX IF NOT EXISTS idx_outbox_brin_created_at
    ON outbox_events USING brin (created_at);

-- Fungsi untuk memastikan partisi harian tersedia
CREATE OR REPLACE FUNCTION ensure_outbox_daily_partition(ts timestamptz)
RETURNS void
LANGUAGE plpgsql
AS $$
DECLARE
    start_date date := date_trunc('day', ts)::date;
    end_date   date := start_date + interval '1 day';
    partition_name text := format('outbox_events_%s', to_char(start_date, 'YYYYMMDD'));
    sql text;
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_class c
        JOIN pg_namespace n ON n.oid = c.relnamespace
        WHERE c.relkind = 'r'
          AND c.relname = partition_name
    ) THEN
        sql := format(
            'CREATE TABLE IF NOT EXISTS %I PARTITION OF outbox_events FOR VALUES FROM (%L) TO (%L);',
            partition_name, start_date, end_date
        );
        EXECUTE sql;
    END IF;
END $$;

-- Trigger untuk auto-create partisi harian saat insert
CREATE OR REPLACE FUNCTION outbox_partition_maintainer()
RETURNS trigger
LANGUAGE plpgsql
AS $$
BEGIN
    PERFORM ensure_outbox_daily_partition(NEW.created_at);
    RETURN NEW;
END $$;

DROP TRIGGER IF EXISTS trg_outbox_partition_maintainer ON outbox_events;
CREATE TRIGGER trg_outbox_partition_maintainer
    BEFORE INSERT ON outbox_events
    FOR EACH ROW
    EXECUTE FUNCTION outbox_partition_maintainer();

COMMIT;