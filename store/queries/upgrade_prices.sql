-- name: UpgradePriceItems :many
SELECT room_class_code, stay_date, amount_cents FROM public.upgrade_price_items
WHERE upgrade_price_id = $1 ORDER BY room_class_code, stay_date LIMIT $2;
