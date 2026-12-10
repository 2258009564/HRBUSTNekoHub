package geoip

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewDisabledWithoutPlaceholder(t *testing.T) {
	if r := New("", time.Second, time.Hour); r != nil {
		t.Fatal("expected nil resolver for empty template")
	}
	if r := New("https://example.com/json", time.Second, time.Hour); r != nil {
		t.Fatal("expected nil resolver without {ip} placeholder")
	}
}

func TestLookupParsesIPWhoIsShape(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		if got := r.URL.Path; got != "/203.0.113.9" {
			t.Errorf("path = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ip":"203.0.113.9","success":true,"country":"中国","region":"黑龙江省","city":"哈尔滨市","connection":{"isp":"中国联通"}}`))
	}))
	defer srv.Close()

	r := New(srv.URL+"/{ip}?lang=zh-CN", time.Second, time.Hour)
	loc := r.Lookup(context.Background(), "203.0.113.9")
	if loc.Display != "中国 黑龙江省 哈尔滨市 · 中国联通" {
		t.Fatalf("display = %q", loc.Display)
	}
	if loc.Country != "中国" || loc.City != "哈尔滨市" || loc.ISP != "中国联通" {
		t.Fatalf("location = %+v", loc)
	}

	// Second lookup must be served from cache.
	r.Lookup(context.Background(), "203.0.113.9")
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("provider hits = %d, want 1", got)
	}
}

func TestLookupParsesFlatShape(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":200,"country":"中国","province":"黑龙江省","city":"哈尔滨市","isp":"中国电信"}`))
	}))
	defer srv.Close()

	r := New(srv.URL+"/json?ip={ip}", time.Second, time.Hour)
	loc := r.Lookup(context.Background(), "198.51.100.7")
	if loc.Region != "黑龙江省" || loc.Display != "中国 黑龙江省 哈尔滨市 · 中国电信" {
		t.Fatalf("location = %+v", loc)
	}
}

func TestLookupPrivateAddressSkipsProvider(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	r := New(srv.URL+"/{ip}", time.Second, time.Hour)
	for _, ip := range []string{"127.0.0.1", "172.20.0.1", "10.1.2.3", "192.168.1.1"} {
		loc := r.Lookup(context.Background(), ip)
		if !loc.Private || loc.Display != "内网地址" {
			t.Fatalf("%s location = %+v", ip, loc)
		}
	}
	if got := atomic.LoadInt32(&hits); got != 0 {
		t.Fatalf("provider hits = %d, want 0", got)
	}
}

func TestLookupCachesFailures(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	r := New(srv.URL+"/{ip}", time.Second, time.Hour)
	for i := 0; i < 3; i++ {
		if loc := r.Lookup(context.Background(), "203.0.113.9"); loc.Display != "" {
			t.Fatalf("expected empty location, got %+v", loc)
		}
	}
	if got := atomic.LoadInt32(&hits); got != 1 {
		t.Fatalf("provider hits = %d, want 1", got)
	}
}

func TestLookupManyDedupes(t *testing.T) {
	var hits int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		_, _ = w.Write([]byte(`{"country":"中国","city":"哈尔滨市"}`))
	}))
	defer srv.Close()

	r := New(srv.URL+"/{ip}", time.Second, time.Hour)
	out := r.LookupMany(context.Background(), []string{"203.0.113.9", "203.0.113.9", "198.51.100.7"})
	if len(out) != 2 {
		t.Fatalf("results = %v", out)
	}
	if got := atomic.LoadInt32(&hits); got != 2 {
		t.Fatalf("provider hits = %d, want 2", got)
	}
}
