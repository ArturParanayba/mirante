package setup

// A tiny JSON tree that keeps the order of object keys, so editing someone's settings file changes only what the
// edit is about (encoding/json sorts map keys, which would rewrite the whole file).

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

type kv struct {
	K string
	V any
}

// obj is an ordered JSON object; arrays are []any; numbers stay json.Number.
type obj []kv

func (o obj) get(k string) (any, bool) {
	for _, e := range o {
		if e.K == k {
			return e.V, true
		}
	}
	return nil, false
}

func (o *obj) set(k string, v any) {
	for i := range *o {
		if (*o)[i].K == k {
			(*o)[i].V = v
			return
		}
	}
	*o = append(*o, kv{k, v})
}

func (o *obj) del(k string) {
	out := (*o)[:0]
	for _, e := range *o {
		if e.K != k {
			out = append(out, e)
		}
	}
	*o = out
}

func parseJSON(b []byte) (any, error) {
	if len(bytes.TrimSpace(b)) == 0 {
		return obj{}, nil
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	v, err := parseValue(d)
	if err != nil {
		return nil, err
	}
	if _, err := d.Token(); err != io.EOF {
		return nil, errors.New("texto sobrando depois do JSON")
	}
	return v, nil
}

func parseValue(d *json.Decoder) (any, error) {
	t, err := d.Token()
	if err != nil {
		return nil, err
	}
	switch x := t.(type) {
	case json.Delim:
		switch x {
		case '{':
			o := obj{}
			for d.More() {
				kt, err := d.Token()
				if err != nil {
					return nil, err
				}
				k, _ := kt.(string)
				v, err := parseValue(d)
				if err != nil {
					return nil, err
				}
				o = append(o, kv{k, v})
			}
			_, err := d.Token()
			return o, err
		case '[':
			a := []any{}
			for d.More() {
				v, err := parseValue(d)
				if err != nil {
					return nil, err
				}
				a = append(a, v)
			}
			_, err := d.Token()
			return a, err
		}
		return nil, errors.New("JSON inválido")
	default:
		return x, nil
	}
}

// writeJSON prints v with the given indent, without HTML escaping, ending with a newline.
func writeJSON(v any, indent string) []byte {
	var b bytes.Buffer
	writeValue(&b, v, indent, 0)
	b.WriteByte('\n')
	return b.Bytes()
}

func scalar(v any) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	_ = e.Encode(v)
	return strings.TrimSuffix(b.String(), "\n")
}

func writeValue(b *bytes.Buffer, v any, ind string, depth int) {
	pad := func(n int) { b.WriteString(strings.Repeat(ind, n)) }
	switch x := v.(type) {
	case obj:
		if len(x) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteString("{\n")
		for i, e := range x {
			pad(depth + 1)
			b.WriteString(scalar(e.K) + ": ")
			writeValue(b, e.V, ind, depth+1)
			if i < len(x)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		pad(depth)
		b.WriteByte('}')
	case []any:
		if len(x) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteString("[\n")
		for i, e := range x {
			pad(depth + 1)
			writeValue(b, e, ind, depth+1)
			if i < len(x)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		pad(depth)
		b.WriteByte(']')
	case json.Number:
		b.WriteString(x.String())
	default:
		b.WriteString(scalar(x))
	}
}

// detectIndent returns the indent of the first indented line ("  " when none).
func detectIndent(b []byte) string {
	for _, l := range strings.Split(string(b), "\n") {
		t := strings.TrimLeft(l, " \t")
		if t != "" && len(t) < len(l) {
			return l[:len(l)-len(t)]
		}
	}
	return "  "
}

// ---------- line diff ----------

type DiffLine struct {
	Op   string `json:"op"` // " " | "+" | "-" | "…"
	Text string `json:"text"`
}

// diff returns the changed lines of a and b with up to 3 lines of context around each change.
func diff(a, b string) []DiffLine {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	n, m := len(x), len(y)
	lcs := make([][]int32, n+1)
	for i := range lcs {
		lcs[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if x[i] == y[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var all []DiffLine
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && x[i] == y[j]:
			all = append(all, DiffLine{" ", x[i]})
			i, j = i+1, j+1
		case j < m && (i == n || lcs[i][j+1] >= lcs[i+1][j]):
			all = append(all, DiffLine{"+", y[j]})
			j++
		default:
			all = append(all, DiffLine{"-", x[i]})
			i++
		}
	}
	keep := make([]bool, len(all))
	for k, l := range all {
		if l.Op != " " {
			for d := max(0, k-3); d <= min(len(all)-1, k+3); d++ {
				keep[d] = true
			}
		}
	}
	var out []DiffLine
	skipped := false
	for k, l := range all {
		if keep[k] {
			out = append(out, l)
			skipped = false
		} else if !skipped {
			out = append(out, DiffLine{"…", ""})
			skipped = true
		}
	}
	return out
}
