package main

import (
	"context"
	"database/sql"
	"errors"
	"time"
)


var ErrNotFound = errors.New("task not found")


type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}


type TaskStore interface {
	Create(ctx context.Context, title string) (Task, error)
	GetAll(ctx context.Context) ([]Task, error)
	GetByID(ctx context.Context, id int) (Task, error)
	Update(ctx context.Context, id int, title string, done bool) (Task, error)
	Delete(ctx context.Context, id int) error
}


type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}


func (s *PostgresStore) Init(ctx context.Context) error {
	query := `
	CREATE TABLE IF NOT EXISTS tasks (
		id SERIAL PRIMARY KEY,
		title TEXT NOT NULL,
		done BOOLEAN NOT NULL DEFAULT FALSE,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	);`
	_, err := s.db.ExecContext(ctx, query)
	return err
}

func (s *PostgresStore) Create(ctx context.Context, title string) (Task, error) {
	var t Task
	
	query := `INSERT INTO tasks (title) VALUES ($1) RETURNING id, title, done, created_at`
	err := s.db.QueryRowContext(ctx, query, title).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	return t, err
}

func (s *PostgresStore) GetAll(ctx context.Context) ([]Task, error) {
	query := `SELECT id, title, done, created_at FROM tasks ORDER BY id ASC`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()


	tasks := []Task{}
	for rows.Next() {
		var t Task
		if err := rows.Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	
	return tasks, rows.Err()
}

func (s *PostgresStore) GetByID(ctx context.Context, id int) (Task, error) {
	var t Task
	query := `SELECT id, title, done, created_at FROM tasks WHERE id = $1`
	err := s.db.QueryRowContext(ctx, query, id).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (s *PostgresStore) Update(ctx context.Context, id int, title string, done bool) (Task, error) {
	var t Task
	query := `UPDATE tasks SET title = $1, done = $2 WHERE id = $3 RETURNING id, title, done, created_at`
	err := s.db.QueryRowContext(ctx, query, title, done, id).Scan(&t.ID, &t.Title, &t.Done, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return t, err
}

func (s *PostgresStore) Delete(ctx context.Context, id int) error {
	query := `DELETE FROM tasks WHERE id = $1`
	res, err := s.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}