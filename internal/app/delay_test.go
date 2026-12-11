package app

import (
	"reflect"
	"testing"

	"github.com/neko233-com/vpn233-client/internal/core"
)

func TestIsNodeTargetSkipsBuiltins(t *testing.T) {
	for _, name := range []string{"DIRECT", "reject", "REJECT-DROP", "PASS", "COMPATIBLE"} {
		if isNodeTarget(name) {
			t.Fatalf("isNodeTarget(%q) = true, want false", name)
		}
	}
	for _, name := range []string{"hk1", "🇭🇰1香港-专线(AnyTLS)", "GLOBAL"} {
		if !isNodeTarget(name) {
			t.Fatalf("isNodeTarget(%q) = false, want true", name)
		}
	}
}

func TestUniqueNodeNamesDedupesInOrder(t *testing.T) {
	groups := []core.Proxy{
		{Name: "G", All: []string{"A", "DIRECT", "B", "A"}},
		{Name: "H", All: []string{"B", "REJECT", "C"}},
	}
	got := uniqueNodeNames(groups)
	want := []string{"A", "B", "C"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("uniqueNodeNames = %v, want %v", got, want)
	}
}
