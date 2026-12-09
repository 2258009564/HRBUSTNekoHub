package moderation

import (
	"errors"
	"hrbust-nekohub/internal/model"
	"time"

	"gorm.io/gorm"
)

var (
	ErrInvalidTargetState = errors.New("当前状态不支持执行该操作")
)

// HideMaterialTx transitions an active material to hidden without removing its storage object or collection links.
func HideMaterialTx(tx *gorm.DB, mat *model.Material, operatorID uint, operatorName, source, reason string) (bool, error) {
	if mat == nil {
		return false, nil
	}
	if mat.Status == model.MaterialStatusHidden {
		return false, nil
	}
	if mat.Status != model.MaterialStatusActive {
		return false, ErrInvalidTargetState
	}
	if source == "" {
		source = model.ModerationSourceAdminManual
	}
	now := time.Now()
	cleanReason := truncateRunes(reason, 240)
	res := tx.Model(&model.Material{}).
		Where("id = ? AND status = ?", mat.ID, model.MaterialStatusActive).
		Updates(map[string]any{
			"status":        model.MaterialStatusHidden,
			"hidden_reason": cleanReason,
			"hidden_at":     &now,
			"hidden_by":     operatorID,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetMaterial, mat.ID, mat.Title, model.ModerationActionHide, &operatorID, operatorName, source, cleanReason)
}

// RestoreMaterialTx restores a hidden material back to active.
func RestoreMaterialTx(tx *gorm.DB, mat *model.Material, operatorID uint, operatorName, reason string) (bool, error) {
	if mat == nil {
		return false, nil
	}
	if mat.Status != model.MaterialStatusHidden {
		return false, ErrInvalidTargetState
	}
	res := tx.Model(&model.Material{}).
		Where("id = ? AND status = ?", mat.ID, model.MaterialStatusHidden).
		Updates(map[string]any{
			"status":        model.MaterialStatusActive,
			"hidden_reason": "",
			"hidden_at":     nil,
			"hidden_by":     nil,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetMaterial, mat.ID, mat.Title, model.ModerationActionRestore, &operatorID, operatorName, model.ModerationSourceAdminManual, reason)
}

// HideCollectionTx transitions an active collection to hidden without deleting its items.
func HideCollectionTx(tx *gorm.DB, col *model.Collection, operatorID uint, operatorName, source, reason string) (bool, error) {
	if col == nil {
		return false, nil
	}
	if col.Status == model.CollectionStatusHidden {
		return false, nil
	}
	if col.Status != "" && col.Status != model.CollectionStatusActive {
		return false, ErrInvalidTargetState
	}
	if source == "" {
		source = model.ModerationSourceAdminManual
	}
	now := time.Now()
	cleanReason := truncateRunes(reason, 240)
	res := tx.Model(&model.Collection{}).
		Where("id = ? AND (status = ? OR status = '')", col.ID, model.CollectionStatusActive).
		Updates(map[string]any{
			"status":        model.CollectionStatusHidden,
			"hidden_reason": cleanReason,
			"hidden_at":     &now,
			"hidden_by":     operatorID,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetCollection, col.ID, col.Title, model.ModerationActionHide, &operatorID, operatorName, source, cleanReason)
}

// RestoreCollectionTx restores a hidden collection back to active.
func RestoreCollectionTx(tx *gorm.DB, col *model.Collection, operatorID uint, operatorName, reason string) (bool, error) {
	if col == nil {
		return false, nil
	}
	if col.Status != model.CollectionStatusHidden {
		return false, ErrInvalidTargetState
	}
	res := tx.Model(&model.Collection{}).
		Where("id = ? AND status = ?", col.ID, model.CollectionStatusHidden).
		Updates(map[string]any{
			"status":        model.CollectionStatusActive,
			"hidden_reason": "",
			"hidden_at":     nil,
			"hidden_by":     nil,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetCollection, col.ID, col.Title, model.ModerationActionRestore, &operatorID, operatorName, model.ModerationSourceAdminManual, reason)
}

// HideDynamicTx transitions an active dynamic post to hidden.
func HideDynamicTx(tx *gorm.DB, dyn *model.DynamicPost, operatorID uint, operatorName, source, reason string) (bool, error) {
	if dyn == nil {
		return false, nil
	}
	if dyn.Status == model.DynamicStatusHidden {
		return false, nil
	}
	if dyn.Status != model.DynamicStatusActive {
		return false, ErrInvalidTargetState
	}
	if source == "" {
		source = model.ModerationSourceAdminManual
	}
	now := time.Now()
	cleanReason := truncateRunes(reason, 240)
	res := tx.Model(&model.DynamicPost{}).
		Where("id = ? AND status = ?", dyn.ID, model.DynamicStatusActive).
		Updates(map[string]any{
			"status":            model.DynamicStatusHidden,
			"moderation_source": source,
			"hidden_reason":     cleanReason,
			"hidden_at":         &now,
			"hidden_by":         operatorID,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetDynamic, dyn.ID, dyn.Content, model.ModerationActionHide, &operatorID, operatorName, source, cleanReason)
}

// RestoreDynamicTx restores a hidden dynamic post back to active.
func RestoreDynamicTx(tx *gorm.DB, dyn *model.DynamicPost, operatorID uint, operatorName, reason string) (bool, error) {
	if dyn == nil {
		return false, nil
	}
	if dyn.Status != model.DynamicStatusHidden {
		return false, ErrInvalidTargetState
	}
	res := tx.Model(&model.DynamicPost{}).
		Where("id = ? AND status = ?", dyn.ID, model.DynamicStatusHidden).
		Updates(map[string]any{
			"status":            model.DynamicStatusActive,
			"moderation_source": "",
			"hidden_reason":     "",
			"hidden_at":         nil,
			"hidden_by":         nil,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetDynamic, dyn.ID, dyn.Content, model.ModerationActionRestore, &operatorID, operatorName, model.ModerationSourceAdminManual, reason)
}

// HideDynamicCommentTx transitions an active dynamic comment to hidden and decrements parent dynamic comment count.
func HideDynamicCommentTx(tx *gorm.DB, dc *model.DynamicComment, operatorID *uint, operatorName, source, reason string) (bool, error) {
	if dc == nil {
		return false, nil
	}
	if dc.Status == model.DynamicStatusHidden {
		return false, nil
	}
	if dc.Status != model.DynamicStatusActive {
		return false, ErrInvalidTargetState
	}
	if source == "" {
		source = model.ModerationSourceAdminManual
	}
	now := time.Now()
	cleanReason := truncateRunes(reason, 240)
	res := tx.Model(&model.DynamicComment{}).
		Where("id = ? AND status = ?", dc.ID, model.DynamicStatusActive).
		Updates(map[string]any{
			"status":            model.DynamicStatusHidden,
			"moderation_source": source,
			"moderation_reason": cleanReason,
			"auto_hidden_at":    &now,
			"hidden_by":         operatorID,
		})
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	if err := tx.Model(&model.DynamicPost{}).Where("id = ?", dc.DynamicID).
		Update("comment_count", gorm.Expr("CASE WHEN comment_count > 1 THEN comment_count - 1 ELSE 0 END")).Error; err != nil {
		return false, err
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetDynamicComment, dc.ID, dc.Content, model.ModerationActionHide, operatorID, operatorName, source, cleanReason)
}

// RestoreDynamicCommentTx restores a hidden dynamic comment back to active and increments parent dynamic comment count.
func RestoreDynamicCommentTx(tx *gorm.DB, dc *model.DynamicComment, operatorID uint, operatorName, reason string, grantImmune bool) (bool, error) {
	if dc == nil {
		return false, nil
	}
	if dc.Status != model.DynamicStatusHidden {
		return false, ErrInvalidTargetState
	}
	updates := map[string]any{
		"status":            model.DynamicStatusActive,
		"moderation_source": "",
		"moderation_reason": "",
		"auto_hidden_at":    nil,
		"hidden_by":         nil,
	}
	if grantImmune {
		updates["auto_hide_immune"] = true
	}
	res := tx.Model(&model.DynamicComment{}).
		Where("id = ? AND status = ?", dc.ID, model.DynamicStatusHidden).
		Updates(updates)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, nil
	}
	if err := tx.Model(&model.DynamicPost{}).Where("id = ?", dc.DynamicID).
		Update("comment_count", gorm.Expr("comment_count + 1")).Error; err != nil {
		return false, err
	}
	return true, RecordModerationLogTx(tx, model.ModerationTargetDynamicComment, dc.ID, dc.Content, model.ModerationActionRestore, &operatorID, operatorName, model.ModerationSourceAdminManual, reason)
}
