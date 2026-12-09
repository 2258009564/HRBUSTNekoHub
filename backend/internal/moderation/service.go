package moderation

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hrbust-nekohub/internal/model"
	"io"
	"log"
	"net"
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
	// DisableThinking forces reasoning models to skip chain-of-thought.
	// Providers that do not support the "thinking" field must keep this false.
	DisableThinking bool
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

type thinkingSpec struct {
	Type string `json:"type"`
}

type chatCompletionReq struct {
	Model       string        `json:"model"`
	Temperature float64       `json:"temperature"`
	Messages    []chatMessage `json:"messages"`
	Thinking    *thinkingSpec `json:"thinking,omitempty"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatUsage struct {
	PromptTokens         int64 `json:"prompt_tokens"`
	CompletionTokens     int64 `json:"completion_tokens"`
	TotalTokens          int64 `json:"total_tokens"`
	PromptCacheHitTokens int64 `json:"prompt_cache_hit_tokens"`
	PromptTokensDetails  *struct {
		CachedTokens int64 `json:"cached_tokens"`
	} `json:"prompt_tokens_details"`
}

func (u *chatUsage) cachedTokens() int64 {
	if u == nil {
		return 0
	}
	if u.PromptTokensDetails != nil && u.PromptTokensDetails.CachedTokens > 0 {
		return u.PromptTokensDetails.CachedTokens
	}
	if u.PromptCacheHitTokens > 0 {
		return u.PromptCacheHitTokens
	}
	return 0
}

type chatCompletionResp struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage *chatUsage `json:"usage"`
}

type Decision string

const (
	DecisionAllow  Decision = "allow"
	DecisionHide   Decision = "hide"
	DecisionReject Decision = "reject"
	// DecisionRetry means moderation could not finish in time. The caller must
	// not persist the content and should ask the author to send it again.
	DecisionRetry Decision = "retry"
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
请严格按以下尺度判断用户发表的评论：
【允许通过（flagged=false）】：
- 正常的学习交流、资料勘误、课程讨论；
- 对资料或课程的客观批评、情绪吐槽，以及非针对他人的轻微/适当口头粗口或感叹（例如“卧槽这题好难”“真坑”等）。

【明令禁止（flagged=true）】：
1. 针对他人或群体的恶意谩骂、人身攻击、侮辱诽谤、骚扰或仇恨言论；
2. 商业广告、微信号/QQ群/外链二维码引流、刷屏灌水；
3. 校园灰产与违规服务：代课、代跑、代考、代写论文、代签、买卖答案等；
4. 涉政敏感、色情低俗、违法违规内容。

请严格仅输出一行 JSON，不要输出其他任何解释文字：
{"flagged": true或false, "reason": "若flagged为true，用不超过20个字的中文说明原因；否则为空字符串"}`

const reportReviewSystemPrompt = `你是高校学习资料分享平台（HRBUSTNekoHub）的举报初审助手。
你会收到一条用户举报记录（包含被举报对象信息与举报理由/详情）。请判断被举报内容是否确实违反平台规范（恶意谩骂/人身攻击、广告引流、代课代跑代考代写、涉政色情违法、严重误导或侵权盗版等）。
注意：正常学习吐槽或轻微非针对性口头粗口不算违规。如果仅凭文本元数据无法确定（如举报资料内容与标题不符但看不到文件内容），请输出 "uncertain"。
请严格仅输出一行 JSON，不要输出其他任何解释文字：
{"decision": "violation或safe或uncertain", "reason": "用不超过30个字的中文说明判断依据"}`

func (s *Service) endpointURL() string {
	base := strings.TrimRight(strings.TrimSpace(s.cfg.BaseURL), "/")
	if strings.HasSuffix(base, "/chat/completions") {
		return base
	}
	return base + "/chat/completions"
}

func (s *Service) recordUsage(scene string, targetID uint, usage *chatUsage, success bool) {
	if s.db == nil {
		return
	}
	entry := model.AIUsageLog{
		Scene:    scene,
		TargetID: targetID,
		Model:    s.cfg.Model,
		Success:  success,
	}
	if usage != nil {
		entry.PromptTokens = usage.PromptTokens
		entry.CachedTokens = usage.cachedTokens()
		entry.CompletionTokens = usage.CompletionTokens
		entry.TotalTokens = usage.TotalTokens
		if entry.TotalTokens == 0 {
			entry.TotalTokens = entry.PromptTokens + entry.CompletionTokens
		}
	}
	if err := s.db.Create(&entry).Error; err != nil {
		log.Printf("record AI usage failed (scene=%s target=%d): %v", scene, targetID, err)
	}
}

func (s *Service) callChatCompletion(ctx context.Context, systemPrompt, userContent, scene string, targetID uint) (string, error) {
	reqBody := chatCompletionReq{
		Model:       s.cfg.Model,
		Temperature: 0,
		Messages: []chatMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userContent},
		},
	}
	if s.cfg.DisableThinking {
		reqBody.Thinking = &thinkingSpec{Type: "disabled"}
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpointURL(), bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.cfg.APIKey)

	resp, err := s.client.Do(req)
	if err != nil {
		s.recordUsage(scene, targetID, nil, false)
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		s.recordUsage(scene, targetID, nil, false)
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		s.recordUsage(scene, targetID, nil, false)
		return "", &httpStatusError{StatusCode: resp.StatusCode, Body: string(body)}
	}

	var parsed chatCompletionResp
	if err := json.Unmarshal(body, &parsed); err != nil {
		s.recordUsage(scene, targetID, nil, false)
		return "", &unparseableError{msg: "invalid response envelope", err: err}
	}
	if len(parsed.Choices) == 0 {
		s.recordUsage(scene, targetID, parsed.Usage, false)
		return "", errEmptyChoices
	}
	s.recordUsage(scene, targetID, parsed.Usage, true)
	return parsed.Choices[0].Message.Content, nil
}

