package pool

import (
	"testing"

	"github.com/darvazeh/darvazeh/core/checker"
	"github.com/darvazeh/darvazeh/core/config"
)

func TestRecordRankSaveLoad(t *testing.T) {
	d := config.New(t.TempDir())
	p := Load(d)
	p.Record("socks5://1.1.1.1:1", &checker.Info{ExitIP: "1.1.1.1", Latency: 0.9}, "a")
	p.Record("socks5://2.2.2.2:1", &checker.Info{ExitIP: "2.2.2.2", Latency: 0.3, City: "Tehran"}, "b")
	p.Record("socks5://3.3.3.3:1", &checker.Info{Latency: 0.1}, "c")
	p.Record("socks5://3.3.3.3:1", nil, "")
	p.Record("socks5://4.4.4.4:1", nil, "") // unknown and failing: ignored
	r := p.Ranked()
	if len(r) != 2 || r[0].URL != "socks5://2.2.2.2:1" || r[1].URL != "socks5://1.1.1.1:1" {
		t.Fatalf("ranked %+v", r)
	}
	if err := p.Save(); err != nil {
		t.Fatal(err)
	}
	q := Load(d)
	if e, ok := q.Get("socks5://3.3.3.3:1"); !ok || e.Fails != 1 || e.Source != "c" {
		t.Fatalf("reloaded %+v", e)
	}
	if q.Ranked()[0].City != "Tehran" {
		t.Fatal("city lost")
	}
	if q.Updated() || q.AgeHours() < 1e8 {
		t.Fatal("never updated")
	}
}

func TestPrune(t *testing.T) {
	p := Load(config.New(t.TempDir()))
	p.Record("socks5://1.1.1.1:1", &checker.Info{Latency: 1}, "")
	p.entries["socks5://1.1.1.1:1"].LastOK = 1
	for i := 0; i < 3; i++ {
		p.Record("socks5://1.1.1.1:1", nil, "")
	}
	p.Prune()
	if len(p.URLs()) != 0 {
		t.Fatal("not pruned")
	}
}
