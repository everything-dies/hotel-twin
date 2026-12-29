-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.forecasts (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    status text NOT NULL,
    horizon_days int NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.forecasts');

CREATE TABLE public.forecast_periods (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    forecast_id text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    multiplier numeric NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, forecast_id) REFERENCES public.forecasts (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.forecast_periods');

CREATE TABLE public.yield_projections (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.yield_projections');

CREATE TABLE public.yield_projection_windows (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    projection_id text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, projection_id) REFERENCES public.yield_projections (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.yield_projection_windows');

CREATE TABLE public.yield_projection_tiers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    window_id text NOT NULL,
    tier_code text NOT NULL,
    weight_bps int NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, window_id) REFERENCES public.yield_projection_windows (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.yield_projection_tiers');

CREATE TABLE public.yield_projection_targets (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    tier_id text NOT NULL,
    target_cents bigint NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, tier_id) REFERENCES public.yield_projection_tiers (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.yield_projection_targets');

CREATE TABLE public.seven_day_estimates (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    horizon_cents bigint NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.seven_day_estimates');

CREATE TABLE public.upgrade_queue_assignments (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    parent_a_id text NOT NULL,
    parent_b_id text NOT NULL,
    archived_batch_id text,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.upgrade_queue_assignments');

CREATE TABLE public.upgrade_queue_assignment_parts (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    assignment_id text NOT NULL,
    part_key text NOT NULL,
    payload jsonb NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, assignment_id) REFERENCES public.upgrade_queue_assignments (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.upgrade_queue_assignment_parts');

CREATE TABLE public.trial_variants (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    trial_id text NOT NULL,
    code text NOT NULL,
    weight int NOT NULL,
    priority int NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, trial_id) REFERENCES public.trials (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, trial_id, code)
);
SELECT public.tenant_table('public.trial_variants');

CREATE TABLE public.test_arm_binding_copies (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    source_trial_id text NOT NULL,
    target_trial_id text NOT NULL,
    copied_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, source_trial_id) REFERENCES public.trials (tenant, id),
    FOREIGN KEY (tenant, target_trial_id) REFERENCES public.trials (tenant, id),
    UNIQUE (tenant, source_trial_id, target_trial_id)
);
SELECT public.tenant_table('public.test_arm_binding_copies');

CREATE TABLE public.room_pool_members (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    room_pool_id text NOT NULL,
    member_code text NOT NULL,
    validated bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, room_pool_id) REFERENCES public.trial_room_pools (tenant, id),
    UNIQUE (tenant, room_pool_id, member_code)
);
SELECT public.tenant_table('public.room_pool_members');

RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.room_pool_members;
DROP TABLE public.test_arm_binding_copies;
DROP TABLE public.trial_variants;
DROP TABLE public.upgrade_queue_assignment_parts;
DROP TABLE public.upgrade_queue_assignments;
DROP TABLE public.seven_day_estimates;
DROP TABLE public.yield_projection_targets;
DROP TABLE public.yield_projection_tiers;
DROP TABLE public.yield_projection_windows;
DROP TABLE public.yield_projections;
DROP TABLE public.forecast_periods;
DROP TABLE public.forecasts;
RESET ROLE;
