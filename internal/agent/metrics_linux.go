package agent

import (
	"context"
	"fmt"
	"runtime"
	"strings"

	"github.com/ArturParanayba/mirante/internal/model"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/sensors"
)

func chipInfo() (string, string) {
	chip := ""
	if i, err := cpu.Info(); err == nil && len(i) > 0 {
		chip = strings.Join(strings.Fields(i[0].ModelName), " ")
	}
	return chip, fmt.Sprintf("%d threads", runtime.NumCPU())
}

func memDetail(v *mem.VirtualMemoryStat) (uint64, []model.MemPart, string) {
	used := v.Total - v.Available
	cache := v.Buffers + v.Cached
	parts := []model.MemPart{{Name: "Usada", Bytes: used}, {Name: "Compartilhada", Bytes: v.Shared}, {Name: "Cache", Bytes: cache}, {Name: "Livre", Bytes: v.Free}}
	return used, parts, fmt.Sprintf("%.1f GB livres", float64(v.Available)/(1<<30))
}

func temperature(ctx context.Context) float64 {
	t, _ := sensors.TemperaturesWithContext(ctx)
	best := 0.0
	for _, s := range t {
		k := strings.ToLower(s.SensorKey)
		if (strings.Contains(k, "coretemp") || strings.Contains(k, "k10temp") || strings.Contains(k, "package") || strings.Contains(k, "tctl")) && s.Temperature > best && s.Temperature < 130 {
			best = s.Temperature
		}
	}
	return round1(best)
}

func defaultDisks() []DiskCfg { return []DiskCfg{{Name: "/", Path: "/"}} }
