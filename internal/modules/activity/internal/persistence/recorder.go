// Package persistence отображает журнал событий на схему Activity.
package persistence

import (
	"context"
	"fmt"

	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/activity/api"
	"github.com/0ne290/ArchLab.Go.Kernel/postgres"
)

// Recorder владеет отображением выполняемых действий в схему Activity.
type Recorder struct {
	executor postgres.Executor
}

// NewRecorder привязывает адаптер к переданной транзакции.
func NewRecorder(executor postgres.Executor) Recorder { return Recorder{executor: executor} }

// RecordProjectCreated сохраняет одну запись в транзакции вызывающего сценария.
func (r Recorder) RecordProjectCreated(ctx context.Context, event api.ProjectCreated) error {
	const insert = `
		INSERT INTO activity.project_creation (project_id)
		VALUES ($1)
	`
	if _, err := r.executor.Exec(ctx, insert, event.ProjectID); err != nil {
		return fmt.Errorf("record project creation: %w", err)
	}
	return nil
}
