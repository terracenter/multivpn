// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Freddy Taborda

package network

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeBin crea un ejecutable falso en un directorio temporal que queda primero en PATH.
func fakeBin(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
}

// El blindaje IPv6 nunca debe pedir contraseña: 'sudo' siempre se invoca con -n y la
// función devuelve las IPs que no pudo blindar sin colgarse.
func TestApplyBlackholeIPv6NoBloqueaConSudo(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "sudo.log")
	fakeBin(t, dir, "ip", "exit 1")
	fakeBin(t, dir, "sudo", `printf '%s\n' "$*" >> `+log+`; [ "$1" = "-n" ] || sleep 30; exit 1`)
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	m := NewLinuxManager()
	done := make(chan []string, 1)
	go func() { done <- m.applyBlackholeIPv6("vpn-test", []string{"2001:db8::1", "2001:db8::2"}) }()

	select {
	case failed := <-done:
		if len(failed) != 2 {
			t.Fatalf("se esperaban 2 IPs fallidas, hubo %v", failed)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("applyBlackholeIPv6 se bloqueó (sudo sin -n)")
	}

	data, _ := os.ReadFile(log)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 2 {
		t.Fatalf("se esperaban 2 llamadas a sudo, hubo %d: %q", len(lines), lines)
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "-n ") {
			t.Fatalf("sudo invocado sin -n: %q", l)
		}
	}
}

// Mientras un comando está en curso, otra VPN no debe quedar retenida por el mutex.
func TestBlackholeNoRetieneMutex(t *testing.T) {
	dir := t.TempDir()
	fakeBin(t, dir, "ip", "sleep 2; exit 0")
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))

	m := NewLinuxManager()
	go m.applyBlackholeIPv6("a", []string{"2001:db8::1"})
	time.Sleep(300 * time.Millisecond)

	done := make(chan struct{})
	go func() { m.clearBlackholeIPv6("b"); close(done) }()
	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("clearBlackholeIPv6 quedó retenido por el mutex de otra VPN")
	}
}
