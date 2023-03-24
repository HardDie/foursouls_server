package service

import (
	"context"
	"sync"

	"github.com/HardDie/foursouls_server/internal/core"
	"github.com/HardDie/foursouls_server/internal/dto"
	"github.com/HardDie/foursouls_server/internal/entity"
	"github.com/HardDie/foursouls_server/internal/errs"
	"github.com/HardDie/foursouls_server/internal/logger"
	"github.com/HardDie/foursouls_server/internal/repository/memory"
	"github.com/HardDie/foursouls_server/internal/utils"
)

const (
	// MaxSessionUsers By default only 4 players can play FourSouls
	MaxSessionUsers = 4
)

type ISessions interface {
	Create(ctx context.Context, req *dto.SessionsCreateRequest) (*entity.Session, error)
	Join(ctx context.Context, req *dto.SessionsJoinRequest) (*entity.Session, error)
	List(ctx context.Context) []entity.Session
	Disconnect(ctx context.Context) error
}

type Sessions struct {
	sessions       map[string]*core.Session
	sessionRWMutex sync.RWMutex

	usersInSession memory.IUsersInSession
	publicSession  memory.IPublicSessions
}

func NewSessions(usersInSession memory.IUsersInSession, publicSession memory.IPublicSessions) *Sessions {
	return &Sessions{
		sessions:       make(map[string]*core.Session),
		usersInSession: usersInSession,
		publicSession:  publicSession,
	}
}

func (s *Sessions) Create(ctx context.Context, req *dto.SessionsCreateRequest) (*entity.Session, error) {
	userID := utils.GetUserIDFromContext(ctx)
	s.sessionRWMutex.Lock()
	defer s.sessionRWMutex.Unlock()

	// Check if user busy
	if s.usersInSession.CheckUserInSession(userID) != "" {
		return nil, errs.UserAlreadyInSession
	}

	// Create new session
	session, err := core.NewSession(req.Title, req.Password, userID)
	if err != nil {
		return nil, err
	}

	// Check if such session not exist
	if _, ok := s.sessions[session.ID]; ok {
		return nil, errs.InternalError.AddMessage("new session have uuid as existing session")
	}

	// Set user busy with created session
	err = s.usersInSession.RegisterUserInSession(userID, session.ID)
	if err != nil {
		return nil, err
	}

	// If session public add to list
	if req.Password == "" {
		err = s.publicSession.AddSession(session.ID, session.Title)
		if err != nil {
			logger.Error.Printf("error adding just created session %q to public list: %v", session.ID, err.Error())
		}
	}

	s.sessions[session.ID] = session
	return &entity.Session{
		ID:       session.ID,
		Title:    session.Title,
		Password: session.Password,
		OwnerID:  session.OwnerID,
		UsersID:  session.UsersID,
	}, nil
}
func (s *Sessions) Join(ctx context.Context, req *dto.SessionsJoinRequest) (*entity.Session, error) {
	userID := utils.GetUserIDFromContext(ctx)
	s.sessionRWMutex.Lock()
	defer s.sessionRWMutex.Unlock()

	// Check if user busy
	if s.usersInSession.CheckUserInSession(userID) != "" {
		return nil, errs.UserAlreadyInSession
	}

	// Check if session exist
	session, ok := s.sessions[req.ID]
	if !ok {
		return nil, errs.SessionNotExist
	}

	// Join user to session
	err := session.Join(req.Password, userID)
	if err != nil {
		return nil, err
	}

	// Set user busy with joined session
	err = s.usersInSession.RegisterUserInSession(userID, session.ID)
	if err != nil {
		session.Disconnect(userID)
		return nil, err
	}

	return &entity.Session{
		ID:       session.ID,
		Title:    session.Title,
		Password: session.Password,
		OwnerID:  session.OwnerID,
		UsersID:  session.UsersID,
	}, nil
}
func (s *Sessions) List(ctx context.Context) []entity.Session {
	return s.publicSession.List()
}
func (s *Sessions) Disconnect(ctx context.Context) error {
	userID := utils.GetUserIDFromContext(ctx)

	sessionID := s.usersInSession.CheckUserInSession(userID)
	if sessionID == "" {
		return errs.SessionsUserNotInSession
	}

	s.sessionRWMutex.Lock()
	defer s.sessionRWMutex.Unlock()
	session, ok := s.sessions[sessionID]
	if !ok {
		return errs.SessionsSessionNotFound
	}

	countPlayers, disconnectErr := session.Disconnect(userID)
	if countPlayers == 0 {
		// We need to remove session even if we got error
		delete(s.sessions, sessionID)
		if session.Password == "" {
			err := s.publicSession.DeleteSession(sessionID)
			if err != nil {
				logger.Error.Println("error deleting session from public list:", err.Error())
			}
		}
	}
	// We need to remove relation user with session even if we got error
	err := s.usersInSession.DeleteUserFromSession(userID)
	if err != nil {
		logger.Error.Println("error deleting user from session:", err.Error())
	}

	// Check if we got error at disconnecting
	if disconnectErr != nil {
		return disconnectErr
	}
	return nil
}
