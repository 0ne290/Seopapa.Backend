// Package application организует сценарии создания и чтения проекта.
package application

import (
	"context"

	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/activity/api"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/domain"
	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
)

// ProjectView содержит данные результата прикладной операции.
type ProjectView struct {
	ID   string
	Name string
}

// Create принимает вход создания проекта.
type Create struct{ Name string }

// Get принимает идентификатор запрошенного проекта.
type Get struct{ ID string }

// Inserter сохраняет новый агрегат в транзакции CreateProject.
// Kernel задаёт SQL-исполнитель, а приложение задаёт владельца записи и её модель.
type Inserter interface {
	Insert(context.Context, domain.Project) error
}

// Finder читает проекцию для GetProject и сообщает об отсутствии проекта.
// Kernel предоставляет контур чтения, а форму данных и отсутствие определяет Projects.
type Finder interface {
	Find(context.Context, string) (ProjectView, error)
}

// ValidateCreate проверяет прямой вход до начала транзакции.
func ValidateCreate(input Create) []apperror.Issue {
	if domain.ValidName(input.Name) {
		return nil
	}
	return []apperror.Issue{{
		Code: "PROJECT_NAME_INVALID", Message: "Provide a name of 1–120 characters without control characters.",
	}}
}

// ValidateGet проверяет формат внешнего идентификатора до чтения.
func ValidateGet(input Get) []apperror.Issue {
	if domain.ValidID(input.ID) {
		return nil
	}
	return []apperror.Issue{{
		Code: "PROJECT_ID_INVALID", Message: "Provide a 32-character lowercase hexadecimal identifier.",
	}}
}

// CreateProject сохраняет проект и его запись в журнале в транзакции владельца вызова.
func CreateProject(ctx context.Context, input Create, id string, store Inserter, activity api.Recorder) (ProjectView, error) {
	project, err := domain.New(id, input.Name)
	if err != nil {
		return ProjectView{}, err
	}
	if err := store.Insert(ctx, project); err != nil {
		return ProjectView{}, err
	}
	if err := activity.RecordProjectCreated(ctx, api.ProjectCreated{ProjectID: project.ID()}); err != nil {
		return ProjectView{}, err
	}
	return ProjectView{ID: project.ID(), Name: project.Name()}, nil
}

// GetProject читает проекцию в режиме без транзакции.
func GetProject(ctx context.Context, input Get, store Finder) (ProjectView, error) {
	return store.Find(ctx, input.ID)
}
