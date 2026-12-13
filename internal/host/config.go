// Package host собирает процесс Backend и управляет его ресурсами.
package host

import (
	"encoding/json/jsontext"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
	"github.com/0ne290/ArchLab.Go.Kernel/config"
	"github.com/0ne290/ArchLab.Go.Kernel/observability"
	"github.com/jackc/pgx/v5/pgxpool"
)

// document описывает внешний JSON-контракт Backend.
type document struct {
	HTTP struct {
		Address string
	}
	PostgreSQL struct {
		DSN jsontext.Value
	}
	Observability struct {
		Environment  string
		OTLPEndpoint string
	}
}

// settings содержит проверенный снимок параметров процесса.
type settings struct {
	address   string
	database  *pgxpool.Config
	telemetry observability.Options
}

// loadSettings разрешает именованный секрет и проверяет настройки до сетевого I/O.
func loadSettings(raw []byte, databaseURL, version string) (settings, error) {
	input, err := config.Decode[document](raw)
	if err != nil {
		return settings{}, err
	}
	dsn, err := config.ResolveString(input.PostgreSQL.DSN, "PostgreSQL.DSN", "DatabaseURL",
		map[string]string{"DatabaseURL": databaseURL})
	if err != nil {
		return settings{}, err
	}

	var issues []apperror.Issue
	host, portText, err := net.SplitHostPort(input.HTTP.Address)
	port, portErr := strconv.Atoi(portText)
	if err != nil || portErr != nil || host == "" || port < 1 || port > 65535 {
		issues = append(issues, apperror.Issue{Code: "HTTP_ADDRESS_INVALID", Message: "HTTP.Address must be a host and a port from 1 to 65535."})
	}
	if input.Observability.Environment == "" {
		issues = append(issues, apperror.Issue{Code: "OBSERVABILITY_ENVIRONMENT_REQUIRED", Message: "Observability.Environment is required."})
	}
	pool := databaseSettings(dsn)
	if pool == nil {
		issues = append(issues, apperror.Issue{Code: "DATABASE_DSN_INVALID", Message: "PostgreSQL.DSN must be a PostgreSQL URL with a database, host and user."})
	}
	if len(issues) != 0 {
		return settings{}, apperror.Validation(config.FailureCode, issues)
	}
	return settings{address: input.HTTP.Address, database: pool, telemetry: observability.Options{
		ServiceName: "engineering-backend", Version: version, Environment: input.Observability.Environment,
		Endpoint: input.Observability.OTLPEndpoint,
	}}, nil
}

// databaseSettings разбирает явный PostgreSQL URL и задаёт бюджет соединения.
func databaseSettings(dsn string) *pgxpool.Config {
	address, err := url.Parse(dsn)
	if err != nil || address.Hostname() == "" || address.User == nil || address.User.Username() == "" ||
		strings.TrimPrefix(address.Path, "/") == "" || address.Fragment != "" ||
		(address.Scheme != "postgres" && address.Scheme != "postgresql") {
		return nil
	}
	pool, err := pgxpool.ParseConfig(dsn)
	if err != nil || pool.ConnConfig.Host == "" || pool.ConnConfig.Database == "" || pool.ConnConfig.User == "" {
		return nil
	}
	if pool.ConnConfig.ConnectTimeout <= 0 {
		pool.ConnConfig.ConnectTimeout = 5 * time.Second
	}
	return pool
}
