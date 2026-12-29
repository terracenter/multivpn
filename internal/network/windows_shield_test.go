package network

import (
	"strings"
	"testing"
)

func TestWindowsShieldOnlyNativeVPNWithoutInterpolation(t *testing.T) {
	var script string
	var env []string
	m := &WindowsManager{
		query: func() ([]byte, error) {
			return []byte(`{"native":[{"Name":"Oficina","Status":"Disconnected"},{"Name":"Sede'; calc","Status":"Disconnected","AllUserConnection":true}],"apps":["Proton VPN 5.1.10"]}`), nil
		},
		ps: func(s string, e ...string) ([]byte, error) { script, env = s, e; return nil, nil },
	}

	if err := m.ShieldConnection("Oficina"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, "Set-VpnConnection -Name $env:MV_NAME -SplitTunneling $true") || strings.Contains(script, "-AllUserConnection") {
		t.Fatalf("script = %q", script)
	}
	if err := m.ShieldConnection("Sede'; calc"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(script, "calc") || !strings.HasSuffix(script, " -AllUserConnection") {
		t.Fatalf("script = %q", script)
	}
	if len(env) != 1 || env[0] != "MV_NAME=Sede'; calc" {
		t.Fatalf("env = %q", env)
	}

	script = ""
	if err := m.ShieldConnection("Proton VPN 5.1.10"); err == nil || script != "" {
		t.Fatalf("app VPN must be refused, err = %v, script = %q", err, script)
	}
}
