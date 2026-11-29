package models

import "time"

type Company struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Description *string   `json:"description"`
    LogoURL     *string   `json:"logo_url"`
    Industry    *string   `json:"industry"`
    Website     *string   `json:"website"`
    Email       *string   `json:"email"`
    Phone       *string   `json:"phone"`
    Address     *string   `json:"address"`
    Country     *string   `json:"country"`
    Timezone    string    `json:"timezone"`
    OwnerID     string    `json:"owner_id"`
    Status      string    `json:"status"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type CompanyMember struct {
    ID               string     `json:"id"`
    CompanyID        string     `json:"company_id"`
    UserID           string     `json:"user_id"`
    RoleID           string     `json:"role_id"`
    DepartmentID     *string    `json:"department_id"`
    PositionID       *string    `json:"position_id"`
    EmploymentStatus string     `json:"employment_status"`
    JoinedAt         time.Time  `json:"joined_at"`
    InvitedBy        *string    `json:"invited_by"`
    CreatedAt        time.Time  `json:"created_at"`
    UpdatedAt        time.Time  `json:"updated_at"`
}

type CompanyInvitation struct {
    ID                  string     `json:"id"`
    CompanyID           string     `json:"company_id"`
    Email               string     `json:"email"`
    InvitedBy           string     `json:"invited_by"`
    RoleID              string     `json:"role_id"`
    InvitationTokenHash string     `json:"invitation_token_hash"`
    Status              string     `json:"status"`
    ExpiresAt           time.Time  `json:"expires_at"`
    AcceptedAt          *time.Time `json:"accepted_at"`
    CreatedAt           time.Time  `json:"created_at"`
}

type JoinRequest struct {
    ID         string     `json:"id"`
    CompanyID  string     `json:"company_id"`
    UserID     string     `json:"user_id"`
    Message    *string    `json:"message"`
    Status     string     `json:"status"`
    ReviewedBy *string    `json:"reviewed_by"`
    ReviewedAt *time.Time `json:"reviewed_at"`
    CreatedAt  time.Time  `json:"created_at"`
}