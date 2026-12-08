package moderation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseVerdictJSON(t *testing.T) {
	v, err := parseVerdictJSON("```json\n{\"flagged\": true, \"reason\": \"疑似广告引流\"}\n```")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !v.Flagged || v.Reason != "疑似广告引流" {
		t.Fatalf("unexpected verdict: %+v", v)
	}
}

func TestEvaluateOpenAICompatibleEndpoint(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("unexpected auth header: %s", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": `{"flagged":true,"reason":"包含微信号引流"}`}},
			},
		})
	}))
	defer srv.Close()

	svc := NewService(nil, Config{
		Enabled: true,
		BaseURL: srv.URL + "/v1",
		APIKey:  "test-key",
		Model:   "gpt-4o-mini",
		Timeout: 2 * time.Second,
	})
	verdict, err := svc.Evaluate(context.Background(), "加微信12345买答案")
	if err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if !verdict.Flagged || verdict.Reason != "包含微信号引流" {
		t.Fatalf("unexpected verdict: %+v", verdict)
	}
}

func TestEvaluateBeforeCreateDecisions(t *testing.T) {
	mode := "unparseable"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch mode {
		case "unparseable":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{
					{"message": map[string]any{"content": "抱歉，我无法判断此内容"}},
				},
			})
		case "flagged":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"choices": []map[string]any{
					{"message": map[string]any{"content": `{"flagged":true,"reason":"包含违禁词"}`}},
				},
			})
		case "policy_reject":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":"content_filter","message":"Input rejected by safety policy"}}`))
		case "server_error":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"upstream timeout"}`))
		}
	}))
	defer srv.Close()

	svc := NewService(nil, Config{
		Enabled: true,
		BaseURL: srv.URL + "/v1",
		APIKey:  "test-key",
		Model:   "gpt-4o-mini",
		Timeout: 2 * time.Second,
	})

	if out := svc.EvaluateBeforeCreate(context.Background(), "test"); out.Decision != DecisionHide {
		t.Fatalf("expected DecisionHide for unparseable output, got %+v", out)
	}

	mode = "flagged"
	if out := svc.EvaluateBeforeCreate(context.Background(), "test"); out.Decision != DecisionReject {
		t.Fatalf("expected DecisionReject for flagged output, got %+v", out)
	}

	mode = "policy_reject"
	if out := svc.EvaluateBeforeCreate(context.Background(), "test"); out.Decision != DecisionReject {
		t.Fatalf("expected DecisionReject for provider content_filter, got %+v", out)
	}

	mode = "server_error"
	if out := svc.EvaluateBeforeCreate(context.Background(), "test"); out.Decision != DecisionAllow {
		t.Fatalf("expected DecisionAllow fail-open on 5xx, got %+v", out)
	}
}
