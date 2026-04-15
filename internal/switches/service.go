package switches

import (
	"fmt"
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

func (s *Service) GetStats(id string) (map[string]any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sw, ok := s.switches[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}

	total := sw.TotalOnTime

	if sw.IsOn && sw.LastOnAt != nil {
		total += time.Since(*sw.LastOnAt)
	}

	stats := map[string]any{
		"id":                      sw.ID,
		"name":                    sw.Name,
		"is_on":                   sw.IsOn,
		"total_on_time_seconds":   total.Seconds(),
		"total_on_time_human":     total.String(),
		"created_at":              sw.CreatedAt,
	}

	return stats, nil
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

func (s *Service) SetState(id string, isOn bool) (*Switch, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sw, ok := s.switches[id]
	if !ok {
		return nil, fmt.Errorf("switch not found")
	}

	now := time.Now()

	if isOn && !sw.IsOn {
		sw.IsOn = true
		sw.LastOnAt = &now
	}

	if !isOn && sw.IsOn {
		if sw.LastOnAt != nil {
			sw.TotalOnTime += now.Sub(*sw.LastOnAt)
		}
		sw.IsOn = false
		sw.LastOnAt = nil
	}

	return sw, nil
}
