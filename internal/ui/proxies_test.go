package ui

import (
	"reflect"
	"testing"
)

func TestSortNodeNamesByDelayPutsUntestedLast(t *testing.T) {
	names := []string{"jp8日本-专线", "us12美国-黄金", "hk1香港-专线"}
	delays := map[string]int{"jp8日本-专线": 120, "hk1香港-专线": 40}
	sortNodeNames(names, "延迟", delays)
	want := []string{"hk1香港-专线", "jp8日本-专线", "us12美国-黄金"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("delay order = %v, want %v", names, want)
	}
}

func TestSortNodeNamesByNameIsCaseInsensitive(t *testing.T) {
	names := []string{"Zeta", "alpha", "Beta"}
	sortNodeNames(names, "名称", nil)
	want := []string{"alpha", "Beta", "Zeta"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("name order = %v, want %v", names, want)
	}
}

func TestSortNodeNamesByRegionGroupsCountries(t *testing.T) {
	names := []string{"us12美国-黄金", "hk1香港-专线", "us11美国西雅图", "jp8日本-专线"}
	sortNodeNames(names, "地区", nil)
	// Same country must stay adjacent; unknown names sink to the end.
	pos := map[string]int{}
	for i, n := range names {
		pos[n] = i
	}
	if !(pos["hk1香港-专线"] < pos["jp8日本-专线"] &&
		pos["jp8日本-专线"] < pos["us11美国西雅图"] &&
		pos["us11美国西雅图"] < pos["us12美国-黄金"]) {
		t.Fatalf("region order = %v", names)
	}
}

func TestSortNodeNamesDefaultKeepsOrder(t *testing.T) {
	names := []string{"c", "a", "b"}
	sortNodeNames(names, "默认", nil)
	want := []string{"c", "a", "b"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("default order = %v, want %v", names, want)
	}
}