// Evaluate calls the configured OpenAI-compatible chat completions endpoint to classify a comment.
func (s *Service) Evaluate(ctx context.Context, content string) (Verdict, error) {
	raw, err := s.callChatCompletion(ctx, moderationSystemPrompt, content, "comment_create", 0)
	if err != nil {
		return Verdict{}, err
	}
	return parseVerdictJSON(raw)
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
// - DecisionRetry: moderation timed out -> do not persist, ask the author to resend.
// - DecisionAllow: safe, or service unavailable for non-timeout reasons (fail-open on network/5xx).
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
		if isTimeoutFailure(err) {
			log.Printf("comment AI moderation timed out, comment not created: %v", err)
			return Outcome{Decision: DecisionRetry, Reason: "审核服务响应超时"}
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

// isTimeoutFailure reports whether the moderation call ran out of time. Only
// this class of failure blocks publishing; other transport errors stay fail-open
// so a full provider outage does not freeze the whole comment section.
func isTimeoutFailure(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	return errors.As(err, &netErr) && netErr.Timeout()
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

type reportReviewVerdict struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

func parseReportReviewJSON(raw string) (reportReviewVerdict, error) {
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
	var v reportReviewVerdict
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return reportReviewVerdict{}, &unparseableError{msg: "invalid report review json", err: err}
	}
	v.Decision = strings.ToLower(strings.TrimSpace(v.Decision))
	switch v.Decision {
	case "violation", "safe", "uncertain":
	default:
		return reportReviewVerdict{}, &unparseableError{msg: "unknown report review decision: " + v.Decision}
	}
	v.Reason = strings.TrimSpace(v.Reason)
	if len([]rune(v.Reason)) > 180 {
		v.Reason = string([]rune(v.Reason)[:180])
	}
	return v, nil
}

// ReviewReportAsync runs AI初审 on a newly submitted report in the background.
func (s *Service) ReviewReportAsync(reportID uint) {
	if !s.IsEnabled() || s.db == nil || reportID == 0 {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), s.cfg.Timeout)
		defer cancel()
		if err := s.ReviewReport(ctx, reportID); err != nil {
			log.Printf("report %d AI review failed: %v", reportID, err)
		}
	}()
}

