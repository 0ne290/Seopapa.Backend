// Package persistence отображает проект на принадлежащую ему схему PostgreSQL.
package persistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/application"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/domain"
	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
	"github.com/0ne290/ArchLab.Go.Kernel/postgres"
	"github.com/jackc/pgx/v5"
)

// Writer сохраняет проект в назначенном SQL-контуре.
type Writer struct{ db postgres.Executor }

// NewWriter привязывает запись к исполнителю активной транзакции.
func NewWriter(db postgres.Executor) Writer { return Writer{db: db} }

// Insert сохраняет проверенное состояние проекта.
func (w Writer) Insert(ctx context.Context, project domain.Project) error {
	const query = `
		INSERT INTO projects.project (id, name)
		VALUES ($1, $2)
	`
	if _, err := w.db.Exec(ctx, query, project.ID(), project.Name()); err != nil {
		return fmt.Errorf("insert project: %w", err)
	}
	return nil
}

// Reader выполняет запросы проекции проекта.
type Reader struct{ db postgres.Reader }

// NewReader привязывает чтение к узкому SQL-интерфейсу.
func NewReader(db postgres.Reader) Reader { return Reader{db: db} }

// Find возвращает проекцию или прикладную ошибку отсутствия.
func (r Reader) Find(ctx context.Context, id string) (application.ProjectView, error) {
	const query = `
		SELECT id, name
		FROM projects.project
		WHERE id = $1
	`
	var result application.ProjectView
	err := r.db.QueryRow(ctx, query, id).Scan(&result.ID, &result.Name)
	if errors.Is(err, pgx.ErrNoRows) {
		return application.ProjectView{}, apperror.New(apperror.NotFound, "PROJECT_NOT_FOUND", "Project not found.", nil)
	}
	if err != nil {
		return application.ProjectView{}, fmt.Errorf("find project: %w", err)
	}
	return result, nil
}
