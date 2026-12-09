package handler

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"

	"github.com/gin-gonic/gin"
)

func TestPresignUploadDailyQuota(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db := openFullTestDB(t)
	uploader := model.User{Email: "quota@example.com", PasswordHash: "x", Nickname: "quota", Role: model.RoleUser, IsVerified: true}
	if err := db.Create(&uploader).Error; err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if err := db.Create(&model.Material{
			Category:   model.MaterialCategoryCourse,
			Title:      "quota",
			CourseName: "math",
			Grade:      1,
			FileName:   "a.pdf",
			FileSize:   10,
			FileExt:    ".pdf",
			BucketID:   "b1",
			StorageKey: "k",
			UploaderID: uploader.ID,
			Status:     model.MaterialStatusActive,
		}).Error; err != nil {
			t.Fatal(err)
		}
	}

	cfg := &config.Config{
		MaxUploadSizeBytes:  10 * 1024 * 1024,
		UploadDailyMaxFiles: 20,
		UploadDailyMaxBytes: 1 << 30,
		DownloadURLTTL:      60,
	}
	h := NewMaterialHandler(db, cfg, nil)
	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set(middleware.ContextUserKey, &uploader)
		c.Next()
	})
	r.POST("/materials/presign-upload", h.PresignUpload)

	body := bytes.NewBufferString(`{"category":"course","major_id":1,"course_name":"math","grade":1,"file_name":"a.pdf","file_size":10}`)
	req := httptest.NewRequest(http.MethodPost, "/materials/presign-upload", body)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status = %d, want 429: %s", w.Code, w.Body.String())
	}
}
