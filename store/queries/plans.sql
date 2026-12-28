-- name: PlanRates :many
SELECT code, currency, base_cents FROM public.plan_rate_codes WHERE plan_id = $1 ORDER BY code;

-- name: EnrolledMealPackages :many
SELECT id, result_payload FROM public.meal_package_runs
WHERE plan_id = $1 AND enrolled ORDER BY id LIMIT $2;
