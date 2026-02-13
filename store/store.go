package store

import (
	"citizen-app/model"
	"errors"
	"net/mail"
	"sync"
)

var (
	ErrCitizenExists   = errors.New("citizen already exists")
	ErrCitizenNotFound = errors.New("citizen not found")
)

type CitizenStore struct {
	mu       sync.RWMutex
	citizens map[string]model.Citizen
	counter  uint64
}

func NewCitizenStore() *CitizenStore {
	return &CitizenStore{
		citizens: make(map[string]model.Citizen),
	}
}

func validateCitizen(c model.Citizen) error {

	_, err := mail.ParseAddress(c.Email)

	if err != nil {
		return errors.New("invalid email")
	}
	if c.Name == "" {
		return errors.New("empty name")
	}
	return nil
}

// AddCitizen adds a new citizen to the store.
func (s *CitizenStore) AddCitizen(c model.Citizen) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := validateCitizen(c)
	if err != nil {
		return err
	}

	_, exists := s.citizens[c.ID]
	if exists {
		return ErrCitizenExists
	}

	s.citizens[c.ID] = c
	return nil
}

// GetCitizen retrieves a citizen by ID.
func (s *CitizenStore) GetCitizen(id string) (model.Citizen, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c, exists := s.citizens[id]
	if !exists {
		return model.Citizen{}, ErrCitizenNotFound
	}

	return c, nil
}

// DeleteCitizen removes a citizen by ID.
func (s *CitizenStore) DeleteCitizen(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.citizens[id]; !exists {
		return ErrCitizenNotFound
	}

	delete(s.citizens, id)

	return nil
}
