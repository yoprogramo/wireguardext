#!/usr/bin/env bash
#
# install.sh — wrapper de desarrollo para instalar el host de WireGuardExt.
#
# La instalación la hace el propio binario del host (subcomando "install",
# ver host/install.go): copia el binario a ~/.local/share/wireguardext/,
# genera el manifest de Native Messaging con el ID fijo de la extensión
# (ngfheojelhaaceelejicpkdfagmhkoam) y lo registra en los navegadores
# Chromium detectados. Este script solo localiza el binario (o lo compila
# con Go si hace falta) y le pasa el subcomando.
#
# Uso:
#   ./install.sh                       # instala con el ID fijo de la extensión
#   ./install.sh --extension-id <id>   # sobrescribe el ID (desarrollo)
#
# Usuario final: no necesitas este script. Descarga el paquete de la release
# y ejecuta directamente  ./wireguardext-host install
# (o usa el instalador de un comando de https://yoprogramo.github.io/wireguardext/).

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"

# --- Localizar el binario del host ---
# Orden de búsqueda: junto a este script (paquete de release), en host/
# (árbol de desarrollo) y, como último recurso, construirlo con Go.
HOST_BIN=""
for name in wireguardext-host wireguardext-host.exe; do
  for c in "$SCRIPT_DIR/$name" "$PROJECT_DIR/host/$name"; do
    if [[ -x "$c" ]]; then
      HOST_BIN="$c"
      break 2
    fi
  done
done

if [[ -z "$HOST_BIN" ]]; then
  if command -v go >/dev/null 2>&1; then
    echo "Construyendo el host con Go…"
    (cd "$PROJECT_DIR/host" && go build -o "$PROJECT_DIR/host/wireguardext-host" .)
    HOST_BIN="$PROJECT_DIR/host/wireguardext-host"
  else
    echo "Error: no se encontró el binario del host ni Go para construirlo." >&2
    echo "Descarga el paquete de la release:" >&2
    echo "  https://github.com/yoprogramo/wireguardext/releases/latest" >&2
    exit 1
  fi
fi

exec "$HOST_BIN" install "$@"