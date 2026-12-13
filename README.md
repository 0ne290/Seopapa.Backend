# Backend

Один Go-процесс с нейтральным примером Projects и Activity. HTTP-запрос создаёт
проект и запись журнала в одной PostgreSQL-транзакции. Чтение проекта выполняется
отдельным запросом. Фактический HTTP-контракт описан в [OpenAPI](docs/openapi.yaml).

- [Границы модулей и транзакция](docs/architecture.md)
- [Конфигурация, локальный запуск и схема](docs/operations.md)
- [Парный рабочий цикл](docs/development.md)
- [Ручная проверка API](docs/postman.md)

Для сборки и unit-тестов из этого каталога нужен Go 1.27.5 и доступ чтения к [Kernel](https://github.com/0ne290/ArchLab.Go.Kernel). PostgreSQL требуется для рабочего
режима чтения и записи.

```powershell
$env:GOPRIVATE = "github.com/0ne290/ArchLab.Go.*"
pwsh -File ./check-dependencies.ps1
go vet ./...
go test -count=1 ./...
go build ./...
```

Для приватной зависимости используйте настроенную Git-аутентификацию.
Чтобы получить собственный шаблон, смените module path в `go.mod`, импортах
и проверке графа. Kernel подключён как обычная версионируемая зависимость.
