package app

import "testing"

func TestReservedPortSkipsOtherClientsDefaults(t *testing.T) {
	for _, p := range []int{7890, 7891, 7897, 9090, 9097, 5335, 5353} {
		if !reservedPort(p) {
			t.Fatalf("port %d must be reserved", p)
		}
	}
	for _, p := range []int{7770, 7771, 7788} {
		if reservedPort(p) {
			t.Fatalf("port %d must not be reserved", p)
		}
	}
}
