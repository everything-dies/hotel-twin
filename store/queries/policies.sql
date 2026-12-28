-- name: ActivePolicyNames :many
SELECT id, name FROM public.cancellation_policies
WHERE active ORDER BY name, id LIMIT $1;
