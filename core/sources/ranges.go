package sources

import (
	"context"
	"encoding/binary"
	"net"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/darvazeh/darvazeh/core/config"
)

// RangesURL lists Iranian IPv4 blocks, one CIDR per line.
const RangesURL = "https://www.ipdeny.com/ipblocks/data/countries/ir.zone"

const rangesMaxAge = 7 * 24 * time.Hour

// Ranges answers "is this IPv4 address in Iran?".
type Ranges struct {
	mu     sync.RWMutex
	starts []uint32
	ends   []uint32
}

// Refresh downloads the blocks if the saved copy is older than a week, then loads them.
func (r *Ranges) Refresh(ctx context.Context, d *config.Dir) {
	st, err := os.Stat(d.IRRanges())
	if err != nil || time.Since(st.ModTime()) > rangesMaxAge {
		text, ferr := Fetch(ctx, RangesURL)
		if ferr == nil && strings.Count(text, "/") > 100 && d.Ensure() == nil {
			_ = os.WriteFile(d.IRRanges(), []byte(text), 0o644)
		} else if ferr != nil {
			d.Log("could not refresh Iranian IP ranges: " + ferr.Error())
		}
	}
	b, _ := os.ReadFile(d.IRRanges())
	r.Load(string(b))
}

// Load parses CIDR blocks, one per line.
func (r *Ranges) Load(text string) {
	type pair struct{ a, b uint32 }
	var ps []pair
	for _, line := range strings.Split(text, "\n") {
		_, n, err := net.ParseCIDR(strings.TrimSpace(line))
		if err != nil || n.IP.To4() == nil {
			continue
		}
		a := binary.BigEndian.Uint32(n.IP.To4())
		ones, _ := n.Mask.Size()
		ps = append(ps, pair{a, a | (^uint32(0) >> ones)})
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].a < ps[j].a })
	starts, ends := make([]uint32, len(ps)), make([]uint32, len(ps))
	for i, p := range ps {
		starts[i], ends[i] = p.a, p.b
	}
	r.mu.Lock()
	r.starts, r.ends = starts, ends
	r.mu.Unlock()
}

// Len is the number of blocks loaded.
func (r *Ranges) Len() int { r.mu.RLock(); defer r.mu.RUnlock(); return len(r.starts) }

// Contains reports whether ip is an IPv4 address inside a block.
func (r *Ranges) Contains(ip string) bool {
	a := net.ParseIP(ip)
	if a == nil || a.To4() == nil {
		return false
	}
	v := binary.BigEndian.Uint32(a.To4())
	r.mu.RLock()
	defer r.mu.RUnlock()
	i := sort.Search(len(r.starts), func(i int) bool { return r.starts[i] > v }) - 1
	return i >= 0 && v <= r.ends[i]
}
