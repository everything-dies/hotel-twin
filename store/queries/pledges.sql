-- name: RoomPoolPledges :many
SELECT id, status, rooms_count FROM public.control_plan_pledges
WHERE room_pool_id = $1 AND partner_id = $2 ORDER BY id LIMIT $3;
