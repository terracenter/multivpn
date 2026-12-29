# 🌐 MultiVPN

![Licencia](https://img.shields.io/badge/licencia-GPLv3-green)
![Estado](https://img.shields.io/badge/estado-En_Desarrollo-orange)
![Stack](https://img.shields.io/badge/stack-Go_%7C_HTMX_%7C_Alpine.js_%7C_Tailwind-informational)
![Plataformas](https://img.shields.io/badge/plataformas-Linux_%7C_Windows_(WIP)_%7C_BSD_(WIP)-blue)

Gestor inteligente de múltiples conexiones VPN con **WebUI local embebida**, persistencia dual en **SQLite** y **blindaje automático de Default Gateway** (Split Tunneling estricto).

Desarrollado en **Go** como un binario estático único, sin dependencias externas pesadas ni cadenas de Node.js.

---

## 🌟 Características Principales

- **🛡️ Blindaje Automático de Default Gateway:** Al detectar cualquier conexión creada en `NetworkManager`, `nmtui` o perfiles del sistema, desactiva automáticamente el gateway remoto (`ipv4.never-default yes`). Tu tráfico de internet habitual **nunca se interrumpe ni se desvía**.
- **🌐 WebUI Local Amigable (HTMX + Alpine.js):** Ejecuta `./multivpn web` y se abrirá automáticamente tu navegador con un panel visual interactivo:
  - Tarjetas de conexión con estado en tiempo real (🟢 Activa / ⚪ Inactiva).
  - Selector individual y en lote ("Conectar Todas" / "Desconectar Todas").
  - Eliminación y Reasignación asistida de VPNs inactivas con modal interactivo: permite transferir subredes y dominios a otra VPN con desduplicación estricta (`INSERT OR IGNORE`) y opción de purgar el perfil en NetworkManager (`nmcli connection delete`).
- **🔎 Búsqueda Global Dual (Atajo `Ctrl+K`):**
  - Paleta flotante rápida (`Ctrl+K` o `Cmd+K`) con vista previa instantánea de VPNs, rutas CIDR y dominios.
  - Vista completa (`/search?q=...`) con tablas agrupadas y contadores de coincidencias.
- **⚡ Gestor de Rutas e IPs con Filtros Dinámicos:**
  - Barra ergonómica de filtrado por VPN con contadores en vivo y botón para "Deseleccionar Todo".
  - Buscador instantáneo en caliente.
  - Formulario modal para **editar y actualizar** subredes y descripciones al vuelo.
- **🌐 Gestor de Dominios y Resolución Paralela:**
  - Resolución DNS concurrente en Go nativo mediante goroutines (ultrarrápida).
  - Filtro por VPN con contadores y botón para deseleccionar todo.
  - Inyección dinámica de IPs resueltas a NetworkManager para sitios con restricciones geográficas.
- **💾 Persistencia Dual y Ubicación de Datos (Estándar XDG):**
  - Base de datos SQLite activa ubicada en `~/.config/multivpn/vpn_data.db` (en Linux).
  - Si la base de datos no existe al iniciar, se inicializa y siembra automáticamente desde `~/.config/multivpn/vpn_data_dump.sql` si existe (ver `data/vpn_data_dump.example.sql` para el formato).
  - Auto-volcado en caliente a `~/.config/multivpn/vpn_data_dump.sql` como respaldo portable de tus datos (no se versiona).
  - Configuración opcional vía variables de entorno en `~/.config/multivpn/config.env`.
- **🚀 Preparado para Multiplataforma:** Motor desacoplado por interfaz `VPNProvider` (Linux y Windows; BSD en desarrollo).

---

## 📦 Instalación y Descarga

### En Linux (Instalación Rápida Oficial)
Ejecuta en tu terminal para descargar, verificar e instalar la última versión oficial:
```bash
curl -fsSL https://raw.githubusercontent.com/terracenter/multivpn/main/install.sh | bash
```
> El instalador detecta la arquitectura de tu sistema, valida la integridad del ejecutable, resuelve automáticamente cualquier conflicto previo de rutas y lo instala en `~/.local/bin/multivpn` (o en `/usr/local/bin/` si se ejecuta con `sudo`).

---

### En Windows
Descarga `multivpn.exe` directamente desde [GitHub Releases](https://github.com/terracenter/multivpn/releases) y ejecútalo en la terminal o PowerShell.

MultiVPN detecta las VPN del equipo y muestra si están conectadas y si se llevan todo el tráfico de internet (IPv4). Usa el botón de escanear.

- **VPN creadas en Configuración de Windows:** conectar, desconectar, blindar (se navega por la conexión local), agregar dominios e IP y borrar.
- **VPN con programa propio (p. ej. Proton VPN):** solo se ven. Se conectan y configuran desde su programa.

> Estas acciones se probaron con Windows simulado; falta validarlas en equipos reales.

---

### Compilar desde el código fuente (Para Desarrolladores - Go 1.22+)
Si tienes Go instalado y quieres compilarlo localmente:
```bash
git clone https://github.com/terracenter/multivpn.git
cd multivpn

# Compilar el binario local
make build

# Instalar directamente en ~/.local/bin/multivpn
make install
```

> **Nota:** Si tienes `~/.local/bin` en tu `PATH`, podrás ejecutar `multivpn` directamente desde cualquier terminal.

---

## 🚀 Inicio Rápido

Una vez instalado o descargado el binario:

### Ejecutar con WebUI Local (Modo Recomendado)
```bash
multivpn web
# O simplemente:
multivpn
```
El sistema levantará el servidor en `http://127.0.0.1:8765` y abrirá automáticamente tu navegador predeterminado.

### Atajos de Teclado en la WebUI
- **`Ctrl + K`** (o **`Cmd + K`** en macOS): Abre la paleta de búsqueda global instantánea para encontrar VPNs, IPs o dominios.
- **`ESC`**: Cierra el modal activo o la paleta de búsqueda.

### Uso por Línea de Comandos (Headless / SSH)
```bash
# Ver estado de las conexiones
multivpn status

# Conectar una VPN específica
multivpn up MiVPN

# Conectar todas las VPNs
multivpn up --all

# Desconectar todo
multivpn down

# Escanear y blindar conexiones del sistema (Split Tunneling)
multivpn shield
```

---

## 🛡️ Blindaje IPv6 y permisos (sudoers)

Si tu equipo tiene IPv6 y la VPN es solo IPv4, multivpn bloquea las IPv6 de los dominios de salida con `ip -6 route ... type unreachable`, que requiere privilegios. multivpn **nunca pide contraseña**: usa `sudo -n` y, si no hay permiso, levanta la VPN igual y muestra un aviso ámbar en la tarjeta.

Para activar el blindaje, crea una regla con `visudo -f /etc/sudoers.d/multivpn` (ajusta `TU_USUARIO` y la ruta de `ip` con `command -v ip`):

```
TU_USUARIO ALL=(root) NOPASSWD: /usr/bin/ip -6 route *
```

---

## 🛠️ Comandos Makefile Disponibles

| Comando | Descripción |
|---|---|
| `make build` | Compila el CSS Tailwind local y genera el binario `./multivpn` |
| `make install` | Compila y copia el binario a `~/.local/bin/multivpn` |
| `make uninstall` | Elimina el binario de `~/.local/bin/multivpn` |
| `make test` | Ejecuta la suite completa de pruebas unitarias (`go test -v ./...`) |
| `make css` | Recompila `internal/web/static/tailwind.css` usando Tailwind v4 local |
| `make build-windows` | Compilación cruzada para Windows (`multivpn.exe`) |
| `make clean` | Elimina binarios compilados locales |

---

## 📁 Ubicación de Archivos en Linux

- **Base de datos SQLite:** `~/.config/multivpn/vpn_data.db`
- **Archivo de configuración opcional:** `~/.config/multivpn/config.env`
- **Binario instalado por usuario:** `~/.local/bin/multivpn`
- **Volcado SQL de respaldo:** `~/.config/multivpn/vpn_data_dump.sql`
- **Ejemplo de volcado (ficticio):** `<repositorio>/data/vpn_data_dump.example.sql`

---

## 🤝 Contribución y Comunidad

Este proyecto es **100% Software Libre** bajo la licencia **GNU General Public License v3.0 o posterior (GPL-3.0-or-later)**. Ver [`LICENSE`](LICENSE).
Todas las ideas de mejora, sugerencias, adaptaciones para Windows/BSD y reportes de errores son más que bienvenidas. 

Por favor, revisa [`CONTRIBUTING.md`](CONTRIBUTING.md) para saber cómo colaborar.
