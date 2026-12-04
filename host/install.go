package main

// install.go — Subcomandos "install" y "uninstall" del host.
//
// El binario del host es auto-instalable: `wireguardext-host install` copia el
// propio binario al directorio de datos del usuario, genera el manifest de
// Native Messaging y lo registra en los navegadores detectados (archivos en
// Linux/macOS, registro HKCU en Windows). No requiere administrador.
//
// El ID de extensión es fijo (DefaultExtensionID) gracias a la clave pública
// "key" del manifest de la extensión, así que la instalación no necesita
// ningún parámetro. Se puede sobrescribir con --extension-id para desarrollo.
//
// El registro por plataforma vive en install_unix.go / install_windows.go.

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
)

// DefaultExtensionID es el ID fijo de la extensión WireGuardExt, fijado por la
// clave pública "key" de extension/manifest.json. Es el mismo en CWS y en
// cargas descomprimidas, por lo que el manifest del host se genera con
// este ID horneado y el instalador no necesita ningún parámetro.
const DefaultExtensionID = "ngfheojelhaaceelejicpkdfagmhkoam"

// hostDescription es la descripción del manifest de Native Messaging.
const hostDescription = "Host de WireGuardExt: ejecuta wireproxy en espacio de usuario para enrutar el tráfico del navegador por WireGuard."

// extIDRe valida un ID de extensión de Chrome: 32 caracteres entre 'a' y 'p'.
var extIDRe = regexp.MustCompile(`^[a-p]{32}$`)

// nmManifest es el manifest de Native Messaging que lee el navegador.
type nmManifest struct {
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	Path           string   `json:"path"`
	Type           string   `json:"type"`
	AllowedOrigins []string `json:"allowed_origins"`
}

// hostBinaryName devuelve el nombre del binario instalado en esta plataforma.
func hostBinaryName() string {
	if runtime.GOOS == "windows" {
		return "wireguardext-host.exe"
	}
	return "wireguardext-host"
}

// installDir es el directorio de usuario donde viven el binario instalado y su
// manifest. En Windows usa %LOCALAPPDATA%; en Unix usa ~/.local/share
// (continuidad con las versiones anteriores del instalador).
func installDir() (string, error) {
	if runtime.GOOS == "windows" {
		if base := os.Getenv("LOCALAPPDATA"); base != "" {
			return filepath.Join(base, "wireguardext"), nil
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo determinar el directorio home: %w", err)
	}
	return filepath.Join(home, ".local", "share", "wireguardext"), nil
}

// manifestPathIn devuelve la ruta del manifest dentro de dir.
func manifestPathIn(dir string) string {
	return filepath.Join(dir, NativeMessagingHost+".json")
}

// runInstall implementa el subcomando "install". Devuelve el código de salida.
func runInstall(args []string) int {
	fs := flag.NewFlagSet("install", flag.ExitOnError)
	extID := fs.String("extension-id", DefaultExtensionID,
		"ID de la extensión (32 caracteres a-p); por defecto el ID fijo de WireGuardExt")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: wireguardext-host install [--extension-id ID]")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Instala el host nativo para los navegadores Chromium detectados.")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if !extIDRe.MatchString(*extID) {
		fmt.Fprintln(os.Stderr, "Error: el ID de extensión debe tener 32 caracteres entre a y p.")
		return 1
	}

	// 1. Localizar el binario en ejecución (resolviendo symlinks).
	src, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo localizar el binario: %v\n", err)
		return 1
	}
	src, err = filepath.EvalSymlinks(src)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo resolver el binario: %v\n", err)
		return 1
	}

	// 2. Copiar el binario al directorio de instalación.
	dir, err := installDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo crear %s: %v\n", dir, err)
		return 1
	}
	dst := filepath.Join(dir, hostBinaryName())
	if err := copySelf(src, dst); err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo instalar el binario: %v\n", err)
		return 1
	}

	// 3. macOS: quitar el atributo quarantine. Los binarios descargados de
	// Internet lo arrastran y Gatekeeper bloquea su ejecución vía Native
	// Messaging ("no se puede verificar al desarrollador").
	if runtime.GOOS == "darwin" {
		clearQuarantine(dst)
	}

	// 4. Generar el manifest de Native Messaging con la ruta real y el ID.
	m := nmManifest{
		Name:        NativeMessagingHost,
		Description: hostDescription,
		Path:        dst,
		Type:        "stdio",
		AllowedOrigins: []string{
			"chrome-extension://" + *extID + "/",
		},
	}
	payload, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo serializar el manifest: %v\n", err)
		return 1
	}
	manifest := manifestPathIn(dir)
	if err := os.WriteFile(manifest, append(payload, '\n'), 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "Error: no se pudo escribir %s: %v\n", manifest, err)
		return 1
	}

	// 5. Registrar el manifest en cada navegador detectado.
	registered, err := registerBrowsers(manifest)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Aviso: error registrando en algunos navegadores: %v\n", err)
	}

	fmt.Println()
	fmt.Println("✓ Instalación completada.")
	fmt.Printf("  Binario:   %s\n", dst)
	fmt.Printf("  Manifest:  %s\n", manifest)
	for _, r := range registered {
		fmt.Printf("  Registrado: %s\n", r)
	}
	if len(registered) == 0 {
		fmt.Println("  (No se detectó ningún navegador conocido;)")
	}
	fmt.Println()
	fmt.Println("Recarga la extensión en chrome://extensions y ya puedes usar WireGuardExt.")
	fmt.Println("Para desinstalar: wireguardext-host uninstall")
	return 0
}

