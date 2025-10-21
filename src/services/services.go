package services

import (
	"myAppTask/src/models"
	"myAppTask/src/repository"
)

type Service struct {
	repo *repository.Repository
}

func NewService(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateTask(task models.TaskRequest) error {
	return s.repo.CreateTask(&models.Task{
		Name:        task.Name,
		Description: task.Description,
	})
}

func (s *Service) GetTaskByID(id int) (*models.TaskResponse, error) {
	task, err := s.repo.GetTaskByID(uint(id))
	if err != nil {
		return nil, err
	}
	return &models.TaskResponse{
		ID:          task.ID,
		Name:        task.Name,
		Description: task.Description,
		Completed:   task.Completed,
	}, nil
}

func (s *Service) UpdateTask(id int) error {
	taskToUpdate := &models.Task{
		ID:        uint(id),
		Completed: true,
	}
	return s.repo.UpdateTask(taskToUpdate)

}

func (s *Service) DeleteTask(id int) error {
	return s.repo.DeleteTask(uint(id))
}

func (s *Service) ListTasks() ([]*models.TaskResponse, error) {
	tasks, err := s.repo.ListTasks()
	if err != nil {
		return nil, err
	}
	var taskResponses []*models.TaskResponse
	for _, task := range tasks {
		taskResponses = append(taskResponses, &models.TaskResponse{
			ID:          task.ID,
			Name:        task.Name,
			Description: task.Description,
			Completed:   task.Completed,
		})
	}
	return taskResponses, nil
}
