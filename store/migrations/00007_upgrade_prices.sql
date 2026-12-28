-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.upgrade_prices (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    currency text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    UNIQUE (tenant, name)
);
SELECT public.tenant_table('public.upgrade_prices');

CREATE TABLE public.upgrade_price_items (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    upgrade_price_id text NOT NULL,
    room_class_code text NOT NULL,
    stay_date date NOT NULL,
    amount_cents bigint NOT NULL CHECK (amount_cents >= 0),
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, upgrade_price_id) REFERENCES public.upgrade_prices (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, upgrade_price_id, room_class_code, stay_date)
);
SELECT public.tenant_table('public.upgrade_price_items');
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.upgrade_price_items;
DROP TABLE public.upgrade_prices;
RESET ROLE;
