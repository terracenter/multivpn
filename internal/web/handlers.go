// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Freddy Taborda

package web

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/terracenter/multivpn/internal/models"
	"github.com/terracenter/multivpn/internal/network"
)

type VPNFilter struct {
	ID    int64
	Name  string
	Count int
}

type pageData struct {
	Title         string
	ActiveTab     string
	Version       string
	DBPath        string
	Stats         *models.Stats
	Connections   []models.Connection
	Routes        []models.Route
	Domains       []models.Domain
	VPNFilters    []VPNFilter
	SearchResults *models.SearchResults
	DetectError   string
	ReadFailed    bool
	OOB           bool
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	conns, stats, liveErr := s.liveConnections()

	data := pageData{
		Title:       "Dashboard",
		ActiveTab:   "dashboard",
		Version:     s.version,
		DBPath:      s.cfg.DBPath,
		Stats:       stats,
		Connections: conns,
		ReadFailed:  liveErr != nil,
	}
	if liveErr != nil {
		data.DetectError = liveErr.Error()
	}

	_ = s.templates["dashboard"].ExecuteTemplate(w, "layout", data)
}

func (s *Server) handleRoutes(w http.ResponseWriter, r *http.Request) {
	routes, _ := s.store.GetRoutes(0, "")
	conns, _ := s.store.GetConnections()
	stats, _ := s.store.GetStats()

	var filters []VPNFilter
	for _, c := range conns {
		cRoutes, _ := s.store.GetRoutes(c.ID, "")
		filters = append(filters, VPNFilter{
			ID:    c.ID,
			Name:  c.Name,
			Count: len(cRoutes),
		})
	}

	data := pageData{
		Title:       "Rutas e IPs",
		ActiveTab:   "routes",
		Version:     s.version,
		DBPath:      s.cfg.DBPath,
		Stats:       stats,
		Connections: conns,
		Routes:      routes,
		VPNFilters:  filters,
	}

	_ = s.templates["routes"].ExecuteTemplate(w, "layout", data)
}

func (s *Server) handleDomains(w http.ResponseWriter, r *http.Request) {
	domains, _ := s.store.GetDomains(0, "")
	conns, _ := s.store.GetConnections()
	stats, _ := s.store.GetStats()

	var filters []VPNFilter
	for _, c := range conns {
		cDomains, _ := s.store.GetDomains(c.ID, "")
		filters = append(filters, VPNFilter{
			ID:    c.ID,
			Name:  c.Name,
			Count: len(cDomains),
		})
	}

	data := pageData{
		Title:       "Dominios",
		ActiveTab:   "domains",
		Version:     s.version,
		DBPath:      s.cfg.DBPath,
		Stats:       stats,
		Connections: conns,
		Domains:     domains,
		VPNFilters:  filters,
	}

	_ = s.templates["domains"].ExecuteTemplate(w, "layout", data)
}

// handleVPNUp conecta una VPN y actualiza la tarjeta mediante HTMX
func (s *Server) handleVPNUp(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "Nombre requerido", http.StatusBadRequest)
		return
	}

	conns, _ := s.store.GetConnections()
	var target *models.Connection
	for _, c := range conns {
		if c.Name == name {
			target = &c
			break
		}
	}

	if target == nil {
		http.Error(w, "VPN no encontrada", http.StatusNotFound)
		return
	}

	s.renderCard(w, name, s.bringUp(*target))
}

// handleVPNDown desconecta una VPN
func (s *Server) handleVPNDown(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "Nombre requerido", http.StatusBadRequest)
		return
	}

	s.renderCard(w, name, s.netMgr.Down(name))
}

// handleVPNShield aplica Split-Tunneling y blindaje de default gateway
func (s *Server) handleVPNShield(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "Nombre requerido", http.StatusBadRequest)
		return
	}

	s.renderCard(w, name, s.netMgr.ShieldConnection(name))
}

