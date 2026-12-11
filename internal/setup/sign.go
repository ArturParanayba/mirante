package setup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// SignID is the code-signing identity made by Sign on each Mac. With a fixed identity the binary keeps the same
// designated requirement across versions, so macOS keeps its Accessibility and Automation permissions.
const SignID = "Mirante Local"

const signIdent = "com.mirante.agent"

// SignState describes the signature of the installed binary (Mac only).
type SignState struct {
	Mac      bool   `json:"mac"`
	Identity bool   `json:"identity"` // the "Mirante Local" identity exists in the login keychain
	Signed   bool   `json:"signed"`   // the binary is signed with it
	Path     string `json:"path"`
}

func exePath() string {
	p, err := os.Executable()
	if err != nil {
		return ""
	}
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}

func run(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func hasIdentity(ctx context.Context) bool {
	out, _ := run(ctx, "/usr/bin/security", "find-identity", "-p", "codesigning")
	return strings.Contains(out, `"`+SignID+`"`)
}

// Signature reports how the given binary (the running one when empty) is signed.
func Signature(ctx context.Context, path string) SignState {
	if path == "" {
		path = exePath()
	}
	st := SignState{Mac: runtime.GOOS == "darwin", Path: path}
	if !st.Mac {
		return st
	}
	st.Identity = hasIdentity(ctx)
	out, _ := run(ctx, "/usr/bin/codesign", "-dvv", path)
	st.Signed = strings.Contains(out, "Authority="+SignID) && strings.Contains(out, "Identifier="+signIdent)
	return st
}

// makeIdentity creates a self-signed code-signing certificate and imports it, with its key, into the login keychain.
// The certificate is not marked as trusted: codesign does not need that. Only codesign may use the key.
func makeIdentity(ctx context.Context) error {
	dir, err := os.MkdirTemp("", "mirante-sign-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	cfg := "[req]\ndistinguished_name=dn\nx509_extensions=ext\nprompt=no\n[dn]\nCN=" + SignID +
		"\n[ext]\nbasicConstraints=critical,CA:false\nkeyUsage=critical,digitalSignature\nextendedKeyUsage=critical,codeSigning\n"
	if err := os.WriteFile(filepath.Join(dir, "cfg"), []byte(cfg), 0o600); err != nil {
		return err
	}
	ossl := "/usr/bin/openssl" // LibreSSL: its PKCS#12 files are the kind `security import` reads
	key, crt, p12 := filepath.Join(dir, "key.pem"), filepath.Join(dir, "cert.pem"), filepath.Join(dir, "id.p12")
	if out, err := run(ctx, ossl, "req", "-x509", "-newkey", "rsa:2048", "-nodes", "-keyout", key, "-out", crt,
		"-days", "3650", "-config", filepath.Join(dir, "cfg")); err != nil {
		return fmt.Errorf("openssl req: %v: %s", err, out)
	}
	pw := randToken(16)
	if out, err := run(ctx, ossl, "pkcs12", "-export", "-inkey", key, "-in", crt, "-name", SignID, "-out", p12,
		"-passout", "pass:"+pw); err != nil {
		return fmt.Errorf("openssl pkcs12: %v: %s", err, out)
	}
	home, _ := os.UserHomeDir()
	if out, err := run(ctx, "/usr/bin/security", "import", p12, "-k", filepath.Join(home, "Library/Keychains/login.keychain-db"),
		"-P", pw, "-T", "/usr/bin/codesign"); err != nil {
		return fmt.Errorf("security import: %v: %s", err, out)
	}
	return nil
}

// Sign makes the identity when it is missing and re-signs the binary at path (the running one when empty). The
// signed copy replaces the file in one rename, so a process already running from it is not disturbed.
func Sign(ctx context.Context, path string) error {
	if runtime.GOOS != "darwin" {
		return nil
	}
	if path == "" {
		path = exePath()
	}
	if path == "" {
		return errors.New("não achei o executável")
	}
	if !hasIdentity(ctx) {
		if err := makeIdentity(ctx); err != nil {
			return err
		}
	}
	tmp := filepath.Join(filepath.Dir(path), ".mirante-sign-"+randToken(4))
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := os.WriteFile(tmp, b, 0o755); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if out, err := run(ctx, "/usr/bin/codesign", "-f", "-s", SignID, "-i", signIdent, tmp); err != nil {
		return fmt.Errorf("codesign: %v: %s", err, out)
	}
	return os.Rename(tmp, path)
}
