package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Layout is how the tablet arranges its pages. It only describes what is shown where: nothing in it runs anything.
type Layout struct {
	Version int    `json:"version"`
	Pages   []Page `json:"pages"`
}

// Page is a swipeable screen: columns of widgets, the deck or the task board.
type Page struct {
	ID   string   `json:"id"`
	Name string   `json:"name"`
	Kind string   `json:"kind"` // cols, deck, tarefas
	Cols []Column `json:"cols,omitempty"`
}

// Column stacks widgets; W is its width relative to the other columns.
type Column struct {
	W     float64  `json:"w"`
	Items []Widget `json:"items"`
}

type Widget struct {
	ID   string            `json:"id"`
	Type string            `json:"type"`
	Size string            `json:"size"` // s, m, l
	Cfg  map[string]string `json:"cfg,omitempty"`
}

// WidgetType is an entry of the catalog. Once means it can appear a single time in the whole layout.
type WidgetType struct {
	Type    string   `json:"type"`
	Name    string   `json:"name"`
	Desc    string   `json:"desc"`
	Sizes   []string `json:"sizes"`
	Default string   `json:"default"`
	Once    bool     `json:"once"`
	Fixed   bool     `json:"fixed,omitempty"` // cannot be removed
	Fields  []Field  `json:"fields,omitempty"`
}

