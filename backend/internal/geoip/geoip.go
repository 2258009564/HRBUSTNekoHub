// Package geoip resolves an IP address to a human readable location through a
// configurable HTTP API. Lookups are cached in memory, bounded in time and
// fail soft: an unreachable provider only means the audit log shows the bare
// IP, never an error to the caller.
package geoip

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	maxBodyBytes   = 64 << 10
	maxCacheEntry  = 8192
	defaultWorkers = 6
	failureTTL     = 5 * time.Minute
)

// Location is the resolved geographic information for one IP address.
type Location struct {
	Country string `json:"country,omitempty"`
	Region  string `json:"region,omitempty"`
	City    string `json:"city,omitempty"`
	ISP     string `json:"isp,omitempty"`
	// Display is the pre-joined, human readable form, e.g.
	// "中国 黑龙江省 哈尔滨市 · 中国联通".
	Display string `json:"display"`
	// Private marks loopback/LAN addresses that are never looked up.
	Private bool `json:"private,omitempty"`
}

type cacheEntry struct {
	location Location
	expires  time.Time
}

// Resolver performs best-effort IP geolocation with an in-memory TTL cache.
type Resolver struct {
	client   *http.Client
	template string
	ttl      time.Duration
	now      func() time.Time

	mu    sync.Mutex
	cache map[string]cacheEntry
}

// New returns a resolver for the given URL template (must contain "{ip}").
// An empty template or one without the placeholder disables lookups and New
// returns nil, so callers can treat nil as "feature off".
func New(template string, timeout, ttl time.Duration) *Resolver {
	template = strings.TrimSpace(template)
	if template == "" || !strings.Contains(template, "{ip}") {
		return nil
	}
	if timeout <= 0 {
		timeout = 1500 * time.Millisecond
	}
	if ttl <= 0 {
		ttl = 24 * time.Hour
	}
	return &Resolver{
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				Proxy:                 http.ProxyFromEnvironment,
				MaxIdleConns:          16,
				IdleConnTimeout:       90 * time.Second,
				TLSHandshakeTimeout:   timeout,
				ResponseHeaderTimeout: timeout,
			},
		},
		template: template,
		ttl:      ttl,
		now:      time.Now,
		cache:    make(map[string]cacheEntry),
	}
}

// Enabled reports whether lookups are configured.
func (r *Resolver) Enabled() bool { return r != nil }

// Lookup resolves one IP. It returns a zero Location when the IP is invalid or
// the provider could not answer.
func (r *Resolver) Lookup(ctx context.Context, raw string) Location {
	ip := net.ParseIP(strings.TrimSpace(raw))
	if ip == nil {
		return Location{}
	}
	if isPrivate(ip) {
		return Location{Display: "内网地址", Private: true}
	}
	key := ip.String()
	if loc, ok := r.get(key); ok {
		return loc
	}
	loc, ok := r.fetch(ctx, key)
	if !ok {
		r.put(key, Location{}, failureTTL)
		return Location{}
	}
	r.put(key, loc, r.ttl)
	return loc
}

// LookupMany resolves a batch of IPs concurrently and returns them keyed by
// the original string, so callers can enrich a list without serial latency.
func (r *Resolver) LookupMany(ctx context.Context, ips []string) map[string]Location {
	out := make(map[string]Location, len(ips))
	if r == nil {
		return out
	}
	unique := make(map[string]struct{}, len(ips))
	for _, ip := range ips {
		ip = strings.TrimSpace(ip)
		if ip != "" {
			unique[ip] = struct{}{}
		}
	}
	if len(unique) == 0 {
		return out
	}

	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		sem     = make(chan struct{}, defaultWorkers)
		pending = make([]string, 0, len(unique))
	)
	for ip := range unique {
		mu.Lock()
		if loc, ok := r.get(ip); ok {
			out[ip] = loc
			mu.Unlock()
			continue
		}
		mu.Unlock()
		pending = append(pending, ip)
	}
	for _, ip := range pending {
		wg.Add(1)
		go func(ip string) {
			defer wg.Done()
			select {
			case sem <- struct{}{}:
				defer func() { <-sem }()
			case <-ctx.Done():
				return
			}
			loc := r.Lookup(ctx, ip)
			mu.Lock()
			out[ip] = loc
			mu.Unlock()
		}(ip)
	}
	wg.Wait()
	return out
}

