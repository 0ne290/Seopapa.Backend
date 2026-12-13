$ErrorActionPreference = 'Stop'

$allowed = @{
    'backend/cmd/service' = @('backend/internal/host', 'kernel/apperror')
    'backend/internal/host' = @(
        'backend/internal/modules/activity', 'backend/internal/modules/projects',
        'kernel/apperror', 'kernel/config', 'kernel/httpserver',
        'kernel/lifecycle', 'kernel/observability', 'kernel/postgres'
    )
    'backend/internal/modules/activity' = @(
        'backend/internal/modules/activity/api',
        'backend/internal/modules/activity/internal/persistence',
        'kernel/postgres'
    )
    'backend/internal/modules/activity/api' = @()
    'backend/internal/modules/activity/internal/persistence' = @(
        'backend/internal/modules/activity/api', 'kernel/postgres'
    )
    'backend/internal/modules/projects' = @(
        'backend/internal/modules/activity/api',
        'backend/internal/modules/projects/internal/application',
        'backend/internal/modules/projects/internal/persistence',
        'backend/internal/modules/projects/internal/transport',
        'kernel/apperror', 'kernel/httpserver', 'kernel/observability',
        'kernel/operation', 'kernel/postgres'
    )
    'backend/internal/modules/projects/internal/application' = @(
        'backend/internal/modules/activity/api', 'backend/internal/modules/projects/internal/domain',
        'kernel/apperror'
    )
    'backend/internal/modules/projects/internal/domain' = @('kernel/apperror')
    'backend/internal/modules/projects/internal/persistence' = @(
        'backend/internal/modules/projects/internal/application',
        'backend/internal/modules/projects/internal/domain',
        'kernel/apperror', 'kernel/postgres'
    )
    'backend/internal/modules/projects/internal/transport' = @(
        'backend/internal/modules/projects/internal/application',
        'kernel/apperror', 'kernel/httpserver', 'kernel/operation'
    )
}

$kernel = 'github.com/0ne290/ArchLab.Go.Kernel/'
$backend = 'github.com/0ne290/ArchLab.Go.Backend/'
$seen = @{}
$violations = @()
foreach ($directory in @('.')) {
    Push-Location (Join-Path $PSScriptRoot $directory)
    try {
        $lines = go list -f '{{.ImportPath}}|{{join .Imports " "}}' ./...
        if ($LASTEXITCODE -ne 0) {
            throw "Не удалось получить граф пакетов $directory."
        }
    } finally {
        Pop-Location
    }

    foreach ($line in $lines) {
        $source, $imports = $line -split '\|', 2
        $name = $source.Replace($kernel, 'kernel/').Replace($backend, 'backend/')
        $seen[$name] = $true
        if (!$allowed.ContainsKey($name)) {
            $violations += "Для $name отсутствует правило зависимостей."
            continue
        }
        foreach ($import in ($imports -split ' ')) {
            if (($import.StartsWith($kernel) -or $import.StartsWith($backend)) -and
                $import.Replace($kernel, 'kernel/').Replace($backend, 'backend/') -notin $allowed[$name]) {
                $violations += "Недопустимый импорт $source -> $import."
            }
        }
    }
}
foreach ($name in $allowed.Keys) {
    if (!$seen.ContainsKey($name)) {
        $violations += "Правило зависит от отсутствующего пакета $name."
    }
}
if ($violations.Count -gt 0) {
    throw ($violations -join [Environment]::NewLine)
}
Write-Output "Границы $($seen.Count) пакетов проверены."
