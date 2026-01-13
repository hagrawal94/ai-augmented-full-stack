package models

import "backend/pkg/mode"

type AIRequest struct {
	UserPrompt string     `json:"user_prompt"`
	Mode       *mode.Mode `json:"mode,omitempty"`
}
