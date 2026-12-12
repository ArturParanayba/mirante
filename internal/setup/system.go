package setup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// ---------- services ----------

// Service is the background service of one role ("server" or "agent").
type Service struct {
	Role      string `json:"role"`
	Installed bool   `json:"installed"`
	Running   bool   `json:"running"`
	Linger    *bool  `json:"linger,omitempty"` // Linux: runs without a login session
}

func label(role string) string { return "com.mirante." + role }

func unitPath(role string) string {
	h, _ := os.UserHomeDir()
	if runtime.GOOS == "darwin" {
		return filepath.Join(h, "Library", "LaunchAgents", label(role)+".plist")
	}
	return filepath.Join(h, ".config", "systemd", "user", "mirante-"+role+".service")
}

func ServiceState(ctx context.Context, role string) Service {
	s := Service{Role: role}
	if _, err := os.Stat(unitPath(role)); err == nil {
		s.Installed = true
	}
	if runtime.GOOS == "darwin" {
		out, _ := run(ctx, "/bin/launchctl", "print", fmt.Sprintf("gui/%d/%s", os.Getuid(), label(role)))
		s.Running = strings.Contains(out, "state = running")
	} else {
		out, _ := run(ctx, "systemctl", "--user", "is-active", "mirante-"+role)
		s.Running = out == "active"
		l, _ := run(ctx, "loginctl", "show-user", strconv.Itoa(os.Getuid()), "-p", "Linger", "--value")
		v := l == "yes"
		s.Linger = &v
	}
	return s
}

