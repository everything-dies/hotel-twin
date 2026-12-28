-- name: LatestEarlyBookingSnapshot :one
SELECT snapshot_id, payload FROM public.early_booking_latest_snapshots WHERE source_key = $1;
