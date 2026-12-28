-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.trial_revisions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    revision integer NOT NULL,
    snapshot jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    trial_id text NOT NULL,
    FOREIGN KEY (tenant, trial_id) REFERENCES public.trials (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, trial_id, revision),
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.trial_revisions');

CREATE TABLE public.test_arm_bindings (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    trial_id text NOT NULL,
    arm_code text NOT NULL,
    room_code text NOT NULL,
    updated_at timestamptz NOT NULL,
    FOREIGN KEY (tenant, trial_id) REFERENCES public.trials (tenant, id),
    UNIQUE (tenant, trial_id, arm_code, room_code),
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.test_arm_bindings');

CREATE TABLE public.room_upgrade_options (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    code text NOT NULL,
    position bigint NOT NULL CHECK (position > 0),
    board_cents bigint NOT NULL CHECK (board_cents >= 0),
    child_discount_bps integer NOT NULL DEFAULT 0,
    updated_at timestamptz NOT NULL,
    UNIQUE (tenant, position) DEFERRABLE INITIALLY DEFERRED,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.room_upgrade_options');

CREATE TABLE public.voucher_terms (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    code text NOT NULL,
    terms_text text NOT NULL,
    valid_from date NOT NULL,
    valid_to date NOT NULL CHECK (valid_to >= valid_from),
    updated_at timestamptz NOT NULL,
    UNIQUE (tenant, code),
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.voucher_terms');

CREATE TABLE public.stay_length_samples (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    nights integer NOT NULL CHECK (nights > 0),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.stay_length_samples');

CREATE TABLE public.allotment_runs (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    allotment_id text NOT NULL,
    mode text NOT NULL,
    status text NOT NULL,
    result_payload jsonb,
    updated_at timestamptz NOT NULL,
    FOREIGN KEY (tenant, allotment_id) REFERENCES public.allotments (tenant, id),
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.allotment_runs');

CREATE TABLE public.group_booking_blocks (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    plan_id text NOT NULL,
    status text NOT NULL,
    result_bucket text NOT NULL,
    result_object text NOT NULL,
    updated_at timestamptz NOT NULL,
    FOREIGN KEY (tenant, plan_id) REFERENCES public.plans (tenant, id),
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.group_booking_blocks');
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.group_booking_blocks;
DROP TABLE public.allotment_runs;
DROP TABLE public.stay_length_samples;
DROP TABLE public.voucher_terms;
DROP TABLE public.room_upgrade_options;
DROP TABLE public.test_arm_bindings;
DROP TABLE public.trial_revisions;
RESET ROLE;
