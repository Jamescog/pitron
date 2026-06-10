package tasks

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Jamescog/pitron/internal/models"
)

var (
	ErrForbidden = errors.New("forbidden")
)

type Service interface {
	CreateTask(userID, title, description string) (*models.Task, error)
	ListTasks(userID string) ([]models.Task, error)
	UpdateTask(userID, taskID string, req updateRequest) (*models.Task, error)
	DeleteTask(userID, taskID string) error
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateTask(userID, title, description string) (*models.Task, error) {
	task := &models.Task{
		ID:          uuid.New().String(),
		Title:       title,
		Description: description,
		Status:      models.StatusPending,
		UserID:      userID,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Create(task); err != nil {
		return nil, err
	}
	return task, nil
}

func (s *service) ListTasks(userID string) ([]models.Task, error) {
	return s.repo.ListByUserID(userID)
}

func (s *service) UpdateTask(userID, taskID string, req updateRequest) (*models.Task, error) {
	task, err := s.repo.GetByID(taskID)
	if err != nil {
		return nil, err
	}

	if task.UserID != userID {
		return nil, ErrForbidden
	}

	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		if *req.Status != models.StatusPending && *req.Status != models.StatusDone {
			return nil, errors.New("status must be 'pending' or 'done'")
		}
		task.Status = *req.Status
	}

	if err := s.repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}

func (s *service) DeleteTask(userID, taskID string) error {
	task, err := s.repo.GetByID(taskID)
	if err != nil {
		return err
	}

	if task.UserID != userID {
		return ErrForbidden
	}

	return s.repo.Delete(taskID)
}
