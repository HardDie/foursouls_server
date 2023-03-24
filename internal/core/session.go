package core

import (
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/HardDie/foursouls_server/internal/errs"
)

const (
	// MaxSessionUsers By default only 4 players can play FourSouls
	MaxSessionUsers = 4
)

type Session struct {
	ID       string  `json:"id"`
	Title    string  `json:"title"`
	Password string  `json:"password"`
	OwnerID  int32   `json:"ownerId"`
	UsersID  []int32 `json:"usersId"`

	mutex sync.Mutex
}

func NewSession(title, password string, userID int32) (*Session, error) {
	id, err := uuid.NewUUID()
	if err != nil {
		return nil, fmt.Errorf("error generate uuid: %w", err)
	}

	return &Session{
		ID:       id.String(),
		Title:    title,
		Password: password,
		OwnerID:  userID,
		UsersID:  []int32{userID},
	}, nil
}

func (s *Session) Join(password string, userID int32) error {
	// Validate password
	if s.Password != "" {
		if s.Password != password {
			return errs.SessionWrongPassword
		}
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	// Check if session is full
	if len(s.UsersID) >= MaxSessionUsers {
		return errs.SessionIsFull
	}

	// Join user to session
	s.UsersID = append(s.UsersID, userID)
	return nil
}

func (s *Session) Disconnect(userID int32) (int, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	var err error
	if userID == s.OwnerID {
		err = s.disconnectOwner(userID)
	} else {
		err = s.disconnectUser(userID)
	}
	return len(s.UsersID), err
}
func (s *Session) disconnectOwner(userID int32) error {
	if len(s.UsersID) == 1 {
		if s.UsersID[0] == userID {
			s.UsersID = []int32{}
			return nil
		}
		s.UsersID = []int32{}
		return errs.CoreSessionOwnerNotInListOfUsers
	}

	var newOwnerID int32
	var newUsersID []int32
	for _, user := range s.UsersID {
		if user == userID {
			continue
		}
		if newOwnerID == 0 {
			newOwnerID = user
		}
		newUsersID = append(newUsersID, user)
	}
	s.OwnerID = newOwnerID
	if len(s.UsersID) == len(newUsersID) {
		return errs.CoreSessionOwnerNotInListOfUsers
	}
	s.UsersID = newUsersID
	return nil
}
func (s *Session) disconnectUser(userID int32) error {
	if len(s.UsersID) == 1 {
		if s.UsersID[0] == userID {
			s.UsersID = []int32{}
			return errs.CoreSessionOnlyUserNotOwner
		}
		return errs.CoreSessionUserNotInSession
	}

	var newUsersID []int32
	for _, user := range s.UsersID {
		if user == userID {
			continue
		}
		newUsersID = append(newUsersID, user)
	}
	if len(s.UsersID) == len(newUsersID) {
		return errs.CoreSessionUserNotInSession
	}
	s.UsersID = newUsersID
	return nil
}
