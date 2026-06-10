package tasks

import (
	"database/sql"
	"errors"
	"time"

	"github.com/Jamescog/pitron/internal/models"
)

var (
	ErrTaskNotFound = errors.New("task not found")
)

type Repository interface {
	Create(task *models.Task) error
	GetByID(id string) (*models.Task, error)
	ListByUserID(userID string) ([]models.Task, error)
	Update(task *models.Task) error
	Delete(id string) error
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (r *sqliteRepository) Create(task *models.Task) error {
	_, err := r.db.Exec(
		"INSERT INTO tasks (id, title, description, status, user_id, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		task.ID, task.Title, task.Description, task.Status, task.UserID, task.CreatedAt.Format(time.RFC3339),
	)
	return err
}

func (r *sqliteRepository) GetByID(id string) (*models.Task, error) {
	var t models.Task
	var createdAt string
	err := r.db.QueryRow(
		"SELECT id, title, description, status, user_id, created_at FROM tasks WHERE id = ?",
		id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.UserID, &createdAt)
	if err == sql.ErrNoRows {
		return nil, ErrTaskNotFound
	}
	if err != nil {
		return nil, err
	}
	t.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
	return &t, nil
}

func (r *sqliteRepository) ListByUserID(userID string) ([]models.Task, error) {
	rows, err := r.db.Query(
		"SELECT id, title, description, status, user_id, created_at FROM tasks WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := []models.Task{}
	for rows.Next() {
		var t models.Task
		var createdAt string
		if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &t.UserID, &createdAt); err != nil {
			return nil, err
		}
		t.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		tasks = append(tasks, t)
	}
	return tasks, nil
}

func (r *sqliteRepository) Update(task *models.Task) error {
	_, err := r.db.Exec(
		"UPDATE tasks SET title = ?, description = ?, status = ? WHERE id = ?",
		task.Title, task.Description, task.Status, task.ID,
	)
	return err
}

func (r *sqliteRepository) Delete(id string) error {
	_, err := r.db.Exec("DELETE FROM tasks WHERE id = ?", id)
	return err
}
