#!/usr/bin/env bash
#
# install.sh — Instalador de un solo comando para WireGuardExt (Linux/macOS).
#
# Detecta el sistema y la arquitectura, descarga el host de la última release
# de GitHub, lo instala (el binario se autoinstala: se copia a
# ~/.local/share/wireguardext/, genera el manifest de Native Messaging con el
# ID fijo de la extensión y lo registra en los navegadores detectados) y
# limpia los temporales. No requiere administrador.
#
# Uso:
#   curl -fsSL https://yoprogramo.github.io/wireguardext/install.sh | bash
#
# Instalación manual (sin este script): descarga el paquete de tu sistema
# desde https://github.com/yoprogramo/wireguardext/releases/latest, extráelo
# y ejecuta  ./wireguardext-host install.

set -euo pipefail

REPO="yoprogramo/wireguardext"

# --- Detectar plataforma ---
case "$(uname -s)" in
  Linux)  OS="linux" ;;
  Darwin) OS="darwin" ;;
  *)
    echo "Error: sistema operativo no soportado: $(uname -s)" >&2
    echo "WireGuardExt solo soporta Linux y macOS en este instalador." >&2
    exit 1
    ;;
esac
case "$(uname -m)" in
  x86_64|amd64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *)
    echo "Error: arquitectura no soportada: $(uname -m)" >&2
    exit 1
    ;;
esac

ASSET_PREFIX="wireguardext-host-${OS}-${ARCH}"

# --- Resolver la última release vía la API de GitHub ---
echo "Buscando la última release de ${REPO}…"
if ! command -v curl >/dev/null 2>&1; then
  echo "Error: se necesita curl para descargar el host." >&2
  exit 1
fi

LATEST_JSON="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest")"
URL="$(printf '%s' "$LATEST_JSON" \
  | grep -oE '"browser_download_url":[[:space:]]*"[^"]+"' \
  | grep -F "$ASSET_PREFIX" \
  | head -n1 \
  | sed -E 's/.*"(https[^"]+)"/\1/')"

if [[ -z "$URL" ]]; then
  echo "Error: no se encontró el asset '${ASSET_PREFIX}-*' en la última release." >&2
  echo "Descárgalo a mano desde: https://github.com/${REPO}/releases/latest" >&2
  exit 1
fi

# --- Descargar, extraer e instalar ---
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

echo "Descargando $(basename "$URL")…"
curl -fsSL "$URL" -o "$TMP_DIR/host.tar.gz"
tar xzf "$TMP_DIR/host.tar.gz" -C "$TMP_DIR"

echo "Instalando el host…"
"$TMP_DIR/wireguardext-host" install

echo ""
echo "Instalación terminada. Recarga la extensión en chrome://extensions."