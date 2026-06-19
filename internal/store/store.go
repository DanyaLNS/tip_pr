package store

type Task struct {
	ID          string
	Title       string
	Description *string
	Done        bool
}

var Tasks = []*Task{
	{ID: "t_001", Title: "Изучить GraphQL", Description: stringPtr("Практическое занятие №11"), Done: false},
	{ID: "t_002", Title: "Реализовать gqlgen", Description: stringPtr("Сгенерировать резолверы"), Done: false},
}

func stringPtr(s string) *string {
	return &s
}

func FindTaskByID(id string) *Task {
	for _, t := range Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}
