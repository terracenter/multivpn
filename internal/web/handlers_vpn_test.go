// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Freddy Taborda

package web

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/terracenter/multivpn/internal/config"
	"github.com/terracenter/multivpn/internal/db"
	"github.com/terracenter/multivpn/internal/models"
	"github.com/terracenter/multivpn/internal/network"
)

// fakeProvider es un VPNProvider controlable para probar los handlers.
type fakeProvider struct {
	upErr  error
	active bool
}

func (f *fakeProvider) ScanConnections() ([]models.Connection, error) { return nil, nil }
func (f *fakeProvider) ShieldConnection(string) error                 { return nil }
func (f *fakeProvider) IsConnectionActive(string) (bool, error)       { return f.active, nil }
func (f *fakeProvider) HasDefaultGatewayRisk(string) (bool, error)    { return false, nil }
func (f *fakeProvider) Up(models.Connection, []string, models.ResolvedTargets) error {
	return f.upErr
}
func (f *fakeProvider) Down(string) error                    { return nil }
func (f *fakeProvider) DeleteConnectionProfile(string) error { return nil }

func newTestServer(t *testing.T, p network.VPNProvider) *Server {
	t.Helper()
	dir := t.TempDir()
	store, err := db.NewStorage(filepath.Join(dir, "t.db"), filepath.Join(dir, "none.sql"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	if _, err := store.UpsertConnection("vpn-x", "vpn", "trabajo", false); err != nil {
		t.Fatal(err)
	}
	s, err := NewServer(&config.Config{ConfigDir: dir}, store, p, "test")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func postUp(s *Server, path string) string {
	req := httptest.NewRequest(http.MethodPost, path, nil)
	rec := httptest.NewRecorder()
	switch {
	case strings.Contains(path, "up-all"):
		s.handleVPNUpAll(rec, req)
	default:
		s.handleVPNUp(rec, req)
	}
	return rec.Body.String()
}

func TestHandleVPNUpMuestraErrorEnLaTarjeta(t *testing.T) {
	s := newTestServer(t, &fakeProvider{upErr: errors.New("fallo de nmcli")})
	body := postUp(s, "/api/vpns/up?name=vpn-x")
	if !strings.Contains(body, "fallo de nmcli") || !strings.Contains(body, "rose-300") {
		t.Fatalf("el error no llegó a la tarjeta como error: %s", body)
	}
}

func TestHandleVPNUpMuestraAvisoSinMarcarError(t *testing.T) {
	s := newTestServer(t, &fakeProvider{upErr: &network.WarnError{Msg: "blindaje IPv6 pendiente"}, active: true})
	body := postUp(s, "/api/vpns/up?name=vpn-x")
	if !strings.Contains(body, "blindaje IPv6 pendiente") || !strings.Contains(body, "amber-300") || strings.Contains(body, "rose-300 border-rose-500/30\">blindaje") {
		t.Fatalf("el aviso debe verse ámbar: %s", body)
	}
	if !strings.Contains(body, "Desconectar") {
		t.Fatalf("la tarjeta debe mostrar la VPN activa: %s", body)
	}
}

func TestHandleVPNUpAllMuestraErrorPorTarjeta(t *testing.T) {
	s := newTestServer(t, &fakeProvider{upErr: errors.New("fallo masivo")})
	body := postUp(s, "/api/vpns/up-all")
	if !strings.Contains(body, "fallo masivo") {
		t.Fatalf("el error de 'activar todas' no llegó a la tarjeta: %s", body)
	}
}

func TestHandleVPNUpSinErrorNoMuestraAviso(t *testing.T) {
	s := newTestServer(t, &fakeProvider{active: true})
	body := postUp(s, "/api/vpns/up?name=vpn-x")
	if strings.Contains(body, `role="alert"`) {
		t.Fatalf("no debe haber aviso sin error: %s", body)
	}
}