// handleVPNShieldAll aplica blindaje a todas las conexiones registradas
func (s *Server) handleVPNShieldAll(w http.ResponseWriter, r *http.Request) {
	conns, _ := s.store.GetConnections()
	notices := map[string]error{}
	for _, c := range conns {
		if network.IsExternal(s.netMgr, c.Name) {
			continue
		}
		if err := s.netMgr.ShieldConnection(c.Name); err != nil {
			notices[c.Name] = err
		}
	}
	s.renderDashboardFragment(w, notices)
}

// handleVPNUpAll conecta todas las VPNs
func (s *Server) handleVPNUpAll(w http.ResponseWriter, r *http.Request) {
	conns, _ := s.store.GetConnections()
	notices := map[string]error{}
	for _, c := range conns {
		if network.IsExternal(s.netMgr, c.Name) {
			continue
		}
		if err := s.bringUp(c); err != nil {
			notices[c.Name] = err
		}
	}

	// Devolver el fragmento de dashboard actualizado
	s.renderDashboardFragment(w, notices)
}

// handleVPNDownAll desconecta todas las VPNs
func (s *Server) handleVPNDownAll(w http.ResponseWriter, r *http.Request) {
	conns, _ := s.store.GetConnections()
	notices := map[string]error{}
	for _, c := range conns {
		if network.IsExternal(s.netMgr, c.Name) {
			continue
		}
		if err := s.netMgr.Down(c.Name); err != nil {
			notices[c.Name] = err
		}
	}
	s.renderDashboardFragment(w, notices)
}

// handleVPNScan detecta conexiones en NetworkManager y las sincroniza en SQLite
func (s *Server) handleVPNScan(w http.ResponseWriter, r *http.Request) {
	detected, err := s.netMgr.ScanConnections()
	if err == nil {
		for _, d := range detected {
			isSalida := strings.Contains(strings.ToLower(d.Name), "salida") || d.Type == "wireguard"
			empresa := "general"
			if !isSalida {
				empresa = "trabajo"
			}
			_, _ = s.store.UpsertConnection(d.Name, d.Type, empresa, isSalida)
			// Auto-blindar al detectar para proteger el gateway
			// Las VPN de otra aplicación no se pueden blindar desde aquí
			if !network.IsExternal(s.netMgr, d.Name) {
				_ = s.netMgr.ShieldConnection(d.Name)
			}
		}
	}
	s.renderDashboard(w, nil, err)
}

// handleVPNDelete elimina una VPN directamente (y opcionalmente en NetworkManager)
func (s *Server) handleVPNDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost && r.Method != http.MethodDelete {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	idStr := r.FormValue("id")
	if idStr == "" {
		idStr = r.URL.Query().Get("id")
	}
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID de VPN no válido", http.StatusBadRequest)
		return
	}

	deleteNM := r.FormValue("delete_nm") == "true" || r.URL.Query().Get("delete_nm") == "true"

	conns, _ := s.store.GetConnections()
	var connName string
	for _, c := range conns {
		if c.ID == id {
			connName = c.Name
			break
		}
	}

	_ = s.store.DeleteConnection(id)

	var delErr error
	if deleteNM && connName != "" {
		delErr = s.deleteProfile(connName)
	}

	s.renderDashboard(w, nil, delErr)
}

// deleteProfile borra el perfil del sistema. Las VPN de aplicación no se tocan.
// Si no se puede leer el sistema devuelve el error en vez de omitir el borrado en silencio.
func (s *Server) deleteProfile(connName string) error {
	if _, err := s.netMgr.IsConnectionActive(connName); err != nil {
		return err
	}
	if network.IsExternal(s.netMgr, connName) {
		return nil
	}
	return s.netMgr.DeleteConnectionProfile(connName)
}

