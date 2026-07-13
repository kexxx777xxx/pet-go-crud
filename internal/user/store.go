package user

import (
	"cmp"
	"errors"
	"slices"
	"sync"
	"sync/atomic"
)

var ErrNotFound = errors.New("user not found")

type Store struct {
	users     map[int]User
	mu        sync.RWMutex
	currentID atomic.Uint64
}

func NewStore() *Store {
	return &Store{
		users: make(map[int]User),
	}
}

func (s *Store) List() []User {
	s.mu.RLock()

	list := make([]User, 0, len(s.users))
	for _, u := range s.users {
		list = append(list, u)
	}

	s.mu.RUnlock()

	slices.SortFunc(list, func(a, b User) int {
		return cmp.Compare(a.ID, b.ID)
	})

	return list
}

func (s *Store) Get(id int) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.users[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return u, nil
}

func (s *Store) Create(in UserInput) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	u := User{
		ID:    int(s.currentID.Add(1)),
		Name:  in.Name,
		Email: in.Email,
	}

	s.users[u.ID] = u

	return u
}

func (s *Store) Update(id int, in UserInput) (User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	u, ok := s.users[id]
	if !ok {
		return User{}, ErrNotFound
	}

	u.Name = in.Name
	u.Email = in.Email

	s.users[id] = u

	return u, nil
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return ErrNotFound
	}

	delete(s.users, id)

	return nil
}
