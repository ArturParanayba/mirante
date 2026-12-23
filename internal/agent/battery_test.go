package agent

import (
	"context"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/ArturParanayba/mirante/internal/model"
)

func accessory(kv ...string) string {
	b := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
`
	for i := 0; i < len(kv); i += 2 {
		b += "\t<key>" + kv[i] + "</key>\n\t" + kv[i+1] + "\n"
	}
	return b + "</dict>\n</plist>\n"
}

func str(s string) string { return "<string>" + s + "</string>" }
func num(s string) string { return "<integer>" + s + "</integer>" }

func TestPmsetBatteries(t *testing.T) {
	out := accessory("Accessory Category", str("Mouse"), "Accessory Identifier", str("segredo-1"), "Current Capacity", num("95"),
		"Low Warn Level", num("20"), "Max Capacity", num("100"), "Name", str("Mouse &amp; Cia")) +
		accessory("Accessory Category", str("Headset"), "Current Capacity", num("100"), "Is Charged", "<true/>", "Is Charging", num("0"),
			"Is Present", "<true/>", "Name", str("Fone"), "Part Identifier", str("Single")) +
		accessory("Accessory Category", str("Keyboard"), "Current Capacity", num("40"), "Is Charging", "<true/>", "Name", str("Teclado"),
			"Extra", "<dict><key>Name</key><string>não sou eu</string></dict>") +
		accessory("Accessory Category", str("Headphone"), "Current Capacity", num("30"), "Group Identifier", str("g"), "Name", str("Fones Case"), "Part Identifier", str("Case"), "Is Charging", "<true/>") +
		accessory("Accessory Category", str("Headphone"), "Current Capacity", num("80"), "Group Identifier", str("g"), "Name", str("Fones"), "Part Identifier", str("Right")) +
		accessory("Accessory Category", str("Headphone"), "Current Capacity", num("70"), "Group Identifier", str("g"), "Name", str("Fones"), "Part Identifier", str("Left")) +
		accessory("Name", str("Sem carga"))
	want := []model.Battery{
		{Name: "Mouse & Cia", Kind: "mouse", Level: 95, Low: 20},
		{Name: "Fone", Kind: "headset", Level: 100},
		{Name: "Teclado", Kind: "keyboard", Level: 40, Charging: true},
		{Name: "Fones", Kind: "headset", Level: 70, Parts: []model.BatteryPart{{Name: "E", Level: 70}, {Name: "D", Level: 80}, {Name: "estojo", Level: 30, Charging: true}}},
	}
	if got := pmsetBatteries([]byte(out)); !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
	if got := pmsetBatteries([]byte("Now drawing from 'AC Power'\n")); got != nil {
		t.Fatalf("texto não é plist: %+v", got)
	}
}

func TestPmsetText(t *testing.T) {
	got := pmsetText("Now drawing from 'AC Power'\n -Mouse (B) (id=55)\t95%; \n -Fone (id=41)\t100%; charged present: true\n -Teclado (id=7)\t9%; charging; 0:10 remaining\n")
	want := []model.Battery{{Name: "Mouse (B)", Kind: "other", Level: 95}, {Name: "Fone", Kind: "other", Level: 100}, {Name: "Teclado", Kind: "other", Level: 9, Charging: true}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
}

func TestProfilerAndJoin(t *testing.T) {
	extra := profilerBatteries([]byte(`{"SPBluetoothDataType":[{"device_connected":[
		{"Fones":{"device_address":"00:00:00:00:00:00","device_batteryLevelCase":"45%","device_batteryLevelLeft":"82%","device_batteryLevelRight":"79%","device_minorType":"Headphones"}},
		{"Teclado":{"device_minorType":"Keyboard"}},
		{"Caixa":{"device_batteryLevelMain":"60 %","device_minorType":"Speaker"}}],
		"device_not_connected":[{"Controle":{"device_batteryLevelMain":"10%"}}]}]}`))
	got := joinBatteries([]model.Battery{{Name: "Fones", Kind: "other", Level: 80, Low: 20}, {Name: "Teclado", Kind: "keyboard", Level: 60}}, extra)
	want := []model.Battery{
		{Name: "Fones", Kind: "headset", Level: 79, Low: 20, Parts: []model.BatteryPart{{Name: "E", Level: 82}, {Name: "D", Level: 79}, {Name: "estojo", Level: 45}}},
		{Name: "Teclado", Kind: "keyboard", Level: 60},
		{Name: "Caixa", Kind: "speaker", Level: 60},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
	if profilerBatteries([]byte("lixo")) != nil {
		t.Fatal("lixo deveria dar vazio")
	}
}

func TestParseUpower(t *testing.T) {
	sec := func(path, supply, kind, rest string) string {
		return "Device: /org/freedesktop/UPower/devices/" + path + "\n  native-path:          x\n" + rest + "  power supply:         " + supply +
			"\n  updated:              Wed Dec 23 16:34:14 2026 (85 seconds ago)\n  " + kind + "\n    present:             yes\n"
	}
	out := sec("battery_BAT0", "yes", "battery", "  model:                Notebook\n") + "    state:               fully-charged\n    percentage:          100%\n\n" +
		sec("mouse_hidpp_battery_0", "no", "mouse", "  model:                Mouse sem fio\n  serial:               segredo\n") + "    state:               discharging\n    percentage:          55% (should be ignored)\n\n" +
		sec("headset_dev", "no", "gaming-input", "") + "    state:               charging\n    percentage:          7%\n\n" +
		sec("DisplayDevice", "no", "battery", "") + "    percentage:          100%\n\n" +
		"Daemon:\n  daemon-version:  0.99.17\n  on-battery:      no\n"
	want := []model.Battery{{Name: "Mouse sem fio", Kind: "mouse", Level: 55}, {Name: "gaming-input", Kind: "gamepad", Level: 7, Charging: true}}
	if got := parseUpower(out); !reflect.DeepEqual(got, want) {
		t.Fatalf("\n got %+v\nwant %+v", got, want)
	}
}

// MIRANTE_BAT_LIVE=1 reads this computer's own peripherals (only how many and which kinds are printed).
func TestBatteriesLive(t *testing.T) {
	if os.Getenv("MIRANTE_BAT_LIVE") == "" {
		t.Skip("defina MIRANTE_BAT_LIVE=1")
	}
	l, err := (&macBatteries{}).read(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	kinds := []string{}
	for _, b := range l {
		kinds = append(kinds, b.Kind)
	}
	t.Logf("%d periféricos: %s", len(l), strings.Join(kinds, ", "))
}
