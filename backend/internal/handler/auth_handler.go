package handler

import (
	"errors"
	"hrbust-nekohub/internal/config"
	"hrbust-nekohub/internal/middleware"
	"hrbust-nekohub/internal/model"
	"hrbust-nekohub/internal/pkg/jwtutil"
	"hrbust-nekohub/internal/pkg/mailer"
	"hrbust-nekohub/internal/verification"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db     *gorm.DB
	cfg    *config.Config
	mailer *mailer.Mailer
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config, m *mailer.Mailer) *AuthHandler {
	return &AuthHandler{db: db, cfg: cfg, mailer: m}
}

type sendCodeReq struct {
	Email string `json:"email" binding:"required"`
}

func (h *AuthHandler) SendCode(c *gin.Context) {
	var req sendCodeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效的邮箱地址"})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	if _, err := mail.ParseAddress(email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱格式不正确"})
		return
	}

	var existingUser model.User
	if err := h.db.Where("email = ?", email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "该邮箱已注册，请直接登录"})
		return
	}

	// 60-second rate limit per email for registration codes
	var recent model.EmailCode
	if err := h.db.Where("email = ? AND purpose = ? AND created_at > ?", email, model.EmailCodePurposeRegister, time.Now().Add(-60*time.Second)).
		Order("created_at DESC").First(&recent).Error; err == nil {
		c.JSON(http.StatusTooManyRequests, gin.H{"error": "发送过于频繁，请 60 秒后再试"})
		return
	}

	code, err := verification.Generate6DigitCode()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成验证码失败"})
		return
	}

	if !h.mailer.Enabled() {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "邮件发送服务暂不可用，请联系管理员处理"})
		return
	}

	if err := h.mailer.SendVerificationCode(c.Request.Context(), email, code); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "验证码邮件发送失败，请稍后重试"})
		return
	}

	record := model.EmailCode{
		Email:     email,
		CodeHash:  verification.HashCode(email, code),
		Purpose:   model.EmailCodePurposeRegister,
		ExpiresAt: time.Now().Add(10 * time.Minute),
	}
	if err := h.db.Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存验证码失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "验证码已发送至你的邮箱，10 分钟内有效"})
}

type registerReq struct {
	Email    string `json:"email" binding:"required"`
	Code     string `json:"code" binding:"required"`
	Password string `json:"password" binding:"required"`
	Nickname string `json:"nickname" binding:"required"`
	MajorID  uint   `json:"major_id" binding:"required"`
	Grade    int    `json:"grade" binding:"required"`
}

func validateNickname(raw string) (string, string) {
	nickname := strings.TrimSpace(raw)
	if len([]rune(nickname)) < 2 || len([]rune(nickname)) > 24 {
		return "", "昵称长度需在 2 到 24 个字符之间"
	}
	return nickname, ""
}

func (h *AuthHandler) findMajorAndValidateGrade(majorID uint, grade int) (*model.Major, string) {
	if grade < 1 || grade > 4 {
		return nil, "请选择有效的年级（大一至大四）"
	}
	var major model.Major
	if err := h.db.First(&major, majorID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "所选专业不存在"
		}
		return nil, "查询专业信息失败"
	}
	return &major, ""
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请填写完整的注册信息"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	code := strings.TrimSpace(req.Code)
	if _, err := mail.ParseAddress(email); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "邮箱格式不正确"})
		return
	}
	if len(req.Password) < 6 || len(req.Password) > 72 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "密码长度需在 6 到 72 位之间"})
		return
	}
	nickname, nickErr := validateNickname(req.Nickname)
	if nickErr != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": nickErr})
		return
	}
	major, metaErr := h.findMajorAndValidateGrade(req.MajorID, req.Grade)
	if metaErr != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": metaErr})
		return
	}

	var existing model.User
	if err := h.db.Where("email = ?", email).First(&existing).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "该邮箱已注册"})
		return
	}

	var emailCode model.EmailCode
	err := h.db.Where("email = ? AND purpose = ? AND used = ? AND expires_at > ?", email, model.EmailCodePurposeRegister, false, time.Now()).
		Order("created_at DESC").First(&emailCode).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码无效或已过期，请重新获取"})
		return
	}
	if emailCode.CodeHash != verification.HashCode(email, code) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码错误"})
		return
	}

	pwHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败"})
		return
	}

	user := model.User{
		Email:        email,
		PasswordHash: string(pwHash),
		Nickname:     nickname,
		MajorID:      &major.ID,
		Grade:        req.Grade,
		Role:         model.RoleUser,
		IsVerified:   false,
		IsBanned:     false,
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&model.EmailCode{}).
			Where("id = ? AND used = ?", emailCode.ID, false).
			Update("used", true)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("verification code already used")
		}
		return tx.Create(&user).Error
	}); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败，请稍后重试"})
		return
	}
	user.Major = major

	token, err := jwtutil.Generate(h.cfg.JWTSecret, user.ID, user.Role, 7*24*time.Hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登录状态创建失败，请重试"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"token": token,
		"user":  userDTO(&user),
	})
}

