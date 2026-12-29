package network

import (
	"errors"
	"reflect"
	"testing"

	"github.com/terracenter/multivpn/internal/models"
)

func TestWindowsUpDownUsesRasdialOnlyForNativeVPN(t *testing.T) {
	var calls [][]string
	var fail error
	m := &WindowsManager{
		query: func() ([]byte, error) {
			return []byte(`{"adapters":[],"routes":[],"native":[{"Name":"Oficina","Status":"Disconnected","SplitTunneling":false}],"apps":["Proton VPN 5.1.10"]}`), nil
		},
		ps: func(string, ...string) ([]byte, error) { return nil, nil },
		dial: func(args ...string) ([]byte, error) {
			calls = append(calls, args)
			return []byte("salida"), fail
		},
	}

	if err := m.Up(models.Connection{Name: "Oficina"}, nil, models.ResolvedTargets{}); err != nil {
		t.Fatal(err)
	}
	if err := m.Down("Oficina"); err != nil {
		t.Fatal(err)
	}
	if err := m.Up(models.Connection{Name: "Proton VPN"}, nil, models.ResolvedTargets{}); err == nil {
		t.Fatal("una VPN de aplicación no debe usar rasdial")
	}
	want := [][]string{{"Oficina"}, {"Oficina", "/disconnect"}}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("llamadas = %v, quiero %v", calls, want)
	}
	fail = errors.New("exit status 691")
	if err := m.Down("Oficina"); !errors.Is(err, fail) {
		t.Fatalf("error = %v", err)
	}
}
