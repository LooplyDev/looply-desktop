package updater

import "testing"

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"0.2.2", "0.2.2", 0},
		{"v0.2.3", "0.2.2", 1},
		{"0.2.2", "v0.2.10", -1},
		{"1.0", "0.9.9", 1},
		{"0.2.2-beta", "0.2.2", 0},
		{"0.2.2", "v0.2.2", 0},
	}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
