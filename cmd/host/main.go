package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"example.com/hotel-twin/app"
	"example.com/hotel-twin/service"
	"example.com/hotel-twin/store/migrations"
	"github.com/everything-dies/mechanization-takes-command/factory"
	"github.com/everything-dies/mechanization-takes-command/platform"
	"github.com/everything-dies/mechanization-takes-command/platform/host"
	"github.com/everything-dies/mechanization-takes-command/platform/postgres"
	mtcblob "github.com/everything-dies/mtc-blob"
	mtcguard "github.com/everything-dies/mtc-guard"
	mtckafka "github.com/everything-dies/mtc-kafka"
	mtcpubsub "github.com/everything-dies/mtc-pubsub"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.opentelemetry.io/otel/metric"

	"example.com/hotel-twin/adapters/conciergellm"
	"example.com/hotel-twin/adapters/listingimpressions"
	mtccoalesce "github.com/everything-dies/mtc-coalesce"
	"github.com/jackc/pgx/v5"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	standalone := isStandalone()
	var shutdownStandalone func(context.Context) error
	var canarySigner *standaloneSigner
	var err error
	if standalone {
		canarySigner, shutdownStandalone, err = prepareStandalone(ctx)
	}
	var settings host.Settings
	if err == nil {
		settings, err = host.FromEnv()
	}
	if err == nil {
		settings.OpenFiles = func(ctx context.Context, buckets map[string]host.BucketConfig) (platform.Files, func(context.Context) error, error) {
			config := make(map[string]mtcblob.BucketConfig, len(buckets))
			for name, bucket := range buckets {
				config[name] = mtcblob.BucketConfig{URL: bucket.URL, Scope: bucket.Scope}
			}
			return mtcblob.OpenFromMap(ctx, config)
		}
		settings.OpenQueue = func(ctx context.Context, project, deadLetter string) (host.QueueRunner, error) {
			if standalone && project == standalonePubSubProject {
				return standaloneQueue{}, nil
			}
			return mtcpubsub.NewQueue(ctx, project, deadLetter)
		}
		settings.OpenTopicSink = func(ctx context.Context, settings host.Settings, policy factory.SinkPolicy, topic string) (platform.Sink, func(context.Context) error, error) {
			switch policy.Type {
			case "push":
				if standalone && settings.PubSubProject == standalonePubSubProject {
					return standaloneSink{kind: "push", topic: topic}, nil, nil
				}
				if settings.PubSubProject == "" {
					return nil, nil, errors.New("SC_PUBSUB_PROJECT is required")
				}
				return mtcpubsub.OpenSink(settings.PubSubProject)(ctx, topic, policy)
			case "broker":
				if standalone && len(settings.KafkaBrokers) == 0 {
					return standaloneSink{kind: "broker", topic: topic}, nil, nil
				}
				if len(settings.KafkaBrokers) == 0 {
					return nil, nil, errors.New("SC_KAFKA_BROKERS is required")
				}
				return mtckafka.OpenSink(settings.KafkaBrokers, nil)(ctx, topic, policy)
			default:
				return nil, nil, fmt.Errorf("unknown sink type %q", policy.Type)
			}
		}
		var dbPool atomic.Pointer[pgxpool.Pool]
		impressions, impErr := mtccoalesce.New(mtccoalesce.Config[int64]{
			MaxKeys:       10_000,
			FlushInterval: 250 * time.Millisecond,
			Merge:         mtccoalesce.AddInt64,
			Flush: func(fctx context.Context, tenant string, batch []mtccoalesce.Entry[int64]) error {
				pool := dbPool.Load()
				if pool == nil {
					return nil
				}
				tx, txErr := pool.Begin(fctx)
				if txErr != nil {
					return txErr
				}
				defer func() { _ = tx.Rollback(fctx) }()
				var b pgx.Batch
				b.Queue("SELECT set_config('app.tenant', $1, true)", tenant)
				var ids []string
				var views []int64
				for _, entry := range batch {
					ids = append(ids, entry.ID)
					views = append(views, entry.Value)
				}
				b.Queue(`
					INSERT INTO public.listing_impressions (tenant, id, views)
					SELECT $1, unnest($2::text[]), unnest($3::bigint[])
					ON CONFLICT (tenant, id) DO UPDATE
						SET views = listing_impressions.views + EXCLUDED.views,
							version = listing_impressions.version + 1
				`, tenant, ids, views)
				res := tx.SendBatch(fctx, &b)
				for range b.Len() {
					if _, execErr := res.Exec(); execErr != nil {
						_ = res.Close()
						return execErr
					}
				}
				if closeErr := res.Close(); closeErr != nil {
					return closeErr
				}
				return tx.Commit(fctx)
			},
		})
		if impErr != nil {
			err = fmt.Errorf("init coalescer: %w", impErr)
			goto STOP
		}
		impressions.Start(ctx)

		guard := mtcguard.New(mtcguard.Config{
			InitialLimit:   64,
			MinLimit:       8,
			MaxLimit:       256,
			BusyThreshold:  0.50,
			MaxTenantShare: 0.40,
			PoolSaturation: func() float64 {
				pool := dbPool.Load()
				if pool == nil {
					return 0
				}
				stat := pool.Stat()
				if stat.MaxConns() == 0 {
					return 0
				}
				return float64(stat.AcquiredConns()) / float64(stat.MaxConns())
			},
		})
		settings.OnPool = func(pool *pgxpool.Pool) { dbPool.Store(pool) }
		settings.RegisterMetrics = func(meter metric.Meter) (func(context.Context) error, error) {
			reg1, regErr := guard.RegisterMetrics(meter)
			if regErr != nil || reg1 == nil {
				return nil, regErr
			}
			reg2, regErr := impressions.RegisterMetrics(meter)
			if regErr != nil || reg2 == nil {
				_ = reg1.Unregister()
				return nil, regErr
			}
			return func(context.Context) error {
				_ = reg1.Unregister()
				_ = reg2.Unregister()
				return nil
			}, nil
		}
		if standalone && canarySigner != nil {
			settings.WrapHandler = func(next http.Handler) http.Handler {
				return standaloneCanaryMiddleware(guard.Wrap(next), &dbPool, canarySigner, 15*time.Second)
			}
		} else {
			settings.WrapHandler = guard.Wrap
		}
		shutdownTracing, traceErr := initTracing(ctx, settings.Name, string(settings.Deployment.Environment))
		if traceErr != nil {
			err = fmt.Errorf("init OTLP tracing: %w", traceErr)
		} else {
			err = host.Run(ctx, settings, service.NewServiceWithServices, service.OutboxPolicies(), func(deps platform.Dependencies) (app.Services, error) {
				services, sErr := app.ConfiguredServices(deps)
				if sErr == nil {
					services.ConciergeLlm = app.NewConciergeLlm(conciergellm.NewFromEnv())
					services.ListingImpressions = app.NewListingImpressions(listingimpressions.New(impressions))
				}
				return services, sErr
			}, postgres.WithMigrations(migrations.Files))
			flushCtx, cancelFlush := context.WithTimeout(context.Background(), 5*time.Second)
			if flushErr := shutdownTracing(flushCtx); flushErr != nil {
				slog.Warn("failed to flush OTLP traces", "error", flushErr)
			}
			_ = impressions.Close(flushCtx)
			cancelFlush()
		}
	}
STOP:
	stop()
	if shutdownStandalone != nil {
		closeCtx, cancelClose := context.WithTimeout(context.Background(), 3*time.Second)
		_ = shutdownStandalone(closeCtx)
		cancelClose()
	}
	if err != nil {
		slog.Error("host stopped", "error", err)
		os.Exit(1)
	}
}
