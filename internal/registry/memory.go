package registry

import (
	"errors"
	"mediasoft_tasks/internal/domain"
)

var (
	ErrRegistryFull     = errors.New("достигнут лимит сотрудников (максимум 512)")
	ErrEmployeeNotFound = errors.New("сотрудник с таким ID не найден")
)

type MemoryRegistry struct {
	employees map[int]*domain.Employee
	maxSize   int
	nextID    int
}

func NewMemoryRegistry(maxSize int) *MemoryRegistry {
	return &MemoryRegistry{
		employees: make(map[int]*domain.Employee),
		maxSize:   maxSize,
		nextID:    1,
	}
}

func (r *MemoryRegistry) Add(name string, age int, position string, salary int) (*domain.Employee, error) {
	if len(r.employees) >= r.maxSize {
		return nil, ErrRegistryFull
	}

	emp := &domain.Employee{
		ID:       r.nextID,
		Name:     name,
		Age:      age,
		Position: position,
		Salary:   salary,
	}

	r.employees[r.nextID] = emp
	r.nextID++
	return emp, nil
}

func (r *MemoryRegistry) Delete(id int) error {
	if _, exists := r.employees[id]; !exists {
		return ErrEmployeeNotFound
	}
	delete(r.employees, id)
	return nil
}

func (r *MemoryRegistry) List() []*domain.Employee {
	list := make([]*domain.Employee, 0, len(r.employees))
	for _, emp := range r.employees {
		list = append(list, emp)
	}
	return list
}
