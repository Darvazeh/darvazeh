// proxyscan tests every public Iranian proxy candidate and writes the
// pre-tested list that apps download first (sources.CheckedURL).
//
//	proxyscan -out DIR [-workers N] [-measure-workers N]
//
// DIR may hold history.json from the previous run; proxyscan updates it and
// writes checked.json, checked.txt, history.json and the Shadowrocket files
// in ios/ (docs/ios.md) there. The "Proxy list"
// workflow runs it every 30 minutes and publishes DIR on the proxy-list branch.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/darvazeh/darvazeh/core/config"
	"github.com/darvazeh/darvazeh/core/pool"
	"github.com/darvazeh/darvazeh/core/scan"
	"github.com/darvazeh/darvazeh/core/sources"
)

func main() {
	out := flag.String("out", "out", "directory for checked.json, checked.txt and history.json")
	workers := flag.Int("workers", 200, "candidates tested at once")
	mworkers := flag.Int("measure-workers", 20, "working servers measured at once")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *out, *workers, *mworkers); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, out string, workers, mworkers int) error {
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp("", "proxyscan")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	d := config.New(tmp)
	p := pool.Load(d)
	pool.Workers = workers
	start := time.Now()
	last := time.Time{}
	total, ok, err := p.UpdateFull(ctx, &sources.Ranges{}, func(done, total int, msg string) {
		if time.Since(last) > 10*time.Second || done == total {
			last = time.Now()
			log.Print(msg)
		}
	})
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	logFile, _ := os.ReadFile(d.LogFile())
	fmt.Print(string(logFile))
	log.Printf("tested %d candidates in %s: %d work from Iran", total, time.Since(start).Round(time.Second), ok)

	results := scan.MeasureAll(ctx, p, mworkers)
	h := scan.History{}
	_ = config.LoadJSON(filepath.Join(out, "history.json"), &h)
	working := make([]string, len(results))
	for i, r := range results {
		working[i] = r.URL
	}
	h.Add(working)
	l := scan.Build(results, h, total, time.Now())

	if err := writeJSON(filepath.Join(out, "checked.json"), l); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(out, "history.json"), h); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(out, "ios"), 0o755); err != nil {
		return err
	}
	domains := config.Defaults().IranDomains
	for name, data := range map[string]string{
		"ios/iran.conf":        scan.ShadowrocketConf(l, domains, false),
		"ios/all.conf":         scan.ShadowrocketConf(l, domains, true),
		"ios/subscription.txt": scan.Subscription(l),
	} {
		if err := os.WriteFile(filepath.Join(out, name), []byte(data), 0o644); err != nil {
			return err
		}
	}
	var txt strings.Builder
	for _, c := range l.Proxies {
		txt.WriteString(c.URL + "\n")
	}
	if err := os.WriteFile(filepath.Join(out, "checked.txt"), []byte(txt.String()), 0o644); err != nil {
		return err
	}
	log.Printf("wrote %d servers in %s", len(l.Proxies), time.Since(start).Round(time.Second))
	for i, c := range l.Proxies {
		if i == 10 {
			break
		}
		log.Printf("%2d. %-28s score %.3f  uptime %.0f%% of %d  latency %.2fs  %5.0f KB/s  %s, %s",
			i+1, c.URL, c.Score, c.Uptime*100, c.Checks, c.Latency, c.SpeedKB, c.City, c.ISP)
	}
	return nil
}

func writeJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o644)
}
