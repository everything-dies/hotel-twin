-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.room_class_upgrades (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    position bigint NOT NULL,
    active boolean NOT NULL,
    payload jsonb NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    UNIQUE (tenant, position) DEFERRABLE INITIALLY DEFERRED
);
SELECT public.tenant_table('public.room_class_upgrades');

CREATE TABLE public.room_class_upgrade_ranks (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    upgrade_id text NOT NULL,
    rank_order integer NOT NULL,
    room_class_code text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, upgrade_id) REFERENCES public.room_class_upgrades (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, upgrade_id, rank_order)
);
SELECT public.tenant_table('public.room_class_upgrade_ranks');
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.room_class_upgrade_ranks;
DROP TABLE public.room_class_upgrades;
RESET ROLE;
