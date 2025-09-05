package grpc

import (
	"context"
	"fmt"

	taskpb "github.com/TwiLightDM/project-protos/proto/task"
	userpb "github.com/TwiLightDM/project-protos/proto/user"
	"github.com/TwiLightDM/tasks-service/internal/task"
)

type Handler struct {
	svc        task.Service
	userClient userpb.UserServiceClient
	taskpb.UnimplementedTaskServiceServer
}

func NewHandler(svc task.Service, uc userpb.UserServiceClient) *Handler {
	return &Handler{svc: svc, userClient: uc}
}

func (h *Handler) CreateTask(ctx context.Context, req *taskpb.CreateTaskRequest) (*taskpb.CreateTaskResponse, error) {
	// проверяем, что юзер существует
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %s not found: %w", req.UserId, err)
	}

	t, err := h.svc.CreateTask(task.Task{
		UserId: req.UserId,
		Title:  req.Title,
		IsDone: req.IsDone,
	})
	if err != nil {
		return nil, err
	}

	return &taskpb.CreateTaskResponse{Task: &taskpb.Task{
		Id:     t.Id,
		Title:  t.Title,
		UserId: t.UserId,
		IsDone: t.IsDone,
	}}, nil
}

func (h *Handler) GetTask(_ context.Context, req *taskpb.GetTaskRequest) (*taskpb.GetTaskResponse, error) {
	t, err := h.svc.ReadTaskById(req.Id)
	if err != nil {
		return nil, fmt.Errorf("failed to get task %s: %w", req.Id, err)
	}

	return &taskpb.GetTaskResponse{Task: &taskpb.Task{
		Id:     t.Id,
		Title:  t.Title,
		UserId: t.UserId,
		IsDone: t.IsDone,
	}}, nil
}

func (h *Handler) ListTasks(_ context.Context, _ *taskpb.ListTasksRequest) (*taskpb.ListTasksResponse, error) {
	tasks, err := h.svc.ReadAllTasks()
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks: %w", err)
	}

	response := &taskpb.ListTasksResponse{}
	for _, t := range tasks {
		response.Tasks = append(response.Tasks, &taskpb.Task{
			Id:     t.Id,
			Title:  t.Title,
			UserId: t.UserId,
			IsDone: t.IsDone,
		})
	}
	return response, nil
}

func (h *Handler) ListTasksByUser(ctx context.Context, req *taskpb.ListTasksByUserIdRequest) (*taskpb.ListTasksByUserIdResponse, error) {
	// проверяем юзера
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %s not found: %w", req.UserId, err)
	}

	tasks, err := h.svc.ReadTasksByUserId(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("failed to list tasks for user %s: %w", req.UserId, err)
	}

	resp := &taskpb.ListTasksByUserIdResponse{}
	for _, t := range tasks {
		resp.Tasks = append(resp.Tasks, &taskpb.Task{
			Id:     t.Id,
			Title:  t.Title,
			UserId: t.UserId,
			IsDone: t.IsDone,
		})
	}
	return resp, nil
}

func (h *Handler) UpdateTask(ctx context.Context, req *taskpb.UpdateTaskRequest) (*taskpb.UpdateTaskResponse, error) {
	if _, err := h.userClient.GetUser(ctx, &userpb.GetUserRequest{Id: req.UserId}); err != nil {
		return nil, fmt.Errorf("user %s not found: %w", req.UserId, err)
	}

	u := task.Task{}
	if req.Title != nil {
		u.Title = *req.Title
	}
	if req.IsDone != nil {
		u.IsDone = *req.IsDone
	}

	t, err := h.svc.UpdateTask(req.Id, u)
	if err != nil {
		return nil, fmt.Errorf("failed to update task %s: %w", req.Id, err)
	}

	return &taskpb.UpdateTaskResponse{Task: &taskpb.Task{
		Id:     t.Id,
		Title:  t.Title,
		UserId: t.UserId,
		IsDone: t.IsDone,
	}}, nil
}

func (h *Handler) DeleteTask(_ context.Context, req *taskpb.DeleteTaskRequest) (*taskpb.DeleteTaskResponse, error) {
	tasks, err := h.svc.ReadTasksByUserId(req.UserId)
	if err != nil {
		return nil, fmt.Errorf("user %s not found: %w", req.UserId, err)
	}

	for _, t := range tasks {
		if t.Id == req.Id {
			if err = h.svc.DeleteTask(req.Id); err != nil {
				return nil, fmt.Errorf("failed to delete task %s: %w", req.Id, err)
			}

			return &taskpb.DeleteTaskResponse{}, nil
		}
	}

	return nil, fmt.Errorf("you can't delete task %s", req.Id)
}
