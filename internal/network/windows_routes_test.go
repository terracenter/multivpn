// SPDX-License-Identifier: GPL-3.0-or-later

package network

import (
	"reflect"
	"testing"

	"github.com/terracenter/multivpn/internal/models"
)

func TestRoutePrefixesNormalizesDedupesAndRejects(t *testing.T) {
	v4, v6, err := routePrefixes(
		[]string{" 10.0.0.5 ", "192.168.1.7/24", ""},
		models.ResolvedTargets{IPv4: []string{"10.0.0.5"}, IPv6: []string{"2001:db8::1"}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"10.0.0.5/32", "192.168.1.0/24"}; !reflect.DeepEqual(v4, want) {
		t.Errorf("v4 = %v, want %v", v4, want)
	}
	if want := []string{"2001:db8::1/128"}; !reflect.DeepEqual(v6, want) {
		t.Errorf("v6 = %v, want %v", v6, want)
	}
	if _, _, err := routePrefixes([]string{"1.2.3.4'; calc"}, models.ResolvedTargets{}); err == nil {
		t.Error("una ruta inválida debe dar error")
	}
}
