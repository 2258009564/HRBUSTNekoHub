package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/verification"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type stubMailSender struct {
	enabled bool
	sent    []struct {
		to   string
		code string
	}
}

func (s *stubMailSender) Enabled() bool { return s != nil && s.enabled }

func (s *stubMailSender) SendVerificationCode(_ context.Context, to, code string) error {
	s.sent = append(s.sent, struct {
		to   string
		code string
	}{to: to, code: code})
	return nil
}

func (s *stubMailSender) SendCampusVerificationCode(_ context.Context, to, code string) error {
	s.sent = append(s.sent, struct {
		to   string
		code string
	}{to: to, code: code})
	return nil
}

func setupHandlerTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite db failed: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}, &model.EmailCode{}, &model.Major{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}
	return db
}

func TestVerificationHandlerFlowAndSecurity(t *testing.T) {
	db := setupHandlerTestDB(t)
	mail := &stubMailSender{enabled: true}
	svc := verification.NewService(db, "handler-salt", mail)
	vh := NewVerificationHandler(svc)

	u1 := model.User{Email: "u1@qq.com", PasswordHash: "x", Nickname: "学生1", Role: model.RoleUser}
	u2 := model.User{Email: "u2@qq.com", PasswordHash: "x", Nickname: "学生2", Role: model.RoleUser}
	if err := db.Create(&u1).Error; err != nil {
		t.Fatalf("create u1 failed: %v", err)
	}
	if err := db.Create(&u2).Error; err != nil {
		t.Fatalf("create u2 failed: %v", err)
	}

	var currentUser *model.User
	r := gin.New()
	r.Use(func(c *gin.Context) {
		if currentUser != nil {
			c.Set(middleware.ContextUserKey, currentUser)
		}
		c.Next()
	})
	r.GET("/auth/verification/methods", vh.ListMethods)
	r.POST("/auth/verification/edu/send-code", vh.SendEduCode)
	r.POST("/auth/verification/verify", vh.Verify)

	currentUser = &u1

	// 1. ListMethods exposes edu_email (available) and sso (unavailable), never manual.
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/auth/verification/methods", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET methods status = %d, want 200", w.Code)
	}
	var methodsResp struct {
		Items []verification.ProviderInfo `json:"items"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &methodsResp); err != nil {
		t.Fatalf("unmarshal methods failed: %v", err)
	}
	if len(methodsResp.Items) != 2 || methodsResp.Items[0].Method != model.VerificationMethodEduEmail || methodsResp.Items[1].Method != model.VerificationMethodSSO {
		t.Fatalf("unexpected methods: %+v", methodsResp.Items)
	}

	// 2. Non-campus email is rejected with 400.
	reqBad := httptest.NewRequest(http.MethodPost, "/auth/verification/edu/send-code", bytes.NewBufferString(`{"edu_email":"2023010101@qq.com"}`))
	reqBad.Header.Set("Content-Type", "application/json")
	wBad := httptest.NewRecorder()
	r.ServeHTTP(wBad, reqBad)
	if wBad.Code != http.StatusBadRequest {
		t.Fatalf("non-edu email status = %d, want 400", wBad.Code)
	}

	// 3. Regular user cannot invoke manual method through self-service endpoint.
	reqManual := httptest.NewRequest(http.MethodPost, "/auth/verification/verify", bytes.NewBufferString(`{"method":"manual","student_id":"2023010101"}`))
	reqManual.Header.Set("Content-Type", "application/json")
	wManual := httptest.NewRecorder()
	r.ServeHTTP(wManual, reqManual)
	if wManual.Code != http.StatusBadRequest {
		t.Fatalf("manual via self-service status = %d, want 400", wManual.Code)
	}

	// 4. Send edu code and verify u1.
	reqSend := httptest.NewRequest(http.MethodPost, "/auth/verification/edu/send-code", bytes.NewBufferString(`{"edu_email":"2023010101@stu.hrbust.edu.cn"}`))
	reqSend.Header.Set("Content-Type", "application/json")
	wSend := httptest.NewRecorder()
	r.ServeHTTP(wSend, reqSend)
	if wSend.Code != http.StatusOK {
		t.Fatalf("send-code status = %d, body=%s", wSend.Code, wSend.Body.String())
	}
	if len(mail.sent) != 1 {
		t.Fatalf("expected 1 sent mail, got %d", len(mail.sent))
	}

	// 5. Cooldown triggers 429 on immediate repeat.
	reqCooldown := httptest.NewRequest(http.MethodPost, "/auth/verification/edu/send-code", bytes.NewBufferString(`{"edu_email":"2023010101@stu.hrbust.edu.cn"}`))
	reqCooldown.Header.Set("Content-Type", "application/json")
	wCooldown := httptest.NewRecorder()
	r.ServeHTTP(wCooldown, reqCooldown)
	if wCooldown.Code != http.StatusTooManyRequests {
		t.Fatalf("cooldown status = %d, want 429", wCooldown.Code)
	}

	// 6. Verify succeeds with 200 and updates DTO without leaking student_id_hash.
	verifyBody, _ := json.Marshal(map[string]string{
		"method":    model.VerificationMethodEduEmail,
		"edu_email": "2023010101@stu.hrbust.edu.cn",
		"code":      mail.sent[0].code,
	})
	reqVerify := httptest.NewRequest(http.MethodPost, "/auth/verification/verify", bytes.NewBuffer(verifyBody))
	reqVerify.Header.Set("Content-Type", "application/json")
	wVerify := httptest.NewRecorder()
	r.ServeHTTP(wVerify, reqVerify)
	if wVerify.Code != http.StatusOK {
		t.Fatalf("verify status = %d, body=%s", wVerify.Code, wVerify.Body.String())
	}
	var verifyResp struct {
		User map[string]any `json:"user"`
	}
	if err := json.Unmarshal(wVerify.Body.Bytes(), &verifyResp); err != nil {
		t.Fatalf("unmarshal verify resp failed: %v", err)
	}
	if verifyResp.User["is_verified"] != true || verifyResp.User["verification_method"] != model.VerificationMethodEduEmail || verifyResp.User["student_id_bound"] != true {
		t.Fatalf("unexpected user DTO: %+v", verifyResp.User)
	}
	if _, leaked := verifyResp.User["student_id_hash"]; leaked {
		t.Fatal("user DTO must not expose student_id_hash")
	}

	// 7. u2 trying to send code for same student ID gets 409.
	currentUser = &u2
	reqDup := httptest.NewRequest(http.MethodPost, "/auth/verification/edu/send-code", bytes.NewBufferString(`{"edu_email":"2023010101@stu.hrbust.edu.cn"}`))
	reqDup.Header.Set("Content-Type", "application/json")
	wDup := httptest.NewRecorder()
	r.ServeHTTP(wDup, reqDup)
	if wDup.Code != http.StatusConflict {
		t.Fatalf("duplicate student ID status = %d, want 409 (body=%s)", wDup.Code, wDup.Body.String())
	}

	// 8. Brute-force attempt lockout returns 429 after 5 wrong attempts.
	for i := 0; i < verifyMaxAttempts; i++ {
		reqWrong := httptest.NewRequest(http.MethodPost, "/auth/verification/verify", bytes.NewBufferString(`{"method":"edu_email","edu_email":"2023010999@stu.hrbust.edu.cn","code":"111111"}`))
		reqWrong.Header.Set("Content-Type", "application/json")
		wWrong := httptest.NewRecorder()
		r.ServeHTTP(wWrong, reqWrong)
		if wWrong.Code != http.StatusBadRequest {
			t.Fatalf("attempt %d status = %d, want 400", i, wWrong.Code)
		}
	}
	reqLocked := httptest.NewRequest(http.MethodPost, "/auth/verification/verify", bytes.NewBufferString(`{"method":"edu_email","edu_email":"2023010999@stu.hrbust.edu.cn","code":"111111"}`))
	reqLocked.Header.Set("Content-Type", "application/json")
	wLocked := httptest.NewRecorder()
	r.ServeHTTP(wLocked, reqLocked)
	if wLocked.Code != http.StatusTooManyRequests {
		t.Fatalf("lockout status = %d, want 429", wLocked.Code)
	}
}
