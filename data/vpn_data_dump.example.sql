-- Ejemplo FICTICIO de volcado de multivpn. Direcciones de documentacion (RFC 5737) y dominios example.*
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE IF NOT EXISTS vpn_connections (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE NOT NULL,
    type TEXT NOT NULL,
    empresa TEXT,
    is_salida INTEGER DEFAULT 0
);
INSERT INTO vpn_connections VALUES(1,'VPN-Oficina','vpn','ejemplo',0);
INSERT INTO vpn_connections VALUES(2,'VPN-Salida','wireguard','ejemplo',1);
CREATE TABLE IF NOT EXISTS vpn_routes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    vpn_id INTEGER NOT NULL,
    route TEXT NOT NULL,
    description TEXT,
    FOREIGN KEY(vpn_id) REFERENCES vpn_connections(id) ON DELETE CASCADE,
    UNIQUE(vpn_id, route)
);
INSERT INTO vpn_routes VALUES(1,1,'192.0.2.0/24','Red de oficina');
INSERT INTO vpn_routes VALUES(2,1,'198.51.100.0/24','Servidores internos');
INSERT INTO vpn_routes VALUES(3,1,'203.0.113.16/28','Laboratorio');
CREATE TABLE IF NOT EXISTS vpn_domains (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    vpn_id INTEGER NOT NULL,
    domain TEXT NOT NULL,
    description TEXT,
    FOREIGN KEY(vpn_id) REFERENCES vpn_connections(id) ON DELETE CASCADE,
    UNIQUE(vpn_id, domain)
);
INSERT INTO vpn_domains VALUES(1,2,'www.example.com','Sitio de ejemplo');
INSERT INTO vpn_domains VALUES(2,2,'api.example.org','API de ejemplo');
INSERT INTO vpn_domains VALUES(3,2,'docs.example.net','Documentacion de ejemplo');
PRAGMA writable_schema=ON;
CREATE TABLE IF NOT EXISTS sqlite_sequence(name,seq);
DELETE FROM sqlite_sequence;
INSERT INTO sqlite_sequence VALUES('vpn_connections',2);
INSERT INTO sqlite_sequence VALUES('vpn_routes',3);
INSERT INTO sqlite_sequence VALUES('vpn_domains',3);
PRAGMA writable_schema=OFF;
COMMIT;
