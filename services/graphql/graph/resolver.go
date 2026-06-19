package graph

import "pr11/services/graphql/internal/repository"

type Resolver struct {
	TaskRepo *repository.TaskRepository
}
