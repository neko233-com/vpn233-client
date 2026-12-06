package geo

import "testing"

func TestLocate(t *testing.T) {
	cases := []struct {
		name string
		key  string
	}{
		{"🇭🇰 香港 01", "HK"},
		{"香港HKT-01", "HK"},
		{"7日本-专线(AnyTLS)", "JP-TYO"},
		{"24新加坡-专线", "SG"},
		{"11美国西集群-全网优化", "US-LAX"},
		{"29美国旧金山-全网优化", "US-SFO"},
		{"39美国华盛顿-全网优化", "US-WAS"},
		{"44美国维加斯-全网优化", "US-LAS"},
		{"17英国-全网优化", "GB-LON"},
		{"13迪拜-全网优化", "AE-DXB"},
		{"26加拿大-全网优化", "CA"},
		{"21智利-全网优化", "CL-SCL"},
		{"JP-Tokyo-01", "JP-TYO"},
		{"Singapore-02", "SG"},
		{"US-West-01", "US-LAX"},
	}
	for _, tc := range cases {
		p, ok := Locate(tc.name)
		if !ok || p.Key != tc.key {
			t.Errorf("Locate(%q) = %q, %v; want %q", tc.name, p.Key, ok, tc.key)
		}
	}
}

func TestLocateRejectsSynthetic(t *testing.T) {
	for _, name := range []string{"DIRECT", "REJECT", "GLOBAL", "广告拦截"} {
		if !IsSynthetic(name) {
			t.Errorf("IsSynthetic(%q) = false", name)
		}
	}
	if p, ok := Locate("DIRECT"); ok {
		t.Errorf("Locate(DIRECT) = %v", p)
	}
}
