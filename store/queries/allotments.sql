-- name: OrderedAllotments :many
SELECT id, sort_order FROM public.allotments ORDER BY sort_order, id LIMIT $1;
