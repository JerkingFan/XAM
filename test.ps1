# Запуск тестов и покрытия из корня проекта.
# Использование: .\test.ps1   или   .\test.ps1 -Cover
Set-Location $PSScriptRoot

if ($args[0] -eq "-Cover") {
    go test ./internal/... -coverprofile=coverage.out -covermode=atomic
    if ($LASTEXITCODE -eq 0 -and (Test-Path coverage.out)) {
        go tool cover -func coverage.out
    }
} else {
    go test ./internal/... -v
}
