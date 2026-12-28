-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.plan_rate_codes (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    plan_id text NOT NULL,
    code text NOT NULL,
    currency text NOT NULL,
    base_cents bigint NOT NULL CHECK (base_cents >= 0),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, plan_id) REFERENCES public.plans (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, plan_id, code)
);
SELECT public.tenant_table('public.plan_rate_codes');

CREATE TABLE public.meal_package_runs (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    plan_id text NOT NULL,
    status text NOT NULL,
    enrolled boolean NOT NULL,
    result_payload jsonb,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, plan_id) REFERENCES public.plans (tenant, id)
);
SELECT public.tenant_table('public.meal_package_runs');
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.meal_package_runs;
DROP TABLE public.plan_rate_codes;
RESET ROLE;
