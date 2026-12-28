-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.channel_weights (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    channel_code text NOT NULL,
    weight_bps integer NOT NULL CHECK (weight_bps BETWEEN 0 AND 10000),
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    UNIQUE (tenant, channel_code)
);
SELECT public.tenant_table('public.channel_weights');
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.channel_weights;
RESET ROLE;
