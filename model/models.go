
package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// ---------------- TENANT ----------------

type Tenant struct {
	ID        uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey"`
	Name      string       `json:"name" gorm:"not null"`
	Email     string       `json:"email" gorm:"uniqueIndex;not null"`
	Status    TenantStatus `json:"status" gorm:"type:varchar(20);not null;default:ACTIVE"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`

	Users []User `json:"users,omitempty" gorm:"foreignKey:TenantID"`
}

// ---------------- USER ----------------

type User struct {
	ID        uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey"`
	Name      string     `json:"name" gorm:"not null"`
	Email     string     `json:"email" gorm:"uniqueIndex;not null"`
	Password  string     `json:"-" gorm:"not null"`
	TenantID  uuid.UUID  `json:"tenant_id" gorm:"type:uuid;not null;index"`
	Role      UserRole   `json:"role" gorm:"type:varchar(30);not null;default:MEMBER"`
	Status    UserStatus `json:"status" gorm:"type:varchar(20);not null;default:PENDING"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Tenant  Tenant   `json:"-" gorm:"foreignKey:TenantID"`
	ApiKeys []APIKey `json:"api_keys,omitempty" gorm:"foreignKey:UserID"`
}

// ---------------- API KEY ----------------

type APIKey struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	TenantID  uuid.UUID `json:"tenant_id" gorm:"type:uuid;not null;index"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null;index"`
	Name      string    `json:"name" gorm:"not null"`
	KeyPrefix string    `json:"key_prefix" gorm:"size:20;not null"`
	KeyHash   string    `json:"-" gorm:"uniqueIndex;not null"`

	Status     APIKeyStatus `json:"status" gorm:"type:varchar(20);not null;default:PENDING"`
	ApprovedBy *uuid.UUID   `json:"approved_by" gorm:"type:uuid"`
	ApprovedAt *time.Time   `json:"approved_at"`
	RejectedAt *time.Time   `json:"rejected_at"`
	ExpiresAt  *time.Time   `json:"expires_at"`
	LastUsedAt *time.Time   `json:"last_used_at"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User             User                     `json:"-" gorm:"foreignKey:UserID"`
	ModelPermissions []APIKeyModelPermission `json:"model_permissions,omitempty" gorm:"foreignKey:APIKeyID"`
}

// ---------------- MODEL ----------------

type Model struct {
	ID              uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey"`
	Name            string       `json:"name" gorm:"not null"`
	Provider        ProviderType `json:"provider" gorm:"type:varchar(30);not null;uniqueIndex:idx_provider_model"`
	ProviderName    string       `json:"provider_name" gorm:"not null;uniqueIndex:idx_provider_model"`
	Description     string       `json:"description"`
	ContextWindow   int          `json:"context_window"`
	SupportsStream  bool         `json:"supports_stream" gorm:"default:true"`
	IsActive        bool         `json:"is_active" gorm:"default:true"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`

	APIKeyPermissions []APIKeyModelPermission `json:"-" gorm:"foreignKey:ModelID"`
}

// ---------------- API KEY MODEL PERMISSION ----------------

type APIKeyModelPermission struct {
	ID         uuid.UUID `json:"id" gorm:"type:uuid;primaryKey"`
	APIKeyID   uuid.UUID `json:"api_key_id" gorm:"type:uuid;not null;uniqueIndex:idx_api_key_model"`
	ModelID    uuid.UUID `json:"model_id" gorm:"type:uuid;not null;uniqueIndex:idx_api_key_model"`
	ApprovedBy uuid.UUID `json:"approved_by" gorm:"type:uuid;not null"`
	ApprovedAt time.Time `json:"approved_at"`

	APIKey APIKey `json:"-" gorm:"foreignKey:APIKeyID"`
	Model  Model  `json:"model,omitempty" gorm:"foreignKey:ModelID"`
}

// ---------------- PROVIDER CREDENTIAL ----------------

type ProviderCredential struct {
	ID              uuid.UUID        `json:"id" gorm:"type:uuid;primaryKey"`
	TenantID        uuid.UUID        `json:"tenant_id" gorm:"type:uuid;not null;index"`
	Provider        ProviderType     `json:"provider" gorm:"type:varchar(30);not null"`
	Name            string           `json:"name" gorm:"not null"`
	EncryptedSecret string           `json:"-" gorm:"not null"`
	KeyVersion      string           `json:"-"`
	Status          CredentialStatus `json:"status" gorm:"type:varchar(20);not null;default:ACTIVE"`
	CreatedBy       uuid.UUID        `json:"created_by" gorm:"type:uuid;not null"`
	CreatedAt       time.Time        `json:"created_at"`
	UpdatedAt       time.Time        `json:"updated_at"`
}

// ---------------- PROVIDER ENDPOINT ----------------

