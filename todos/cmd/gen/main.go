package main

import (
	"gorm.io/gen"

	"github.com/nhoainam/training-project/todos/internal/domain/entity"
)

func main() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "internal/infrastructure/query",
		Mode:    gen.WithDefaultQuery | gen.WithQueryInterface,
	})

	g.ApplyBasic(
		entity.Todo{},
		entity.TodoList{},
	)

	g.Execute()
}
