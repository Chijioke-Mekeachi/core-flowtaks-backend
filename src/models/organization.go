package models

import "time"

type Department struct {
    ID             string    `json:"id"`
    CompanyID      string    `json:"company_id"`
    Name           string    `json:"name"`
    Description    *string   `json:"description"`
    ManagerMemberID *string  `json:"manager_member_id"`
    CreatedAt      time.Time `json:"created_at"`
    UpdatedAt      time.Time `json:"updated_at"`
}

type Position struct {
    ID           string    `json:"id"`
    CompanyID    string    `json:"company_id"`
    Title        string    `json:"title"`
    Description  *string   `json:"description"`
    DepartmentID *string   `json:"department_id"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}