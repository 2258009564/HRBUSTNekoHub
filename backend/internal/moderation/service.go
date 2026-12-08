package moderation

import (
	"bytes"
	"context"
	"encoding/json"
	"hrbust-nekohub/internal/model"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"
)

type Config struct {
	Enabled bool
	BaseURL string
	APIKey  string
	Model   string
	Timeout time.Duration
}

type Service struct {
	db     *gorm.DB
	cfg    Config
	client *http.Client
}

func NewService(db *gorm.DB, cfg Config) *Service {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 8 * time.Second
	}
	if strings.TrimSpace(cfg.Model) == "" {
		cfg.Model = "gpt-4o-mini"
	}
	return &Service{
		db:     db,
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
	}
}

func (s *Service) IsEnabled() bool {
	return s != nil && s.cfg.Enabled && strings.TrimSpace(s.cfg.BaseURL) != "" && strings.TrimSpace(s.cfg.APIKey) != ""
}

type chatCompletionReq struct {
	Model       string        `json:"model"`
	Temperature float64       `json:"temperature"`
	Messages    []chatMessage `json:"messages"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatCompletionResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

type Decision string

const (
	DecisionAllow  Decision = "allow"
	DecisionHide   Decision = "hide"
	DecisionReject Decision = "reject"
)

type Outcome struct {
	Decision Decision
	Reason   string
}

type Verdict struct {
	Flagged bool   `json:"flagged"`
	Reason  string `json:"reason"`
}

const moderationSystemPrompt = `你是高校学习资料分享平台（HRBUSTNekoHub）的评论安全审核助手。
请判断用户发表的评论是否包含以下违规内容：
1. 垃圾广告、商业推广、微信号/QQ群/外链二维码引流、刷屏灌水；
2. 严重人身攻击、恶意辱骂、骚扰或仇恨言论；
3. 涉政敏感、色情低俗、违法违规内容。

正常的学习讨论、对资料质量的客观批评或吐槽（未包含严重辱骂）属于安全内容，不应拦截。
请严格仅输出一行 JSON，不要输出其他任何解释文字：
{"flagged": true或false, "reason": "若flagged为true，用不超过20个字的中文说明原因；否则为空字符串"}`

func (s *Service) endpointURL() string {
	base := strings.TrimRight(strings.TrimSpace(s.cfg.BaseURL), "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	return base + "/chat/completions"
}

// Evaluate calls the configured OpenAI-compatible chat completions endpoint to classify a comment.
func (s *Service) Evaluate(ctx context.Context, content string) (Verdict, error) {
	reqBody := chatCompletionReq{
		Model:       s.cfg.Model,
		Temperature: 0,
		Messages: []chatMessage{
			{Role: "system", Content: moderationSystemPrompt},
			{Role: "user", Content: content},
		},
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return Verdict{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpointURL(), bytes.NewReader(payload))
	if err != nil {
		return Verdict{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		return Verdict{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Verdict{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Verdict{}, &httpStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var parsed chatCompletionResp
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Verdict{}, &unparseableError{msg: "invalid response envelope", err: err}
	}
	if len(parsed.Choices) == 0 {
		return Verdict{}, errEmptyChoices
	}
	return parseVerdictJSON(parsed.Choices[0].Message.Content)
}

type httpStatusError struct {
	StatusCode int
	Body       string
}

func (e *httpStatusError) Error() string {
	return "moderation API returned non-2xx status"
}

func parseVerdictJSON(raw string) (Verdict, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "```json")
	s = strings.TrimPrefix(s, "```")
	s = strings.TrimSuffix(s, "```")
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, "{"); idx >= 0 {
		if end := strings.LastIndex(s, "}"); end > idx {
			s = s[idx : end+1]
		}
	}
	var v Verdict
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return Verdict{}, &unparseableError{msg: "invalid verdict json", err: err}
	}
	v.Reason = strings.TrimSpace(v.Reason)
	if len([]rune(v.Reason)) > 120 {
		v.Reason = string([]rune(v.Reason)[:120])
	}
	return v, nil
}

// EvaluateBeforeCreate synchronously checks a comment before persisting it:
// - DecisionReject: AI explicitly flagged violation or provider rejected due to content policy -> block sending.
// - DecisionHide: AI returned unparseable/unexpected format -> save as hidden (author-only visible) for review.
// - DecisionAllow: safe or service unavailable (fail-open on network/5xx).
func (s *Service) EvaluateBeforeCreate(ctx context.Context, content string) Outcome {
	if !s.IsEnabled() {
		return Outcome{Decision: DecisionAllow}
	}
	ctx, cancel := context.WithTimeout(ctx, s.cfg.Timeout)
	defer cancel()

	verdict, err := s.Evaluate(ctx, content)
	if err != nil {
		var statusErr *httpStatusError
		if isContentPolicyRejection(err, &statusErr) {
			return Outcome{Decision: DecisionReject, Reason: "包含敏感或违禁内容"}
		}
		if isUnparseableResponse(err) {
			return Outcome{Decision: DecisionHide, Reason: "AI 审核返回格式异常，已自动隐藏等待复核"}
		}
		log.Printf("comment AI moderation skipped/failed (fail-open): %v", err)
		return Outcome{Decision: DecisionAllow}
	}
	if verdict.Flagged {
		reason := verdict.Reason
		if reason == "" {
			reason = "评论内容疑似违规"
		}
		return Outcome{Decision: DecisionReject, Reason: reason}
	}
	return Outcome{Decision: DecisionAllow}
}

