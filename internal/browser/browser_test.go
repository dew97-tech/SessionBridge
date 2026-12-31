package browser

import "testing"

func TestOpenRefusesOtherAddresses(t *testing.T) {
	for _, bad := range []string{"", "file:///etc/passwd", "javascript:alert(1)", "calc.exe", "https://", "-flag"} {
		if err := Open(bad); err == nil {
			t.Errorf("opened %q", bad)
		}
	}
}
