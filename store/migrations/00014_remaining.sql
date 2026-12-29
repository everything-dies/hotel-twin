-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.sample_inventories (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    period_key text NOT NULL,
    room_class_code text NOT NULL,
    rooms_count int NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.sample_inventories');

CREATE TABLE public.guest_segments (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.guest_segments');

CREATE TABLE public.guest_segment_criteria (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    segment_id text NOT NULL,
    criterion_key text NOT NULL,
    criterion_value text NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, segment_id) REFERENCES public.guest_segments (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.guest_segment_criteria');

CREATE TABLE public.eligible_loyalty_guests (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    guest_code text NOT NULL,
    tier_code text NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    UNIQUE (tenant, guest_code)
);
SELECT public.tenant_table('public.eligible_loyalty_guests');

CREATE TABLE public.stay_rehearsals (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    label text NOT NULL,
    check_in date NOT NULL,
    nights int NOT NULL,
    payload jsonb NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.stay_rehearsals');

CREATE TABLE public.stay_length_bands (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    label text NOT NULL,
    min_nights int NOT NULL,
    max_nights int NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.stay_length_bands');

CREATE TABLE public.stay_length_band_exceptions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    band_id text NOT NULL,
    code text NOT NULL,
    reason text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, band_id) REFERENCES public.stay_length_bands (tenant, id)
);
SELECT public.tenant_table('public.stay_length_band_exceptions');

CREATE TABLE public.plan_change_requests (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    plan_id text NOT NULL,
    summary text NOT NULL,
    status text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, plan_id) REFERENCES public.plans (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.plan_change_requests');

CREATE TABLE public.draft_revisions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    position bigint NOT NULL,
    revision_code text NOT NULL,
    payload jsonb NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    UNIQUE (tenant, position) DEFERRABLE INITIALLY DEFERRED
);
SELECT public.tenant_table('public.draft_revisions');

CREATE TABLE public.sandbox_rooms (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    room_code text NOT NULL,
    room_class text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.sandbox_rooms');

RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.sandbox_rooms;
DROP TABLE public.draft_revisions;
DROP TABLE public.plan_change_requests;
DROP TABLE public.stay_length_band_exceptions;
DROP TABLE public.stay_length_bands;
DROP TABLE public.stay_rehearsals;
DROP TABLE public.eligible_loyalty_guests;
DROP TABLE public.guest_segment_criteria;
DROP TABLE public.guest_segments;
DROP TABLE public.sample_inventories;
RESET ROLE;
