# Changelog

Todas las notas importantes de este proyecto se documentan aquí.

El formato sigue Keep a Changelog y versionado SemVer cuando aplique.

## [Unreleased]

### Added

- Windows: detección de VPN por adaptador de red y VPN nativas, estado de conexión y aviso de tráfico completo por la VPN.
- Windows: las VPN de aplicación instaladas (p. ej. Proton VPN) aparecen aunque estén desconectadas.
- Windows: conectar y desconectar las VPN creadas en Configuración de Windows (`rasdial`); las VPN de aplicación se controlan desde su programa.
- Windows: blindaje (split-tunneling) de las VPN creadas en Configuración de Windows, para navegar por la conexión local.
- Windows: rutas e IPs de los dominios en las VPN creadas en Windows; al conectar se blinda la conexión.
- Windows: borrar desde MultiVPN las VPN creadas en Configuración de Windows.
- Windows: botones de conectar, desconectar, blindar y borrar en las VPN creadas en Windows; las VPN de aplicación siguen en solo lectura.
- Encabezados SPDX `GPL-3.0-or-later` en todo el código Go.
- `data/vpn_data_dump.example.sql` con datos ficticios como formato de ejemplo del volcado.

### Changed

- El volcado SQL real vive en `~/.config/multivpn/vpn_data_dump.sql` y ya no se versiona; una instalación nueva arranca sin datos.
- Licencia declarada como GPL-3.0-or-later.

- Regla única de repo y vault: se completan `ROADMAP.md` y el `.gitignore` (4 entradas para los archivos locales de agentes); la ficha, las guías y las bitácoras viven en el vault.

### Fixed

- La WebUI ya no se cuelga al levantar una VPN: el blindaje IPv6 usa `sudo -n` (nunca pide contraseña) y no retiene el mutex mientras ejecuta comandos.
- La tarjeta muestra el error de `Up`/`Down` (rojo) o el aviso de blindaje IPv6 no aplicado (ámbar), también en «Conectar/Desconectar todas».

### Security
