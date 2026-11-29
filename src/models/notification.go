package models

import (
	"time"
	"encoding/json"
)

type Notification struct {
    ID            string     `json:"id"`
    UserID        string     `json:"user_id"`
    CompanyID     *string    `json:"company_id"`
    Type          string     `json:"type"`
    Title         string     `json:"title"`
    Message       string     `json:"message"`
    ReferenceType *string    `json:"reference_type"`
    ReferenceID   *string    `json:"reference_id"`
    ReadAt        *time.Time `json:"read_at"`
    CreatedAt     time.Time  `json:"created_at"`
}

type NotificationPreference struct {
    ID               string `json:"id"`
    UserID           string `json:"user_id"`
    NotificationType string `json:"notification_type"`
    InAppEnabled     bool   `json:"in_app_enabled"`
    EmailEnabled     bool   `json:"email_enabled"`
}

type AuditLog struct {
    ID          string          `json:"id"`
    CompanyID   string          `json:"company_id"`
    ActorUserID *string         `json:"actor_user_id"`
    Action      string          `json:"action"`
    EntityType  string          `json:"entity_type"`
    EntityID    *string         `json:"entity_id"`
    OldValues   json.RawMessage `json:"old_values"`
    NewValues   json.RawMessage `json:"new_values"`
    IPAddress   *string         `json:"ip_address"`
    CreatedAt   time.Time       `json:"created_at"`
}

type BackgroundJob struct {
    ID           string          `json:"id"`
    JobType      string          `json:"job_type"`
    Payload      json.RawMessage `json:"payload"`
    Status       string          `json:"status"`
    Attempts     int             `json:"attempts"`
    MaxAttempts  int             `json:"max_attempts"`
    AvailableAt  time.Time       `json:"available_at"`
    LockedAt     *time.Time      `json:"locked_at"`
    LastError    *string         `json:"last_error"`
    CreatedAt    time.Time       `json:"created_at"`
    CompletedAt  *time.Time      `json:"completed_at"`
}

type EmailDelivery struct {
    ID        string          `json:"id"`
    Recipient string          `json:"recipient"`
    Subject   string          `json:"subject"`
    Template  string          `json:"template"`
    Payload   json.RawMessage `json:"payload"`
    Status    string          `json:"status"`
    Attempts  int             `json:"attempts"`
    LastError *string         `json:"last_error"`
    SentAt    *time.Time      `json:"sent_at"`
    CreatedAt time.Time       `json:"created_at"`
}