func unitText(role, exe string) string {
	h, _ := os.UserHomeDir()
	if runtime.GOOS == "darwin" {
		log := filepath.Join(h, "Library", "Logs", "mirante-"+role+".log")
		extra := ""
		if role == "agent" {
			extra = "\n  <key>ProcessType</key><string>Background</string>\n  <key>LowPriorityIO</key><true/>"
		}
		return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>Label</key><string>%s</string>
  <key>ProgramArguments</key><array><string>%s</string><string>%s</string></array>
  <key>EnvironmentVariables</key><dict><key>PATH</key><string>/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin:/usr/sbin:/sbin:%s</string></dict>
  <key>RunAtLoad</key><true/>
  <key>KeepAlive</key><true/>%s
  <key>StandardErrorPath</key><string>%s</string>
  <key>StandardOutPath</key><string>%s</string>
</dict>
</plist>
`, label(role), xmlEsc(exe), role, xmlEsc(filepath.Dir(exe)), extra, xmlEsc(log), xmlEsc(log))
	}
	if role == "server" {
		return fmt.Sprintf(`# Criado por mirante setup
[Unit]
Description=Mirante (servidor do painel)
After=network-online.target

[Service]
ExecStart=%s server
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ReadWritePaths=%%h/.local/state/mirante %%h/.config/mirante
MemoryMax=150M

[Install]
WantedBy=default.target
`, exe)
	}
	return fmt.Sprintf(`# Criado por mirante setup
[Unit]
Description=Mirante (coletor deste computador)
After=network-online.target mirante-server.service

[Service]
ExecStart=%s agent
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
MemoryMax=100M

[Install]
WantedBy=default.target
`, exe)
}

func xmlEsc(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

// InstallService writes the unit for the running binary and starts it (or restarts it, when it was running).
func InstallService(ctx context.Context, role string) error {
	if role != "server" && role != "agent" {
		return errors.New("papel inválido")
	}
	exe := exePath()
	p := unitPath(role)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(unitText(role, exe)), 0o644); err != nil {
		return err
	}
	if runtime.GOOS == "darwin" {
		dom := fmt.Sprintf("gui/%d", os.Getuid())
		_, _ = run(ctx, "/bin/launchctl", "bootout", dom+"/"+label(role))
		if out, err := run(ctx, "/bin/launchctl", "bootstrap", dom, p); err != nil {
			return fmt.Errorf("launchctl: %s", out)
		}
		return nil
	}
	if out, err := run(ctx, "systemctl", "--user", "daemon-reload"); err != nil {
		return fmt.Errorf("systemctl: %s", out)
	}
	if out, err := run(ctx, "systemctl", "--user", "enable", "mirante-"+role); err != nil {
		return fmt.Errorf("systemctl: %s", out)
	}
	if out, err := run(ctx, "systemctl", "--user", "restart", "mirante-"+role); err != nil {
		return fmt.Errorf("systemctl: %s", out)
	}
	return nil
}

// RestartService restarts a role's service when it is installed, so it reads its configuration again.
func RestartService(ctx context.Context, role string) error {
	if !ServiceState(ctx, role).Installed {
		return nil
	}
	if runtime.GOOS == "darwin" {
		out, err := run(ctx, "/bin/launchctl", "kickstart", "-k", fmt.Sprintf("gui/%d/%s", os.Getuid(), label(role)))
		if err != nil {
			return fmt.Errorf("launchctl: %s", out)
		}
		return nil
	}
	if out, err := run(ctx, "systemctl", "--user", "restart", "mirante-"+role); err != nil {
		return fmt.Errorf("systemctl: %s", out)
	}
	return nil
}

// ---------- Tailscale ----------

type Tailscale struct {
	Installed bool     `json:"installed"`
	Running   bool     `json:"running"`
	DNSName   string   `json:"dnsName"`
	HTTPS     bool     `json:"https"`     // the tailnet has HTTPS certificates on
	Ports     []string `json:"ports"`     // ports `tailscale serve` already uses
	OurPort   string   `json:"ourPort"`   // the port that already serves Mirante, if any
	Userspace bool     `json:"userspace"` // tailscaled runs in userspace mode (collectors need its SOCKS5 proxy)
	Funnel    bool     `json:"funnel"`    // our address is also open on the internet (Tailscale Funnel)
}

func tailscaleBin() string {
	if p, err := exec.LookPath("tailscale"); err == nil {
		return p
	}
	for _, p := range []string{"/Applications/Tailscale.app/Contents/MacOS/Tailscale", "/opt/homebrew/bin/tailscale", "/usr/local/bin/tailscale"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// tsRun runs the tailscale CLI, pointing it at the daemon's socket when tailscaled runs with its own (userspace
// mode under a user account, for example).
func tsRun(ctx context.Context, args ...string) (string, error) {
	if ps, _ := run(ctx, "pgrep", "-fl", "tailscaled"); ps != "" {
		if m := regexp.MustCompile(`--socket[= ](\S+)`).FindStringSubmatch(ps); m != nil {
			args = append([]string{"--socket=" + m[1]}, args...)
		}
	}
	return run(ctx, tailscaleBin(), args...)
}

func TailscaleState(ctx context.Context) Tailscale {
	t := Tailscale{}
	bin := tailscaleBin()
	if bin == "" {
		return t
	}
	t.Installed = true
	out, err := tsRun(ctx, "status", "--json")
	if err != nil {
		return t
	}
	var st struct {
		BackendState string
		Self         struct{ DNSName string }
		CertDomains  []string
	}
	if json.Unmarshal([]byte(out), &st) != nil {
		return t
	}
	t.Running = st.BackendState == "Running"
	t.DNSName = strings.TrimSuffix(st.Self.DNSName, ".")
	t.HTTPS = len(st.CertDomains) > 0
	if sv, err := tsRun(ctx, "serve", "status", "--json"); err == nil {
		var cfg struct {
			TCP map[string]json.RawMessage
			Web map[string]struct {
				Handlers map[string]struct{ Proxy string }
			}
			AllowFunnel map[string]bool
		}
		if json.Unmarshal([]byte(sv), &cfg) == nil {
			for p := range cfg.TCP {
				t.Ports = append(t.Ports, p)
			}
			for hp, w := range cfg.Web {
				for _, h := range w.Handlers {
					if strings.Contains(h.Proxy, "127.0.0.1:8787") || strings.Contains(h.Proxy, "localhost:8787") {
						if _, port, err := net.SplitHostPort(hp); err == nil {
							t.OurPort = port
							t.Funnel = cfg.AllowFunnel[hp]
						}
					}
				}
			}
		}
	}
	if ps, _ := run(ctx, "pgrep", "-fl", "tailscaled"); strings.Contains(ps, "userspace-networking") {
		t.Userspace = true
	}
	return t
}

// TailscaleServe publishes the local server with HTTPS on the tailnet and returns its address.
func TailscaleServe(ctx context.Context, port string) (string, error) {
	t := TailscaleState(ctx)
	switch {
	case !t.Installed:
		return "", errors.New("o Tailscale não está instalado neste computador")
	case !t.Running:
		return "", errors.New("o Tailscale está desligado: ligue e entre na sua conta")
	case !t.HTTPS:
		return "", errors.New("ligue \"HTTPS Certificates\" no painel do Tailscale (DNS → HTTPS Certificates) e tente de novo")
	}
	if port != "443" && port != "8443" {
		return "", errors.New("porta inválida")
	}
	if t.OurPort == "" {
		if out, err := tsRun(ctx, "serve", "--bg", "--https="+port, "http://127.0.0.1:8787"); err != nil {
			return "", fmt.Errorf("tailscale serve: %s", out)
		}
		t.OurPort = port
	}
	u := "https://" + t.DNSName
	if t.OurPort != "443" {
		u += ":" + t.OurPort
	}
	return u, nil
}

// ---------- home network ----------

type LAN struct {
	Host string   `json:"host"` // name.local, when the computer answers to it
	IPs  []string `json:"ips"`  // private IPv4 addresses
}

func LANState(ctx context.Context) LAN {
	l := LAN{}
	if runtime.GOOS == "darwin" {
		if n, err := run(ctx, "/usr/sbin/scutil", "--get", "LocalHostName"); err == nil && n != "" {
			l.Host = n + ".local"
		}
	} else if out, err := run(ctx, "systemctl", "is-active", "avahi-daemon"); err == nil && out == "active" {
		if h, err := os.Hostname(); err == nil {
			l.Host = strings.Split(h, ".")[0] + ".local"
		}
	}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || strings.HasPrefix(i.Name, "docker") ||
			strings.HasPrefix(i.Name, "br-") || strings.HasPrefix(i.Name, "veth") || strings.HasPrefix(i.Name, "utun") ||
			strings.HasPrefix(i.Name, "tailscale") || strings.HasPrefix(i.Name, "bridge") {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() && !strings.HasPrefix(n.IP.String(), "100.") {
				l.IPs = append(l.IPs, n.IP.String())
			}
		}
	}
	return l
}

// ---------- opening things ----------

func openURL(u string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("/usr/bin/open", u).Start()
	}
	return exec.Command("xdg-open", u).Start()
}

// Mac privacy panes the setup page may open. Only these: the page sends a key, never an address.
var panes = map[string]string{
	"accessibility": "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility",
	"automation":    "x-apple.systempreferences:com.apple.preference.security?Privacy_Automation",
}

func OpenPane(key string) error {
	u, ok := panes[key]
	if !ok || runtime.GOOS != "darwin" {
		return errors.New("painel desconhecido")
	}
	return exec.Command("/usr/bin/open", u).Start()
}

// funnelURL finds the address Tailscale shows when Funnel is not yet allowed for this computer.
var funnelURL = regexp.MustCompile(`https://login\.tailscale\.com/\S+`)

// TailscaleFunnel opens (or closes) the server's Tailscale address to the internet, so a tablet without the
// Tailscale app reaches it. Pairing still guards everything; closing goes back to the tailnet only.
func TailscaleFunnel(ctx context.Context, on bool) error {
	t := TailscaleState(ctx)
	if !t.Running || t.OurPort == "" {
		return errors.New("primeiro ligue o servidor pelo Tailscale (botão Usar o Tailscale)")
	}
	port := t.OurPort
	if on {
		if port != "443" && port != "8443" && port != "10000" {
			return errors.New("o Funnel só funciona nas portas 443, 8443 e 10000")
		}
		cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		out, err := tsRun(cctx, "funnel", "--bg", "--yes", "--https="+port, "http://127.0.0.1:8787")
		if u := funnelURL.FindString(out); u != "" && (err != nil || !TailscaleState(ctx).Funnel) {
			return fmt.Errorf("o Funnel ainda não está liberado na sua conta do Tailscale. Abra %s, libere para este computador e toque em Abrir de novo", u)
		}
		if err != nil {
			return fmt.Errorf("tailscale funnel: %s", out)
		}
		if !TailscaleState(ctx).Funnel {
			return errors.New("o Tailscale não confirmou o Funnel; veja `tailscale funnel status` neste computador")
		}
		return nil
	}
	if out, err := tsRun(ctx, "funnel", "--https="+port, "off"); err != nil && TailscaleState(ctx).Funnel {
		return fmt.Errorf("tailscale funnel: %s", out)
	}
	if TailscaleState(ctx).OurPort == "" { // turning Funnel off may take the tailnet address with it: put it back
		if _, err := TailscaleServe(ctx, port); err != nil {
			return err
		}
	}
	if TailscaleState(ctx).Funnel {
		return errors.New("o Funnel continua ligado; veja `tailscale funnel status` neste computador")
	}
	return nil
}
