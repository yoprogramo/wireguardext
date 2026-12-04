//go:build !windows

package main

// install_unix.go — Registro del manifest de Native Messaging en Linux/macOS.
//
// Cada navegador Chromium busca el manifest en
//   Linux:  ~/.config/<navegador>/NativeMessagingHosts/com.wireguardext.host.json
//   macOS:  ~/Library/Application Support/<navegador>/NativeMessagingHosts/com.wireguardext.host.json
// Se registra solo en los navegadores cuyos directorios base existen.

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// nmCandidateDirs devuelve las rutas completas de NativeMessagingHosts de los
// navegadores conocidos (orden indistinto; la primera es Chrome).
func nmCandidateDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}

	var base string
	var rel []string
	if runtime.GOOS == "darwin" {
		base = filepath.Join(home, "Library", "Application Support")
		rel = []string{
			"Google/Chrome/NativeMessagingHosts",
			"Chromium/NativeMessagingHosts",
			"Google/Chrome Beta/NativeMessagingHosts",
			"Microsoft Edge/NativeMessagingHosts",
			"BraveSoftware/Brave-Browser/NativeMessagingHosts",
			"Vivaldi/NativeMessagingHosts",
		}
	} else {
		base = filepath.Join(home, ".config")
		rel = []string{
			"google-chrome/NativeMessagingHosts",
			"chromium/NativeMessagingHosts",
			"google-chrome-beta/NativeMessagingHosts",
			"microsoft-edge/NativeMessagingHosts",
			"BraveSoftware/Brave-Browser/NativeMessagingHosts",
			"vivaldi/NativeMessagingHosts",
		}
	}

	dirs := make([]string, 0, len(rel))
	for _, r := range rel {
		dirs = append(dirs, filepath.Join(base, r))
	}
	return dirs
}

// registerBrowsers copia el manifest a la carpeta NativeMessagingHosts de cada
// navegador instalado (cuyo directorio base existe). Si no detecta ninguno,
// usa la ruta por defecto de Chrome. Devuelve las rutas escritas.
func registerBrowsers(manifest string) ([]string, error) {
	data, err := os.ReadFile(manifest)
	if err != nil {
		return nil, err
	}

	candidates := nmCandidateDirs()
	var registered []string
	for _, dir := range candidates {
		// Registrar solo si el navegador parece instalado (existe su dir base).
		if _, err := os.Stat(filepath.Dir(dir)); err != nil {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return registered, fmt.Errorf("no se pudo crear %s: %w", dir, err)
		}
		dst := filepath.Join(dir, NativeMessagingHost+".json")
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return registered, fmt.Errorf("no se pudo escribir %s: %w", dst, err)
		}
		registered = append(registered, dst)
	}

	// Ningún navegador conocido: dejar el manifest en la ruta por defecto de
	// Chrome para que el usuario lo mueva si usa otro.
	if len(registered) == 0 && len(candidates) > 0 {
		dir := candidates[0]
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("no se pudo crear %s: %w", dir, err)
		}
		dst := filepath.Join(dir, NativeMessagingHost+".json")
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return nil, fmt.Errorf("no se pudo escribir %s: %w", dst, err)
		}
		registered = append(registered, dst)
	}
	return registered, nil
}

// unregisterBrowsers elimina el manifest de todas las rutas candidatas
// (ignora las que no existen).
func unregisterBrowsers() {
	for _, dir := range nmCandidateDirs() {
		p := filepath.Join(dir, NativeMessagingHost+".json")
		if err := os.Remove(p); err == nil {
			fmt.Printf("Eliminado: %s\n", p)
		}
	}
}
