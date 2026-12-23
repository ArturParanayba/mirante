// Package model holds the JSON types shared by the server, the agent and the web page.
package model

import "encoding/json"

// Machine is one computer's system reading, sent by its agent every couple of seconds.
type Machine struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	OS       string     `json:"os"`
	Chip     string     `json:"chip"`
	Cores    string     `json:"cores"`
	BootAt   int64      `json:"bootAt"`
	CPU      float64    `json:"cpu"`
	Load     [3]float64 `json:"load"`
	Temp     float64    `json:"temp,omitempty"`
	MemTotal uint64     `json:"memTotal"`
	MemUsed  uint64     `json:"memUsed"`
	SwapUsed uint64     `json:"swapUsed"`
	MemParts []MemPart  `json:"memParts"`
	Pressure string     `json:"pressure"`
	Disks    []Disk     `json:"disks"`
	NetRx    float64    `json:"netRx"` // bytes per second
	NetTx    float64    `json:"netTx"`
	Procs    []Proc     `json:"procs"`
}

type MemPart struct {
	Name  string `json:"name"`
	Bytes uint64 `json:"bytes"`
}

type Disk struct {
	Name  string `json:"name"`
	Total uint64 `json:"total"`
	Used  uint64 `json:"used"`
}

type Proc struct {
	Name string  `json:"name"`
	CPU  float64 `json:"cpu"`
	Mem  uint64  `json:"mem"`
}

// Session is one Claude Code or Codex session seen on a machine.
type Session struct {
	ID        string    `json:"id"`
	Tool      string    `json:"tool"` // claude | codex
	Machine   string    `json:"machine"`
	Project   string    `json:"project"`
	Title     string    `json:"title,omitempty"`
	Cwd       string    `json:"cwd"`
	Branch    string    `json:"branch,omitempty"`
	Model     string    `json:"model,omitempty"`
	Status    string    `json:"status"` // wait | done | work | idle
	StartedAt int64     `json:"startedAt"`
	LastAt    int64     `json:"lastAt"`
	Tokens    int64     `json:"tokens"`
	CtxUsed   int64     `json:"ctxUsed"`
	CtxMax    int64     `json:"ctxMax"`
	LastMsg   string    `json:"lastMsg,omitempty"`
	Where     string    `json:"where,omitempty"` // terminal | vscode | claude | chatgpt: the app the session runs in
	Tools     []ToolUse `json:"tools,omitempty"`
	Question  string    `json:"question,omitempty"` // the question the session is waiting on (AskUserQuestion)
	Options   []string  `json:"options,omitempty"`
}

// HookEvent is a change reported by a tool's hook: sessions of tools Mirante cannot read from files, and questions.
type HookEvent struct {
	Tool     string   `json:"tool"`
	Session  string   `json:"session"`
	Cwd      string   `json:"cwd,omitempty"`
	Status   string   `json:"status"` // work | wait | done | idle | end
	Title    string   `json:"title,omitempty"`
	Msg      string   `json:"msg,omitempty"`
	TTY      string   `json:"tty,omitempty"`   // the terminal the tool runs in (ttys003)
	Where    string   `json:"where,omitempty"` // terminal | cursor | vscode ...
	Question string   `json:"question,omitempty"`
	Options  []string `json:"options,omitempty"`
}

type ToolUse struct {
	At     int64  `json:"at"`
	Name   string `json:"name"`
	Detail string `json:"detail"`
}

// Limit is one usage window of a subscription (Claude or Codex).
type Limit struct {
	Tool      string  `json:"tool"`
	Key       string  `json:"key"`
	Label     string  `json:"label"`
	Used      float64 `json:"used"`
	WindowSec int64   `json:"windowSec"`
	ResetsAt  int64   `json:"resetsAt"`
	Plan      string  `json:"plan,omitempty"`
	At        int64   `json:"at"`
}

// Meeting is the call open on a machine, if any.
type Meeting struct {
	App   string `json:"app"` // Google Meet | Zoom
	Title string `json:"title"`
	URL   string `json:"url,omitempty"`
	Since int64  `json:"since"`
	Mic   *bool  `json:"mic"` // nil when the agent can't tell
	Cam   *bool  `json:"cam"`
	Hand  bool   `json:"hand"`
	SysIn bool   `json:"sysIn"` // the Mac's input volume was zeroed by Mirante
}

// Button is a deck button defined in an agent's config. What it runs stays on the agent.
type Button struct {
	ID     string `json:"id"`
	Tab    string `json:"tab"`
	Label  string `json:"label"`
	Icon   string `json:"icon"`
	Color  string `json:"color"`
	Kind   string `json:"kind"`   // app | url | keys | media | cmd
	Detail string `json:"detail"` // shown on the iPad: app name, address, keys or a description
	Toggle string `json:"toggle,omitempty"`
}

// Report is what an agent posts to the server.
type Report struct {
	Version   string    `json:"version"`
	Machine   Machine   `json:"machine"`
	Sessions  []Session `json:"sessions"`
	Limits    []Limit   `json:"limits"`
	Meeting   *Meeting  `json:"meeting"`
	Deck      []Button  `json:"deck"`
	Apps      []string  `json:"apps"`
	Services  []Service `json:"services,omitempty"`
	GitHub    *GitHub   `json:"github,omitempty"`
	Music     *Music    `json:"music,omitempty"`
	Batteries []Battery `json:"batteries,omitempty"`
}

