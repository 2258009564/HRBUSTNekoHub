package moderation

import (
	"context"
	"encoding/json"
	"hrbust-nekohub/internal/model"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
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

func TestUsageLoggingAndReportReview(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.Major{}, &model.Material{}, &model.Comment{}, &model.Report{}, &model.AIUsageLog{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	u := model.User{Email: "u@test.com", PasswordHash: "x", Nickname: "U", IsVerified: true}
	db.Create(&u)
	maj := model.Major{College: "C", Code: "C", Name: "N"}
	db.Create(&maj)
	mat := model.Material{Title: "高数", MajorID: &maj.ID, CourseName: "高数", FileName: "a.pdf", FileExt: "PDF", BucketID: "b", StorageKey: "k", UploaderID: u.ID, Status: model.MaterialStatusActive, CommentCount: 1}
	db.Create(&mat)
	cmt := model.Comment{MaterialID: mat.ID, UserID: u.ID, Content: "加微信代考包过", Status: model.CommentStatusActive}
	db.Create(&cmt)
	cmtID := cmt.ID
	rep := model.Report{TargetType: model.ReportTargetComment, MaterialID: mat.ID, CommentID: &cmtID, TargetAuthorID: u.ID, TargetSnippet: cmt.Content, ReporterID: u.ID, ReasonType: "spam", Status: model.ReportStatusPending}
	db.Create(&rep)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": `{"decision":"violation","reason":"代考广告引流"}`}},
			},
			"usage": map[string]any{
				"prompt_tokens":     200,
				"completion_tokens": 20,
				"total_tokens":      220,
				"prompt_tokens_details": map[string]any{
					"cached_tokens": 120,
				},
			},
		})
	}))
	defer srv.Close()

	svc := NewService(db, Config{
		Enabled: true,
		BaseURL: srv.URL + "/v1",
		APIKey:  "test-key",
		Model:   "mimo-v2.6-flash",
		Timeout: 2 * time.Second,
	})
	if err := svc.ReviewReport(context.Background(), rep.ID); err != nil {
		t.Fatalf("ReviewReport failed: %v", err)
	}

	var updatedRep model.Report
	db.First(&updatedRep, rep.ID)
	if updatedRep.AIReviewStatus != "violation" || updatedRep.AIReviewReason != "代考广告引流" {
		t.Fatalf("unexpected report AI review fields: %+v", updatedRep)
	}

	var updatedCmt model.Comment
	db.First(&updatedCmt, cmt.ID)
	if updatedCmt.Status != model.CommentStatusHidden {
		t.Fatalf("expected comment hidden by report AI review, got %s", updatedCmt.Status)
	}

	var usage model.AIUsageLog
	if err := db.First(&usage).Error; err != nil {
		t.Fatalf("expected AIUsageLog recorded: %v", err)
	}
	if usage.Scene != "report_review" || usage.PromptTokens != 200 || usage.CachedTokens != 120 || usage.CompletionTokens != 20 || !usage.Success {
		t.Fatalf("unexpected usage log: %+v", usage)
	}
}

func TestEvaluateBeforeCreateTimeoutRequiresResend(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(400 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": `{"flagged":false,"reason":""}`}},
			},
		})
	}))
	defer srv.Close()

	svc := NewService(nil, Config{
		Enabled: true,
		BaseURL: srv.URL + "/v1",
		APIKey:  "test-key",
		Model:   "xing4.1-preview",
		Timeout: 100 * time.Millisecond,
	})

	out := svc.EvaluateBeforeCreate(context.Background(), "正常评论")
	if out.Decision != DecisionRetry {
		t.Fatalf("expected DecisionRetry on moderation timeout, got %+v", out)
	}
	if out.Reason == "" {
		t.Fatalf("expected a retry reason")
	}
}

func TestDisableThinkingRequestField(t *testing.T) {
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"content": `{"flagged":false,"reason":""}`}},
			},
		})
	}))
	defer srv.Close()

	newSvc := func(disable bool) *Service {
		return NewService(nil, Config{
			Enabled:         true,
			BaseURL:         srv.URL + "/v1",
			APIKey:          "test-key",
			Model:           "xing4.1-preview",
			Timeout:         2 * time.Second,
			DisableThinking: disable,
		})
	}

	if _, err := newSvc(true).Evaluate(context.Background(), "正常评论"); err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	thinking, ok := gotBody["thinking"].(map[string]any)
	if !ok || thinking["type"] != "disabled" {
		t.Fatalf("expected thinking.type=disabled in request body, got %+v", gotBody["thinking"])
	}

	gotBody = nil
	if _, err := newSvc(false).Evaluate(context.Background(), "正常评论"); err != nil {
		t.Fatalf("Evaluate failed: %v", err)
	}
	if _, exists := gotBody["thinking"]; exists {
		t.Fatalf("expected thinking field omitted when disabled, got %+v", gotBody["thinking"])
	}
}
