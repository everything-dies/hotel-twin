-- name: LastUpgradePosition :one
SELECT position FROM public.room_class_upgrades ORDER BY position DESC LIMIT 1;
