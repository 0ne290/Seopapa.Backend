// Package transport связывает публичный HTTP-контракт с операциями Projects.
package transport

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"mime"
	"net/http"

	"github.com/0ne290/ArchLab.Go.Backend/internal/modules/projects/internal/application"
	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
	"github.com/0ne290/ArchLab.Go.Kernel/httpserver"
	"github.com/0ne290/ArchLab.Go.Kernel/operation"
)

// createRequest описывает единственное входное поле POST.
type createRequest struct {
	Name string `json:"name"`
}

// projectResponse задаёт JSON-проекцию проекта независимо от прикладного типа.
type projectResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Register подключает транспорт к уже собранным операциям.
func Register(router *httpserver.Router, create operation.Handler[application.Create, application.ProjectView],
	get operation.Handler[application.Get, application.ProjectView]) {
	router.Handle("POST /projects", "PostProject", func(request *http.Request) (httpserver.Response, error) {
		input, err := readCreate(request)
		if err != nil {
			return httpserver.Response{}, err
		}
		project, err := create(request.Context(), application.Create{Name: input.Name})
		if err != nil {
			return httpserver.Response{}, err
		}
		header := make(http.Header)
		header.Set("Location", "/projects/"+project.ID)
		return httpserver.Response{Status: http.StatusCreated, Header: header,
			Body: projectResponse{ID: project.ID, Name: project.Name}}, nil
	})
	router.Handle("GET /projects/{id}", "GetProject", func(request *http.Request) (httpserver.Response, error) {
		project, err := get(request.Context(), application.Get{ID: request.PathValue("id")})
		if err != nil {
			return httpserver.Response{}, err
		}
		return httpserver.Response{Status: http.StatusOK,
			Body: projectResponse{ID: project.ID, Name: project.Name}}, nil
	})
}

// readCreate проверяет размер, тип и форму тела перед вызовом Application.
func readCreate(request *http.Request) (createRequest, error) {
	contentType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || contentType != "application/json" {
		return createRequest{}, malformed()
	}
	const limit = 16 * 1024
	data, err := io.ReadAll(io.LimitReader(request.Body, limit+1))
	if err != nil {
		if request.Context().Err() != nil {
			return createRequest{}, request.Context().Err()
		}
		return createRequest{}, malformed()
	}
	var input createRequest
	if len(data) > limit || jsontext.Value(data).Kind() != '{' ||
		json.Unmarshal(data, &input, json.RejectUnknownMembers(true)) != nil {
		return createRequest{}, malformed()
	}
	return input, nil
}

// malformed скрывает содержимое тела запроса и техническую ошибку парсера.
func malformed() error {
	return apperror.New(apperror.Invalid, "PROJECT_BODY_INVALID", "Provide an application/json object up to 16 KiB.", nil)
}