// Field is a setting of a widget, edited as a short text.
type Field struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Placeholder string `json:"placeholder,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

var reposField = Field{Key: "repos", Label: "Só estes repositórios (opcional)", Placeholder: "dono/repo, dono/*"}

var WidgetTypes = []WidgetType{
	{"clock", "Relógio", "Hora, data, clima e o resumo do que precisa de você", []string{"m"}, "m", true, false, nil},
	{"meeting", "Próxima reunião", "A reunião que está acontecendo ou a próxima, com os controles", []string{"m"}, "m", true, false, nil},
	{"agenda", "Agenda", "Compromissos de hoje e dos próximos dias", []string{"s", "m", "l"}, "l", true, false, nil},
	{"days", "Calendário por dias", "Os próximos dias lado a lado, com os compromissos de cada um", []string{"s", "m", "l"}, "m", true, false, []Field{
		{Key: "days", Label: "Quantos dias (vazio: 3, 5 ou 7, pelo tamanho)", Placeholder: "7"}}},
	{"approvals", "Autorizações", "Os pedidos de Permitir / Negar; sempre presente", []string{"m"}, "m", true, true, nil},
	{"services", "Serviços", "Sites vigiados, containers e CI, em bolinhas", []string{"m"}, "m", true, false, nil},
	{"sessions", "Sessões de IA", "O que está trabalhando, o que terminou e o que espera você; com filtro, dá para ter várias", []string{"s", "m", "l"}, "l", false, false, []Field{
		{Key: "title", Label: "Título (opcional)", Placeholder: "Clientes"},
		{Key: "projects", Label: "Só estes projetos (opcional; * e ! para tirar)", Placeholder: "api-*, app-receitas, !teste-*"},
		{Key: "tools", Label: "Só estes provedores (opcional)", Placeholder: "claude, codex"},
		{Key: "pcs", Label: "Só estes computadores (opcional)", Placeholder: "Mac mini"}}},
	{"limits", "Limites de uso", "Janelas de 5 horas e semanal, com a projeção", []string{"m"}, "m", true, false, nil},
	{"computers", "Computadores", "CPU, memória, discos e rede de cada computador", []string{"m", "l"}, "l", true, false, nil},
	{"gh-reviews", "GitHub · revisões", "PRs esperando a sua revisão, com aviso quando chega um", []string{"s", "m", "l"}, "m", true, false, []Field{reposField}},
	{"gh-prs", "GitHub · meus PRs", "Seus PRs abertos, com o CI e as revisões", []string{"s", "m", "l"}, "m", true, false, []Field{reposField}},
	{"gh-issues", "GitHub · issues", "Issues atribuídas a você", []string{"s", "m", "l"}, "m", true, false, []Field{reposField}},
	{"gh-notifs", "GitHub · notificações", "Notificações não lidas do GitHub", []string{"s", "m", "l"}, "m", true, false, []Field{reposField}},
	{"value", "Valor (webhook)", "Um número ou texto que você manda com mirante push NOME VALOR", []string{"s", "m"}, "s", false, false, []Field{
		{Key: "key", Label: "Nome do valor", Placeholder: "vendas", Required: true},
		{Key: "label", Label: "Título (opcional)", Placeholder: "Vendas hoje"},
		{Key: "unit", Label: "Unidade (opcional)", Placeholder: "R$, %, ms"}}},
	{"status", "Status externo", "Se Anthropic, OpenAI, GitHub e outros estão no ar, pelas páginas de status deles", []string{"s", "m"}, "m", true, false, []Field{
		{Key: "providers", Label: "Serviços (vazio: Anthropic, OpenAI e GitHub)", Placeholder: "anthropic, openai, github, cloudflare, vercel, supabase, npm"}}},
	{"pomodoro", "Pomodoro", "Foco e pausa com aviso sonoro; o tempo fica no tablet", []string{"s", "m"}, "m", true, false, []Field{
		{Key: "focus", Label: "Minutos de foco", Placeholder: "25"},
		{Key: "pause", Label: "Minutos de pausa", Placeholder: "5"}}},
	{"notes", "Notas", "Uma lista de coisas para fazer, guardada no servidor", []string{"s", "m", "l"}, "m", false, false, []Field{
		{Key: "title", Label: "Título (opcional)", Placeholder: "Hoje"}}},
	{"batteries", "Baterias", "A carga do mouse, do teclado, do fone e dos outros periféricos sem fio, com aviso quando acaba", []string{"s", "m"}, "m", true, false, nil},
	{"music", "Música tocando", "O que toca no Spotify ou no Música do Mac, com os controles", []string{"s", "m"}, "m", true, false, nil},
	{"zones", "Relógios do mundo", "A hora em outras cidades", []string{"s", "m"}, "s", false, false, []Field{
		{Key: "zones", Label: "Cidades (Nome=fuso, separadas por vírgula)", Placeholder: "Lisboa=Europe/Lisbon, Nova York=America/New_York", Required: true}}},
}

var PageKinds = map[string]string{"cols": "Colunas", "deck": "Deck de atalhos", "tarefas": "Tarefas (Trello)"}

func widgetType(t string) *WidgetType {
	for i := range WidgetTypes {
		if WidgetTypes[i].Type == t {
			return &WidgetTypes[i]
		}
	}
	return nil
}

const (
	MaxPages   = 30
	MaxCols    = 4
	MaxItems   = 8
	maxCfgKeys = 8
)

var (
	layoutID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,23}$`)
	cfgKey   = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9]{0,23}$`)
)

// Normalize checks a layout and fixes what is harmless to fix (sizes, widths, missing ids, the approvals widget).
func (l *Layout) Normalize() error {
	if len(l.Pages) == 0 {
		return errors.New("o layout precisa de pelo menos uma página")
	}
	if len(l.Pages) > MaxPages {
		return fmt.Errorf("no máximo %d páginas", MaxPages)
	}
	l.Version = 1
	ids, kinds, once := map[string]bool{}, map[string]bool{}, map[string]bool{}
	firstCols := -1
	for pi := range l.Pages {
		p := &l.Pages[pi]
		if p.ID == "" {
			p.ID = fmt.Sprintf("p%d", pi+1)
		}
		p.ID = strings.ToLower(p.ID)
		if !layoutID.MatchString(p.ID) || ids[p.ID] {
			return fmt.Errorf("identificador de página inválido ou repetido: %q", p.ID)
		}
		ids[p.ID] = true
		p.Name = strings.TrimSpace(p.Name)
		if p.Name == "" {
			p.Name = PageKinds[p.Kind]
		}
		if len([]rune(p.Name)) > 24 {
			return errors.New("nome de página com mais de 24 letras")
		}
		if _, ok := PageKinds[p.Kind]; !ok {
			return fmt.Errorf("tipo de página desconhecido: %q", p.Kind)
		}
		if p.Kind != "cols" {
			if kinds[p.Kind] {
				return fmt.Errorf("só pode haver uma página %s", PageKinds[p.Kind])
			}
			kinds[p.Kind] = true
			p.Cols = nil
			continue
		}
		if firstCols < 0 {
			firstCols = pi
		}
		if len(p.Cols) == 0 || len(p.Cols) > MaxCols {
			return fmt.Errorf("uma página de colunas tem de 1 a %d colunas", MaxCols)
		}
		for ci := range p.Cols {
			c := &p.Cols[ci]
			if c.W <= 0 || math.IsNaN(c.W) {
				c.W = 1
			}
			c.W = math.Round(math.Min(1.6, math.Max(0.6, c.W))*20) / 20
			if len(c.Items) > MaxItems {
				return fmt.Errorf("no máximo %d widgets por coluna", MaxItems)
			}
			if c.Items == nil {
				c.Items = []Widget{}
			}
			for wi := range c.Items {
				w := &c.Items[wi]
				t := widgetType(w.Type)
				if t == nil {
					return fmt.Errorf("widget desconhecido: %q", w.Type)
				}
				if t.Once {
					if once[w.Type] {
						return fmt.Errorf("o widget %s só pode aparecer uma vez", t.Name)
					}
					once[w.Type] = true
				}
				w.ID = strings.ToLower(w.ID)
				if w.ID == "" || !layoutID.MatchString(w.ID) || ids[w.ID] {
					w.ID = fmt.Sprintf("w-%s-%d-%d", p.ID, ci, wi)
				}
				if ids[w.ID] {
					return fmt.Errorf("identificador repetido: %q", w.ID)
				}
				ids[w.ID] = true
				if !contains(t.Sizes, w.Size) {
					w.Size = t.Default
				}
				if len(w.Cfg) > maxCfgKeys {
					return errors.New("ajustes demais num widget")
				}
				for k, v := range w.Cfg {
					if !cfgKey.MatchString(k) || len(v) > 200 || !hasField(t, k) {
						return errors.New("ajuste de widget inválido")
					}
				}
				for _, f := range t.Fields {
					if f.Required && strings.TrimSpace(w.Cfg[f.Key]) == "" {
						return fmt.Errorf("o widget %s precisa de: %s", t.Name, strings.ToLower(f.Label))
					}
				}
			}
		}
	}
	// the approvals widget is how the tablet answers a request: it is always somewhere
	for _, t := range WidgetTypes {
		if t.Fixed && !once[t.Type] {
			if firstCols < 0 {
				return errors.New("o layout precisa de uma página de colunas para as autorizações")
			}
			c := &l.Pages[firstCols].Cols[0]
			if len(c.Items) >= MaxItems {
				return errors.New("sem lugar para o widget de autorizações")
			}
			c.Items = append([]Widget{{ID: "w-" + t.Type, Type: t.Type, Size: t.Default}}, c.Items...)
			if ids["w-"+t.Type] {
				c.Items[0].ID = "w-" + t.Type + "-1"
			}
		}
	}
	return nil
}

func hasField(t *WidgetType, k string) bool {
	for _, f := range t.Fields {
		if f.Key == k {
			return true
		}
	}
	return false
}

func contains(a []string, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}

// Template is a ready-made layout.
type Template struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Layout Layout `json:"layout"`
}

func w(t, size string) Widget { return Widget{ID: "w-" + t, Type: t, Size: size} }

func Templates() []Template {
	deck := Page{ID: "deck", Name: "Deck", Kind: "deck"}
	tasks := Page{ID: "tarefas", Name: "Tarefas", Kind: "tarefas"}
	return []Template{
		{"padrao", "Padrão", "Tudo numa página: agenda, sessões, limites e computadores; depois o deck e as tarefas.", Layout{1, []Page{
			{ID: "painel", Name: "Painel", Kind: "cols", Cols: []Column{
				{0.92, []Widget{w("clock", "m"), w("meeting", "m"), w("agenda", "l")}},
				{1.12, []Widget{w("approvals", "m"), w("services", "m"), w("sessions", "l")}},
				{1, []Widget{w("limits", "m"), w("computers", "l")}},
			}}, deck, tasks}}},
		{"dev", "Dev", "Sessões de IA em destaque, os PRs do GitHub ao lado; a agenda numa página separada.", Layout{1, []Page{
			{ID: "trabalho", Name: "Trabalho", Kind: "cols", Cols: []Column{
				{0.95, []Widget{w("clock", "m"), w("approvals", "m"), w("limits", "m")}},
				{1.3, []Widget{w("sessions", "l")}},
				{1.05, []Widget{w("gh-reviews", "m"), w("gh-prs", "l"), w("services", "m")}},
			}},
			{ID: "sistema", Name: "Sistema", Kind: "cols", Cols: []Column{
				{1, []Widget{w("status", "m"), w("gh-issues", "l")}},
				{1.2, []Widget{w("computers", "l")}},
			}},
			{ID: "agenda", Name: "Agenda", Kind: "cols", Cols: []Column{
				{1, []Widget{w("meeting", "m")}},
				{1.4, []Widget{w("agenda", "l")}},
			}}, deck, tasks}}},
		{"reunioes", "Reuniões", "Agenda e reunião em destaque; sistema numa página separada.", Layout{1, []Page{
			{ID: "dia", Name: "Dia", Kind: "cols", Cols: []Column{
				{1.2, []Widget{w("clock", "m"), w("meeting", "m"), w("agenda", "l")}},
				{1, []Widget{w("approvals", "m"), w("sessions", "l")}},
			}},
			{ID: "sistema", Name: "Sistema", Kind: "cols", Cols: []Column{
				{1, []Widget{w("limits", "m"), w("services", "m")}},
				{1.2, []Widget{w("computers", "l")}},
			}}, deck, tasks}}},
		{"minimalista", "Minimalista", "Só o essencial: relógio, autorizações, reunião e sessões.", Layout{1, []Page{
			{ID: "painel", Name: "Painel", Kind: "cols", Cols: []Column{
				{1.1, []Widget{w("clock", "m"), w("approvals", "m"), w("meeting", "m")}},
				{1, []Widget{w("sessions", "l")}},
			}}, deck}}},
	}
}

// DefaultLayout is the layout of a server that never saved one: the panel as it always was.
func DefaultLayout() Layout {
	l := Templates()[0].Layout
	return CloneLayout(l)
}

func CloneLayout(l Layout) Layout {
	b, _ := json.Marshal(l)
	var c Layout
	_ = json.Unmarshal(b, &c)
	return c
}
