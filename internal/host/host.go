package host

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/activity"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects"
	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
	"github.com/0ne290/ArchLab.Go.Kernel/httpserver"
	"github.com/0ne290/ArchLab.Go.Kernel/lifecycle"
	"github.com/0ne290/ArchLab.Go.Kernel/observability"
	"github.com/0ne290/ArchLab.Go.Kernel/postgres"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// shutdownBudget ограничивает остановку HTTP и ресурсов процесса.
const shutdownBudget = 30 * time.Second

// Run загружает конфигурацию, собирает приложение и ждёт завершения процесса.
func Run(ctx context.Context, logger *slog.Logger, raw []byte, databaseURL, version string) error {
	cfg, err := loadSettings(raw, databaseURL, version)
	if err != nil {
		return err
	}
	telemetry, err := observability.New(ctx, logger, cfg.telemetry)
	if err != nil {
		return apperror.New(apperror.Internal, "TELEMETRY_SETUP_FAILED", "Could not initialize observability.", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg.database)
	if err != nil {
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownBudget)
		defer cancel()
		return errors.Join(apperror.New(apperror.Internal, "DATABASE_POOL_SETUP_FAILED", "Could not initialize PostgreSQL pool.", err), telemetry.Shutdown(shutdown))
	}
	listenConfig := net.ListenConfig{}
	listener, err := listenConfig.Listen(ctx, "tcp", cfg.address)
	if err != nil {
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownBudget)
		defer cancel()
		return errors.Join(apperror.New(apperror.Internal, "HTTP_LISTENER_FAILED", "Could not open HTTP listener.", err), closeResources(shutdown, pool, telemetry))
	}
	router, health := compose(pool, telemetry, logger)
	server := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    32 * 1024,
	}
	logger.Info("Backend is listening")
	return lifecycle.Serve(ctx, listener, server, shutdownBudget, health.SetAccepting, func(shutdown context.Context) error {
		return closeResources(shutdown, pool, telemetry)
	})
}

// compose соединяет модули через фасад Activity и транзакционный runner Kernel.
func compose(pool *pgxpool.Pool, telemetry *observability.Telemetry, logger *slog.Logger) (*httpserver.Router, *httpserver.Health) {
	router := httpserver.NewRouter(telemetry)
	health := httpserver.NewHealth(5*time.Second, pool.Ping)
	health.Register(router)

	runner := postgres.NewRunner(func(ctx context.Context, options pgx.TxOptions) (postgres.Transaction, error) {
		return pool.BeginTx(ctx, options)
	}, logger, 3*time.Second)
	projects.Register(router, telemetry, pool, func(ctx context.Context, work postgres.Work) error {
		return runner.Within(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, work)
	}, activity.Bind)
	return router, health
}

// closeResources ограничивает ожидание возврата соединений и выгружает телеметрию.
func closeResources(ctx context.Context, pool *pgxpool.Pool, telemetry *observability.Telemetry) error {
	closed := make(chan struct{})
	go func() {
		pool.Close()
		close(closed)
	}()
	select {
	case <-closed:
		return telemetry.Shutdown(ctx)
	case <-ctx.Done():
		return errors.Join(errors.New("PostgreSQL pool shutdown budget exceeded"), telemetry.Shutdown(ctx))
	}
}
