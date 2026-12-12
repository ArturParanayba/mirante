package agent

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Push sends a value to the server for the "Valor" widget: `mirante push vendas 42`. An empty value removes it.
func Push(key, value string) error {
	cfg, err := LoadConfig()
	if err != nil {
		return err
	}
	c, err := cfg.client(10 * time.Second)
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]string{"key": key, "value": value})
	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(cfg.Server, "/")+"/agent/v1/values", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("servidor fora do ar: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		var e struct{ Error string }
		b, _ := io.ReadAll(io.LimitReader(res.Body, 4096))
		_ = json.Unmarshal(b, &e)
		if e.Error == "" {
			e.Error = res.Status
		}
		return fmt.Errorf("%s", e.Error)
	}
	return nil
}
