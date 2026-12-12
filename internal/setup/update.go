package setup

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/ArturParanayba/mirante/internal/agent"
)

// Updating from the setup page: the latest GitHub release, checked against its SHA256SUMS, replaces the running
// binary (the old one stays next to it as .prev), is signed on the Mac and the services restart.

const releaseRepo = "ArturParanayba/mirante"

type UpdateInfo struct {
	Current  string `json:"current"`
	Latest   string `json:"latest"`
	State    string `json:"state"` // new | current | ahead | dev | error
	Notes    string `json:"notes"`
	URL      string `json:"url"`
	Date     string `json:"date"`
	Err      string `json:"err,omitempty"`
	Path     string `json:"path"`
	Writable bool   `json:"writable"`
	Prev     string `json:"prev,omitempty"` // version of the backup left by the last update
}

type release struct {
	Tag       string    `json:"tag_name"`
	Body      string    `json:"body"`
	URL       string    `json:"html_url"`
	Published time.Time `json:"published_at"`
	Assets    []struct {
		Name string `json:"name"`
		URL  string `json:"browser_download_url"`
	} `json:"assets"`
}

var webc = &http.Client{Timeout: 2 * time.Minute}

func getRelease(ctx context.Context, which string) (*release, error) {
	cctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(cctx, http.MethodGet, "https://api.github.com/repos/"+releaseRepo+"/releases/"+which, nil)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Mirante")
	res, err := webc.Do(req)
	if err != nil {
		return nil, errors.New("sem conexão com o GitHub")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("o GitHub respondeu %s", res.Status)
	}
	var r release
	if err := json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&r); err != nil {
		return nil, errors.New("resposta inesperada do GitHub")
	}
	return &r, nil
}

