-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.trials (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    status text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.trials');

CREATE TABLE public.trial_room_pools (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    trial_id text NOT NULL,
    name text NOT NULL,
    active boolean NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, trial_id) REFERENCES public.trials (tenant, id)
);
SELECT public.tenant_table('public.trial_room_pools');

CREATE TABLE public.control_plan_pledges (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    room_pool_id text NOT NULL,
    partner_id text NOT NULL,
    status text NOT NULL,
    rooms_count integer NOT NULL CHECK (rooms_count > 0),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, room_pool_id) REFERENCES public.trial_room_pools (tenant, id)
);
SELECT public.tenant_table('public.control_plan_pledges');
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.control_plan_pledges;
DROP TABLE public.trial_room_pools;
DROP TABLE public.trials;
RESET ROLE;
