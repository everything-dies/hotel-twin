-- +goose Up
SET LOCAL ROLE service_contracts_owner;

CREATE TABLE public.room_class_exclusions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    current_version_id text,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.room_class_exclusions');

CREATE TABLE public.room_class_exclusion_versions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    exclusion_id text NOT NULL,
    revision int NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, exclusion_id) REFERENCES public.room_class_exclusions (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, exclusion_id, revision)
);
SELECT public.tenant_table('public.room_class_exclusion_versions');

ALTER TABLE public.room_class_exclusions
    ADD CONSTRAINT room_class_exclusions_current_version_id_fkey
    FOREIGN KEY (tenant, current_version_id) REFERENCES public.room_class_exclusion_versions (tenant, id) DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE public.room_class_upgrade_room_exclusions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    upgrade_id text NOT NULL,
    exclusion_id text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, upgrade_id) REFERENCES public.room_class_upgrades (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, exclusion_id) REFERENCES public.room_class_exclusions (tenant, id),
    UNIQUE (tenant, upgrade_id, exclusion_id)
);
SELECT public.tenant_table('public.room_class_upgrade_room_exclusions');

CREATE TABLE public.loyalty_exclusions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    current_version_id text,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.loyalty_exclusions');

CREATE TABLE public.loyalty_exclusion_versions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    exclusion_id text NOT NULL,
    revision int NOT NULL,
    payload jsonb NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, exclusion_id) REFERENCES public.loyalty_exclusions (tenant, id) ON DELETE CASCADE,
    UNIQUE (tenant, exclusion_id, revision)
);
SELECT public.tenant_table('public.loyalty_exclusion_versions');

ALTER TABLE public.loyalty_exclusions
    ADD CONSTRAINT loyalty_exclusions_current_version_id_fkey
    FOREIGN KEY (tenant, current_version_id) REFERENCES public.loyalty_exclusion_versions (tenant, id) DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE public.room_class_upgrade_loyalty_exclusions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    upgrade_id text NOT NULL,
    rank_id text NOT NULL,
    exclusion_id text NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, upgrade_id) REFERENCES public.room_class_upgrades (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, rank_id) REFERENCES public.room_class_upgrade_ranks (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, exclusion_id) REFERENCES public.loyalty_exclusions (tenant, id)
);
SELECT public.tenant_table('public.room_class_upgrade_loyalty_exclusions');

CREATE TABLE public.plan_room_class_exclusions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    plan_id text NOT NULL,
    rate_code_id text NOT NULL,
    exclusion_id text NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, plan_id) REFERENCES public.plans (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, rate_code_id) REFERENCES public.plan_rate_codes (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, exclusion_id) REFERENCES public.room_class_exclusions (tenant, id)
);
SELECT public.tenant_table('public.plan_room_class_exclusions');

CREATE TABLE public.plan_loyalty_exclusions (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    plan_id text NOT NULL,
    rate_code_id text NOT NULL,
    exclusion_id text NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, plan_id) REFERENCES public.plans (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, rate_code_id) REFERENCES public.plan_rate_codes (tenant, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant, exclusion_id) REFERENCES public.loyalty_exclusions (tenant, id)
);
SELECT public.tenant_table('public.plan_loyalty_exclusions');

CREATE TABLE public.control_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    payload jsonb NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.control_rules');

CREATE TABLE public.member_discount_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    discount_bps int NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.member_discount_rules');

CREATE TABLE public.member_discount_waivers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    rule_id text NOT NULL,
    tier_code text NOT NULL,
    waiver_bps int NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, rule_id) REFERENCES public.member_discount_rules (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.member_discount_waivers');

CREATE TABLE public.nonrefundable_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    discount_bps int NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.nonrefundable_rules');

CREATE TABLE public.nonrefundable_waivers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    rule_id text NOT NULL,
    channel_code text NOT NULL,
    note text NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, rule_id) REFERENCES public.nonrefundable_rules (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.nonrefundable_waivers');

CREATE TABLE public.early_booking_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    lead_days int NOT NULL,
    discount_bps int NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.early_booking_rules');

CREATE TABLE public.early_booking_waivers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    rule_id text NOT NULL,
    room_class_code text NOT NULL,
    waiver_bps int NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, rule_id) REFERENCES public.early_booking_rules (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.early_booking_waivers');

CREATE TABLE public.late_check_out_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.late_check_out_rules');

CREATE TABLE public.late_check_out_rule_tiers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    rule_id text NOT NULL,
    checkout_hour int NOT NULL,
    fee_cents bigint NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, rule_id) REFERENCES public.late_check_out_rules (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.late_check_out_rule_tiers');

CREATE TABLE public.weekend_rules (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    name text NOT NULL,
    active bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.weekend_rules');

CREATE TABLE public.weekend_rule_tiers (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    rule_id text NOT NULL,
    weekday int NOT NULL,
    surcharge_bps int NOT NULL,
    PRIMARY KEY (tenant, id),
    FOREIGN KEY (tenant, rule_id) REFERENCES public.weekend_rules (tenant, id) ON DELETE CASCADE
);
SELECT public.tenant_table('public.weekend_rule_tiers');

CREATE TABLE public.property_refund_policies (
    tenant text NOT NULL DEFAULT current_setting('app.tenant', true) REFERENCES public.tenants (id),
    id text NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    property_code text NOT NULL,
    policy_code text NOT NULL,
    is_default bool NOT NULL,
    updated_at timestamptz NOT NULL,
    PRIMARY KEY (tenant, id)
);
SELECT public.tenant_table('public.property_refund_policies');
CREATE UNIQUE INDEX property_refund_policies_default_idx ON public.property_refund_policies (tenant) WHERE is_default;

-- +goose StatementBegin
CREATE FUNCTION public.check_room_class_exclusions_current_version_id() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.current_version_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM public.room_class_exclusion_versions
                   WHERE tenant = NEW.tenant AND id = NEW.current_version_id AND exclusion_id = NEW.id) THEN
        RAISE foreign_key_violation USING MESSAGE = 'parent check failed';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER check_room_class_exclusions_current_version_id BEFORE INSERT OR UPDATE ON public.room_class_exclusions
    FOR EACH ROW EXECUTE FUNCTION public.check_room_class_exclusions_current_version_id();
-- +goose StatementBegin
CREATE FUNCTION public.check_loyalty_exclusions_current_version_id() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.current_version_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM public.loyalty_exclusion_versions
                   WHERE tenant = NEW.tenant AND id = NEW.current_version_id AND exclusion_id = NEW.id) THEN
        RAISE foreign_key_violation USING MESSAGE = 'parent check failed';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER check_loyalty_exclusions_current_version_id BEFORE INSERT OR UPDATE ON public.loyalty_exclusions
    FOR EACH ROW EXECUTE FUNCTION public.check_loyalty_exclusions_current_version_id();
