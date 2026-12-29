// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Freddy Taborda

package network

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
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
$v = @(@(Get-VpnConnection -ErrorAction SilentlyContinue) + @(Get-VpnConnection -AllUserConnection -ErrorAction SilentlyContinue) | ForEach-Object { [pscustomobject]@{ Name = $_.Name; Status = [string]$_.ConnectionStatus; SplitTunneling = [bool]$_.SplitTunneling; AllUserConnection = [bool]$_.AllUserConnection } })
$u = @(foreach ($h in 'HKLM:','HKCU:') { foreach ($k in 'SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*','SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*') { $h + '\' + $k } })
$p = @(Get-ItemProperty -Path $u -ErrorAction SilentlyContinue | Where-Object { $_.DisplayName } | ForEach-Object { [string]$_.DisplayName })
ConvertTo-Json -Compress -Depth 3 -InputObject @{ adapters = $a; routes = $r; native = $v; apps = $p }`

// vpnAdapterPattern reconoce un adaptador de VPN por su nombre o descripción.
var vpnAdapterPattern = regexp.MustCompile(`(?i)vpn|wireguard|wintun|tap-windows|tailscale|zerotier|forti|anyconnect|globalprotect|pangp|zscaler|juniper|check point|sonicwall|nordlynx|mullvad|warp|surfshark`)

// vpnFamilies une una aplicación instalada con los adaptadores que ella crea.
var vpnFamilies = []*regexp.Regexp{
	regexp.MustCompile(`(?i)proton ?vpn|protun`),
	regexp.MustCompile(`(?i)forti(client|net)`),
	regexp.MustCompile(`(?i)openvpn|tap-windows`),
	regexp.MustCompile(`(?i)wireguard`),
	regexp.MustCompile(`(?i)nord ?(vpn|lynx)`),
	regexp.MustCompile(`(?i)mullvad`),
	regexp.MustCompile(`(?i)surfshark`),
	regexp.MustCompile(`(?i)cloudflare warp`),
	regexp.MustCompile(`(?i)tailscale`),
	regexp.MustCompile(`(?i)zerotier`),
	regexp.MustCompile(`(?i)anyconnect|cisco secure client`),
	regexp.MustCompile(`(?i)globalprotect|pangp`),
	regexp.MustCompile(`(?i)zscaler`),
	regexp.MustCompile(`(?i)sonicwall`),
	regexp.MustCompile(`(?i)check point.*(vpn|mobile)`),
}

// appVersionSuffix es el número de versión al final del nombre de un programa.
var appVersionSuffix = regexp.MustCompile(`\s+v?\d+(\.\d+)+.*$`)

// vpnFamily devuelve el índice de la familia de VPN del texto, o -1.
func vpnFamily(text string) int {
	for i, f := range vpnFamilies {
		if f.MatchString(text) {
			return i
		}
	}
	return -1
}

// windowsCacheTTL evita lanzar PowerShell una vez por cada dato de cada tarjeta.
const windowsCacheTTL = 2 * time.Second

// windowsQueryTimeout corta una consulta de PowerShell colgada.
const windowsQueryTimeout = 15 * time.Second

// rasdialTimeout corta una conexión colgada.
const rasdialTimeout = 60 * time.Second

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
		Name              string
		Status            string
		SplitTunneling    bool
		AllUserConnection bool
	} `json:"native"`
	Apps []string `json:"apps"`
}

// WindowsManager implementa VPNProvider en Windows en modo de solo lectura.
type WindowsManager struct {
	mu     sync.Mutex
	query  func() ([]byte, error)
	dial   func(args ...string) ([]byte, error)
	ps     func(script string, env ...string) ([]byte, error)
	cached []models.Connection
	native map[string]bool // VPN creadas en Windows (valor: perfil de todos los usuarios)
	err    error
	readAt time.Time
}

// NewWindowsManager crea el gestor de Windows.
func NewWindowsManager() *WindowsManager {
	return &WindowsManager{query: runWindowsQuery, dial: runRasdial, ps: runPowerShell}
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

func runRasdial(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), rasdialTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "rasdial.exe", args...).CombinedOutput()
	if ctx.Err() != nil {
		return out, fmt.Errorf("rasdial no respondió en %s", rasdialTimeout)
	}
	return out, err
}

// runPowerShell ejecuta un script fijo. Los datos (nombre de la VPN, prefijos)
// viajan en variables de entorno para que nunca se interpreten como código.
func runPowerShell(script string, env ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), windowsQueryTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return out, fmt.Errorf("PowerShell no respondió en %s", windowsQueryTimeout)
	}
	return out, err
}

// nativeNames devuelve las VPN creadas en Windows que trae la consulta.
func nativeNames(raw []byte) map[string]bool {
	var snap windowsSnapshot
	raw = bytes.TrimPrefix(bytes.TrimSpace(raw), []byte("\xef\xbb\xbf"))
	names := make(map[string]bool)
	if json.Unmarshal(raw, &snap) != nil {
		return names
	}
	for _, v := range snap.Native {
		if v.Name != "" {
			names[v.Name] = names[v.Name] || v.AllUserConnection
		}
	}
	return names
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
	// Las VPN de aplicación usan el nombre del programa, que no cambia al
	// conectar o desconectar; el adaptador solo aporta el estado.
	apps := make(map[int]int) // familia -> posición en conns
	for _, app := range snap.Apps {
		f := vpnFamily(app)
		if _, ok := apps[f]; f < 0 || ok {
			continue
		}
		name := strings.TrimSpace(appVersionSuffix.ReplaceAllString(app, ""))
		if seen[name] {
			continue
		}
		seen[name] = true
		connType := "vpn"
		if strings.Contains(strings.ToLower(name), "wireguard") {
			connType = "wireguard"
		}
		apps[f] = len(conns)
		conns = append(conns, models.Connection{Name: name, Type: connType})
	}
	for _, a := range snap.Adapters {
		if i, ok := apps[vpnFamily(a.Name+" "+a.Description)]; ok {
			if strings.EqualFold(a.Status, "Up") {
				conns[i].IsActive = true
				conns[i].HasDefaultGateway = conns[i].HasDefaultGateway || takesAll(a.Name)
			}
			continue
		}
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
	m.native = nil
	raw, err := m.query()
	if err != nil {
		return nil, err
	}
	m.native = nativeNames(raw)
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

// ShieldConnection activa el split tunneling de una VPN creada en Windows.
func (m *WindowsManager) ShieldConnection(connName string) error {
	return m.runNative(connName, "Set-VpnConnection -Name $env:MV_NAME -SplitTunneling $true")
}

// runNative ejecuta un cmdlet de VpnClient sobre una VPN creada en Windows.
func (m *WindowsManager) runNative(connName, command string, env ...string) error {
	if _, err := m.ScanConnections(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	allUser, ok := m.native[connName]
	if !ok {
		return notNativeError(connName)
	}
	if allUser {
		command += " -AllUserConnection"
	}
	out, err := m.ps("$ErrorActionPreference = 'Stop'; "+command, append(env, "MV_NAME="+connName)...)
	m.readAt = time.Time{}
	if err != nil {
		return fmt.Errorf("PowerShell falló: %s (%w)", strings.ToValidUTF8(strings.TrimSpace(string(out)), "?"), err)
	}
	return nil
}

func notNativeError(connName string) error {
	return fmt.Errorf("%q no es una VPN creada en Windows: contrólala desde su propia aplicación", connName)
}

// Up conecta una VPN creada en Windows. Las rutas todavía no se aplican.
func (m *WindowsManager) Up(conn models.Connection, _ []string, _ models.ResolvedTargets) error {
	return m.rasdial(conn.Name, conn.Name)
}

// Down desconecta una VPN creada en Windows.
func (m *WindowsManager) Down(connName string) error {
	return m.rasdial(connName, connName, "/disconnect")
}

// rasdial ejecuta la orden solo sobre una VPN creada en Windows.
func (m *WindowsManager) rasdial(connName string, args ...string) error {
	if _, err := m.ScanConnections(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.native[connName]; !ok {
		return notNativeError(connName)
	}
	out, err := m.dial(args...)
	m.readAt = time.Time{} // el estado cambió: la próxima lectura consulta de nuevo
	if err != nil {
		return fmt.Errorf("rasdial falló: %s (%w)", strings.ToValidUTF8(strings.TrimSpace(string(out)), "?"), err)
	}
	return nil
}

// DeleteConnectionProfile no borra nada en Windows.
func (m *WindowsManager) DeleteConnectionProfile(string) error { return ErrWindowsReadOnly }