func (r *Resolver) get(key string) (Location, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entry, ok := r.cache[key]
	if !ok || r.now().After(entry.expires) {
		return Location{}, false
	}
	return entry.location, true
}

func (r *Resolver) put(key string, loc Location, ttl time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.cache) >= maxCacheEntry {
		now := r.now()
		for k, entry := range r.cache {
			if now.After(entry.expires) {
				delete(r.cache, k)
			}
		}
		if len(r.cache) >= maxCacheEntry {
			r.cache = make(map[string]cacheEntry)
		}
	}
	r.cache[key] = cacheEntry{location: loc, expires: r.now().Add(ttl)}
}

func (r *Resolver) fetch(ctx context.Context, ip string) (Location, bool) {
	endpoint := strings.ReplaceAll(r.template, "{ip}", url.PathEscape(ip))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return Location{}, false
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "hrbust-nekohub-audit/1.0")

	resp, err := r.client.Do(req)
	if err != nil {
		return Location{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Location{}, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return Location{}, false
	}

	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return Location{}, false
	}
	if failed(payload) {
		return Location{}, false
	}
	loc := Location{
		Country: pick(payload, countryKeys),
		Region:  pick(payload, regionKeys),
		City:    pick(payload, cityKeys),
		ISP:     pick(payload, ispKeys),
	}
	loc.Display = join(loc.Country, loc.Region, loc.City, loc.ISP)
	if loc.Display == "" {
		return Location{}, false
	}
	return loc, true
}

// Field candidates across the common free providers (ipwho.is, ip-api.com,
// ipinfo.io, ip.useragentinfo.com, vore.top). Paths are dot separated and
// matched case-insensitively.
var (
	countryKeys = []string{"country", "country_name", "country.name", "data.country", "ipdata.info1"}
	regionKeys  = []string{"region", "region_name", "regionname", "province", "data.region", "ipdata.info2"}
	cityKeys    = []string{"city", "city_name", "data.city", "ipdata.info3"}
	ispKeys     = []string{"isp", "connection.isp", "connection.org", "org", "data.isp", "ipdata.isp"}
)

func failed(payload map[string]any) bool {
	if v, ok := payload["success"]; ok {
		if b, ok := v.(bool); ok && !b {
			return true
		}
	}
	if v, ok := payload["status"]; ok {
		if s, ok := v.(string); ok && strings.EqualFold(s, "fail") {
			return true
		}
	}
	return false
}

func pick(payload map[string]any, paths []string) string {
	for _, path := range paths {
		if v := walk(payload, path); v != "" {
			return v
		}
	}
	return ""
}

func walk(payload map[string]any, path string) string {
	var current any = payload
	for _, segment := range strings.Split(path, ".") {
		m, ok := current.(map[string]any)
		if !ok {
			return ""
		}
		found := false
		for key, value := range m {
			if strings.EqualFold(key, segment) {
				current = value
				found = true
				break
			}
		}
		if !found {
			return ""
		}
	}
	switch v := current.(type) {
	case string:
		return strings.TrimSpace(v)
	case map[string]any:
		if name, ok := v["name"].(string); ok {
			return strings.TrimSpace(name)
		}
	}
	return ""
}

func join(country, region, city, isp string) string {
	seen := make(map[string]struct{}, 4)
	address := make([]string, 0, 3)
	for _, part := range []string{country, region, city} {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if _, dup := seen[part]; dup {
			continue
		}
		seen[part] = struct{}{}
		address = append(address, part)
	}
	head := strings.Join(address, " ")

	isp = strings.TrimSpace(isp)
	if isp == "" {
		return head
	}
	if _, dup := seen[isp]; dup {
		return head
	}
	if head == "" {
		return isp
	}
	// The ISP is not part of the address; keep it visually separate.
	return head + " · " + isp
}

func isPrivate(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast()
}
