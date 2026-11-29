package models

import "time"

type Meeting struct {
    ID                string     `json:"id"`
    CompanyID         string     `json:"company_id"`
    Title             string     `json:"title"`
    Description       *string    `json:"description"`
    MeetingType       string     `json:"meeting_type"`
    MeetingURL        *string    `json:"meeting_url"`
    PhysicalLocation  *string    `json:"physical_location"`
    StartAt           time.Time  `json:"start_at"`
    EndAt             time.Time  `json:"end_at"`
    Timezone          string     `json:"timezone"`
    Agenda            *string    `json:"agenda"`
    OrganizerMemberID string     `json:"organizer_member_id"`
    Status            string     `json:"status"`
    CreatedAt         time.Time  `json:"created_at"`
    UpdatedAt         time.Time  `json:"updated_at"`
}

type MeetingParticipant struct {
    ID              string     `json:"id"`
    MeetingID       string     `json:"meeting_id"`
    CompanyMemberID string     `json:"company_member_id"`
    ResponseStatus  string     `json:"response_status"`
    InvitedAt       time.Time  `json:"invited_at"`
    RespondedAt     *time.Time `json:"responded_at"`
}

type MeetingMinute struct {
    ID        string    `json:"id"`
    MeetingID string    `json:"meeting_id"`
    Content   string    `json:"content"`
    CreatedBy string    `json:"created_by"`
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
}

type MeetingActionItem struct {
    ID          string     `json:"id"`
    MeetingID   string     `json:"meeting_id"`
    Title       string     `json:"title"`
    Description *string    `json:"description"`
    AssignedTo  *string    `json:"assigned_to"`
    Deadline    *time.Time `json:"deadline"`
    Status      string     `json:"status"`
    CreatedAt   time.Time  `json:"created_at"`
}

type EmployeeAvailability struct {
    ID          string    `json:"id"`
    UserID      string    `json:"user_id"`
    DayOfWeek   int       `json:"day_of_week"`
    StartTime   time.Time `json:"start_time"`
    EndTime     time.Time `json:"end_time"`
    Timezone    string    `json:"timezone"`
    IsAvailable bool      `json:"is_available"`
}