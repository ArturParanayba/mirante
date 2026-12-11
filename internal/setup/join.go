package setup

// Invites: one code that carries everything a computer needs to join a server (its address, its token, and in
// home-network mode with HTTPS the fingerprint of the server's certificate authority).

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/agent"
	"github.com/ArturParanayba/mirante/internal/server"
)

const invitePrefix = "mirante1."

type invite struct {
	Server string `json:"s"`
	Token  string `json:"t"`
	Name   string `json:"n"`
	CA     string `json:"f,omitempty"` // SHA-256 of the authority's certificate
}

// NewInvite registers a computer on this server and returns its invite code. The token is shown only inside it.
func NewInvite(name string) (string, error) {
	c, err := server.LoadConfig()
	if err != nil {
		return "", err
	}
	if c.PublicURL == "" {
		return "", errors.New("escolha primeiro como o servidor é acessado (Conexão)")
	}
	tok, err := server.NewAgent(server.AgentID(name), name)
	if err != nil {
		return "", err
	}
	in := invite{Server: c.PublicURL, Token: tok, Name: name}
	if c.Mode == "lan" && c.TLS {
		in.CA = server.CAFingerprint()
	}
	b, _ := json.Marshal(in)
	return invitePrefix + base64.RawURLEncoding.EncodeToString(b), nil
}

func parseInvite(code string) (*invite, error) {
	code = strings.Join(strings.Fields(code), "")
	raw, ok := strings.CutPrefix(code, invitePrefix)
	if !ok {
		return nil, errors.New("código de convite inválido: ele começa com mirante1.")
	}
	b, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil, errors.New("código de convite incompleto: copie o código inteiro")
	}
	in := &invite{}
	if json.Unmarshal(b, in) != nil || in.Server == "" || !strings.HasPrefix(in.Token, "mir_") {
		return nil, errors.New("código de convite inválido")
	}
	if err := agent.CheckServerURL(in.Server); err != nil {
		return nil, err
	}
	return in, nil
}

// fetchCA downloads the server's certificate authority over plain HTTP (next port) and accepts it only when its
// fingerprint matches the one in the invite.
func fetchCA(ctx context.Context, server, want string) (string, error) {
	u, _ := url.Parse(server)
	port, _ := strconv.Atoi(u.Port())
	if port == 0 {
		port = 443
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(u.Hostname(), strconv.Itoa(port+1))+"/mirante-ca.crt", nil)
	res, err := (&http.Client{Timeout: 8 * time.Second}).Do(req)
	if err != nil {
		return "", fmt.Errorf("não consegui baixar o certificado do servidor: %v", err)
	}
	defer res.Body.Close()
	der, err := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	if err != nil || res.StatusCode != 200 {
		return "", errors.New("o servidor não entregou o certificado")
	}
	sum := sha256.Sum256(der)
	if hex.EncodeToString(sum[:]) != want {
		return "", errors.New("o certificado do servidor não confere com o convite: confira se está na rede certa")
	}
	if _, err := x509.ParseCertificate(der); err != nil {
		return "", errors.New("certificado do servidor inválido")
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})), nil
}

// Join writes agent.json from an invite, keeping this computer's other settings (deck, disks, services), after
// checking that the server answers. With Tailscale in userspace mode it tries the local SOCKS5 proxy too.
func Join(ctx context.Context, code string) error {
	in, err := parseInvite(code)
	if err != nil {
		return err
	}
	c, err := agent.ReadConfig()
	if err != nil {
		return err
	}
	c.Server, c.Token, c.CA, c.Proxy = in.Server, in.Token, "", ""
	if in.CA != "" {
		if c.CA, err = fetchCA(ctx, in.Server, in.CA); err != nil {
			return err
		}
	}
	if err := c.Ping(ctx); err != nil {
		c.Proxy = "socks5://localhost:1055"
		if c.Ping(ctx) != nil {
			c.Proxy = ""
			return fmt.Errorf("o servidor não respondeu em %s: confira a rede ou a VPN deste computador (%v)", in.Server, err)
		}
	}
	return agent.SaveConfig(c)
}

// localAgent points this computer's collector at a server running on it ("só tenho este computador").
func localAgent(ctx context.Context, name string) error {
	sc, err := server.LoadConfig()
	if err != nil {
		return err
	}
	tok, err := server.NewAgent(server.Slug(name), name)
	if err != nil {
		return err
	}
	c, err := agent.ReadConfig()
	if err != nil {
		return err
	}
	c.Token, c.Proxy, c.CA = tok, "", ""
	_, port, _ := net.SplitHostPort(sc.Listen)
	switch {
	case sc.Mode == "lan" && sc.TLS:
		c.Server, c.CA = sc.PublicURL, server.CAPEM()
	case sc.Mode == "lan":
		c.Server = sc.PublicURL
	default:
		c.Server = "http://127.0.0.1:" + port
	}
	return agent.SaveConfig(c)
}

func hostName() string {
	if h, err := os.Hostname(); err == nil {
		h = strings.TrimSuffix(strings.Split(h, ".")[0], ".local")
		if h != "" {
			return h
		}
	}
	return "este computador"
}
