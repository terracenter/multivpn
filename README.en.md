# 🌐 MultiVPN

![License](https://img.shields.io/badge/license-GPLv3-green)
![Status](https://img.shields.io/badge/status-Active_Development-orange)
![Stack](https://img.shields.io/badge/stack-Go_%7C_HTMX_%7C_Alpine.js_%7C_Tailwind-informational)
![Platforms](https://img.shields.io/badge/platforms-Linux_%7C_Windows_(WIP)_%7C_BSD_(WIP)-blue)

Intelligent VPN connection manager with **embedded local WebUI**, dual persistence with **SQLite**, and **automatic Default Gateway shielding** (Strict Split Tunneling).

Built with **Go** as a standalone single static binary without heavy external dependencies or Node.js toolchains.

---

## 📦 Installation & Download

### On Linux (Official Quick Install)
Run the following in your terminal to download, verify, and install the latest release:
```bash
curl -fsSL https://raw.githubusercontent.com/terracenter/multivpn/main/install.sh | bash
```
> The installer detects your system architecture, verifies binary integrity, resolves any previous path collisions, and installs cleanly to `~/.local/bin/multivpn` (or `/usr/local/bin/` if run with `sudo`).

---

### On Windows
Download `multivpn.exe` directly from [GitHub Releases](https://github.com/terracenter/multivpn/releases) and run it via Terminal or PowerShell.

---

### Build from source (For Developers - Go 1.22+)
```bash
git clone https://github.com/terracenter/multivpn.git
cd multivpn
make build
```

---

## 🚀 Quick Start

Once you have the `multivpn` binary:

```bash
./multivpn web
# Or simply:
./multivpn
```

The system will start on `http://127.0.0.1:8765` and automatically launch your default web browser.

---

## 🛡️ IPv6 shield and permissions (sudoers)

If your host has IPv6 and the VPN is IPv4-only, multivpn blocks the IPv6 addresses of the exit domains with `ip -6 route ... type unreachable`, which needs privileges. multivpn **never prompts for a password**: it uses `sudo -n` and, without permission, still brings the VPN up and shows an amber warning on the card.

To enable the shield, create a rule with `visudo -f /etc/sudoers.d/multivpn` (replace `YOUR_USER` and check the `ip` path with `command -v ip`):

```
YOUR_USER ALL=(root) NOPASSWD: /usr/bin/ip -6 route *
```

---

## 🤝 Contributing

This project is **100% Free Software** under the **GNU General Public License v3.0 or later (GPL-3.0-or-later)**. See [`LICENSE`](LICENSE).
Contributions, bug reports, and enhancements are welcome! See [`CONTRIBUTING.md`](CONTRIBUTING.md).
