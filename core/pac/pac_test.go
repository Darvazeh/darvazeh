package pac

import (
	"strings"
	"testing"
)

func TestFile(t *testing.T) {
	got := File(8899)
	if !strings.Contains(got, "return 'PROXY 127.0.0.1:8899; DIRECT';") {
		t.Fatalf("missing proxy line:\n%s", got)
	}
	if !strings.HasPrefix(got, "function FindProxyForURL(url, host) {\n") || !strings.HasSuffix(got, "}\n") {
		t.Fatalf("not a PAC function:\n%s", got)
	}
}
