package main

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	redis "github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	rkboot "github.com/rookie-ninja/rk-boot/v2"
	rkentry "github.com/rookie-ninja/rk-entry/v2/entry"
	rkgrpc "github.com/rookie-ninja/rk-grpc/v2/boot"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	sessionv1 "github.com/aquilia/education-sessions/session-service/gen/proto/session/v1"
	grpcadapter "github.com/aquilia/education-sessions/session-service/internal/adapters/grpc"
	kafkaadapter "github.com/aquilia/education-sessions/session-service/internal/adapters/kafka"
	"github.com/aquilia/education-sessions/session-service/internal/adapters/postgres"
	sqlcdb "github.com/aquilia/education-sessions/session-service/internal/adapters/postgres/sqlc"
	redisadapter "github.com/aquilia/education-sessions/session-service/internal/adapters/redis"
	"github.com/aquilia/education-sessions/session-service/internal/application/command"
	"github.com/aquilia/education-sessions/session-service/internal/application/query"
	"github.com/aquilia/education-sessions/session-service/internal/config"
	"github.com/aquilia/education-sessions/session-service/internal/platform/migrate"
	"github.com/aquilia/education-sessions/session-service/internal/workers"
)

func main() {
	cfg := config.Load()

	z, err := zap.NewProduction()
	if err != nil {
		log.Fatalf("logger: %v", err)
	}
	defer func() { _ = z.Sync() }()

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	if err := migrate.Apply(ctx, pool); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("redis: %v", err)
	}

	kw := &kafka.Writer{
		Addr:                   kafka.TCP(cfg.KafkaBrokers...),
		Topic:                  cfg.KafkaTopic,
		AllowAutoTopicCreation: true,
		BatchTimeout:           10 * time.Millisecond,
	}

	qdb := sqlcdb.New(pool)
	repo := postgres.NewSessionRepository(pool)
	outboxRepo := postgres.NewOutboxRepository(qdb)
	bus := kafkaadapter.NewPublisher(kw)
	presence := redisadapter.NewPresence(rdb)

	cmds := &command.Commands{
		Sessions: repo,
		Presence: presence,
		TTL:      cfg.SessionPresenceTTL,
	}
	qry := &query.Queries{
		Sessions: repo,
		Presence: presence,
	}

	srv := grpcadapter.NewSessionService(cmds, qry)

	boot := rkboot.NewBoot(rkboot.WithBootConfigPath("boot.yaml", nil))

	entry := rkentry.GlobalAppCtx.GetEntry(rkgrpc.GrpcEntryType, "session")
	if entry == nil {
		log.Fatal("grpc entry 'session' missing from boot.yaml")
	}
	entry.(*rkgrpc.GrpcEntry).AddRegFuncGrpc(func(s *grpc.Server) {
		sessionv1.RegisterSessionServiceServer(s, srv)
	})

	wctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	outboxW := workers.OutboxPublisher{
		Outbox:   outboxRepo,
		Bus:      bus,
		Topic:    cfg.KafkaTopic,
		Batch:    cfg.OutboxBatch,
		Interval: cfg.OutboxInterval,
		Logger:   z,
	}
	go outboxW.Run(wctx)

	expW := workers.SessionExpiration{
		Sessions: repo,
		Presence: presence,
		Idle:     cfg.SessionIdleTimeout,
		Batch:    cfg.ExpireBatch,
		Interval: cfg.ExpireInterval,
		Logger:   z,
	}
	go expW.Run(wctx)

	boot.AddShutdownHookFunc("workers", func() {
		cancel()
		_ = kw.Close()
	})

	boot.Bootstrap(context.Background())
	boot.WaitForShutdownSig(context.Background())
}
