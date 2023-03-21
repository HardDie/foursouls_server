package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/HardDie/foursouls_server/internal/dto"
	"github.com/HardDie/foursouls_server/internal/entity"
	"github.com/HardDie/foursouls_server/internal/errs"
	"github.com/HardDie/foursouls_server/internal/logger"
	"github.com/HardDie/foursouls_server/internal/utils"
)

const (
	// MaxSessionUsers By default only 4 players can play FourSouls
	MaxSessionUsers = 4
)

type ISessions interface {
	Create(ctx context.Context, req *dto.SessionsCreateRequest) (*entity.Session, error)
	Join(ctx context.Context, req *dto.SessionsJoinRequest) (*entity.Session, error)
}

type Sessions struct {
	sessions map[string]*entity.Session
}

func NewSessions() *Sessions {
	return &Sessions{
		sessions: make(map[string]*entity.Session),
	}
}

func (s *Sessions) Create(ctx context.Context, req *dto.SessionsCreateRequest) (*entity.Session, error) {
	userID := utils.GetUserIDFromContext(ctx)

	var sessionID string

	// Just in case try few times if we will get same uuid
	for i := 0; i < 10; i++ {
		id, err := uuid.NewUUID()
		if err != nil {
			logger.Error.Printf("error generating uuid: %v", err.Error())
			return nil, errs.InternalError.AddMessage("uuid generation failed")
		}
		if _, ok := s.sessions[id.String()]; ok {
			logger.Warn.Printf("session with just generated uuid %s already exist", id.String())
			continue
		}

		sessionID = id.String()
		break
	}

	session := &entity.Session{
		ID:       sessionID,
		Title:    req.Title,
		Password: req.Password,
		OwnerID:  userID,
		UsersID:  []int32{userID},
	}
	s.sessions[sessionID] = session

	return session, nil
}
func (s *Sessions) Join(ctx context.Context, req *dto.SessionsJoinRequest) (*entity.Session, error) {
	userID := utils.GetUserIDFromContext(ctx)

	session, ok := s.sessions[req.ID]
	if !ok {
		return nil, errs.SessionNotExist
	}

	if session.Password != "" {
		if session.Password != req.Password {
			return nil, errs.SessionWrongPassword
		}
	}

	if len(session.UsersID) >= MaxSessionUsers {
		return nil, errs.SessionIsFull
	}
	for _, id := range session.UsersID {
		if userID == id {
			return nil, errs.SessionAlreadyJoined
		}
	}
	session.UsersID = append(session.UsersID, userID)

	return session, nil
}
