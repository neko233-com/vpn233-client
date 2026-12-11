package settings

import "testing"

func TestDefaultEnablesIPv6AndRecommendedDNS(t *testing.T) {
	s := Default()
	if !s.IPv6 || !s.DNS.IPv6 {
		t.Fatalf("IPv6 defaults: ipv6=%v dns.ipv6=%v", s.IPv6, s.DNS.IPv6)
	}
	if len(s.DNS.Nameservers) == 0 || len(s.DNS.Fallback) == 0 || len(s.DNS.DefaultNameservers) == 0 {
		t.Fatalf("DNS defaults missing: %#v", s.DNS)
	}
	if s.DNS.Mode != "fake-ip" {
		t.Fatalf("mode = %q", s.DNS.Mode)
	}
}

func TestNormalizeFillsMissingDNS(t *testing.T) {
	s := Default()
	s.DNS = DNS{}
	s.normalizeDNS()
	if len(s.DNS.Nameservers) == 0 || s.DNS.Mode == "" {
		t.Fatalf("DNS not normalised: %#v", s.DNS)
	}
}
