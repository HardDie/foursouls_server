package dto

type SessionsCreateRequest struct {
	Title    string `json:"title" validate:"required"`
	Password string `json:"password"`
}

type SessionsJoinRequest struct {
	ID       string `json:"id" validate:"required"`
	Password string `json:"password"`
}
