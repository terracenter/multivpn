// SPDX-License-Identifier: GPL-3.0-or-later

package network

import (
	"strings"
	"testing"
)

func TestWindowsDeleteProfileOnlyForNativeVPN(t *testing.T) {
	var scripts []string
	m := &WindowsManager{
		query: func() ([]byte, error) {
			return []byte(`{"adapters":[],"routes":[],"native":[{"Name":"Oficina","Status":"Disconnected","SplitTunneling":true,"AllUserConnection":true}],"apps":["Proton VPN 5.1.10"]}`), nil
		},
		ps: func(script string, _ ...string) ([]byte, error) {
			scripts = append(scripts, script)
			return nil, nil
		},
	}

	if err := m.DeleteConnectionProfile("Proton VPN"); err == nil {
		t.Fatal("una VPN de aplicación no se debe borrar")
	}
	if len(scripts) != 0 {
		t.Fatalf("no debía ejecutar nada: %v", scripts)
	}
	if err := m.DeleteConnectionProfile("Oficina"); err != nil {
		t.Fatal(err)
	}
	want := "Remove-VpnConnection -Name $env:MV_NAME -Force -AllUserConnection"
	if len(scripts) != 1 || !strings.HasSuffix(scripts[0], want) {
		t.Fatalf("scripts = %v", scripts)
	}
}
