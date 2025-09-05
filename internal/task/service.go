package task

import (
	"github.com/google/uuid"
)

type Service interface {
	CreateTask(task Task) (Task, error)
	ReadTasksByUserId(userId string) ([]Task, error)
	ReadAllTasks() ([]Task, error)
	ReadTaskById(id string) (Task, error)
	UpdateTask(id string, task Task) (Task, error)
	DeleteTask(id string) error
}

type service struct {
	repo TaskRepository
}

func NewTaskService(repo TaskRepository) Service {
	return &service{repo: repo}
}

func (s service) CreateTask(task Task) (Task, error) {
	task.Id = uuid.NewString()

	err := s.repo.CreateTask(task)
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func (s service) ReadTasksByUserId(userId string) ([]Task, error) {
	tasks, err := s.repo.ReadTasksByUserId(userId)
	if err != nil {
		return []Task{}, err
	}

	return tasks, nil
}

func (s service) ReadAllTasks() ([]Task, error) {
	tasks, err := s.repo.ReadAllTasks()
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s service) ReadTaskById(id string) (Task, error) {
	task, err := s.repo.ReadTaskById(id)
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func (s service) UpdateTask(id string, task Task) (Task, error) {
	task, err := s.repo.UpdateTask(id, task)
	if err != nil {
		return Task{}, err
	}

	return task, nil
}

func (s service) DeleteTask(id string) error {
	err := s.repo.DeleteTask(id)
	if err != nil {
		return err
	}

	return nil
}
