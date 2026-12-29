-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.child_ages (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    label text NOT NULL,
    min_age int NOT NULL,
    max_age int NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.child_ages');

CREATE TABLE public.extra_child_board_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    fee_cents bigint NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.extra_child_board_rules');

CREATE TABLE public.extra_child_board_waivers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    rule_id text NOT NULL,
    child_age_id text NOT NULL,
    waived bool NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, rule_id) REFERENCES public.extra_child_board_rules (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, child_age_id) REFERENCES public.child_ages (tenant, id) ON DELETE RESTRICT
);
SELECT public.tenant_table('public.extra_child_board_waivers');

CREATE TABLE public.cleaning_board_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    fee_cents bigint NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.cleaning_board_rules');

CREATE TABLE public.pet_types (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    code text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    UNIQUE (tenant, code)
);
SELECT public.tenant_table('public.pet_types');

CREATE TABLE public.pet_boarding_board_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.pet_boarding_board_rules');

CREATE TABLE public.pet_boarding_board_tiers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    rule_id text NOT NULL,
    pet_type_id text NOT NULL,
    fee_cents bigint NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, rule_id) REFERENCES public.pet_boarding_board_rules (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, pet_type_id) REFERENCES public.pet_types (tenant, id) ON DELETE RESTRICT
);
SELECT public.tenant_table('public.pet_boarding_board_tiers');

CREATE TABLE public.breakfast_board_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    fee_cents bigint NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.breakfast_board_rules');

CREATE TABLE public.service_board_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    fee_cents bigint NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.service_board_rules');

CREATE TABLE public.resort_levies (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    rate_bps int NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.resort_levies');

CREATE TABLE public.resort_levy_revisions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    levy_id text NOT NULL,
    revision int NOT NULL,
    rate_bps int NOT NULL,
    effective_on date NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, levy_id) REFERENCES public.resort_levies (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, levy_id, revision)
);
SELECT public.tenant_table('public.resort_levy_revisions');

CREATE TABLE public.linen_board_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    fee_cents bigint NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.linen_board_rules');

RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.linen_board_rules;
DROP TABLE public.resort_levy_revisions;
DROP TABLE public.resort_levies;
DROP TABLE public.service_board_rules;
DROP TABLE public.breakfast_board_rules;
DROP TABLE public.pet_boarding_board_tiers;
DROP TABLE public.pet_boarding_board_rules;
DROP TABLE public.pet_types;
DROP TABLE public.cleaning_board_rules;
DROP TABLE public.extra_child_board_waivers;
DROP TABLE public.extra_child_board_rules;
DROP TABLE public.child_ages;
RESET ROLE;
