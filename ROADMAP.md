# Roadmap — multivpn

## Estado actual

- Estado: activo
- Último hito: versión 1.0.0 publicada (WebUI local, blindaje de gateway, búsqueda global, resolución DNS concurrente)
- Próxima acción: Fase 3, base de datos centralizada (PostgreSQL). Pendientes menores en issues #1 (`Down`) y #2 (release)

## Fase 0 — Base operativa

- [x] Ficha del proyecto en el vault.
- [x] Documentación mínima del repo.
- [x] Validación local mínima documentada (`make test`).
- [x] `.gitignore` protege secretos y artefactos generados.

## Fase 1 — Funcionalidad inicial

- [x] WebUI local con SQLite, rutas y dominios por VPN.
- [x] Blindaje de Default Gateway (split-tunneling estricto) sobre NetworkManager.
- [ ] Soporte de Windows (WIP).
  - [x] Windows: agregar dominios e IP a una VPN, igual que en Linux. (solo VPN nativas; pendiente de prueba en Windows real)
  - [x] Windows: blindaje (split-tunneling): el usuario navega por su conexión local y solo las rutas declaradas van por la VPN. (solo VPN nativas; pendiente de prueba en Windows real)
  - [x] Windows: conectar y desconectar la VPN, donde sea posible. (solo VPN nativas; pendiente de prueba en Windows real)
- [ ] Soporte de BSD (WIP).

## Fase 2 — Publicación y mejoras

- [x] Datos reales fuera del repo (volcado ficticio de ejemplo).
- [x] Licencia GPL-3.0-or-later con encabezados SPDX.
- [ ] Repo limpio y público, release 1.0.0 con `install.sh` funcional.
- [x] Rutas declaradas visibles tras conectar una VPN.
- [x] Estado en vivo de las tarjetas VPN en la UI (levantar y desconectar verificados en `le-fibex`, 2026-12-07).
- [ ] Validación de duplicados entre VPNs y Description como TAG.

## Fase 3 — Base de datos centralizada (PostgreSQL)

Motivo: con SQLite cada equipo tiene sus propios datos (las rutas cargadas en una laptop no existen en otra). Con PostgreSQL centralizado los datos se cargan una sola vez y todos los equipos los ven. SQLite queda solo para quien no tenga base centralizada.

- [ ] Interfaz `Store` extraída de `internal/db/db.go`; SQLite sigue como implementación actual, sin cambios de comportamiento.
- [ ] Implementación PostgreSQL con `pgx/v5/stdlib` (sin CGO; el binario sigue estático). Mismo esquema y mismos `UNIQUE` por VPN. **[D]** `pgx` es dependencia nueva: requiere aprobación de Freddy.
- [ ] Selección por configuración: con `MULTIVPN_DATABASE_URL=postgres://...` (`config.env` con permisos 600 o variable de entorno) se usa PostgreSQL; sin ella, SQLite local como hoy. Credenciales nunca en el repo.
- [ ] Migraciones idempotentes al arrancar.
- [ ] Tests: SQLite en memoria siempre; PostgreSQL contra contenedor solo bajo demanda.
- [ ] Documentar en README y en la ficha del vault.
- [ ] **[D]** Definir cómo llegan los equipos al PostgreSQL (IP directa con `pg_hba.conf` restringido, túnel SSH o VPN).
- [ ] Validación global de duplicados (IP o dominio repetido entre VPNs) sobre la base compartida; un `UNIQUE` global es cambio de esquema y requiere aprobación.

## Firma y publicación segura (pendiente, después de la paridad de Windows)

- [ ] Elegir la firma del ejecutable de Windows (SignPath Foundation, certificado OV, o sin firma de Windows).
- [ ] Clave GPG propia de multivpn (la genera el autor) y firma de `SHA256SUMS`.
- [ ] Releases inmutables en GitHub y verificación de la descarga en `install.sh`.
- [ ] Guía para entornos con controlador de dominio (re-firma con AD CS y regla de editor por GPO/AppLocker).

## Bloqueos

- Sin bloqueos conocidos.