type ProviderEndpoint struct {
	ID           uuid.UUID    `json:"id" gorm:"type:uuid;primaryKey"`
	TenantID     uuid.UUID    `json:"tenant_id" gorm:"type:uuid;not null;index"`
	Provider     ProviderType `json:"provider" gorm:"type:varchar(30);not null"`
	Name         string       `json:"name" gorm:"not null"`
	BaseURL      string       `json:"base_url" gorm:"not null"`
	CredentialID *uuid.UUID   `json:"credential_id" gorm:"type:uuid"`
	Status       EndpointStatus `json:"status" gorm:"type:varchar(20);not null;default:ACTIVE"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`

	Credential *ProviderCredential `json:"-" gorm:"foreignKey:CredentialID"`
}

// ---------------- USAGE RECORD ----------------

type UsageRecord struct {
	ID           uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	RequestID    uuid.UUID      `json:"request_id" gorm:"type:uuid;not null;uniqueIndex"`
	TenantID     uuid.UUID      `json:"tenant_id" gorm:"type:uuid;not null;index"`
	UserID       uuid.UUID      `json:"user_id" gorm:"type:uuid;not null;index"`
	APIKeyID     uuid.UUID      `json:"api_key_id" gorm:"type:uuid;not null;index"`
	ModelID      uuid.UUID      `json:"model_id" gorm:"type:uuid;not null;index"`
	Provider     ProviderType   `json:"provider" gorm:"type:varchar(30);not null"`
	InputTokens  int64          `json:"input_tokens" gorm:"default:0"`
	OutputTokens int64          `json:"output_tokens" gorm:"default:0"`
	TotalTokens  int64          `json:"total_tokens" gorm:"default:0"`
	LatencyMs    int64          `json:"latency_ms"`
	TTFTMs       int64          `json:"ttft_ms"`
	Cost         decimal.Decimal `json:"cost" gorm:"type:numeric(20,10);default:0"`
	StatusCode   int            `json:"status_code"`
	ErrorCode    string         `json:"error_code,omitempty"`
	CreatedAt    time.Time      `json:"created_at" gorm:"index"`
}

// ---------------- AUDIT LOG ----------------

type AuditLog struct {
	ID           uuid.UUID      `json:"id" gorm:"type:uuid;primaryKey"`
	TenantID     uuid.UUID      `json:"tenant_id" gorm:"type:uuid;not null;index"`
	ActorID      uuid.UUID      `json:"actor_id" gorm:"type:uuid;not null;index"`
	Action       string         `json:"action" gorm:"not null"`
	ResourceType string         `json:"resource_type" gorm:"not null"`
	ResourceID   uuid.UUID      `json:"resource_id" gorm:"type:uuid;not null"`
	Description  string         `json:"description"`
	Metadata     datatypes.JSON `json:"metadata" gorm:"type:jsonb"`
	IPAddress    string         `json:"ip_address"`
	UserAgent    string         `json:"user_agent"`
	CreatedAt    time.Time      `json:"created_at" gorm:"index"`
}

// ---------------- STATUS CONSTANTS ----------------

type TenantStatus string
type UserRole string
type UserStatus string
type APIKeyStatus string
type ProviderType string
type CredentialStatus string
type EndpointStatus string

const (
	TenantActive    TenantStatus = "ACTIVE"
	TenantInactive  TenantStatus = "INACTIVE"
	TenantSuspended TenantStatus = "SUSPENDED"
)

const (
	RoleTenantAdmin UserRole = "TENANT_ADMIN"
	RoleMember      UserRole = "MEMBER"
)

const (
	UserPending  UserStatus = "PENDING"
	UserApproved UserStatus = "APPROVED"
	UserRejected UserStatus = "REJECTED"
	UserInactive UserStatus = "INACTIVE"
)

const (
	APIKeyPending  APIKeyStatus = "PENDING"
	APIKeyActive   APIKeyStatus = "ACTIVE"
	APIKeyRejected APIKeyStatus = "REJECTED"
	APIKeyRevoked  APIKeyStatus = "REVOKED"
)

const (
	ProviderAnthropic ProviderType = "ANTHROPIC"
	ProviderOpenAI    ProviderType = "OPENAI"
	ProviderGemini    ProviderType = "GEMINI"
	ProviderVLLM      ProviderType = "VLLM"
)

const (
	CredentialActive   CredentialStatus = "ACTIVE"
	CredentialInactive CredentialStatus = "INACTIVE"
)

const (
	EndpointActive   EndpointStatus = "ACTIVE"
	EndpointInactive EndpointStatus = "INACTIVE"
)

// ---------------- UUID HOOK ----------------

func (t *Tenant) BeforeCreate(tx *gorm.DB) error {
	if t.ID == uuid.Nil {
		t.ID = uuid.New()
	}
	return nil
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (a *APIKey) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func (m *Model) BeforeCreate(tx *gorm.DB) error {
	if m.ID == uuid.Nil {
		m.ID = uuid.New()
	}
	return nil
}

func (p *APIKeyModelPermission) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *ProviderCredential) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (p *ProviderEndpoint) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func (u *UsageRecord) BeforeCreate(tx *gorm.DB) error {
	if u.ID == uuid.Nil {
		u.ID = uuid.New()
	}
	return nil
}

func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}








 



