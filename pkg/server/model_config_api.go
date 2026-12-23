package server

import (
	"github.com/gin-gonic/gin"
	"github.com/tianniu-ai/tianniu/pkg/vo"
)

func (s *Server) modelConfigUserID(c *gin.Context) string {
	userID, exists := c.Get("userID")
	if !exists {
		return ""
	}
	return userID.(string)
}

// GET /models
func (s *Server) listModelConfigs(c *gin.Context) {
	userID := s.modelConfigUserID(c)
	if userID == "" {
		respondError(c, StatusUsernameError, nil)
		return
	}

	list, err := s.svc.ListModelConfigs(userID)
	if err != nil {
		respondError(c, StatusInternalServerError, err)
		return
	}
	respondSuccess(c, list)
}

// POST /models
func (s *Server) createModelConfig(c *gin.Context) {
	userID := s.modelConfigUserID(c)
	if userID == "" {
		respondError(c, StatusUsernameError, nil)
		return
	}

	var req vo.CreateModelConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, StatusInvalidParam, err)
		return
	}

	cfg, err := s.svc.CreateModelConfig(userID, req)
	if err != nil {
		respondError(c, StatusInternalServerError, err)
		return
	}
	respondSuccess(c, cfg)
}

// PUT /models/:id
func (s *Server) updateModelConfig(c *gin.Context) {
	userID := s.modelConfigUserID(c)
	if userID == "" {
		respondError(c, StatusUsernameError, nil)
		return
	}

	var req vo.UpdateModelConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, StatusInvalidParam, err)
		return
	}

	cfg, err := s.svc.UpdateModelConfig(userID, c.Param("id"), req)
	if err != nil {
		respondError(c, StatusInternalServerError, err)
		return
	}
	respondSuccess(c, cfg)
}

// DELETE /models/:id
func (s *Server) deleteModelConfig(c *gin.Context) {
	userID := s.modelConfigUserID(c)
	if userID == "" {
		respondError(c, StatusUsernameError, nil)
		return
	}

	if err := s.svc.DeleteModelConfig(userID, c.Param("id")); err != nil {
		respondError(c, StatusInternalServerError, err)
		return
	}
	respondSuccess(c, nil)
}

// POST /models/:id/activate
func (s *Server) activateModelConfig(c *gin.Context) {
	userID := s.modelConfigUserID(c)
	if userID == "" {
		respondError(c, StatusUsernameError, nil)
		return
	}

	if err := s.svc.SetActiveModelConfig(userID, c.Param("id")); err != nil {
		respondError(c, StatusInternalServerError, err)
		return
	}
	respondSuccess(c, nil)
}
