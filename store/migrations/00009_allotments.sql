-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.allotments (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    item_code text NOT NULL,
    status text NOT NULL,
    sort_order integer NOT NULL,
    active_run_id text,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    UNIQUE (tenant, item_code)
);
SELECT public.tenant_table('public.allotments');
SELECT public.guard_columns('public.allotments', ARRAY['status', 'sort_order']);

-- A single revision per brand serializes repairs across workers.
CREATE TABLE public.allotment_orders (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL CHECK (id = 'order'),
    version bigint NOT NULL DEFAULT 1,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.allotment_orders');

-- +goose StatementBegin
CREATE FUNCTION public.repair_allotment_order() RETURNS trigger
LANGUAGE plpgsql SECURITY INVOKER SET search_path = pg_catalog AS $$
BEGIN
    WITH ranked AS (
        SELECT id, row_number() OVER (ORDER BY sort_order, id) AS position
        FROM public.allotments WHERE tenant = NEW.tenant
    )
    UPDATE public.allotments AS a
    SET sort_order = ranked.position, version = a.version + 1, updated_at = NEW.updated_at
    FROM ranked
    WHERE a.tenant = NEW.tenant AND a.id = ranked.id
      AND a.active_run_id IS NULL AND a.sort_order <> ranked.position;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER repair_allotment_order AFTER INSERT OR UPDATE ON public.allotment_orders
FOR EACH ROW EXECUTE FUNCTION public.repair_allotment_order();
REVOKE ALL ON FUNCTION public.repair_allotment_order() FROM PUBLIC;
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.allotment_orders;
DROP FUNCTION public.repair_allotment_order();
DROP TABLE public.allotments;
RESET ROLE;
