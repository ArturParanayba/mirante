package setup

import (
	"context"
	"errors"
	"net"
	"slices"

	"github.com/ArturParanayba/mirante/internal/server"
)

// NetChoice is what the person picks on the Connection screen.
type NetChoice struct {
	Mode string `json:"mode"` // tailscale | lan
	Port string `json:"port"` // tailscale: 443 or 8443
	IP   string `json:"ip"`   // lan: the address to listen on
	Name string `json:"name"` // lan: the address tablets use (name.local or the IP)
	TLS  bool   `json:"tls"`  // lan: HTTPS with the local certificate authority
}

// ApplyNetwork sets how tablets and computers reach the server and returns the panel's address.
func ApplyNetwork(ctx context.Context, n NetChoice) (string, error) {
	var net0 server.Network
	switch n.Mode {
	case "tailscale":
		if n.Port == "" {
			n.Port = "443"
		}
		u, err := TailscaleServe(ctx, n.Port)
		if err != nil {
			return "", err
		}
		net0 = server.Network{Mode: "tailscale", Listen: "127.0.0.1:8787", PublicURL: u}
	case "lan":
		lan := LANState(ctx)
		if !slices.Contains(lan.IPs, n.IP) {
			return "", errors.New("escolha um dos endereços da rede de casa deste computador")
		}
		if n.Name != n.IP && n.Name != lan.Host {
			return "", errors.New("nome inválido")
		}
		scheme := "http"
		if n.TLS {
			scheme = "https"
			var hosts []string
			if lan.Host != "" {
				hosts = append(hosts, lan.Host)
			}
			if err := server.EnsureLocalTLS(hosts, []net.IP{net.ParseIP(n.IP)}); err != nil {
				return "", err
			}
		}
		net0 = server.Network{Mode: "lan", Listen: net.JoinHostPort(n.IP, "8787"), TLS: n.TLS,
			PublicURL: scheme + "://" + net.JoinHostPort(n.Name, "8787")}
	default:
		return "", errors.New("escolha Tailscale ou rede de casa")
	}
	if err := server.InitWith(net0); err != nil {
		return "", err
	}
	if err := server.PutNetwork(net0); err != nil {
		return "", err
	}
	return net0.PublicURL, nil
}
