package server

import (
	"strings"
	"testing"
	"time"
)

const sample = "BEGIN:VCALENDAR\r\nX-WR-TIMEZONE:America/Sao_Paulo\r\n" +
	"BEGIN:VEVENT\r\nUID:daily@x\r\nDTSTART;TZID=America/Sao_Paulo:20261207T101500\r\nDTEND;TZID=America/Sao_Paulo:20261207T110000\r\n" +
	"RRULE:FREQ=WEEKLY;BYDAY=MO,TU,WE,TH,FR\r\nEXDATE;TZID=America/Sao_Paulo:20261210T101500\r\nSUMMARY:Daily do time\r\n" +
	"DESCRIPTION:Entrar: https://meet.google.com/abc-defg-hij\\nPauta\\, bloqueios\r\n" +
	"ATTENDEE;CN=Ana Souza;PARTSTAT=ACCEPTED:mailto:ana@x.com\r\nATTENDEE;PARTSTAT=ACCEPTED:mailto:bruno@x.com\r\n" +
	"BEGIN:VALARM\r\nACTION:DISPLAY\r\nSUMMARY:alarme\r\nEND:VALARM\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:daily@x\r\nRECURRENCE-ID;TZID=America/Sao_Paulo:20261209T101500\r\nDTSTART;TZID=America/Sao_Paulo:20261209T140000\r\n" +
	"DTEND;TZID=America/Sao_Paulo:20261209T143000\r\nSUMMARY:Daily (movida)\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:allday@x\r\nDTSTART;VALUE=DATE:20261209\r\nDTEND;VALUE=DATE:20261210\r\nSUMMARY:Feriado\r\nEND:VEVENT\r\n" +
	"BEGIN:VEVENT\r\nUID:once@x\r\nDTSTART:20261209T180000Z\r\nDURATION:PT45M\r\nSUMMARY:Call com\r\n  cliente\r\nLOCATION:https://us02web.zoom.us/j/123456789?pwd=abc\r\nEND:VEVENT\r\n" +
	"END:VCALENDAR\r\n"

func TestExpand(t *testing.T) {
	evs, tz, err := parseICS(strings.NewReader(sample))
	if err != nil || tz != "America/Sao_Paulo" {
		t.Fatal(err, tz)
	}
	sp, _ := time.LoadLocation("America/Sao_Paulo")
	from := time.Date(2026, 12, 8, 0, 0, 0, 0, sp)
	out := expand(evs, tz, "trabalho", from, from.Add(4*24*time.Hour))
	var got []string
	for _, e := range out {
		got = append(got, time.UnixMilli(e.Start).In(sp).Format("02 15:04")+" "+e.Title)
	}
	want := []string{"08 10:15 Daily do time", "09 14:00 Daily (movida)", "09 15:00 Call com cliente", "11 10:15 Daily do time"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got  %v\nwant %v", got, want)
	}
	d := out[0]
	if d.Link != "https://meet.google.com/abc-defg-hij" || len(d.People) != 2 || d.People[0] != "Ana Souza" || d.People[1] != "bruno" || !strings.Contains(d.Desc, "Pauta, bloqueios") {
		t.Fatalf("detalhes: %+v", d)
	}
	if out[2].Link != "https://us02web.zoom.us/j/123456789?pwd=abc" || out[2].End-out[2].Start != 45*60*1000 {
		t.Fatalf("zoom: %+v", out[2])
	}
}

func TestSummary(t *testing.T) {
	k, c := summary("Bash", []byte(`{"command":"npm test","description":"x"}`))
	if k != "Bash" || c != "npm test" {
		t.Fatal(k, c)
	}
	_, c = summary("", []byte(`{"command":["bash","-lc","terraform plan"]}`))
	if c != "terraform plan" {
		t.Fatal(c)
	}
}
