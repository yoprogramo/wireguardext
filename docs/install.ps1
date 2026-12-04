# install.ps1 — Instalador de un solo comando para WireGuardExt (Windows).
#
# Detecta la arquitectura, descarga el host de la última release de GitHub,
# lo instala (el .exe se autoinstala: se copia a %LOCALAPPDATA%\wireguardext\,
# genera el manifest de Native Messaging con el ID fijo de la extensión y lo
# registra en Chrome y Edge vía HKCU, sin administrador) y limpia los
# temporales.
#
# Uso:
#   irm https://yoprogramo.github.io/wireguardext/install.ps1 | iex
#
# (Ejecutado vía Invoke-Expression, la ExecutionPolicy de Windows no bloquea
# este comando aunque la ejecución de scripts venga deshabilitada.)
#
# Instalación manual (sin PowerShell): descarga el .zip de tu sistema desde
# https://github.com/yoprogramo/wireguardext/releases/latest, extráelo y
# ejecuta  .\wireguardext-host.exe install.

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"  # descarga más rápida sin barra de progreso

$Repo = "yoprogramo/wireguardext"

# --- Detectar arquitectura ---
if (-not [Environment]::Is64BitOperatingSystem) {
    Write-Error "Windows de 32 bits no es compatible."
    exit 1
}
$Arch = if ($env:PROCESSOR_ARCHITECTURE -eq "ARM64") { "arm64" } else { "amd64" }
$AssetPrefix = "wireguardext-host-windows-$Arch"

# --- Resolver la última release vía la API de GitHub ---
Write-Host "Buscando la última release de $Repo..."
$Latest = Invoke-RestMethod "https://api.github.com/repos/$Repo/releases/latest"
$Url = ($Latest.assets | Where-Object { $_.name -like "$AssetPrefix*" } | Select-Object -First 1).browser_download_url

if (-not $Url) {
    Write-Error "No se encontró el asset '$AssetPrefix*' en la última release. Descárgalo a mano desde: https://github.com/$Repo/releases/latest"
    exit 1
}

# --- Descargar, extraer e instalar ---
$TmpDir = Join-Path $env:TEMP ("wireguardext-" + [guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Path $TmpDir | Out-Null

try {
    $ZipPath = Join-Path $TmpDir "host.zip"
    Write-Host "Descargando..."
    Invoke-WebRequest -Uri $Url -OutFile $ZipPath

    Write-Host "Extrayendo..."
    Expand-Archive -Path $ZipPath -DestinationPath $TmpDir -Force

    Write-Host "Instalando el host..."
    & (Join-Path $TmpDir "wireguardext-host.exe") install
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

    Write-Host ""
    Write-Host "Instalación terminada. Recarga la extensión en chrome://extensions."
} finally {
    Remove-Item -Recurse -Force $TmpDir -ErrorAction SilentlyContinue
}