var errEmptyChoices = &unparseableError{msg: "empty choices in moderation response"}

type unparseableError struct {
	msg string
	err error
}

func (e *unparseableError) Error() string {
	if e.err != nil {
		return e.msg + ": " + e.err.Error()
	}
	return e.msg
}

func isUnparseableResponse(err error) bool {
	_, ok := err.(*unparseableError)
	return ok
}

func isContentPolicyRejection(err error, target **httpStatusError) bool {
	httpErr, ok := err.(*httpStatusError)
	if !ok {
		return false
	}
	*target = httpErr
	if httpErr.StatusCode != http.StatusBadRequest && httpErr.StatusCode != http.StatusUnprocessableEntity {
		return false
	}
	lower := strings.ToLower(httpErr.Body)
	for _, kw := range []string{
		"content_filter", "data_inspection_failed", "sensitive", "prohibited",
		"safety", "moderation", "policy", "违禁", "敏感", "违规", "不安全",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}
func (s *Service) CheckAsync(commentID uint, content string) {
	if !s.IsEnabled() || s.db == nil || commentID == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), s.cfg.Timeout)
		defer cancel()

		verdict, err := s.Evaluate(ctx, content)
		if err != nil {
			log.Printf("comment %d AI moderation skipped/failed: %v", commentID, err)
			return
		}
		if !verdict.Flagged {
			return
		}
		reason := verdict.Reason
		if reason == "" {
			reason = "AI 自动审核判定存在违规风险"
		}
		if err := HideCommentTx(s.db, commentID, "auto_api", reason); err != nil {
			log.Printf("comment %d AI auto-hide failed: %v", commentID, err)
		}
	}()
}

// HideCommentTx transitions an active, non-immune comment to hidden and decrements public counters.
func HideCommentTx(db *gorm.DB, commentID uint, source, reason string) error {
	now := time.Now()
	return db.Transaction(func(tx *gorm.DB) error {
		var comment model.Comment
		if err := tx.First(&comment, commentID).Error; err != nil {
			return err
		}
		if comment.Status != model.CommentStatusActive || comment.AutoHideImmune {
			return nil
		}
		res := tx.Model(&model.Comment{}).
			Where("id = ? AND status = ? AND auto_hide_immune = ?", comment.ID, model.CommentStatusActive, false).
			Updates(map[string]any{
				"status":            model.CommentStatusHidden,
				"moderation_source": source,
				"moderation_reason": reason,
				"auto_hidden_at":    &now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		if err := tx.Model(&model.Material{}).Where("id = ?", comment.MaterialID).
			Update("comment_count", gorm.Expr("CASE WHEN comment_count > 1 THEN comment_count - 1 ELSE 0 END")).Error; err != nil {
			return err
		}
		if comment.RootID != nil {
			if err := tx.Model(&model.Comment{}).Where("id = ?", *comment.RootID).
				Update("reply_count", gorm.Expr("CASE WHEN reply_count > 1 THEN reply_count - 1 ELSE 0 END")).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// RestoreHiddenCommentTx restores a hidden comment back to active and marks it immune to future auto-hiding.
func RestoreHiddenCommentTx(tx *gorm.DB, comment *model.Comment) (bool, error) {
	if comment == nil {
		return false, nil
	}
	if err := tx.Model(&model.Comment{}).Where("id = ?", comment.ID).
		Update("auto_hide_immune", true).Error; err != nil {
		return false, err
	}
	if comment.Status != model.CommentStatusHidden {
		return false, nil
	}
	res := tx.Model(&model.Comment{}).
		Where("id = ? AND status = ?", comment.ID, model.CommentStatusHidden).
		Updates(map[string]any{
			"status":           model.CommentStatusActive,
			"auto_hide_immune": true,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	if err := tx.Model(&model.Material{}).Where("id = ?", comment.MaterialID).
		Update("comment_count", gorm.Expr("comment_count + 1")).Error; err != nil {
		return false, err
	}
	if comment.RootID != nil {
		if err := tx.Model(&model.Comment{}).Where("id = ?", *comment.RootID).
			Update("reply_count", gorm.Expr("reply_count + 1")).Error; err != nil {
			return false, err
		}
	}
	return true, nil
}
