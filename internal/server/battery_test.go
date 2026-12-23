package server

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/ArturParanayba/mirante/internal/model"
)

// The report of an agent goes through JSON to the tablet: only online computers, each battery with its computer.
func TestSnapshotBatteries(t *testing.T) {
	t.Setenv("MIRANTE_STATE", t.TempDir())
	h := NewHub(&Config{Agents: []AgentCfg{{ID: "mac", Name: "Mac"}, {ID: "velho", Name: "Desligado"}}})
	b, _ := json.Marshal(model.Report{Batteries: []model.Battery{{Name: "Fones", Kind: "headset", Level: 70, Low: 20,
		Parts: []model.BatteryPart{{Name: "E", Level: 70}}}}})
	for id, seen := range map[string]time.Time{"mac": time.Now(), "velho": time.Now().Add(-time.Hour)} {
		if err := json.Unmarshal(b, &h.machines[id].rep); err != nil {
			t.Fatal(err)
		}
		h.machines[id].seen = seen
	}
	var out struct{ Batteries []BatteryView }
	if err := json.Unmarshal(h.snapshotJSON(), &out); err != nil {
		t.Fatal(err)
	}
	if len(out.Batteries) != 1 || out.Batteries[0].PC != "Mac" || out.Batteries[0].Machine != "mac" || out.Batteries[0].Level != 70 || len(out.Batteries[0].Parts) != 1 {
		t.Fatalf("baterias erradas no tablet: %+v", out.Batteries)
	}
}
