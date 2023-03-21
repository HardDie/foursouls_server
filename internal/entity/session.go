package entity

type Session struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Password string  `json:"password"`
	OwnerID  int32   `json:"ownerId"`
	UsersID  []int32 `json:"usersId"`
}
