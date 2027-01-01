-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.guest_review_triages (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true),
    id text NOT NULL,
    review_text text NOT NULL,
    sentiment text NOT NULL,
    category text NOT NULL,
    priority text NOT NULL,
    summary text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.guest_review_triages');

CREATE TABLE public.listing_impressions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true),
    id text NOT NULL,
    views bigint NOT NULL DEFAULT 0,
    last_cursor bigint NOT NULL DEFAULT 0,
    version bigint NOT NULL DEFAULT 1,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.listing_impressions');

RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;

DROP TABLE public.listing_impressions;
DROP TABLE public.guest_review_triages;

RESET ROLE;