// runUninstall implementa el subcomando "uninstall". Devuelve el código de salida.
func runUninstall(args []string) int {
	fs := flag.NewFlagSet("uninstall", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Uso: wireguardext-host uninstall")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Elimina el registro del host en los navegadores y el binario instalado.")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}

	// 1. Quitar el registro de todos los navegadores (candidatos).
	unregisterBrowsers()

	// 2. Borrar el binario y el manifest instalados.
	dir, err := installDir()
	if err == nil {
		for _, p := range []string{filepath.Join(dir, hostBinaryName()), manifestPathIn(dir)} {
			if err := os.Remove(p); err == nil {
				fmt.Printf("Eliminado: %s\n", p)
			} else if !os.IsNotExist(err) {
				fmt.Fprintf(os.Stderr, "Aviso: no se pudo eliminar %s: %v\n", p, err)
			}
		}
		// Eliminar el directorio solo si ha quedado vacío.
		if entries, err := os.ReadDir(dir); err == nil && len(entries) == 0 {
			os.Remove(dir)
		}
	}

	fmt.Println()
	fmt.Println("✓ Desinstalación completada.")
	fmt.Println("Recarga la extensión en chrome://extensions para que deje de intentar conectar.")
	return 0
}

// copySelf copia el binario en ejecución a dst. Si ya están en la misma ruta
// (el usuario ejecuta la copia instalada), no hace falta copiar nada.
func copySelf(src, dst string) error {
	if ss, err := os.Stat(src); err == nil {
		if ds, err := os.Stat(dst); err == nil && os.SameFile(ss, ds) {
			fmt.Println("El binario ya está instalado en su ubicación final; no hace falta copiarlo.")
			return nil
		}
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		return fmt.Errorf("%w (¿hay una conexión VPN activa? Ciérrala y reintenta)", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

// clearQuarantine elimina los atributos extendidos de macOS del binario
// instalado (best effort: si xattr falla o no hay atributos, se ignora).
func clearQuarantine(path string) {
	_ = exec.Command("xattr", "-d", "com.apple.quarantine", path).Run()
	_ = exec.Command("xattr", "-cr", path).Run()
}

// printUsage muestra la ayuda de línea de comandos.
func printUsage() {
	fmt.Fprint(os.Stderr, `wireguardext-host — native messaging host de WireGuardExt

Uso:
  wireguardext-host                 ejecutar como host de Native Messaging (lo lanza el navegador)
  wireguardext-host install         instalar el host para los navegadores Chromium detectados
  wireguardext-host uninstall       desinstalar el host
  wireguardext-host version         mostrar la versión

Opciones de install:
  --extension-id ID   ID de la extensión (por defecto, el ID fijo de WireGuardExt)
`)
}
