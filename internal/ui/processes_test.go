package ui

import (
	"testing"
	"time"
)

func TestShortDuration(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{42 * time.Second, "42 秒"},
		{2*time.Minute + 7*time.Second, "2 分 07 秒"},
		{3*time.Hour + 4*time.Minute, "3 时 04 分"},
		{-time.Second, "—"},
	}
	for _, tc := range cases {
		if got := shortDuration(tc.in); got != tc.want {
			t.Fatalf("shortDuration(%v)=%q want %q", tc.in, got, tc.want)
		}
	}
}

func TestProcessCount(t *testing.T) {
	if got := processCount(false); got != 1 {
		t.Fatalf("stopped core count=%d", got)
	}
	if got := processCount(true); got != 2 {
		t.Fatalf("running core count=%d", got)
	}
}
