package dto

type UserGetRequest struct {
	ID int32 `json:"id" validate:"gt=0"`
}
