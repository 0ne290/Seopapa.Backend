package application

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/activity/api"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/domain"
)

// insertFunc даёт тесту подменить запись проекта.
type insertFunc func(context.Context, domain.Project) error

// Insert вызывает заданный тестом сценарий.
func (f insertFunc) Insert(ctx context.Context, project domain.Project) error { return f(ctx, project) }

// recordFunc даёт тесту подменить запись активности.
type recordFunc func(context.Context, api.ProjectCreated) error

// RecordProjectCreated вызывает заданный тестом сценарий.
func (f recordFunc) RecordProjectCreated(ctx context.Context, event api.ProjectCreated) error {
	return f(ctx, event)
}

// TestCreateProject_ValidProject_RecordsSameID проверяет порядок и данные двух записей.
func TestCreateProject_ValidProject_RecordsSameID(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	var actions []string
	insert := insertFunc(func(_ context.Context, project domain.Project) error {
		actions = append(actions, "insert")
		if project.ID() != id || project.Name() != "Example" {
			t.Errorf("stored project = %q, %q", project.ID(), project.Name())
		}
		return nil
	})
	record := recordFunc(func(_ context.Context, event api.ProjectCreated) error {
		actions = append(actions, "record")
		if event.ProjectID != id {
			t.Errorf("event project ID = %q", event.ProjectID)
		}
		return nil
	})

	project, err := CreateProject(t.Context(), Create{Name: " Example "}, id, insert, record)

	if err != nil || project.ID != id || project.Name != "Example" ||
		!slices.Equal(actions, []string{"insert", "record"}) {
		t.Fatalf("project = %#v, actions = %v, error = %v", project, actions, err)
	}
}

// TestCreateProject_RecordFails_ReturnsFailure оставляет решение о rollback владельцу транзакции.
func TestCreateProject_RecordFails_ReturnsFailure(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	failure := errors.New("could not write activity")
	insert := insertFunc(func(context.Context, domain.Project) error { return nil })
	record := recordFunc(func(context.Context, api.ProjectCreated) error { return failure })

	result, err := CreateProject(t.Context(), Create{Name: "Example"}, id, insert, record)

	if !errors.Is(err, failure) || (result != ProjectView{}) {
		t.Fatalf("project = %#v, error = %v", result, err)
	}
}
