package models

import "time"

type Role struct {
    ID           string    `json:"id"`
    CompanyID    *string   `json:"company_id"`
    Name         string    `json:"name"`
    Description  *string   `json:"description"`
    IsSystemRole bool      `json:"is_system_role"`
    CreatedAt    time.Time `json:"created_at"`
}

type Permission struct {
    ID          string  `json:"id"`
    Key         string  `json:"key"`
    Name        string  `json:"name"`
    Description *string `json:"description"`
    Module      string  `json:"module"`
}

type RolePermission struct {
    ID           string    `json:"id"`
    RoleID       string    `json:"role_id"`
    PermissionID string    `json:"permission_id"`
    CreatedAt    time.Time `json:"created_at"`
}

type MemberPermission struct {
    ID              string     `json:"id"`
    CompanyMemberID string     `json:"company_member_id"`
    PermissionID    string     `json:"permission_id"`
    GrantedBy       string     `json:"granted_by"`
    ExpiresAt       *time.Time `json:"expires_at"`
    CreatedAt       time.Time  `json:"created_at"`
}