// ReviewReport evaluates a report using AI, updates Report.AIReview* fields,
// and auto-hides non-immune comments when AI confirms a violation.
func (s *Service) ReviewReport(ctx context.Context, reportID uint) error {
	if !s.IsEnabled() || s.db == nil || reportID == 0 {
		return nil
	}
	var rep model.Report
	if err := s.db.WithContext(ctx).Preload("Material").Preload("Comment").Preload("Dynamic").First(&rep, reportID).Error; err != nil {
		return err
	}

	effTarget := rep.TargetType
	if effTarget == "" {
		effTarget = model.ReportTargetMaterial
	}

	var promptInput strings.Builder
	fmt.Fprintf(&promptInput, "举报目标类型：%s\n举报原因类型：%s\n举报补充说明：%s\n", effTarget, rep.ReasonType, rep.Detail)
	switch effTarget {
	case model.ReportTargetComment:
		content := rep.TargetSnippet
		if rep.Comment != nil && rep.Comment.Content != "" {
			content = rep.Comment.Content
		}
		fmt.Fprintf(&promptInput, "被举报评论内容：%s\n所属资料标题：%s\n", content, rep.Material.Title)
	case model.ReportTargetDynamic:
		content := rep.TargetSnippet
		if rep.Dynamic != nil && rep.Dynamic.Content != "" {
			content = rep.Dynamic.Content
		}
		fmt.Fprintf(&promptInput, "被举报校园动态内容：%s\n", content)
	default:
		fmt.Fprintf(&promptInput, "被举报资料标题：%s\n课程：%s\n简介：%s\n标签：%s\n文件名：%s\n",
			rep.Material.Title, rep.Material.CourseName, rep.Material.Description, rep.Material.Tags, rep.Material.FileName)
	}

	raw, err := s.callChatCompletion(ctx, reportReviewSystemPrompt, promptInput.String(), "report_review", rep.ID)
	now := time.Now()
	if err != nil {
		var statusErr *httpStatusError
		if isContentPolicyRejection(err, &statusErr) {
			return s.applyReportReviewResult(ctx, &rep, "violation", "内容触发模型安全策略拒绝", now)
		}
		if isUnparseableResponse(err) {
			return s.applyReportReviewResult(ctx, &rep, "uncertain", "AI 返回格式异常，待人工复核", now)
		}
		return err
	}

	verdict, err := parseReportReviewJSON(raw)
	if err != nil {
		return s.applyReportReviewResult(ctx, &rep, "uncertain", "AI 返回格式异常，待人工复核", now)
	}
	return s.applyReportReviewResult(ctx, &rep, verdict.Decision, verdict.Reason, now)
}

func (s *Service) applyReportReviewResult(ctx context.Context, rep *model.Report, decision, reason string, now time.Time) error {
	if err := s.db.WithContext(ctx).Model(&model.Report{}).Where("id = ?", rep.ID).Updates(map[string]any{
		"ai_review_status": decision,
		"ai_review_reason": reason,
		"ai_reviewed_at":   &now,
	}).Error; err != nil {
		return err
	}
	if decision == "violation" && rep.TargetType == model.ReportTargetComment && rep.CommentID != nil {
		hideReason := reason
		if hideReason == "" {
			hideReason = "举报触发 AI 审核判定违规，已自动隐藏"
		}
		if err := HideCommentTx(s.db, *rep.CommentID, "report_ai", hideReason); err != nil {
			log.Printf("report %d AI auto-hide comment %d failed: %v", rep.ID, *rep.CommentID, err)
		}
	}
	return nil
}

func truncateRunes(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen])
}

// RecordModerationLogTx writes an audit trail entry when the moderation_logs table is present.
func RecordModerationLogTx(tx *gorm.DB, targetType string, targetID uint, snapshot, action string, operatorID *uint, operatorName, source, reason string) error {
	if tx == nil || targetID == 0 || !tx.Migrator().HasTable(&model.ModerationLog{}) {
		return nil
	}
	entry := model.ModerationLog{
		TargetType:     targetType,
		TargetID:       targetID,
		TargetSnapshot: truncateRunes(snapshot, 240),
		Action:         action,
		OperatorID:     operatorID,
		OperatorName:   truncateRunes(operatorName, 64),
		Source:         source,
		Reason:         truncateRunes(reason, 240),
	}
	return tx.Create(&entry).Error
}

