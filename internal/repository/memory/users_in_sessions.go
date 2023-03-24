package memory

import (
	"sync"

	"github.com/HardDie/foursouls_server/internal/errs"
)

type IUsersInSession interface {
	RegisterUserInSession(userID int32, sessionID string) error
	DeleteUserFromSession(userID int32) error
	CheckUserInSession(userID int32) string
}

type usersInSession struct {
	mapping map[int32]string
	rwMutex sync.RWMutex
}

func NewUserInSession() IUsersInSession {
	return &usersInSession{
		mapping: make(map[int32]string),
	}
}

func (r *usersInSession) RegisterUserInSession(userID int32, sessionID string) error {
	r.rwMutex.Lock()
	defer r.rwMutex.Unlock()

	if _, ok := r.mapping[userID]; ok {
		return errs.SessionAlreadyJoined
	}

	r.mapping[userID] = sessionID
	return nil
}
func (r *usersInSession) DeleteUserFromSession(userID int32) error {
	r.rwMutex.Lock()
	defer r.rwMutex.Unlock()

	if _, ok := r.mapping[userID]; !ok {
		return errs.UsersInSessionUserNotInSession
	}

	delete(r.mapping, userID)
	return nil
}
func (r *usersInSession) CheckUserInSession(userID int32) string {
	r.rwMutex.RLock()
	defer r.rwMutex.RUnlock()

	sessionID, ok := r.mapping[userID]
	if !ok {
		return ""
	}
	return sessionID
}
