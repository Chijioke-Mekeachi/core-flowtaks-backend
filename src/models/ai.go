package models

import (
	"time"
	"encoding/json"
)

type TaskAIPreference struct {
    ID              string    `json:"id"`
    TaskID          string    `json:"task_id"`
    CompanyMemberID string    `json:"company_member_id"`
    Enabled         bool      `json:"enabled"`
    UpdatedAt       time.Time `json:"updated_at"`
}

type TaskWorkflow struct {
    ID              string     `json:"id"`
    TaskID          string     `json:"task_id"`
    CompanyMemberID string     `json:"company_member_id"`
    Title           string     `json:"title"`
    Description     *string    `json:"description"`
    Status          string     `json:"status"`
    GeneratedBy     string     `json:"generated_by"`
    AcceptedAt      *time.Time `json:"accepted_at"`
    CreatedAt       time.Time  `json:"created_at"`
    UpdatedAt       time.Time  `json:"updated_at"`
}

type WorkflowStep struct {
    ID                string     `json:"id"`
    WorkflowID        string     `json:"workflow_id"`
    Title             string     `json:"title"`
    Description       *string    `json:"description"`
    Sequence          int        `json:"sequence"`
    EstimatedMinutes  *int       `json:"estimated_minutes"`
    CompletionCriteria *string   `json:"completion_criteria"`
    Status            string     `json:"status"`
    XPReward          int        `json:"xp_reward"`
    CompletedAt       *time.Time `json:"completed_at"`
    CreatedAt         time.Time  `json:"created_at"`
    UpdatedAt         time.Time  `json:"updated_at"`
}

type WorkflowStepDependency struct {
    ID               string `json:"id"`
    WorkflowStepID   string `json:"workflow_step_id"`
    DependsOnStepID  string `json:"depends_on_step_id"`
}

type AIGeneration struct {
    ID         string          `json:"id"`
    UserID     string          `json:"user_id"`
    TaskID     *string         `json:"task_id"`
    Provider   string          `json:"provider"`
    Model      string          `json:"model"`
    Prompt     string          `json:"prompt"`
    Response   json.RawMessage `json:"response"`
    Status     string          `json:"status"`
    TokensUsed *int            `json:"tokens_used"`
    CreatedAt  time.Time       `json:"created_at"`
}