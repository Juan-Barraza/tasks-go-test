package repository

import (
	"database/sql"
	"myAppTask/src/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateTask(task *models.Task) error {
	query := "INSERT INTO tasks (name, description) VALUES ($1, $2)"
	_, err := r.db.Exec(query, task.Name, task.Description)
	return err
}

func (r *Repository) GetTaskByID(id uint) (*models.Task, error) {
	var task models.Task
	query := "SELECT name, description, completed FROM tasks WHERE id = $1"
	row := r.db.QueryRow(query, id)

	err := row.Scan(&task.Name, &task.Description, &task.Completed)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *Repository) UpdateTask(task *models.Task) error {
	query := "UPDATE tasks SET  completed = $1 WHERE id = $2"
	_, err := r.db.Exec(query, task.Completed, task.ID)
	return err
}

func (r *Repository) DeleteTask(id uint) error {
	query := "DELETE FROM tasks WHERE id = $1"
	_, err := r.db.Exec(query, id)
	return err
}

func (r *Repository) ListTasks() ([]*models.Task, error) {
	query := "SELECT id, name, description, completed FROM tasks"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []*models.Task
	for rows.Next() {
		var task models.Task
		err := rows.Scan(&task.ID, &task.Name, &task.Description, &task.Completed)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, &task)
	}
	return tasks, nil
}
