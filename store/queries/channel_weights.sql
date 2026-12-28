-- name: ChannelWeights :many
SELECT channel_code, weight_bps FROM public.channel_weights ORDER BY channel_code LIMIT $1;
