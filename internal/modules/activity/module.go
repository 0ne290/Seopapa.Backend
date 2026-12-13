// Package activity собирает инфраструктуру журнала активности.
package activity

import (
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/activity/api"
	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/activity/internal/persistence"
	"github.com/0ne290/ArchLab.Go.Kernel/postgres"
)

// Bind привязывает фасад журнала к активному SQL-исполнителю.
func Bind(executor postgres.Executor) api.Recorder {
	return persistence.NewRecorder(executor)
}
