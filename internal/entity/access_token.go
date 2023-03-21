package entity

import "time"

type AccessToken struct {
	ID        int32      `json:"id"`
	UserID    int32      `json:"userId"`
	Token     string     `json:"token,omitempty"`
	TokenHash string     `json:"tokenHash,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
	DeletedAt *time.Time `json:"deletedAt"`
}
