package main

import "testing"

func TestCompareVersion(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{{"v1.0.1", "1.0.0", 1}, {"v1.0.0", "1.0.0", 0}, {"0.9.9", "1.0.0", -1}, {"v1.2", "1.1.99", 1}} {
		if got := compareVersion(tc.a, tc.b); got != tc.want {
			t.Errorf("compareVersion(%q,%q)=%d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
