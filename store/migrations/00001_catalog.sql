-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.markets (
    id text PRIMARY KEY,
    version bigint NOT NULL DEFAULT 1,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    currency text NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE public.resort_amenities (
    id text PRIMARY KEY,
    version bigint NOT NULL DEFAULT 1,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    category text NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE public.seasons (
    id text PRIMARY KEY,
    version bigint NOT NULL DEFAULT 1,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    active boolean NOT NULL,
    updated_at timestamptz NOT NULL
);

CREATE TABLE public.season_windows (
    id text PRIMARY KEY,
    version bigint NOT NULL DEFAULT 1,
    season_id text NOT NULL REFERENCES public.seasons (id) ON DELETE CASCADE,
    starts_on date NOT NULL,
    ends_on date NOT NULL CHECK (ends_on >= starts_on)
);

GRANT SELECT ON public.markets, public.resort_amenities TO service_contracts_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON public.seasons, public.season_windows TO service_contracts_app;
RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
DROP TABLE public.season_windows;
DROP TABLE public.seasons;
DROP TABLE public.resort_amenities;
DROP TABLE public.markets;
RESET ROLE;