// Battery is a wireless peripheral connected to the computer: a mouse, a keyboard, headphones…
type Battery struct {
	Name     string        `json:"name"`
	Kind     string        `json:"kind"` // mouse | keyboard | trackpad | headset | gamepad | speaker | pen | watch | phone | other
	Level    int           `json:"level"`
	Charging bool          `json:"charging,omitempty"`
	Low      int           `json:"low,omitempty"`   // the level the system itself calls low; 0 when it does not say
	Parts    []BatteryPart `json:"parts,omitempty"` // AirPods and the like: each side and the case
}

type BatteryPart struct {
	Name     string `json:"name"` // E | D | estojo
	Level    int    `json:"level"`
	Charging bool   `json:"charging,omitempty"`
}

// Music is what Spotify or Music is playing on a Mac.
type Music struct {
	App    string  `json:"app"`
	State  string  `json:"state"` // playing | paused
	Track  string  `json:"track"`
	Artist string  `json:"artist"`
	Album  string  `json:"album"`
	Art    string  `json:"art,omitempty"` // https://i.scdn.co/image/… (Spotify only)
	Pos    float64 `json:"pos"`           // seconds
	Dur    float64 `json:"dur"`
	At     int64   `json:"at"`
}

// ExtStatus is a public status page (Statuspage format) read by the server.
type ExtStatus struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	URL       string     `json:"url"`
	State     string     `json:"state"` // ok | minor | major | maint | off (could not read)
	Desc      string     `json:"desc"`
	Incidents []Incident `json:"incidents"`
	Comps     []string   `json:"comps"` // parts that are not operational
	At        int64      `json:"at"`
}

type Incident struct {
	Name    string `json:"name"`
	Impact  string `json:"impact"`
	Status  string `json:"status"`
	Updated int64  `json:"updated"`
}

// GitHub is what the gh CLI of a computer reads for its signed-in user: PRs waiting for their review, their own
// open PRs, issues assigned to them and unread notifications.
type GitHub struct {
	Login    string   `json:"login"`
	At       int64    `json:"at"`
	Err      string   `json:"err,omitempty"`
	Reviews  []GHItem `json:"reviews"`
	Mine     []GHItem `json:"mine"`
	Issues   []GHItem `json:"issues"`
	Notifs   []GHItem `json:"notifs"`
	ReviewsN int      `json:"reviewsN"`
	MineN    int      `json:"mineN"`
	IssuesN  int      `json:"issuesN"`
	NotifsN  int      `json:"notifsN"`
}

type GHItem struct {
	Repo    string   `json:"repo"`
	Number  int      `json:"number,omitempty"`
	Title   string   `json:"title"`
	URL     string   `json:"url"`
	Author  string   `json:"author,omitempty"`
	Draft   bool     `json:"draft,omitempty"`
	CI      string   `json:"ci,omitempty"`     // success, failure, pending
	Review  string   `json:"review,omitempty"` // approved, changes, required
	Labels  []string `json:"labels,omitempty"`
	Kind    string   `json:"kind,omitempty"`   // notifications: PullRequest, Issue, Release…
	Reason  string   `json:"reason,omitempty"` // notifications: review_requested, mention…
	Updated int64    `json:"updated"`
}

// Service is one thing worth a green or red dot: a group of Docker containers, a repository's last CI run or a
// site the server checks.
type Service struct {
	ID     string        `json:"id"`
	Kind   string        `json:"kind"` // docker | ci | http
	Name   string        `json:"name"`
	State  string        `json:"state"` // ok | warn | fail | run | off
	Detail string        `json:"detail"`
	URL    string        `json:"url,omitempty"`
	At     int64         `json:"at"`              // when it was read (ms)
	Since  int64         `json:"since,omitempty"` // when the state last changed or the run started (ms)
	Items  []ServiceItem `json:"items,omitempty"`
}

type ServiceItem struct {
	Name   string `json:"name"`
	State  string `json:"state"`
	Detail string `json:"detail"`
}

// ApprovalRequest is what the hook sends; the server answers once the iPad decides.
type ApprovalRequest struct {
	Tool       string          `json:"tool"` // claude | codex
	Session    string          `json:"session"`
	Cwd        string          `json:"cwd"`
	ToolName   string          `json:"toolName"`
	Input      json.RawMessage `json:"input"`
	Said       string          `json:"said"`
	TimeoutSec int             `json:"timeoutSec"`
	// Always describes the "always allow" choices the AI tool itself offered (its own permission suggestions);
	// they stay with the hook on the computer, the tablet only picks one by number.
	Always []string `json:"always,omitempty"`
}

type ApprovalAnswer struct {
	Decision string `json:"decision"`         // allow | deny | "" (no answer: ask in the terminal)
	Always   int    `json:"always,omitempty"` // with allow: 1-based choice in ApprovalRequest.Always
}

// Command goes from the server to an agent.
type Command struct {
	ID     string `json:"id"`
	Type   string `json:"type"` // deck | custom | meeting | open
	Button string `json:"button,omitempty"`
	Kind   string `json:"kind,omitempty"`
	Value  string `json:"value,omitempty"`
	Action string `json:"action,omitempty"`
}

type CommandResult struct {
	ID  string `json:"id"`
	OK  bool   `json:"ok"`
	Msg string `json:"msg"`
}
