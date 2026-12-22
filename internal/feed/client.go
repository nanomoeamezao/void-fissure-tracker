package feed

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
	"voidfissures/internal/fissure"
)

const URL = "https://api.warframe.com/cdn/worldState.php"

type Client struct {
	HTTP    *http.Client
	URL     string
	Catalog fissure.Catalog
}

func (c Client) Fetch(parent context.Context) (Snapshot, time.Duration, error) {
	ctx, cancel := context.WithTimeout(parent, 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL, nil)
	if err != nil {
		return Snapshot{}, 0, err
	}
	req.Header.Set("User-Agent", "VoidFissures/1.0 (Windows)")
	res, err := c.HTTP.Do(req)
	if err != nil {
		return Snapshot{}, 0, err
	}
	defer res.Body.Close()
	delay := retryDelay(res.Header)
	if res.StatusCode/100 != 2 {
		return Snapshot{}, delay, fmt.Errorf("worldstate HTTP %d", res.StatusCode)
	}
	const limit = 8 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return Snapshot{}, delay, err
	}
	if len(body) > limit {
		return Snapshot{}, delay, errors.New("worldstate too large")
	}
	s, err := Decode(body, c.Catalog)
	return s, delay, err
}
func seconds(s string) time.Duration {
	n, err := strconv.ParseUint(strings.Trim(s, " \""), 10, 32)
	if err != nil {
		return 0
	}
	return time.Duration(n) * time.Second
}
func retryDelay(h http.Header) time.Duration {
	raw := h.Get("Retry-After")
	d := seconds(raw)
	if at, err := http.ParseTime(raw); err == nil {
		d = max(d, time.Until(at))
	}
	for _, part := range strings.Split(h.Get("Cache-Control"), ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(part), "=")
		if strings.EqualFold(key, "max-age") {
			d = max(d, seconds(value)-seconds(h.Get("Age")))
		}
	}
	return d
}
