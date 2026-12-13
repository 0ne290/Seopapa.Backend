// Package api задаёт поддерживаемые межмодульные вызовы журнала активности.
package api

import "context"

// ProjectCreated связывает запись журнала с созданным проектом.
type ProjectCreated struct {
	ProjectID string
}

// Recorder записывает активность в уже открытую транзакцию вызывающего сценария.
// Создание проекта пользуется этим контрактом, чтобы атомарно сохранить проект и
// историю. Kernel управляет транзакцией, а схему и запись определяет Activity.
type Recorder interface {
	RecordProjectCreated(context.Context, ProjectCreated) error
}
