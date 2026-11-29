package models

import "time"

type TaskSubmission struct {
    ID          string    `json:"id"`
    TaskID      string    `json:"task_id"`
    SubmittedBy string    `json:"submitted_by"`
    Summary     string    `json:"summary"`
    Details     *string   `json:"details"`
    Status      string    `json:"status"`
    SubmittedAt time.Time `json:"submitted_at"`
}

type SubmissionReview struct {
    ID               string     `json:"id"`
    SubmissionID     string     `json:"submission_id"`
    ReviewerMemberID string     `json:"reviewer_member_id"`
    Decision         string     `json:"decision"`
    Feedback         *string    `json:"feedback"`
    ReviewedAt       time.Time  `json:"reviewed_at"`
}