# Roadmap — multivpn

## Estado actual

- Estado: activo
- Último hito: versión 1.0.0 publicada (WebUI local, blindaje de gateway, búsqueda global, resolución DNS concurrente)
- Próxima acción: definir el alcance del soporte de Windows y BSD, hoy marcado como en desarrollo (WIP)

## Fase 0 — Base operativa

- [x] Ficha del proyecto en el vault.
- [x] Documentación mínima del repo.
- [x] Validación local mínima documentada (`make test`).
- [x] `.gitignore` protege secretos y artefactos generados.

## Fase 1 — Funcionalidad inicial

- [x] WebUI local con SQLite, rutas y dominios por VPN.
- [x] Blindaje de Default Gateway (split-tunneling estricto) sobre NetworkManager.
- [ ] Soporte de Windows (WIP).
- [ ] Soporte de BSD (WIP).

## Fase 2 — Publicación y mejoras

- [x] Datos reales fuera del repo (volcado ficticio de ejemplo).
- [x] Licencia GPL-3.0-or-later con encabezados SPDX.
- [ ] Repo limpio y público, release 1.0.0 con `install.sh` funcional.
- [ ] Rutas declaradas visibles tras conectar una VPN.
- [ ] Estado en vivo de las tarjetas VPN en la UI.
- [ ] Validación de duplicados entre VPNs y Description como TAG.
- [ ] Base de datos centralizada (PostgreSQL) o local (SQLite) a elección.

## Bloqueos

- Sin bloqueos conocidos.
