package protocol

import (
	"github.com/JoaoAnunciacaoDev/PBL---VaiJunto-Concorrencia-E-Conectividade/internal/models"
	"github.com/google/uuid"
)

type CreateUserRequest struct {
	Name          string          `json:"name"`
	Email         string          `json:"email"`
	CPF           string          `json:"cpf,omitempty"`
	Password      string          `json:"password"`
	Role          models.UserRole `json:"role"`
	WalletAddress string          `json:"wallet_address,omitempty"`
	IdentityHash  string          `json:"identity_hash,omitempty"`
}

type UserResponse struct {
	ID            uuid.UUID       `json:"uuid"`
	Name          string          `json:"name"`
	Email         string          `json:"email"`
	CPF           string          `json:"cpf,omitempty"`
	Role          models.UserRole `json:"role"`
	CompanyID     string          `json:"company_id,omitempty"`
	WalletAddress string          `json:"wallet_address,omitempty"`
	IdentityHash  string          `json:"identity_hash,omitempty"`
	ReservationID uuid.UUID       `json:"reservation_id,omitempty"`
	SegmentIndex  int             `json:"segment_index,omitempty"`
	NoShow        bool            `json:"no_show,omitempty"`
}

type DriverResponse struct {
	UserResponse
	Vehicle *models.Vehicle `json:"vehicle,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
