-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.cancellation_policies (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    cutoff_hours integer NOT NULL CHECK (cutoff_hours >= 0),
    penalty_bps integer NOT NULL CHECK (penalty_bps BETWEEN 0 AND 10000),
    active boolean NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.cancellation_policies');
CREATE INDEX cancellation_policies_by_name ON public.cancellation_policies (tenant, name, id) WHERE active;

CREATE TABLE public.plans (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    status text NOT NULL,
    rate_code_hash text NOT NULL,
    external_id text,
    effective_rates_ref text,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.plans');
SELECT public.guard_columns('public.plans', ARRAY['status', 'rate_code_hash']);

CREATE TABLE public.plan_rule_links (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    plan_id text NOT NULL,
    rule_kind text NOT NULL,
    rule_id text NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, plan_id) REFERENCES public.plans (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, plan_id, rule_kind, rule_id)
);
SELECT public.tenant_table('public.plan_rule_links');
CREATE INDEX plan_rule_links_by_rule ON public.plan_rule_links (tenant, rule_kind, rule_id);
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.plan_rule_links;
DROP TABLE public.plans;
DROP TABLE public.cancellation_policies;
RESET ROLE;
