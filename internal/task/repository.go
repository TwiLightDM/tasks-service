package task

import (
	"gorm.io/gorm"
)

type TaskRepository interface {
	CreateTask(task Task) error
	ReadTasksByUserId(userId string) ([]Task, error)
	ReadTaskById(id string) (Task, error)
	ReadAllTasks() ([]Task, error)
	UpdateTask(id string, task Task) (Task, error)
	DeleteTask(id string) error
}

type taskRepository struct {
	db *gorm.DB
}

func NewTaskRepository(db *gorm.DB) TaskRepository {
	return &taskRepository{db: db}
}

func (r taskRepository) CreateTask(task Task) error {
	return r.db.Create(&task).Error
}

func (r taskRepository) ReadTasksByUserId(userId string) ([]Task, error) {
	var tasks []Task
	err := r.db.Where("user_id = ?", userId).Find(&tasks).Error
	return tasks, err
}

func (r taskRepository) ReadAllTasks() ([]Task, error) {
	var tasks []Task
	err := r.db.Find(&tasks).Error
	return tasks, err
}

func (r taskRepository) ReadTaskById(id string) (Task, error) {
	var task Task
	err := r.db.Where("id = ?", id).First(&task).Error
	return task, err
}

func (r taskRepository) UpdateTask(id string, task Task) (Task, error) {
	var updatedTask Task

	err := r.db.Model(&Task{}).
		Where("id = ?", id).
		Updates(task).
		Scan(&updatedTask).Error

	if err != nil {
		return Task{}, err
	}

	return updatedTask, nil
}

func (r taskRepository) DeleteTask(id string) error {
	return r.db.Delete(&Task{}, "id = ?", id).Error
}
