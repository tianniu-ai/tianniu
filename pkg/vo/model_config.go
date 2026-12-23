package vo

// CreateModelConfigReq POST /models request body
type CreateModelConfigReq struct {
	Name          string `json:"name" binding:"required"`
	BaseURL       string `json:"base_url" binding:"required"`
	APIKey        string `json:"api_key" binding:"required"`
	Model         string `json:"model" binding:"required"`
	ContextWindow int    `json:"context_window"`
}

// UpdateModelConfigReq PUT /models/{id} request body
type UpdateModelConfigReq struct {
	Name          string `json:"name" binding:"required"`
	BaseURL       string `json:"base_url" binding:"required"`
	APIKey        string `json:"api_key" binding:"required"`
	Model         string `json:"model" binding:"required"`
	ContextWindow int    `json:"context_window"`
}

// ModelConfigVO model configuration view object
type ModelConfigVO struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	BaseURL       string `json:"base_url"`
	APIKey        string `json:"api_key"`
	Model         string `json:"model"`
	ContextWindow int    `json:"context_window"`
	IsActive      bool   `json:"is_active"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
}
