// Package projects собирает операции и HTTP-маршруты модуля проектов.
package projects

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"time"

	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/activity/api"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/application"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/persistence"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/transport"
	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
	"github.com/0ne290/ArchLab.Go.Kernel/httpserver"
	"github.com/0ne290/ArchLab.Go.Kernel/observability"
	"github.com/0ne290/ArchLab.Go.Kernel/operation"
	"github.com/0ne290/ArchLab.Go.Kernel/postgres"
)

// Transact выполняет создание проекта и связанные записи с единым commit.
type Transact func(context.Context, postgres.Work) error

// Register подключает модуль. Чтение получает отдельный узкий SQL-интерфейс.
func Register(router *httpserver.Router, telemetry *observability.Telemetry, read postgres.Reader,
	transact Transact, activity func(postgres.Executor) api.Recorder) {
	reader := persistence.NewReader(read)
	get := operation.New(telemetry, "GetProject", "GET_PROJECT_VALIDATION_FAILED",
		func(ctx context.Context, input application.Get) (application.ProjectView, error) {
			return application.GetProject(ctx, input, reader)
		}, application.ValidateGet)

	create := operation.New(telemetry, "CreateProject", "CREATE_PROJECT_VALIDATION_FAILED",
		func(ctx context.Context, input application.Create) (application.ProjectView, error) {
			var result application.ProjectView
			err := transact(ctx, func(ctx context.Context, executor postgres.Executor) (err error) {
				result, err = application.CreateProject(ctx, input, newID(),
					persistence.NewWriter(executor), activity(executor))
				return err
			})
			if err != nil {
				return application.ProjectView{}, err
			}
			return result, nil
		}, application.ValidateCreate)
	transport.Register(router, withBudget(create), withBudget(get))
}

// operationDeadline маркирует истечение собственного бюджета Projects.
var operationDeadline = errors.New("projects operation deadline")

// withBudget классифицирует собственный deadline без маскировки неизвестного commit.
func withBudget[I, O any](handler operation.Handler[I, O]) operation.Handler[I, O] {
	return func(ctx context.Context, input I) (O, error) {
		bounded, cancel := context.WithTimeoutCause(ctx, 10*time.Second, operationDeadline)
		defer cancel()
		result, err := handler(bounded, input)
		if context.Cause(bounded) == operationDeadline && apperror.Cancelled(bounded, err) {
			return result, apperror.New(apperror.Deadline, "DEADLINE_EXCEEDED", "The operation deadline was exceeded.", err)
		}
		return result, err
	}
}

// newID генерирует случайный 128-битный идентификатор проекта.
func newID() string {
	var bytes [16]byte
	rand.Read(bytes[:])
	return hex.EncodeToString(bytes[:])
}
