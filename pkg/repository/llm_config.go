package repository

import (
	"github.com/tianniu-ai/tianniu/pkg/model"
	"gorm.io/gorm"
)

func (r *SQLStore) CountLLMConfigs(userID string) (int64, error) {
	var count int64
	if err := r.db.Model(&model.LLMConfig{}).Where("user_id = ?", userID).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *SQLStore) ListLLMConfigs(userID string) ([]*model.LLMConfig, error) {
	var list []*model.LLMConfig
	if err := r.db.Where("user_id = ?", userID).Order("created_at asc").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *SQLStore) GetLLMConfigByID(id, userID string) (*model.LLMConfig, error) {
	var cfg model.LLMConfig
	if err := r.db.Where("id = ? AND user_id = ?", id, userID).First(&cfg).Error; err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *SQLStore) GetActiveLLMConfig(userID string) (*model.LLMConfig, error) {
	var cfg model.LLMConfig
	if err := r.db.Where("user_id = ? AND is_active = ?", userID, true).First(&cfg).Error; err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *SQLStore) UpdateLLMConfig(cfg *model.LLMConfig) error {
	return r.db.Model(&model.LLMConfig{}).
		Where("id = ? AND user_id = ?", cfg.ID, cfg.UserID).
		Updates(map[string]interface{}{
			"name":           cfg.Name,
			"base_url":       cfg.BaseURL,
			"api_key":        cfg.APIKey,
			"model":          cfg.Model,
			"context_window": cfg.ContextWindow,
			"updated_at":     cfg.UpdatedAt,
		}).Error
}

func (r *SQLStore) DeleteLLMConfig(id, userID string) error {
	return r.db.Where("id = ? AND user_id = ?", id, userID).Delete(&model.LLMConfig{}).Error
}

func (r *SQLStore) SetActiveLLMConfig(userID, id string) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.LLMConfig{}).Where("user_id = ?", userID).Update("is_active", false).Error; err != nil {
			return err
		}
		if err := tx.Model(&model.LLMConfig{}).Where("id = ? AND user_id = ?", id, userID).Update("is_active", true).Error; err != nil {
			return err
		}
		return nil
	})
}