// handleVPNReassign reasigna rutas y dominios de una VPN a otra y luego elimina la VPN de origen
func (s *Server) handleVPNReassign(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", http.StatusMethodNotAllowed)
		return
	}
	_ = r.ParseForm()
	fromID, _ := strconv.ParseInt(r.FormValue("from_id"), 10, 64)
	toID, _ := strconv.ParseInt(r.FormValue("to_id"), 10, 64)
	deleteNM := r.FormValue("delete_nm") == "true"

	if fromID <= 0 || toID <= 0 {
		http.Error(w, "IDs de VPN no válidos", http.StatusBadRequest)
		return
	}

	conns, _ := s.store.GetConnections()
	var connName string
	for _, c := range conns {
		if c.ID == fromID {
			connName = c.Name
			break
		}
	}

	if err := s.store.ReassignConnectionData(fromID, toID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	var delErr error
	if deleteNM && connName != "" {
		delErr = s.deleteProfile(connName)
	}

	s.renderDashboard(w, nil, delErr)
}

// handleVPNItem maneja operaciones sobre /api/vpns/{id}
func (s *Server) handleVPNItem(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/vpns/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID no válido", http.StatusBadRequest)
		return
	}

	if r.Method == http.MethodDelete {
		deleteNM := r.URL.Query().Get("delete_nm") == "true"
		conns, _ := s.store.GetConnections()
		var connName string
		for _, c := range conns {
			if c.ID == id {
				connName = c.Name
				break
			}
		}

		_ = s.store.DeleteConnection(id)
		var delErr error
		if deleteNM && connName != "" {
			delErr = s.deleteProfile(connName)
		}
		s.renderDashboard(w, nil, delErr)
		return
	}

	http.Error(w, "Método no soportado", http.StatusMethodNotAllowed)
}

func (s *Server) renderDashboardFragment(w http.ResponseWriter, notices map[string]error) {
	s.renderDashboard(w, notices, nil)
}

// renderDashboard pinta el fragmento; detectErr es el fallo al leer las VPN del sistema.
func (s *Server) renderDashboard(w http.ResponseWriter, notices map[string]error, detectErr error) {
	conns, stats, liveErr := s.liveConnections()
	for i := range conns {
		setNotice(&conns[i], notices[conns[i].Name])
	}
	// La marca solo refleja lo leído del sistema: un fallo de escaneo no la cambia.
	readFailed := liveErr != nil
	if liveErr != nil {
		detectErr = liveErr
	}

	data := pageData{
		Stats:       stats,
		Connections: conns,
		ReadFailed:  readFailed,
	}
	if detectErr != nil {
		data.DetectError = detectErr.Error()
	}
	_ = s.templates["dashboard"].ExecuteTemplate(w, "content", data)
}

// renderCard pinta la tarjeta de una VPN y, fuera de banda, el contador.
// Solo cambia esa tarjeta: las demás conservan sus avisos y sus acciones en curso.
func (s *Server) renderCard(w http.ResponseWriter, name string, actionErr error) {
	conns, stats, _ := s.liveConnections()
	for i := range conns {
		if conns[i].Name != name {
			continue
		}
		setNotice(&conns[i], actionErr)
		tmpl := s.templates["vpn_card"]
		data := pageData{Stats: stats, OOB: true}
		_ = tmpl.ExecuteTemplate(w, "vpn_card", &conns[i])
		_ = tmpl.ExecuteTemplate(w, "stat_active", data)
		return
	}
}

// liveConnections lee las VPN guardadas con su estado actual en el sistema.
func (s *Server) liveConnections() ([]models.Connection, *models.Stats, error) {
	conns, _ := s.store.GetConnections()
	stats, _ := s.store.GetStats()
	var liveErr error
	for i := range conns {
		active, err := s.netMgr.IsConnectionActive(conns[i].Name)
		if err != nil {
			liveErr = err
		}
		hasRisk, _ := s.netMgr.HasDefaultGatewayRisk(conns[i].Name)
		conns[i].IsActive = active
		conns[i].HasDefaultGateway = hasRisk
		conns[i].External = network.IsExternal(s.netMgr, conns[i].Name)
		if active {
			stats.ActiveVPNs++
		}
	}
	return conns, stats, liveErr
}

