package host

import (
	"errors"
	"strings"
	"testing"

	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
	"github.com/0ne290/ArchLab.Go.Kernel/config"
)

// sampleSettings передаёт только именованную ссылку, без открытых реквизитов.
const sampleSettings = `{
	"HTTP":{"Address":"127.0.0.1:8080"},
	"PostgreSQL":{"DSN":{"From":"DatabaseURL"}},
	"Observability":{"Environment":"local"}
}`

// TestLoadSettings_NamedDatabaseInput_ParsesWithoutConnecting проверяет разрешение и снимок настроек.
func TestLoadSettings_NamedDatabaseInput_ParsesWithoutConnecting(t *testing.T) {
	const dsn = "postgres://test-role:placeholder@127.0.0.1:5432/example?sslmode=disable"

	got, err := loadSettings([]byte(sampleSettings), dsn, "test")

	if err != nil {
		t.Fatal(err)
	}
	if got.address != "127.0.0.1:8080" || got.database.ConnConfig.Database != "example" ||
		got.database.ConnConfig.User != "test-role" || got.database.ConnConfig.ConnectTimeout <= 0 ||
		got.telemetry.Environment != "local" {
		t.Fatal("configured values or connection budget were lost")
	}
}

// TestLoadSettings_InvalidDatabaseInput_ReturnsSafeIssue проверяет отсутствие DSN в диагностике.
func TestLoadSettings_InvalidDatabaseInput_ReturnsSafeIssue(t *testing.T) {
	const dsn = "postgres://user:private-marker@127.0.0.1:5432/?sslmode=disable"

	_, err := loadSettings([]byte(sampleSettings), dsn, "test")

	var failure *apperror.Error
	if !errors.As(err, &failure) || failure.Code() != config.FailureCode {
		t.Fatal("expected a safe configuration error")
	}
	issues := failure.Issues()
	if len(issues) != 1 || issues[0].Code != "DATABASE_DSN_INVALID" ||
		strings.Contains(failure.Error()+issues[0].Message, "private-marker") {
		t.Fatal("unexpected configuration diagnostics")
	}
}
