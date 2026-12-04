//go:build windows

package main

// install_windows.go — Registro del manifest de Native Messaging en Windows.
//
// Chrome y Edge buscan el host en el registro de usuario (HKCU, no requiere
// administrador):
//   HKCU\SOFTWARE\<Navegador>\NativeMessagingHosts\com.wireguardext.host
// cuyo valor por defecto es la ruta al manifest JSON.

import (
	"fmt"

	"golang.org/x/sys/windows/registry"
)

// nmRegistryBrowsers son las claves HKCU de Native MessagingHosts por navegador.
var nmRegistryBrowsers = []string{
	`SOFTWARE\Google\Chrome\NativeMessagingHosts`,
	`SOFTWARE\Microsoft\Edge\NativeMessagingHosts`,
}

// registerBrowsers escribe el valor por defecto de la clave de registro de cada
// navegador con la ruta al manifest. Devuelve las claves registradas.
func registerBrowsers(manifest string) ([]string, error) {
	var registered []string
	var firstErr error
	for _, browser := range nmRegistryBrowsers {
		keyPath := browser + `\` + NativeMessagingHost
		k, _, err := registry.CreateKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("no se pudo abrir %s: %w", keyPath, err)
			}
			continue
		}
		if err := k.SetStringValue("", manifest); err != nil {
			k.Close()
			if firstErr == nil {
				firstErr = fmt.Errorf("no se pudo escribir %s: %w", keyPath, err)
			}
			continue
		}
		k.Close()
		registered = append(registered, `HKCU\`+keyPath)
	}
	return registered, firstErr
}

// unregisterBrowsers borra el valor por defecto de las claves de registro
// (ignora las que no existen).
func unregisterBrowsers() {
	for _, browser := range nmRegistryBrowsers {
		keyPath := browser + `\` + NativeMessagingHost
		k, err := registry.OpenKey(registry.CURRENT_USER, keyPath, registry.SET_VALUE)
		if err != nil {
			continue
		}
		_ = k.DeleteValue("")
		k.Close()
		fmt.Printf("Eliminado: HKCU\\%s\n", keyPath)
	}
}
