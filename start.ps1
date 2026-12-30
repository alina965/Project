$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$goCommand = Get-Command go -ErrorAction SilentlyContinue
if ($goCommand) { $goExecutable = $goCommand.Source }
else {
    $localSdk = Get-ChildItem (Join-Path $env:USERPROFILE 'sdk') -Directory -Filter 'go*' -ErrorAction SilentlyContinue |
        Where-Object { Test-Path (Join-Path $_.FullName 'bin\go.exe') } |
        Sort-Object Name -Descending | Select-Object -First 1
    if (-not $localSdk) { throw 'Установите Go 1.22+ и добавьте go в PATH: https://go.dev/dl/' }
    $goExecutable = Join-Path $localSdk.FullName 'bin\go.exe'
}
Push-Location frontend
try {
    if (-not (Test-Path node_modules)) {
        & npm.cmd ci
        if ($LASTEXITCODE -ne 0) { throw 'Не удалось установить зависимости фронтенда' }
    }
    & npm.cmd run build
    if ($LASTEXITCODE -ne 0) { throw 'Не удалось собрать фронтенд' }
}
finally { Pop-Location }
Write-Host 'Приложение: http://127.0.0.1:8080 (Ctrl+C для остановки)' -ForegroundColor Green
& $goExecutable -C backend run ./cmd/server