var verRe = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)(?:-(\d+)-g[0-9a-f]+)?(?:-dirty)?$`)

// parseVer reads v1.2.3 and what `git describe` gives after it (v1.2.3-4-gabc: four commits ahead).
func parseVer(v string) ([4]int, bool) {
	m := verRe.FindStringSubmatch(strings.TrimSpace(v))
	if m == nil {
		return [4]int{}, false
	}
	var n [4]int
	for i := 0; i < 4; i++ {
		n[i], _ = strconv.Atoi(m[i+1])
	}
	return n, true
}

func compareVer(a, b [4]int) int {
	for i := range a {
		if a[i] != b[i] {
			if a[i] < b[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func CheckUpdate(ctx context.Context) UpdateInfo {
	path := exePath()
	u := UpdateInfo{Current: agent.Version, Path: path, Writable: dirWritable(filepath.Dir(path))}
	if _, err := os.Stat(path + ".prev"); err == nil {
		if out, err := run(ctx, path+".prev", "version"); err == nil {
			u.Prev = strings.TrimSpace(out)
		}
	}
	r, err := getRelease(ctx, "latest")
	if err != nil {
		u.State, u.Err = "error", err.Error()
		return u
	}
	u.Latest, u.Notes, u.URL = r.Tag, strings.TrimSpace(r.Body), r.URL
	if len(u.Notes) > 4000 {
		u.Notes = u.Notes[:4000] + "…"
	}
	if !r.Published.IsZero() {
		u.Date = r.Published.Format("02/01/2006")
	}
	cur, ok1 := parseVer(u.Current)
	lat, ok2 := parseVer(u.Latest)
	switch {
	case !ok1 || !ok2:
		u.State = "dev"
	case compareVer(cur, lat) < 0:
		u.State = "new"
	case compareVer(cur, lat) == 0:
		u.State = "current"
	default:
		u.State = "ahead"
	}
	return u
}

func dirWritable(d string) bool {
	f, err := os.CreateTemp(d, ".mirante-w-*")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

// Update installs the release tag (the latest when empty) and restarts the services. It returns the new version.
func Update(ctx context.Context, tag string) (string, error) {
	path := exePath()
	if path == "" || !dirWritable(filepath.Dir(path)) {
		return "", fmt.Errorf("sem permissão para trocar %s", path)
	}
	which := "latest"
	if tag != "" {
		if _, ok := parseVer(tag); !ok {
			return "", errors.New("versão inválida")
		}
		which = "tags/" + tag
	}
	r, err := getRelease(ctx, which)
	if err != nil {
		return "", err
	}
	name := "mirante-" + runtime.GOOS + "-" + runtime.GOARCH
	var binURL, sumURL string
	for _, a := range r.Assets {
		if a.Name == name {
			binURL = a.URL
		}
		if a.Name == "SHA256SUMS" {
			sumURL = a.URL
		}
	}
	if binURL == "" || sumURL == "" {
		return "", fmt.Errorf("a versão %s não tem o arquivo %s", r.Tag, name)
	}
	sums, err := download(ctx, sumURL, 1<<16, nil)
	if err != nil {
		return "", err
	}
	want := ""
	for _, l := range strings.Split(string(sums), "\n") {
		if f := strings.Fields(l); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			want = strings.ToLower(f[0])
		}
	}
	if len(want) != 64 {
		return "", errors.New("o SHA256SUMS da versão não lista este arquivo")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".mirante-update-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	h := sha256.New()
	if _, err := download(ctx, binURL, 200<<20, io.MultiWriter(tmp, h)); err != nil {
		tmp.Close()
		return "", err
	}
	tmp.Close()
	if hex.EncodeToString(h.Sum(nil)) != want {
		return "", errors.New("o arquivo baixado não confere com o SHA256SUMS: nada foi trocado")
	}
	if err := os.Chmod(tmp.Name(), 0o755); err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" && hasIdentity(ctx) { // the Mac keeps its permissions only with the same signature
		if out, err := run(ctx, "/usr/bin/codesign", "-f", "-s", SignID, "-i", signIdent, tmp.Name()); err != nil {
			return "", fmt.Errorf("não consegui assinar: %s", out)
		}
	}
	ver, err := run(ctx, tmp.Name(), "version")
	if err != nil {
		return "", errors.New("o binário novo não rodou neste computador: nada foi trocado")
	}
	if err := swapIn(path, tmp.Name()); err != nil {
		return "", err
	}
	restartAll(ctx)
	return strings.TrimSpace(ver), nil
}

// swapIn keeps the current binary as .prev and puts the new one in its place.
func swapIn(path, fresh string) error {
	if err := os.Rename(path, path+".prev"); err != nil {
		return err
	}
	if err := os.Rename(fresh, path); err != nil {
		_ = os.Rename(path+".prev", path)
		return err
	}
	return nil
}

// Rollback goes back to the binary the last update replaced.
func Rollback(ctx context.Context) (string, error) {
	path := exePath()
	prev := path + ".prev"
	if _, err := os.Stat(prev); err != nil {
		return "", errors.New("não há versão anterior guardada")
	}
	tmp := path + ".swap"
	if err := os.Rename(path, tmp); err != nil {
		return "", err
	}
	if err := os.Rename(prev, path); err != nil {
		_ = os.Rename(tmp, path)
		return "", err
	}
	_ = os.Rename(tmp, prev)
	restartAll(ctx)
	out, _ := run(ctx, path, "version")
	return strings.TrimSpace(out), nil
}

func restartAll(ctx context.Context) {
	for _, role := range []string{"server", "agent"} {
		_ = RestartService(ctx, role)
	}
}

func download(ctx context.Context, url string, max int64, w io.Writer) ([]byte, error) {
	if !strings.HasPrefix(url, "https://github.com/"+releaseRepo+"/releases/download/") {
		return nil, errors.New("endereço de download inesperado")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("User-Agent", "Mirante")
	res, err := webc.Do(req)
	if err != nil {
		return nil, errors.New("não consegui baixar do GitHub")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("o GitHub respondeu %s", res.Status)
	}
	if w == nil {
		return io.ReadAll(io.LimitReader(res.Body, max))
	}
	n, err := io.Copy(w, io.LimitReader(res.Body, max+1))
	if err != nil {
		return nil, errors.New("o download parou no meio")
	}
	if n > max {
		return nil, errors.New("arquivo grande demais")
	}
	return nil, nil
}
