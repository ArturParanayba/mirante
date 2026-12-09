package agent

import (
	"context"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/net"
)

type metrics struct {
	cfg      *Config
	static   model.Machine
	lastNet  [2]uint64
	lastAt   time.Time
	procs    []model.Proc
	procsAt  time.Time
	disks    []model.Disk
	disksAt  time.Time
}

func newMetrics(cfg *Config) *metrics {
	m := &metrics{cfg: cfg}
	m.static.OS = runtime.GOOS
	m.static.Chip, m.static.Cores = chipInfo()
	if bt, err := host.BootTime(); err == nil {
		m.static.BootAt = int64(bt) * 1000
	}
	_, _ = cpu.Percent(0, false) // first call primes the delta
	return m
}

func (m *metrics) read(ctx context.Context) model.Machine {
	r := m.static
	if p, err := cpu.PercentWithContext(ctx, 0, false); err == nil && len(p) > 0 {
		r.CPU = round1(p[0])
	}
	if l, err := load.AvgWithContext(ctx); err == nil {
		r.Load = [3]float64{round2(l.Load1), round2(l.Load5), round2(l.Load15)}
	}
	if v, err := mem.VirtualMemoryWithContext(ctx); err == nil {
		r.MemTotal = v.Total
		r.MemUsed, r.MemParts, r.Pressure = memDetail(v)
	}
	if s, err := mem.SwapMemoryWithContext(ctx); err == nil {
		r.SwapUsed = s.Used
	}
	r.Temp = temperature(ctx)
	if c, err := net.IOCountersWithContext(ctx, true); err == nil {
		var rx, tx uint64
		for _, n := range c {
			if strings.HasPrefix(n.Name, "lo") {
				continue
			}
			rx, tx = rx+n.BytesRecv, tx+n.BytesSent
		}
		now := time.Now()
		if !m.lastAt.IsZero() && rx >= m.lastNet[0] && tx >= m.lastNet[1] {
			dt := now.Sub(m.lastAt).Seconds()
			r.NetRx, r.NetTx = round1(float64(rx-m.lastNet[0])/dt), round1(float64(tx-m.lastNet[1])/dt)
		}
		m.lastNet, m.lastAt = [2]uint64{rx, tx}, now
	}
	if time.Since(m.disksAt) > 30*time.Second {
		m.disks, m.disksAt = m.readDisks(ctx), time.Now()
	}
	r.Disks = m.disks
	if time.Since(m.procsAt) > 10*time.Second {
		m.procs, m.procsAt = topProcs(ctx), time.Now()
	}
	r.Procs = m.procs
	return r
}

func (m *metrics) readDisks(ctx context.Context) []model.Disk {
	list := m.cfg.Disks
	if len(list) == 0 {
		list = defaultDisks()
	}
	var out []model.Disk
	for _, d := range list {
		u, err := disk.UsageWithContext(ctx, d.Path)
		if err != nil || u.Total == 0 {
			continue
		}
		out = append(out, model.Disk{Name: d.Name, Total: u.Total, Used: u.Total - u.Free})
	}
	return out
}

// topProcs uses ps: one short process every 10 seconds costs less than reading every process ourselves.
func topProcs(ctx context.Context) []model.Proc {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := []string{"-Ao", "pcpu=,rss=,comm="}
	out, err := exec.CommandContext(ctx, "ps", args...).Output()
	if err != nil {
		return nil
	}
	agg := map[string]*model.Proc{}
	for _, l := range strings.Split(string(out), "\n") {
		f := strings.Fields(l)
		if len(f) < 3 {
			continue
		}
		c, _ := strconv.ParseFloat(strings.ReplaceAll(f[0], ",", "."), 64)
		rss, _ := strconv.ParseUint(f[1], 10, 64)
		name := filepath.Base(strings.Join(f[2:], " "))
		if i := strings.Index(name, " Helper"); i > 0 {
			name = name[:i]
		}
		p := agg[name]
		if p == nil {
			p = &model.Proc{Name: name}
			agg[name] = p
		}
		p.CPU += c
		p.Mem += rss * 1024
	}
	list := make([]model.Proc, 0, len(agg))
	for _, p := range agg {
		p.CPU = round1(p.CPU)
		list = append(list, *p)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].CPU > list[j].CPU || list[i].CPU == list[j].CPU && list[i].Mem > list[j].Mem })
	if len(list) > 8 {
		list = list[:8]
	}
	return list
}

func round1(v float64) float64 { return float64(int64(v*10+0.5)) / 10 }
func round2(v float64) float64 { return float64(int64(v*100+0.5)) / 100 }