-- +goose StatementBegin
CREATE FUNCTION public.check_room_class_upgrade_loyalty_exclusions_rank_id() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public.room_class_upgrade_ranks
                   WHERE tenant = NEW.tenant AND id = NEW.rank_id AND upgrade_id = NEW.upgrade_id) THEN
        RAISE foreign_key_violation USING MESSAGE = 'parent check failed';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER check_room_class_upgrade_loyalty_exclusions_rank_id BEFORE INSERT OR UPDATE ON public.room_class_upgrade_loyalty_exclusions
    FOR EACH ROW EXECUTE FUNCTION public.check_room_class_upgrade_loyalty_exclusions_rank_id();
-- +goose StatementBegin
CREATE FUNCTION public.check_plan_room_class_exclusions_rate_code_id() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public.plan_rate_codes
                   WHERE tenant = NEW.tenant AND id = NEW.rate_code_id AND plan_id = NEW.plan_id) THEN
        RAISE foreign_key_violation USING MESSAGE = 'parent check failed';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER check_plan_room_class_exclusions_rate_code_id BEFORE INSERT OR UPDATE ON public.plan_room_class_exclusions
    FOR EACH ROW EXECUTE FUNCTION public.check_plan_room_class_exclusions_rate_code_id();
-- +goose StatementBegin
CREATE FUNCTION public.check_plan_loyalty_exclusions_rate_code_id() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM public.plan_rate_codes
                   WHERE tenant = NEW.tenant AND id = NEW.rate_code_id AND plan_id = NEW.plan_id) THEN
        RAISE foreign_key_violation USING MESSAGE = 'parent check failed';
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd
CREATE TRIGGER check_plan_loyalty_exclusions_rate_code_id BEFORE INSERT OR UPDATE ON public.plan_loyalty_exclusions
    FOR EACH ROW EXECUTE FUNCTION public.check_plan_loyalty_exclusions_rate_code_id();

RESET ROLE;

-- +goose Down
SET LOCAL ROLE service_contracts_owner;
ALTER TABLE public.loyalty_exclusions DROP CONSTRAINT loyalty_exclusions_current_version_id_fkey;
ALTER TABLE public.room_class_exclusions DROP CONSTRAINT room_class_exclusions_current_version_id_fkey;
DROP INDEX public.property_refund_policies_default_idx;
DROP TABLE public.property_refund_policies;
DROP TABLE public.weekend_rule_tiers;
DROP TABLE public.weekend_rules;
DROP TABLE public.late_check_out_rule_tiers;
DROP TABLE public.late_check_out_rules;
DROP TABLE public.early_booking_waivers;
DROP TABLE public.early_booking_rules;
DROP TABLE public.nonrefundable_waivers;
DROP TABLE public.nonrefundable_rules;
DROP TABLE public.member_discount_waivers;
DROP TABLE public.member_discount_rules;
DROP TABLE public.control_rules;
DROP TABLE public.plan_loyalty_exclusions;
DROP TABLE public.plan_room_class_exclusions;
DROP TABLE public.room_class_upgrade_loyalty_exclusions;
DROP TABLE public.loyalty_exclusion_versions;
DROP TABLE public.loyalty_exclusions;
DROP TABLE public.room_class_upgrade_room_exclusions;
DROP TABLE public.room_class_exclusion_versions;
DROP TABLE public.room_class_exclusions;
DROP FUNCTION public.check_plan_loyalty_exclusions_rate_code_id();
DROP FUNCTION public.check_plan_room_class_exclusions_rate_code_id();
DROP FUNCTION public.check_room_class_upgrade_loyalty_exclusions_rank_id();
DROP FUNCTION public.check_loyalty_exclusions_current_version_id();
DROP FUNCTION public.check_room_class_exclusions_current_version_id();
RESET ROLE;
