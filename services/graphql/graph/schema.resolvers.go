package graph

import (
	"context"
	"fmt"

	"example.com/pz11-graphql/services/graphql/graph/model"
)

func toGraphQLTask(taskID string, title string, description *string, done bool) *model.Task {
	return &model.Task{
		ID:          taskID,
		Title:       title,
		Description: description,
		Done:        done,
	}
}

func (r *mutationResolver) CreateTask(ctx context.Context, input model.CreateTaskInput) (*model.Task, error) {
	task := r.TaskRepo.Create(input.Title, input.Description)

	return toGraphQLTask(
		task.ID,
		task.Title,
		task.Description,
		task.Done,
	), nil
}

func (r *mutationResolver) UpdateTask(ctx context.Context, id string, input model.UpdateTaskInput) (*model.Task, error) {
	task, ok := r.TaskRepo.Update(id, input.Title, input.Description, input.Done)
	if !ok {
		return nil, fmt.Errorf("task not found")
	}

	return toGraphQLTask(
		task.ID,
		task.Title,
		task.Description,
		task.Done,
	), nil
}

func (r *mutationResolver) DeleteTask(ctx context.Context, id string) (bool, error) {
	deleted := r.TaskRepo.Delete(id)

	return deleted, nil
}

func (r *queryResolver) Tasks(ctx context.Context) ([]*model.Task, error) {
	tasks := r.TaskRepo.List()

	result := make([]*model.Task, 0, len(tasks))

	for _, task := range tasks {
		result = append(result, toGraphQLTask(
			task.ID,
			task.Title,
			task.Description,
			task.Done,
		))
	}

	return result, nil
}

func (r *queryResolver) Task(ctx context.Context, id string) (*model.Task, error) {
	task, ok := r.TaskRepo.GetByID(id)
	if !ok {
		return nil, nil
	}

	return toGraphQLTask(
		task.ID,
		task.Title,
		task.Description,
		task.Done,
	), nil
}

func (r *Resolver) Mutation() MutationResolver {
	return &mutationResolver{r}
}

func (r *Resolver) Query() QueryResolver {
	return &queryResolver{r}
}

type mutationResolver struct {
	*Resolver
}

type queryResolver struct {
	*Resolver
}
