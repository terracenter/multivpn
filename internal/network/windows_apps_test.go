// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Freddy Taborda

package network

import "testing"

func TestParseWindowsSnapshotInstalledApp(t *testing.T) {
	cases := []struct {
		name, raw       string
		active, gateway bool
	}{
		{"disconnected", `{"adapters":[],"routes":[],"native":[],"apps":["Proton VPN 5.1.10","Proton Drive"]}`, false, false},
		{"connected", `{"adapters":[{"Name":"ProTUN","Description":"Proton VPN Windows Tunnel","Status":"Up"}],"routes":[{"Alias":"ProTUN","Prefix":"0.0.0.0/0"}],"native":[],"apps":["Proton VPN 5.1.10"]}`, true, true},
	}
	for _, c := range cases {
		conns, err := parseWindowsSnapshot([]byte(c.raw))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(conns) != 1 || conns[0].Name != "Proton VPN" || conns[0].IsActive != c.active || conns[0].HasDefaultGateway != c.gateway {
			t.Errorf("%s: got %+v", c.name, conns)
		}
	}
}
