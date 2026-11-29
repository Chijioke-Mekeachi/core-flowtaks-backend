package models

import "time"

type User struct {
    ID            string    `json:"id"`
    FirstName     string    `json:"first_name"`
    LastName      string    `json:"last_name"`
    Email         string    `json:"email"`
    Phone         *string   `json:"phone"`
    AvatarURL     *string   `json:"avatar_url"`
    EmailVerified bool      `json:"email_verified"`
    AccountStatus string    `json:"account_status"`
    Timezone      string    `json:"timezone"`
    CreatedAt     time.Time `json:"created_at"`
    UpdatedAt     time.Time `json:"updated_at"`
}

type UserCredential struct {
    ID                string    `json:"id"`
    UserID            string    `json:"user_id"`
    PasswordHash      string    `json:"password_hash"`
    PasswordChangedAt time.Time `json:"password_changed_at"`
    CreatedAt         time.Time `json:"created_at"`
    UpdatedAt         time.Time `json:"updated_at"`
}

type OAuthAccount struct {
    ID             string    `json:"id"`
    UserID         string    `json:"user_id"`
    Provider       string    `json:"provider"`
    ProviderUserID string    `json:"provider_user_id"`
    ProviderEmail  *string   `json:"provider_email"`
    CreatedAt      time.Time `json:"created_at"`
}

type OTP struct {
    ID        string     `json:"id"`
    UserID    *string    `json:"user_id"`
    Email     string     `json:"email"`
    CodeHash  string     `json:"code_hash"`
    Purpose   string     `json:"purpose"`
    ExpiresAt time.Time  `json:"expires_at"`
    Attempts  int        `json:"attempts"`
    ConsumedAt *time.Time `json:"consumed_at"`
    CreatedAt time.Time  `json:"created_at"`
}

type UserSession struct {
    ID               string     `json:"id"`
    UserID           string     `json:"user_id"`
    RefreshTokenHash string     `json:"refresh_token_hash"`
    DeviceName       *string    `json:"device_name"`
    IPAddress        *string    `json:"ip_address"`
    UserAgent        *string    `json:"user_agent"`
    ExpiresAt        time.Time  `json:"expires_at"`
    RevokedAt        *time.Time `json:"revoked_at"`
    CreatedAt        time.Time  `json:"created_at"`
}