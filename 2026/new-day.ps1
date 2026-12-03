param(
    [int]$Giorno = (Get-Date).Day
)

$root = $PSScriptRoot
$dir = Join-Path $root $Giorno
$template = Join-Path $root "template.go.txt"

if (-not (Test-Path $template)) { throw "Template non trovato: $template" }

New-Item -ItemType Directory -Path $dir -Force | Out-Null

function New-FileIfMissing($path, $content) {
    if (Test-Path $path) {
        Write-Host "Esiste già, salto: $path"
    } else {
        Set-Content -Path $path -Value $content
        Write-Host "Creato: $path"
    }
}

$goFile = Join-Path $dir "$Giorno.go"
if (Test-Path $goFile) {
    Write-Host "Esiste già, salto: $goFile"
} else {
    Copy-Item $template $goFile
    Write-Host "Creato: $goFile"
}

New-FileIfMissing (Join-Path $dir "$Giorno.txt") ""
New-FileIfMissing (Join-Path $dir "test.txt") ""
New-FileIfMissing (Join-Path $dir "${Giorno}_test.go") "package main"

if (-not (Test-Path (Join-Path $dir "go.mod"))) {
    Push-Location $dir
    try { go mod init "giorno$Giorno" } finally { Pop-Location }
}

Write-Host "Giorno $Giorno pronto in $dir"
