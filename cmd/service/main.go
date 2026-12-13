// Команда service запускает Backend с конфигурацией из окружения процесса.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"

	"github.com/0ne290/ArchLab.Go.Backend/internal/host"
	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
)

// main передаёт сигнал остановки владельцу процесса.
func main() {
	os.Exit(run())
}

// run создаёт логгер и освобождает подписку на сигналы после остановки.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	err := host.Run(ctx, logger, []byte(os.Getenv("BACKEND_CONFIGURATION")), os.Getenv("DATABASE_URL"), version())
	if err == nil {
		return 0
	}
	var failure *apperror.Error
	if errors.As(err, &failure) {
		logger.Error("Backend stopped", "code", failure.Code(), "issues", failure.Issues())
	} else {
		logger.Error("Backend stopped", "code", "BACKEND_PROCESS_FAILED")
	}
	return 1
}

// version возвращает версию сборки для ресурса наблюдаемости.
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return "dev"
	}
	return info.Main.Version
}
