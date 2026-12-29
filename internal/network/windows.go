// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Freddy Taborda

package network

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/terracenter/multivpn/internal/models"
)

// ErrWindowsReadOnly se devuelve en las acciones que en Windows aún no existen.
var ErrWindowsReadOnly = errors.New("en Windows MultiVPN todavía solo detecta y muestra el estado; usa la aplicación de tu VPN para esta acción")

// windowsQuery lee adaptadores, rutas por defecto y VPN nativas. No modifica nada.
// Solo usa comillas simples: viaja como un único argumento de powershell.exe.
const windowsQuery = `$ErrorActionPreference = 'Stop'
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$a = @(Get-NetAdapter | ForEach-Object { [pscustomobject]@{ Name = $_.Name; Description = $_.InterfaceDescription; Status = [string]$_.Status } })
$r = @(Get-NetRoute -AddressFamily IPv4 -ErrorAction SilentlyContinue | Where-Object { $_.DestinationPrefix -in '0.0.0.0/0','0.0.0.0/1','128.0.0.0/1' } | ForEach-Object { [pscustomobject]@{ Alias = $_.InterfaceAlias; Prefix = $_.DestinationPrefix } })
$v = @(@(Get-VpnConnection -ErrorAction SilentlyContinue) + @(Get-VpnConnection -AllUserConnection -ErrorAction SilentlyContinue) | ForEach-Object { [pscustomobject]@{ Name = $_.Name; Status = [string]$_.ConnectionStatus; SplitTunneling = [bool]$_.SplitTunneling } })
ConvertTo-Json -Compress -Depth 3 -InputObject @{ adapters = $a; routes = $r; native = $v }`

// vpnAdapterPattern reconoce un adaptador de VPN por su nombre o descripción.
var vpnAdapterPattern = regexp.MustCompile(`(?i)vpn|wireguard|wintun|tap-windows|tailscale|zerotier|forti|anyconnect|globalprotect|pangp|zscaler|juniper|check point|sonicwall|nordlynx|mullvad|warp|surfshark`)

// windowsCacheTTL evita lanzar PowerShell una vez por cada dato de cada tarjeta.
const windowsCacheTTL = 2 * time.Second

// windowsQueryTimeout corta una consulta de PowerShell colgada.
const windowsQueryTimeout = 15 * time.Second

type windowsSnapshot struct {
	Adapters []struct {
		Name        string
		Description string
		Status      string
	} `json:"adapters"`
	Routes []struct {
		Alias  string
		Prefix string
	} `json:"routes"`
	Native []struct {
		Name           string
		Status         string
		SplitTunneling bool
	} `json:"native"`
}

// WindowsManager implementa VPNProvider en Windows en modo de solo lectura.
type WindowsManager struct {
	mu     sync.Mutex
	query  func() ([]byte, error)
	cached []models.Connection
	err    error
	readAt time.Time
}

// NewWindowsManager crea el gestor de Windows.
func NewWindowsManager() *WindowsManager {
	return &WindowsManager{query: runWindowsQuery}
}

func runWindowsQuery() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), windowsQueryTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", windowsQuery)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("PowerShell no respondió en %s", windowsQueryTimeout)
	}
	if err != nil {
		return nil, fmt.Errorf("error consultando Windows con PowerShell: %s (%w)", strings.TrimSpace(stderr.String()), err)
	}
	return out, nil
}

// parseWindowsSnapshot convierte la salida de windowsQuery en conexiones VPN.
func parseWindowsSnapshot(raw []byte) ([]models.Connection, error) {
	var snap windowsSnapshot
	raw = bytes.TrimPrefix(bytes.TrimSpace(raw), []byte("\xef\xbb\xbf"))
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, fmt.Errorf("respuesta de PowerShell no válida: %w", err)
	}

	prefixes := make(map[string]map[string]bool)
	for _, r := range snap.Routes {
		if prefixes[r.Alias] == nil {
			prefixes[r.Alias] = make(map[string]bool)
		}
		prefixes[r.Alias][r.Prefix] = true
	}
	// takesAll: la interfaz se lleva todo el tráfico IPv4.
	takesAll := func(alias string) bool {
		p := prefixes[alias]
		return p["0.0.0.0/0"] || (p["0.0.0.0/1"] && p["128.0.0.0/1"])
	}

	var conns []models.Connection
	seen := make(map[string]bool)
	for _, v := range snap.Native {
		if v.Name == "" || seen[v.Name] {
			continue
		}
		seen[v.Name] = true
		active := strings.EqualFold(v.Status, "Connected")
		conns = append(conns, models.Connection{
			Name:              v.Name,
			Type:              "vpn",
			IsActive:          active,
			HasDefaultGateway: !v.SplitTunneling || (active && takesAll(v.Name)),
		})
	}
	for _, a := range snap.Adapters {
		if a.Name == "" || seen[a.Name] || !vpnAdapterPattern.MatchString(a.Name+" "+a.Description) {
			continue
		}
		seen[a.Name] = true
		active := strings.EqualFold(a.Status, "Up")
		connType := "vpn"
		if strings.Contains(strings.ToLower(a.Description), "wireguard") {
			connType = "wireguard"
		}
		conns = append(conns, models.Connection{
			Name:              a.Name,
			Type:              connType,
			IsActive:          active,
			HasDefaultGateway: active && takesAll(a.Name),
		})
	}
	return conns, nil
}

// ScanConnections detecta las VPN del sistema.
func (m *WindowsManager) ScanConnections() ([]models.Connection, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.readAt.IsZero() || time.Since(m.readAt) >= windowsCacheTTL {
		m.cached, m.err = m.read()
		m.readAt = time.Now()
	}
	return append([]models.Connection(nil), m.cached...), m.err
}

func (m *WindowsManager) read() ([]models.Connection, error) {
	raw, err := m.query()
	if err != nil {
		return nil, err
	}
	return parseWindowsSnapshot(raw)
}

// ReadOnly indica que en Windows solo se detecta y se muestra.
func (m *WindowsManager) ReadOnly() bool { return true }

// find devuelve la conexión detectada con ese nombre; si no existe, una vacía (inactiva).
func (m *WindowsManager) find(connName string) (models.Connection, error) {
	conns, err := m.ScanConnections()
	if err != nil {
		return models.Connection{}, err
	}
	for _, c := range conns {
		if c.Name == connName {
			return c, nil
		}
	}
	return models.Connection{}, nil
}

// IsConnectionActive verifica si una VPN está conectada.
func (m *WindowsManager) IsConnectionActive(connName string) (bool, error) {
	c, err := m.find(connName)
	return c.IsActive, err
}

// HasDefaultGatewayRisk indica si la VPN se lleva todo el tráfico de internet.
func (m *WindowsManager) HasDefaultGatewayRisk(connName string) (bool, error) {
	c, err := m.find(connName)
	return c.HasDefaultGateway, err
}

// ShieldConnection no está disponible en Windows todavía.
func (m *WindowsManager) ShieldConnection(string) error { return ErrWindowsReadOnly }

// Up no está disponible en Windows todavía.
func (m *WindowsManager) Up(models.Connection, []string, models.ResolvedTargets) error {
	return ErrWindowsReadOnly
}

// Down no está disponible en Windows todavía.
func (m *WindowsManager) Down(string) error { return ErrWindowsReadOnly }

// DeleteConnectionProfile no borra nada en Windows.
func (m *WindowsManager) DeleteConnectionProfile(string) error { return ErrWindowsReadOnly }
