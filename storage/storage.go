package storage

import (
	"notification-back/models"
	"sync"
)

type Storage struct {
	mu     sync.RWMutex
	status map[string]string
}

func NewStorage() *Storage {
	return &Storage{
		status: make(map[string]string),
	}
}

func (s *Storage) SetStatus(mensagemID, status string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status[mensagemID] = status
}

func (s *Storage) GetStatus(mensagemID string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	status, exists := s.status[mensagemID]
	return status, exists
}

func (s *Storage) SetInitialStatus(mensagemID string) {
	s.SetStatus(mensagemID, models.StatusAguardando)
}
