package service

import (
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/tianniu-ai/tianniu/pkg/model"
	"github.com/tianniu-ai/tianniu/pkg/vo"
)

const defaultContextWindow = 128000

func (s *Service) CreateModelConfig(userID string, req vo.CreateModelConfigReq) (vo.ModelConfigVO, error) {
	if err := validateModelConfigFields(req.Name, req.BaseURL, req.Model); err != nil {
		return vo.ModelConfigVO{}, err
	}

	now := time.Now().Unix()
	cfg := &model.LLMConfig{
		ID:            uuid.New().String(),
		UserID:        userID,
		Name:          req.Name,
		BaseURL:       req.BaseURL,
		APIKey:        req.APIKey,
		Model:         req.Model,
		ContextWindow: normalizeContextWindow(req.ContextWindow),
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	// The first model configured for a user becomes active automatically.
	count, err := s.db.CountLLMConfigs(userID)
	if err != nil {
		return vo.ModelConfigVO{}, err
	}
	if count == 0 {
		cfg.IsActive = true
	}

	if err := s.db.Create(cfg); err != nil {
		return vo.ModelConfigVO{}, err
	}

	return toModelConfigVO(cfg), nil
}

func (s *Service) ListModelConfigs(userID string) ([]vo.ModelConfigVO, error) {
	list, err := s.db.ListLLMConfigs(userID)
	if err != nil {
		return nil, err
	}
	result := make([]vo.ModelConfigVO, 0, len(list))
	for _, cfg := range list {
		result = append(result, toModelConfigVO(cfg))
	}
	return result, nil
}

func (s *Service) UpdateModelConfig(userID, id string, req vo.UpdateModelConfigReq) (vo.ModelConfigVO, error) {
	if err := validateModelConfigFields(req.Name, req.BaseURL, req.Model); err != nil {
		return vo.ModelConfigVO{}, err
	}

	cfg, err := s.db.GetLLMConfigByID(id, userID)
	if err != nil {
		return vo.ModelConfigVO{}, err
	}

	cfg.Name = req.Name
	cfg.BaseURL = req.BaseURL
	cfg.APIKey = req.APIKey
	cfg.Model = req.Model
	cfg.ContextWindow = normalizeContextWindow(req.ContextWindow)
	cfg.UpdatedAt = time.Now().Unix()

	if err := s.db.UpdateLLMConfig(cfg); err != nil {
		return vo.ModelConfigVO{}, err
	}

	cfg, err = s.db.GetLLMConfigByID(id, userID)
	if err != nil {
		return vo.ModelConfigVO{}, err
	}
	return toModelConfigVO(cfg), nil
}

func (s *Service) DeleteModelConfig(userID, id string) error {
	cfg, err := s.db.GetLLMConfigByID(id, userID)
	if err != nil {
		return err
	}

	if err := s.db.DeleteLLMConfig(id, userID); err != nil {
		return err
	}

	// If the deleted config was active, promote the first remaining config.
	if cfg.IsActive {
		remaining, _ := s.db.ListLLMConfigs(userID)
		if len(remaining) > 0 {
			_ = s.db.SetActiveLLMConfig(userID, remaining[0].ID)
		}
	}
	return nil
}

func (s *Service) SetActiveModelConfig(userID, id string) error {
	if _, err := s.db.GetLLMConfigByID(id, userID); err != nil {
		return err
	}
	return s.db.SetActiveLLMConfig(userID, id)
}

func normalizeContextWindow(window int) int {
	if window <= 0 {
		return defaultContextWindow
	}
	return window
}

func validateModelConfigFields(name, baseURL, modelName string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("name is required")
	}
	if strings.TrimSpace(baseURL) == "" {
		return errors.New("base_url is required")
	}
	if strings.TrimSpace(modelName) == "" {
		return errors.New("model is required")
	}
	return nil
}

func toModelConfigVO(cfg *model.LLMConfig) vo.ModelConfigVO {
	return vo.ModelConfigVO{
		ID:            cfg.ID,
		Name:          cfg.Name,
		BaseURL:       cfg.BaseURL,
		APIKey:        cfg.APIKey,
		Model:         cfg.Model,
		ContextWindow: cfg.ContextWindow,
		IsActive:      cfg.IsActive,
		CreatedAt:     cfg.CreatedAt,
		UpdatedAt:     cfg.UpdatedAt,
	}
}
