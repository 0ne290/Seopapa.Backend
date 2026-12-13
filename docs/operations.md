# Локальный запуск Backend

## Конфигурация

Backend считывает `BACKEND_CONFIGURATION` при запуске. [Пример](../config.example.json)
задаёт loopback HTTP, PostgreSQL URL через именованный вход `DatabaseURL` и
профиль телеметрии. `DatabaseURL` разрешается только для `PostgreSQL.DSN`
из переменной процесса `DATABASE_URL`. Значения соединения храните вне Git.
`Observability.OTLPEndpoint` принимает базовый HTTP(S) URL. При его отсутствии
доступны структурированные stdout-логи и корреляция.

## Схема

Используйте подготовленный PostgreSQL 17 и две разные роли. Владелец схемы
выполняет DDL. Приложение получает только права из
[миграции V001](../database/migrations/V001__create_projects_and_activity.sql).
Для runtime-роли указывайте простое имя из строчных букв, цифр и подчёркиваний.
Команды выполняются из Backend, с учётными данными DDL-роли в среде Flyway.

```powershell
$env:FLYWAY_URL = 'jdbc:postgresql://127.0.0.1:5432/engineering'
$env:FLYWAY_USER = 'engineering_migrator'
# FLYWAY_PASSWORD задаётся в текущей сессии из локального хранилища секретов.
flyway -configFiles=database/flyway.conf '-placeholders.runtimeRole=engineering_app' '-ignoreMigrationPatterns=*:pending' validate
flyway -configFiles=database/flyway.conf '-placeholders.runtimeRole=engineering_app' migrate
flyway -configFiles=database/flyway.conf '-placeholders.runtimeRole=engineering_app' validate
```

Проверяйте код завершения каждой команды перед переходом к следующей. Рецепт
использует Flyway 11.14.1. Список миграций, совместимость и восстановление
регулирует [стандарт Kernel](https://github.com/0ne290/ArchLab.Go.Kernel/blob/main/docs/engineering/postgresql-migrations.md).

## Процесс

```powershell
$env:BACKEND_CONFIGURATION = Get-Content -Raw ./config.example.json
# DATABASE_URL задаётся в этой сессии для runtime-роли.
go run ./cmd/service
```

Образец URL с подстановочными значениями
`postgres://engineering_app:password@127.0.0.1:5432/engineering?sslmode=disable`.
Режим без TLS подходит только для изолированного локального соединения.

`/health/live` проверяет процесс. `/health/ready` проверяет соединение с БД
с пятисекундным бюджетом. Ошибка соединения при готовности даёт 503, а версия
схемы проверяется при работе с миграциями. Вызовы Projects получают собственный
десятисекундный дедлайн. При Ctrl+C процесс прекращает допуск работы,
останавливает HTTP и освобождает пул и телеметрию в общем 30-секундном бюджете.

HTTP-пример слушает loopback и показывает технические контракты без политики
аутентификации. При использовании его в сервисе доступ и доверие определяются
в транспортном слое сервиса до открытия сети.
