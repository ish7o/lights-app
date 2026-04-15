package switches

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Service struct {
	mu       sync.Mutex
	switches map[string]*Switch
}

func NewService() *Service {
	return &Service{
		switches: make(map[string]*Switch),
	}
}

func (s *Service) Create(name string) *Switch {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := uuid.New().String()

	sw := &Switch{
		ID:        id,
		Name:      name,
		IsOn:      false,
		CreatedAt: time.Now(),
	}

	s.switches[id] = sw

	return sw
}

func (s *Service) CreateWithID(id string, name string) *Switch {
	s.mu.Lock()
	defer s.mu.Unlock()

	sw := &Switch{
		ID:        id,
		Name:      name,
		IsOn:      false,
		CreatedAt: time.Now(),
	}

	s.switches[id] = sw
	return sw
}

func (s *Service) GetAll() []*Switch {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]*Switch, 0, len(s.switches))
	for _, sw := range s.switches {
		result = append(result, sw)
	}

	return result
}
