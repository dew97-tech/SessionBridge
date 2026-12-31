package pathmap

import "testing"

func TestURIWithoutAPath(t *testing.T) {
	for _, u := range []string{"file://", "file://server"} {
		for _, target := range []string{"windows", "linux"} {
			got, ok := URI(u, target, Map{}.For(target))
			if !ok || got != u {
				t.Errorf("%s for %s: got %q, %v", u, target, got, ok)
			}
		}
	}
	m := Map{{Windows: `\\nas\work`, Linux: "/mnt/work"}, {Windows: `C:\w`, Linux: "/w"}}
	for in, want := range map[string]string{"file:///mnt/work/a%20b": "file://nas/work/a%20b", "file:///w/a": "file:///c%3A/w/a"} {
		if got, ok := URI(in, "windows", m.For("windows")); !ok || got != want {
			t.Errorf("%s: got %q, %v, want %q", in, got, ok, want)
		}
	}
}