func hideCommentInTx(tx *gorm.DB, comment *model.Comment, source, reason string, operatorID *uint, operatorName string, bypassImmune bool) (bool, error) {
	if comment == nil || comment.Status != model.CommentStatusActive {
		return false, nil
	}
	if !bypassImmune && comment.AutoHideImmune {
		return false, nil
	}
	now := time.Now()
	q := tx.Model(&model.Comment{}).Where("id = ? AND status = ?", comment.ID, model.CommentStatusActive)
	if !bypassImmune {
		q = q.Where("auto_hide_immune = ?", false)
	}
	updates := map[string]any{
		"status":            model.CommentStatusHidden,
		"moderation_source": source,
		"moderation_reason": truncateRunes(reason, 240),
		"auto_hidden_at":    &now,
		"hidden_by":         operatorID,
	}
	res := q.Updates(updates)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}

	var decrement int64 = 1
	if comment.RootID == nil {
		var activeChildren int64
		_ = tx.Model(&model.Comment{}).
			Where("root_id = ? AND status = ?", comment.ID, model.CommentStatusActive).
			Count(&activeChildren).Error
		decrement += activeChildren
	} else {
		var root model.Comment
		if err := tx.Select("id, status").First(&root, *comment.RootID).Error; err == nil {
			if root.Status != model.CommentStatusActive {
				decrement = 0
			}
		}
		if err := tx.Model(&model.Comment{}).Where("id = ?", *comment.RootID).
			Update("reply_count", gorm.Expr("CASE WHEN reply_count > 1 THEN reply_count - 1 ELSE 0 END")).Error; err != nil {
			return false, err
		}
	}

	if decrement > 0 {
		if err := tx.Model(&model.Material{}).Where("id = ?", comment.MaterialID).
			Update("comment_count", gorm.Expr("CASE WHEN comment_count > ? THEN comment_count - ? ELSE 0 END", decrement, decrement)).Error; err != nil {
			return false, err
		}
	}

	if err := RecordModerationLogTx(tx, model.ModerationTargetComment, comment.ID, comment.Content, model.ModerationActionHide, operatorID, operatorName, source, reason); err != nil {
		return false, err
	}
	return true, nil
}

// HideCommentTx transitions an active, non-immune comment to hidden and decrements public counters.
func HideCommentTx(db *gorm.DB, commentID uint, source, reason string) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var comment model.Comment
		if err := tx.First(&comment, commentID).Error; err != nil {
			return err
		}
		_, err := hideCommentInTx(tx, &comment, source, reason, nil, "系统自动审核", false)
		return err
	})
}

// ManualHideCommentTx temporarily hides an active comment by an admin regardless of AutoHideImmune.
func ManualHideCommentTx(tx *gorm.DB, comment *model.Comment, adminID uint, adminName, source, reason string) (bool, error) {
	if source == "" {
		source = model.ModerationSourceAdminManual
	}
	return hideCommentInTx(tx, comment, source, reason, &adminID, adminName, true)
}

// RestoreCommentTx restores a hidden comment back to active, reconciles counters, and records an audit log.
func RestoreCommentTx(tx *gorm.DB, comment *model.Comment, operatorID *uint, operatorName, reason string, grantImmune bool) (bool, error) {
	if comment == nil {
		return false, nil
	}
	if grantImmune {
		if err := tx.Model(&model.Comment{}).Where("id = ?", comment.ID).
			Update("auto_hide_immune", true).Error; err != nil {
			return false, err
		}
	}
	if comment.Status != model.CommentStatusHidden {
		return false, nil
	}
	updates := map[string]any{
		"status":            model.CommentStatusActive,
		"moderation_source": "",
		"moderation_reason": "",
		"auto_hidden_at":    nil,
		"hidden_by":         nil,
	}
	if grantImmune {
		updates["auto_hide_immune"] = true
	}
	res := tx.Model(&model.Comment{}).
		Where("id = ? AND status = ?", comment.ID, model.CommentStatusHidden).
		Updates(updates)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}

	var increment int64 = 1
	if comment.RootID == nil {
		var activeChildren int64
		_ = tx.Model(&model.Comment{}).
			Where("root_id = ? AND status = ?", comment.ID, model.CommentStatusActive).
			Count(&activeChildren).Error
		increment += activeChildren
	} else {
		var root model.Comment
		if err := tx.Select("id, status").First(&root, *comment.RootID).Error; err == nil {
			if root.Status != model.CommentStatusActive {
				increment = 0
			}
		}
		if err := tx.Model(&model.Comment{}).Where("id = ?", *comment.RootID).
			Update("reply_count", gorm.Expr("reply_count + 1")).Error; err != nil {
			return false, err
		}
	}

	if increment > 0 {
		if err := tx.Model(&model.Material{}).Where("id = ?", comment.MaterialID).
			Update("comment_count", gorm.Expr("comment_count + ?", increment)).Error; err != nil {
			return false, err
		}
	}

	if err := RecordModerationLogTx(tx, model.ModerationTargetComment, comment.ID, comment.Content, model.ModerationActionRestore, operatorID, operatorName, model.ModerationSourceAdminManual, reason); err != nil {
		return false, err
	}
	return true, nil
}

// RestoreHiddenCommentTx restores a hidden comment back to active and marks it immune to future auto-hiding.
func RestoreHiddenCommentTx(tx *gorm.DB, comment *model.Comment) (bool, error) {
	return RestoreCommentTx(tx, comment, nil, "管理员", "审核放行恢复显示", true)
}
