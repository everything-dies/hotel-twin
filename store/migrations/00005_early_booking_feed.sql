-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.early_booking_feed_snapshots (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    source_key text NOT NULL,
    payload jsonb NOT NULL,
    received_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.early_booking_feed_snapshots');

CREATE TABLE public.early_booking_latest_snapshots (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    source_key text NOT NULL,
    snapshot_id text NOT NULL,
    payload jsonb NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, snapshot_id) REFERENCES public.early_booking_feed_snapshots (tenant, id),
    UNIQUE (tenant, source_key)
);
SELECT public.tenant_table('public.early_booking_latest_snapshots');

-- +goose StatementBegin
CREATE FUNCTION public.check_snapshot_source() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public.early_booking_feed_snapshots
                   WHERE tenant = NEW.tenant AND id = NEW.snapshot_id AND source_key = NEW.source_key) THEN
        RAISE foreign_key_violation USING MESSAGE = 'snapshot source mismatch';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER check_snapshot_source BEFORE INSERT OR UPDATE ON public.early_booking_latest_snapshots
    FOR EACH ROW EXECUTE FUNCTION public.check_snapshot_source();
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.early_booking_latest_snapshots;
DROP TABLE public.early_booking_feed_snapshots;
DROP FUNCTION public.check_snapshot_source();
RESET ROLE;