// stateKey resume lo que la pantalla muestra: si falló la lectura, el estado de
// cada tarjeta y el contador de VPN activas. El navegador arma la misma clave con
// las tarjetas y el contador que tiene a la vista (layout.html, seen()).
func stateKey(conns []models.Connection, liveErr error) string {
	parts := []string{strconv.FormatBool(liveErr != nil)}
	active := 0
	for _, c := range conns {
		parts = append(parts, c.StateToken())
		if c.IsActive {
			active++
		}
	}
	parts = append(parts, strconv.Itoa(active))
	return strings.Join(parts, ",")
}

// handleVPNState pide recargar la pantalla solo si el estado ya no es el que se ve.
func (s *Server) handleVPNState(w http.ResponseWriter, r *http.Request) {
	conns, _, liveErr := s.liveConnections()
	if r.URL.Query().Get("seen") != stateKey(conns, liveErr) {
		w.Header().Set("HX-Refresh", "true")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleRoutesSearch responde con filas filtradas para HTMX
func (s *Server) handleRoutesSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	routeFilter := r.URL.Query().Get("route")
	descFilter := r.URL.Query().Get("description")
	if descFilter == "" {
		descFilter = r.URL.Query().Get("desc")
	}
	vpnID, _ := strconv.ParseInt(r.URL.Query().Get("vpn_id"), 10, 64)
	sortBy := r.URL.Query().Get("sort_by")
	sortOrder := r.URL.Query().Get("sort_order")

	routes, _ := s.store.GetRoutesFiltered(vpnID, routeFilter, descFilter, query, sortBy, sortOrder)
	data := pageData{Routes: routes}
	_ = s.templates["route_rows"].ExecuteTemplate(w, "route_rows", data)
}

// handleRoutesCollection maneja POST /api/routes para agregar
func (s *Server) handleRoutesCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		vpnID, _ := strconv.ParseInt(r.FormValue("vpn_id"), 10, 64)
		route := r.FormValue("route")
		desc := r.FormValue("description")

		if vpnID > 0 && route != "" {
			_ = s.store.AddRoute(vpnID, route, desc)
		}

		routes, _ := s.store.GetRoutes(0, "")
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<tbody id="routes-table-body" class="divide-y divide-slate-800/40">`)
		_ = s.templates["route_rows"].ExecuteTemplate(w, "route_rows", pageData{Routes: routes})
		fmt.Fprint(w, `</tbody>`)
	}
}

// handleRouteItem maneja PUT y DELETE sobre /api/routes/{id}
func (s *Server) handleRouteItem(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/routes/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID no válido", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		_ = r.ParseForm()
		vpnID, _ := strconv.ParseInt(r.FormValue("vpn_id"), 10, 64)
		route := r.FormValue("route")
		desc := r.FormValue("description")

		if vpnID > 0 && route != "" {
			_ = s.store.UpdateRoute(id, vpnID, route, desc)
		}

		routes, _ := s.store.GetRoutes(0, "")
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<tbody id="routes-table-body" class="divide-y divide-slate-800/40">`)
		_ = s.templates["route_rows"].ExecuteTemplate(w, "route_rows", pageData{Routes: routes})
		fmt.Fprint(w, `</tbody>`)

	case http.MethodDelete:
		_ = s.store.DeleteRoute(id)
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "Método no soportado", http.StatusMethodNotAllowed)
	}
}

// handleDomainsSearch responde con filas filtradas para HTMX
func (s *Server) handleDomainsSearch(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	domainFilter := r.URL.Query().Get("domain")
	descFilter := r.URL.Query().Get("description")
	if descFilter == "" {
		descFilter = r.URL.Query().Get("desc")
	}
	vpnID, _ := strconv.ParseInt(r.URL.Query().Get("vpn_id"), 10, 64)
	sortBy := r.URL.Query().Get("sort_by")
	sortOrder := r.URL.Query().Get("sort_order")

	domains, _ := s.store.GetDomainsFiltered(vpnID, domainFilter, descFilter, query, sortBy, sortOrder)
	data := pageData{Domains: domains}
	_ = s.templates["domain_rows"].ExecuteTemplate(w, "domain_rows", data)
}

