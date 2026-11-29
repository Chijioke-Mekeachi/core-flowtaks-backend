package models
import (
	"time"
	"encoding/json"
)

type Project struct {
    ID          string     `json:"id"`
    CompanyID   string     `json:"company_id"`
    Name        string     `json:"name"`
    Description *string    `json:"description"`
    Status      string     `json:"status"`
    Priority    string     `json:"priority"`
    StartDate   *time.Time `json:"start_date"`
    Deadline    *time.Time `json:"deadline"`
    CreatedBy   string     `json:"created_by"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
}

type Task struct {
    ID               string     `json:"id"`
    CompanyID        string     `json:"company_id"`
    ProjectID        *string    `json:"project_id"`
    Title            string     `json:"title"`
    Description      *string    `json:"description"`
    TaskType         string     `json:"task_type"`
    Priority         string     `json:"priority"`
    Status           string     `json:"status"`
    Location         *string    `json:"location"`
    StartAt          *time.Time `json:"start_at"`
    Deadline         *time.Time `json:"deadline"`
    CreatedBy        string     `json:"created_by"`
    ReviewerMemberID *string    `json:"reviewer_member_id"`
    CreatedAt        time.Time  `json:"created_at"`
    UpdatedAt        time.Time  `json:"updated_at"`
}

type TaskAssignee struct {
    ID              string     `json:"id"`
    TaskID          string     `json:"task_id"`
    CompanyMemberID string     `json:"company_member_id"`
    AssignedBy      string     `json:"assigned_by"`
    AssignedAt      time.Time  `json:"assigned_at"`
    AcceptedAt      *time.Time `json:"accepted_at"`
    Status          string     `json:"status"`
}

type TaskDependency struct {
    ID              string    `json:"id"`
    TaskID          string    `json:"task_id"`
    DependsOnTaskID string    `json:"depends_on_task_id"`
    CreatedAt       time.Time `json:"created_at"`
}

type TaskComment struct {
    ID              string    `json:"id"`
    TaskID          string    `json:"task_id"`
    CompanyMemberID string    `json:"company_member_id"`
    Content         string    `json:"content"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

type TaskActivity struct {
    ID           string          `json:"id"`
    TaskID       string          `json:"task_id"`
    ActorMemberID *string         `json:"actor_member_id"`
    Action       string          `json:"action"`
    OldValue     json.RawMessage `json:"old_value"`
    NewValue     json.RawMessage `json:"new_value"`
    CreatedAt    time.Time       `json:"created_at"`
}