package metrics

import (
	"math"
	"sort"
	"strings"
	"sync"
	"time"
)

var latencyBoundsMS = []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}

type routeStat struct {
	Requests     int64
	ClientErrors int64
	ServerErrors int64
}

type RouteError struct {
	Route        string `json:"route"`
	Count        int64  `json:"count"`
	ServerErrors int64  `json:"server_errors"`
}

// Snapshot is the JSON shape consumed by the admin dashboard.
type Snapshot struct {
	Since                time.Time    `json:"since"`
	UptimeSeconds        int64        `json:"uptime_seconds"`
	RequestsTotal        int64        `json:"requests_total"`
	Status2xx            int64        `json:"status_2xx"`
	Status3xx            int64        `json:"status_3xx"`
	Status4xx            int64        `json:"status_4xx"`
	Status5xx            int64        `json:"status_5xx"`
	ErrorRatePercent     float64      `json:"error_rate_percent"`
	LatencyP50MS         float64      `json:"latency_p50_ms"`
	LatencyP95MS         float64      `json:"latency_p95_ms"`
	LatencyP99MS         float64      `json:"latency_p99_ms"`
	RateLimitedTotal     int64        `json:"rate_limited_total"`
	UploadPresignSuccess int64        `json:"upload_presign_success"`
	UploadPresignFailed  int64        `json:"upload_presign_failed"`
	UploadConfirmSuccess int64        `json:"upload_confirm_success"`
	UploadConfirmFailed  int64        `json:"upload_confirm_failed"`
	DownloadTotal        int64        `json:"download_total"`
	PreviewTotal         int64        `json:"preview_total"`
	TopErrorRoutes       []RouteError `json:"top_error_routes"`
}

// Collector aggregates request metrics in-process. Counters reset when the
// process restarts; the dashboard labels the window as "since start".
type Collector struct {
	mu        sync.Mutex
	since     time.Time
	total     int64
	status2xx int64
	status3xx int64
	status4xx int64
	status5xx int64
	rateLimit int64

	latencies [11]int64 // one bucket per bound, last is +Inf

	presignOK  int64
	presignBad int64
	confirmOK  int64
	confirmBad int64
	downloads  int64
	previews   int64

	routes map[string]*routeStat
}

func New() *Collector {
	return &Collector{since: time.Now(), routes: make(map[string]*routeStat)}
}

// Observe records one completed request. path should be the route template
// (gin FullPath), not the raw URL, to keep cardinality bounded.
func (c *Collector) Observe(method, path string, status int, latency time.Duration) {
	if c == nil {
		return
	}
	if method == "" || path == "" {
		path = "unmatched"
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	c.total++
	switch {
	case status >= 500:
		c.status5xx++
	case status >= 400:
		c.status4xx++
	case status >= 300:
		c.status3xx++
	default:
		c.status2xx++
	}
	if status == 429 {
		c.rateLimit++
	}
	c.latencies[bucketIndex(float64(latency.Milliseconds()))]++

	key := strings.ToUpper(method) + " " + path
	rs := c.routes[key]
	if rs == nil {
		rs = &routeStat{}
		c.routes[key] = rs
	}
	rs.Requests++
	if status >= 500 {
		rs.ServerErrors++
	} else if status >= 400 {
		rs.ClientErrors++
	}

	c.countEndpoint(path, status)
}

func (c *Collector) countEndpoint(path string, status int) {
	ok := status >= 200 && status < 300
	switch path {
	case "/api/materials/presign-upload", "/api/agent/uploads/presign":
		if ok {
			c.presignOK++
		} else {
			c.presignBad++
		}
	case "/api/materials/:id/confirm", "/api/agent/uploads/:id/confirm":
		if ok {
			c.confirmOK++
		} else {
			c.confirmBad++
		}
	case "/api/materials/:id/download", "/api/agent/materials/:id/download":
		if ok {
			c.downloads++
		}
	case "/api/materials/:id/preview", "/api/agent/materials/:id/preview":
		if ok {
			c.previews++
		}
	}
}

func bucketIndex(ms float64) int {
	for i, bound := range latencyBoundsMS {
		if ms <= bound {
			return i
		}
	}
	return len(latencyBoundsMS)
}

func (c *Collector) Snapshot() Snapshot {
	if c == nil {
		return Snapshot{Since: time.Now(), TopErrorRoutes: []RouteError{}}
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	snap := Snapshot{
		Since:                c.since,
		UptimeSeconds:        int64(time.Since(c.since).Seconds()),
		RequestsTotal:        c.total,
		Status2xx:            c.status2xx,
		Status3xx:            c.status3xx,
		Status4xx:            c.status4xx,
		Status5xx:            c.status5xx,
		RateLimitedTotal:     c.rateLimit,
		UploadPresignSuccess: c.presignOK,
		UploadPresignFailed:  c.presignBad,
		UploadConfirmSuccess: c.confirmOK,
		UploadConfirmFailed:  c.confirmBad,
		DownloadTotal:        c.downloads,
		PreviewTotal:         c.previews,
		TopErrorRoutes:       []RouteError{},
	}
	if c.total > 0 {
		snap.ErrorRatePercent = round2(float64(c.status5xx) / float64(c.total) * 100)
	}
	snap.LatencyP50MS = percentile(c.latencies[:], c.total, 0.50)
	snap.LatencyP95MS = percentile(c.latencies[:], c.total, 0.95)
	snap.LatencyP99MS = percentile(c.latencies[:], c.total, 0.99)

	for key, rs := range c.routes {
		errs := rs.ClientErrors + rs.ServerErrors
		if errs == 0 {
			continue
		}
		snap.TopErrorRoutes = append(snap.TopErrorRoutes, RouteError{
			Route:        key,
			Count:        errs,
			ServerErrors: rs.ServerErrors,
		})
	}
	sort.Slice(snap.TopErrorRoutes, func(i, j int) bool {
		if snap.TopErrorRoutes[i].Count != snap.TopErrorRoutes[j].Count {
			return snap.TopErrorRoutes[i].Count > snap.TopErrorRoutes[j].Count
		}
		return snap.TopErrorRoutes[i].Route < snap.TopErrorRoutes[j].Route
	})
	if len(snap.TopErrorRoutes) > 5 {
		snap.TopErrorRoutes = snap.TopErrorRoutes[:5]
	}
	return snap
}

// percentile returns the upper bound of the bucket containing the requested
// percentile. It is intentionally approximate and costs O(buckets).
func percentile(counts []int64, total int64, p float64) float64 {
	if total <= 0 {
		return 0
	}
	threshold := int64(math.Ceil(float64(total) * p))
	var cumulative int64
	for i, n := range counts {
		cumulative += n
		if cumulative >= threshold {
			if i < len(latencyBoundsMS) {
				return latencyBoundsMS[i]
			}
			return 5000
		}
	}
	return 5000
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
