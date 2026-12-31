package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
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
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	standalone := isStandalone()
	var shutdownStandalone func(context.Context) error
	var err error
	if standalone {
		shutdownStandalone, err = prepareStandalone(ctx)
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
			reg, regErr := guard.RegisterMetrics(meter)
			if regErr != nil || reg == nil {
				return nil, regErr
			}
			return func(context.Context) error { return reg.Unregister() }, nil
		}
		settings.WrapHandler = guard.Wrap
		shutdownTracing, traceErr := initTracing(ctx, settings.Name, string(settings.Deployment.Environment))
		if traceErr != nil {
			err = fmt.Errorf("init OTLP tracing: %w", traceErr)
		} else {
			err = host.Run(ctx, settings, service.NewServiceWithServices, service.OutboxPolicies(), app.ConfiguredServices, postgres.WithMigrations(migrations.Files))
			flushCtx, cancelFlush := context.WithTimeout(context.Background(), 5*time.Second)
			if flushErr := shutdownTracing(flushCtx); flushErr != nil {
				slog.Warn("failed to flush OTLP traces", "error", flushErr)
			}
			cancelFlush()
		}
	}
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