// handleDomainsCollection maneja POST /api/domains
func (s *Server) handleDomainsCollection(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		_ = r.ParseForm()
		vpnID, _ := strconv.ParseInt(r.FormValue("vpn_id"), 10, 64)
		domain := r.FormValue("domain")
		desc := r.FormValue("description")

		if vpnID > 0 && domain != "" {
			_ = s.store.AddDomain(vpnID, domain, desc)
		}

		domains, _ := s.store.GetDomains(0, "")
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<tbody id="domains-table-body" class="divide-y divide-slate-800/40">`)
		_ = s.templates["domain_rows"].ExecuteTemplate(w, "domain_rows", pageData{Domains: domains})
		fmt.Fprint(w, `</tbody>`)
	}
}

// handleDomainItem maneja PUT y DELETE sobre /api/domains/{id}
func (s *Server) handleDomainItem(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/domains/")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "ID no válido", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPut:
		_ = r.ParseForm()
		vpnID, _ := strconv.ParseInt(r.FormValue("vpn_id"), 10, 64)
		domain := r.FormValue("domain")
		desc := r.FormValue("description")

		if vpnID > 0 && domain != "" {
			_ = s.store.UpdateDomain(id, vpnID, domain, desc)
		}

		domains, _ := s.store.GetDomains(0, "")
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<tbody id="domains-table-body" class="divide-y divide-slate-800/40">`)
		_ = s.templates["domain_rows"].ExecuteTemplate(w, "domain_rows", pageData{Domains: domains})
		fmt.Fprint(w, `</tbody>`)

	case http.MethodDelete:
		_ = s.store.DeleteDomain(id)
		w.WriteHeader(http.StatusOK)

	default:
		http.Error(w, "Método no soportado", http.StatusMethodNotAllowed)
	}
}

// handleSearchPage maneja la vista web completa de resultados de búsqueda (/search?q=...)
func (s *Server) handleSearchPage(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	stats, _ := s.store.GetStats()

	results, err := s.store.GlobalSearch(q)
	if err != nil {
		results = &models.SearchResults{Query: q}
	}

	// Actualizar estado en vivo de VPNs encontradas
	for i := range results.Connections {
		active, _ := s.netMgr.IsConnectionActive(results.Connections[i].Name)
		results.Connections[i].IsActive = active
	}

	data := pageData{
		Title:         "Búsqueda Global",
		ActiveTab:     "search",
		Version:       s.version,
		DBPath:        s.cfg.DBPath,
		Stats:         stats,
		SearchResults: results,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.templates["search"].ExecuteTemplate(w, "layout", data)
}

// handleSearchQuick maneja la búsqueda reactiva en vivo para el modal flotante (Ctrl+K)
func (s *Server) handleSearchQuick(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<div class="py-6 text-center text-slate-500 text-xs">Escribe para buscar VPNs, rutas CIDR o dominios registrados...</div>`)
		return
	}

	results, err := s.store.GlobalSearch(q)
	if err != nil {
		results = &models.SearchResults{Query: q}
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = s.templates["search_quick"].ExecuteTemplate(w, "search_quick", pageData{SearchResults: results})
}

// bringUp reúne rutas y dominios de la VPN y la levanta. Devuelve el error real de Up.
func (s *Server) bringUp(c models.Connection) error {
	dbRoutes, _ := s.store.GetRoutes(c.ID, "")
	var routeCIDRs []string
	for _, rt := range dbRoutes {
		routeCIDRs = append(routeCIDRs, rt.Route)
	}

	var targets models.ResolvedTargets
	if c.IsSalida {
		dbDomains, _ := s.store.GetDomains(c.ID, "")
		var doms []string
		for _, d := range dbDomains {
			doms = append(doms, d.Domain)
		}
		targets = network.ResolveDomainsParallel(doms, 3*time.Second, network.IsHostDualStack())
	}
	return s.netMgr.Up(c, routeCIDRs, targets)
}

// setNotice traslada el resultado de una operación a la tarjeta: aviso (WarnError) o error.
func setNotice(c *models.Connection, err error) {
	if err == nil {
		return
	}
	c.Notice = err.Error()
	var w *network.WarnError
	c.NoticeIsError = !errors.As(err, &w)
}