type loginReq struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入邮箱和密码"})
		return
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))
	var user model.User
	if err := h.db.Preload("Major").Where("email = ?", email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "邮箱或密码错误"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登录查询失败"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "邮箱或密码错误"})
		return
	}

	token, err := jwtutil.Generate(h.cfg.JWTSecret, user.ID, user.Role, 7*24*time.Hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "登录状态创建失败，请重试"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token": token,
		"user":  userDTO(&user),
	})
}

func (h *AuthHandler) Me(c *gin.Context) {
	user := middleware.CurrentUser(c)
	c.JSON(http.StatusOK, gin.H{"user": userDTO(user)})
}

type incentiveBadge struct {
	Level string `json:"level"`
	Label string `json:"label"`
	Hint  string `json:"hint"`
}

func computeIncentiveBadge(uploads, downloads, likes int64) incentiveBadge {
	score := uploads*20 + downloads + likes*3
	switch {
	case score >= 500 || uploads >= 15:
		return incentiveBadge{Level: "luminary", Label: "理工之光", Hint: "累计分享众多优质资料，照亮全校同学的期末周"}
	case score >= 150 || uploads >= 6:
		return incentiveBadge{Level: "prolific", Label: "高产猫娘", Hint: "持续输出高价值课程资料，社区中坚力量"}
	case score >= 30 || uploads >= 2:
		return incentiveBadge{Level: "helper", Label: "热心学长", Hint: "积极分享学习笔记，帮助同学们少走弯路"}
	default:
		return incentiveBadge{Level: "newcomer", Label: "萌新学者", Hint: "上传资料或收获点赞即可解锁更高荣誉徽章"}
	}
}

func (h *AuthHandler) MyStats(c *gin.Context) {
	user := middleware.CurrentUser(c)
	var agg struct {
		UploadCount    int64
		TotalDownloads int64
		TotalLikes     int64
		TotalFavorites int64
	}
	if err := h.db.Model(&model.Material{}).
		Where("uploader_id = ? AND status = ?", user.ID, model.MaterialStatusActive).
		Select("COUNT(*) AS upload_count, COALESCE(SUM(download_count), 0) AS total_downloads, COALESCE(SUM(like_count), 0) AS total_likes, COALESCE(SUM(favorite_count), 0) AS total_favorites").
		Scan(&agg).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "统计个人贡献失败"})
		return
	}

	var commentCount int64
	_ = h.db.Model(&model.Comment{}).
		Where("user_id = ? AND status = ?", user.ID, model.CommentStatusActive).
		Count(&commentCount).Error

	c.JSON(http.StatusOK, gin.H{
		"upload_count":    agg.UploadCount,
		"total_downloads": agg.TotalDownloads,
		"total_likes":     agg.TotalLikes,
		"total_favorites": agg.TotalFavorites,
		"comment_count":   commentCount,
		"badge":           computeIncentiveBadge(agg.UploadCount, agg.TotalDownloads, agg.TotalLikes),
	})
}

type updateProfileReq struct {
	Nickname *string `json:"nickname"`
	MajorID  uint    `json:"major_id" binding:"required"`
	Grade    int     `json:"grade" binding:"required"`
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	var req updateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择完整的专业与年级信息"})
		return
	}
	major, metaErr := h.findMajorAndValidateGrade(req.MajorID, req.Grade)
	if metaErr != "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": metaErr})
		return
	}

	user := middleware.CurrentUser(c)
	updates := map[string]any{
		"major_id": major.ID,
		"grade":    req.Grade,
	}
	if req.Nickname != nil {
		nickname, nickErr := validateNickname(*req.Nickname)
		if nickErr != "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": nickErr})
			return
		}
		updates["nickname"] = nickname
		user.Nickname = nickname
	}

	if err := h.db.Model(user).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "保存个人设置失败"})
		return
	}
	user.MajorID = &major.ID
	user.Major = major
	user.Grade = req.Grade

	c.JSON(http.StatusOK, gin.H{
		"message": "个人设置已保存",
		"user":    userDTO(user),
	})
}

func userDTO(u *model.User) gin.H {
	var college, majorName string
	if u.Major != nil {
		college = u.Major.College
		majorName = u.Major.Name
	}
	studentIDBound := u.StudentIDHash != nil && *u.StudentIDHash != ""
	return gin.H{
		"id":                  u.ID,
		"email":               u.Email,
		"nickname":            u.Nickname,
		"major_id":            u.MajorID,
		"college":             college,
		"major_name":          majorName,
		"grade":               u.Grade,
		"role":                u.Role,
		"is_verified":         u.IsVerified,
		"verification_method": u.VerificationMethod,
		"verified_at":         u.VerifiedAt,
		"student_id_bound":    studentIDBound,
		"is_banned":           u.IsBanned,
		"badge":               u.BadgeKind(),
		"badge_label":         u.BadgeLabel(),
		"created_at":          u.CreatedAt,
	}
}
