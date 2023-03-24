package memory

import (
	"sort"
	"sync"

	"github.com/HardDie/foursouls_server/internal/entity"
	"github.com/HardDie/foursouls_server/internal/errs"
)

type IPublicSessions interface {
	AddSession(id, name string) error
	DeleteSession(id string) error
	List() []entity.Session
}

type publicSessions struct {
	sessionsMap  map[string]entity.Session
	sessionList  []entity.Session
	isListSorted bool
	rwMutex      sync.RWMutex
}

func NewPublicSession() IPublicSessions {
	return &publicSessions{
		sessionsMap: make(map[string]entity.Session),
	}
}

func (r *publicSessions) AddSession(id, title string) error {
	r.rwMutex.Lock()
	defer r.rwMutex.Unlock()

	if _, ok := r.sessionsMap[id]; ok {
		return errs.PublicSessionsAlreadyRegistered
	}

	info := entity.Session{
		ID:    id,
		Title: title,
	}

	r.sessionsMap[id] = info
	r.sessionList = append(r.sessionList, info)
	r.isListSorted = false
	return nil
}
func (r *publicSessions) DeleteSession(id string) error {
	r.rwMutex.Lock()
	defer r.rwMutex.Unlock()

	if _, ok := r.sessionsMap[id]; !ok {
		return errs.PublicSessionsNotExist
	}

	delete(r.sessionsMap, id)
	newSessionList := make([]entity.Session, 0, len(r.sessionList))
	for _, info := range r.sessionList {
		if info.ID == id {
			continue
		}
		newSessionList = append(newSessionList, info)
	}
	r.sessionList = newSessionList
	return nil
}
func (r *publicSessions) List() []entity.Session {
	if len(r.sessionList) == 0 {
		return []entity.Session{}
	}

	// If list sorted, just return copy
	r.rwMutex.RLock()
	if r.isListSorted {
		res := make([]entity.Session, len(r.sessionList))
		copy(res, r.sessionList)
		r.rwMutex.RUnlock()
		return res
	}
	r.rwMutex.RUnlock()

	// If list not sorted, sort and return copy
	r.rwMutex.Lock()
	defer r.rwMutex.Unlock()
	sort.SliceStable(r.sessionList, func(i, j int) bool {
		return r.sessionList[i].Title < r.sessionList[j].Title
	})
	r.isListSorted = true
	res := make([]entity.Session, len(r.sessionList))
	copy(res, r.sessionList)
	return res
}
