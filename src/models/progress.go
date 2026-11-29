package models

import (
	"time"
	"encoding/json"
)

type TaskReward struct {
    ID              string    `json:"id"`
    CompanyMemberID string    `json:"company_member_id"`
    TaskID          *string   `json:"task_id"`
    WorkflowStepID  *string   `json:"workflow_step_id"`
    XPEarned        int       `json:"xp_earned"`
    Reason          string    `json:"reason"`
    CreatedAt       time.Time `json:"created_at"`
}

type Achievement struct {
    ID          string          `json:"id"`
    Name        string          `json:"name"`
    Description string          `json:"description"`
    Icon        *string         `json:"icon"`
    XPReward    int             `json:"xp_reward"`
    Criteria    json.RawMessage `json:"criteria"`
    CreatedAt   time.Time       `json:"created_at"`
}

type UserAchievement struct {
    ID            string    `json:"id"`
    UserID        string    `json:"user_id"`
    AchievementID string    `json:"achievement_id"`
    EarnedAt      time.Time `json:"earned_at"`
}