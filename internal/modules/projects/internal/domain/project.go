// Package domain владеет моделью и инвариантами проекта.
package domain

import (
	"encoding/hex"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/0ne290/ArchLab.Go.Kernel/apperror"
)

// Project — сохранённое состояние проекта.
type Project struct {
	id   string
	name string
}

// New создаёт проект или восстанавливает его из проверенных значений.
func New(id, name string) (Project, error) {
	if !ValidID(id) {
		return Project{}, apperror.New(apperror.Internal, "PROJECT_ID_INVALID", "Invalid generated or stored project identifier.", nil)
	}
	name = strings.TrimSpace(name)
	if !ValidName(name) {
		return Project{}, apperror.New(apperror.Invalid, "PROJECT_NAME_INVALID", "Provide a name of 1–120 characters without control characters.", nil)
	}
	return Project{id: id, name: name}, nil
}

// ID возвращает стабильный идентификатор проекта.
func (p Project) ID() string { return p.id }

// Name возвращает принятое имя проекта.
func (p Project) Name() string { return p.name }

// ValidID проверяет каноническое представление 128-битного идентификатора.
func ValidID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

// ValidName проверяет имя после удаления пробельного обрамления.
func ValidName(name string) bool {
	name = strings.TrimSpace(name)
	length := utf8.RuneCountInString(name)
	if length < 1 || length > 120 || !utf8.ValidString(name) {
		return false
	}
	return strings.IndexFunc(name, unicode.IsControl) == -1
}
