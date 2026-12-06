package profile

import "testing"

func TestParseUserinfo(t *testing.T) {
	u := parseUserinfo("upload=1024; download=2048; total=1048576; expire=1790000000")
	if u.Upload != 1024 || u.Download != 2048 || u.Total != 1048576 || u.Expire != 1790000000 {
		t.Fatalf("unexpected usage: %+v", u)
	}
	if got := (Profile{Upload: u.Upload, Download: u.Download}).Used(); got != 3072 {
		t.Fatalf("Used() = %d", got)
	}
	if u := parseUserinfo(""); u != (Usage{}) {
		t.Fatalf("empty header = %+v", u)
	}
}
