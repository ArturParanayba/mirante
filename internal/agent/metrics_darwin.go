package agent

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ArturParanayba/mirante/internal/model"
	"github.com/shirou/gopsutil/v4/mem"
	"golang.org/x/sys/unix"
)

func chipInfo() (string, string) {
	chip, _ := unix.Sysctl("machdep.cpu.brand_string")
	chip = strings.TrimPrefix(chip, "Apple ")
	p, _ := unix.SysctlUint32("hw.perflevel0.physicalcpu")
	e, _ := unix.SysctlUint32("hw.perflevel1.physicalcpu")
	n, _ := unix.SysctlUint32("hw.ncpu")
	if p > 0 && e > 0 {
		return chip, fmt.Sprintf("%d núcleos (%dP + %dE)", p+e, p, e)
	}
	return chip, fmt.Sprintf("%d núcleos", n)
}

func memDetail(v *mem.VirtualMemoryStat) (uint64, []model.MemPart, string) {
	comp, _ := unix.SysctlUint64("vm.compressor_bytes_used") // memory held by the compressor
	apps := v.Active
	used := apps + v.Wired + comp
	if used > v.Total {
		used = v.Total
	}
	free := v.Free
	cache := uint64(0)
	if v.Total > used+free {
		cache = v.Total - used - free
	}
	parts := []model.MemPart{{Name: "Apps", Bytes: apps}, {Name: "Wired", Bytes: v.Wired}, {Name: "Comprimida", Bytes: comp},
		{Name: "Cache", Bytes: cache}, {Name: "Livre", Bytes: free}}
	pressure := "normal"
	if l, err := unix.SysctlUint32("kern.memorystatus_vm_pressure_level"); err == nil {
		switch l {
		case 2:
			pressure = "alerta"
		case 4:
			pressure = "crítica"
		}
	}
	return used, parts, pressure
}

func temperature(context.Context) float64 { return 0 } // needs the SMC; left out

// defaultDisks: the internal disk plus every external volume.
func defaultDisks() []DiskCfg {
	out := []DiskCfg{{Name: "Interno", Path: "/System/Volumes/Data"}}
	ents, _ := os.ReadDir("/Volumes")
	for _, e := range ents {
		p := filepath.Join("/Volumes", e.Name())
		if fi, err := os.Lstat(p); err != nil || fi.Mode()&os.ModeSymlink != 0 || e.Name() == "Macintosh HD" {
			continue
		}
		out = append(out, DiskCfg{Name: e.Name(), Path: p})
	}
	return out
}
