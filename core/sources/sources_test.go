package sources

import (
	"reflect"
	"testing"

	"github.com/darvazeh/darvazeh/core/config"
)

func TestParseLines(t *testing.T) {
	text := "# comment\n1.2.3.4:8080\nsocks5://5.6.7.8:1080\nbad line\n999.1.1.1:80\n9.9.9.9:70000\n"
	got := Parse(Source{Kind: "lines", Scheme: "socks4"}, text)
	want := []string{"socks4://1.2.3.4:8080", "socks5://5.6.7.8:1080"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestParseProxifly(t *testing.T) {
	text := `[{"proxy":"http://1.2.3.4:80"},{"proxy":"5.6.7.8:1080"},{"proxy":"socks5://9.9.9.9:1"}]`
	got := Parse(Source{Kind: "proxifly_json"}, text)
	want := []string{"http://1.2.3.4:80", "socks5://9.9.9.9:1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestRanges(t *testing.T) {
	var r Ranges
	r.Load("2.144.0.0/14\n5.22.0.0/17\nnot a cidr\n")
	cases := map[string]bool{"2.144.0.1": true, "2.147.255.255": true, "2.148.0.0": false,
		"5.22.127.1": true, "8.8.8.8": false, "::1": false, "x": false}
	for ip, want := range cases {
		if r.Contains(ip) != want {
			t.Errorf("%s: want %v", ip, want)
		}
	}
	if r.Len() != 2 {
		t.Fatalf("len %d", r.Len())
	}
}

func TestCustom(t *testing.T) {
	d := config.New(t.TempDir())
	if got := ReadCustom(d); len(got) != 0 {
		t.Fatal(got)
	}
	if AddCustom(d, "nonsense") != "" {
		t.Fatal("accepted nonsense")
	}
	if u := AddCustom(d, "socks5://1.2.3.4:1080"); u != "socks5://1.2.3.4:1080" {
		t.Fatal(u)
	}
	AddCustom(d, "socks5://1.2.3.4:1080")
	if got := ReadCustom(d); !reflect.DeepEqual(got, []string{"socks5://1.2.3.4:1080"}) {
		t.Fatal(got)
	}
	if HostOf("socks5://1.2.3.4:1080") != "1.2.3.4" {
		t.Fatal("HostOf")
	}
}
