# install.ps1 — wrapper de desarrollo para instalar el host de WireGuardExt.
#
# La instalación la hace el propio binario del host (subcomando "install",
# ver host/install.go): copia el .exe a %LOCALAPPDATA%\wireguardext\, genera
# el manifest de Native Messaging con el ID fijo de la extensión
# (ngfheojelhaaceelejicpkdfagmhkoam) y lo registra en Chrome y Edge (HKCU,
# sin administrador). Este script solo localiza el binario (o lo compila con
# Go si hace falta) y le pasa el subcomando.
#
# Uso (PowerShell):
#   .\install.ps1                       # instala con el ID fijo de la extensión
#   .\install.ps1 --extension-id <id>   # sobrescribe el ID (desarrollo)
#
# Usuario final: no necesitas este script ni PowerShell. Descarga el .zip de
# la release, extráelo y ejecuta  .\wireguardext-host.exe install
# (o usa el instalador de un comando:  irm https://yoprogramo.github.io/wireguardext/install.ps1 | iex).
#
# ---------------------------------------------------------------------------
# ¿No te deja ejecutar este script? (error "no se puede cargar porque la
# ejecución de scripts está deshabilitada en este sistema")
#
# Windows trae ExecutionPolicy restringida por defecto. Opciones:
#
#   A) Ejecutar esta vez sin cambiar la global (recomendado, solo esta sesión):
#        powershell -ExecutionPolicy Bypass -File .\install.ps1
#
#   B) Saltarla por completo: el binario .exe se autoinstala, no hace falta
#      PowerShell. Extrae el .zip de la release y ejecuta:
#        .\wireguardext-host.exe install
# ---------------------------------------------------------------------------

param(
    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Rest
)

$ErrorActionPreference = "Stop"
$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Definition
$ProjectDir = Split-Path -Parent $ScriptDir

# --- Localizar el binario del host ---
# Orden de búsqueda: junto a este script (paquete de release), en host\
# (árbol de desarrollo) y, como último recurso, construirlo con Go.
$HostBin = $null
foreach ($cand in @(
        (Join-Path $ScriptDir "wireguardext-host.exe"),
        (Join-Path $ProjectDir "host\wireguardext-host.exe"),
        (Join-Path $ScriptDir "wireguardext-host"),
        (Join-Path $ProjectDir "host\wireguardext-host"))) {
    if (Test-Path $cand) { $HostBin = $cand; break }
}

if (-not $HostBin) {
    if (Get-Command go -ErrorAction SilentlyContinue) {
        Write-Host "Construyendo el host con Go..." -ForegroundColor Yellow
        $out = Join-Path $ProjectDir "host\wireguardext-host.exe"
        Push-Location (Join-Path $ProjectDir "host")
        go build -o $out .
        Pop-Location
        $HostBin = $out
    } else {
        Write-Error "No se encontro el binario del host ni Go para construirlo. Descarga el paquete de la release: https://github.com/yoprogramo/wireguardext/releases/latest"
        exit 1
    }
}

& $HostBin install @Rest
exit $LASTEXITCODE