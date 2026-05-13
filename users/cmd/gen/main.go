package main

import (
	"gorm.io/gen"

	"github.com/nhoainam/training-project/users/internal/domain/entity"
)

func main() {
	g := gen.NewGenerator(gen.Config{
		OutPath: "internal/infra/query",
		Mode:    gen.WithDefaultQuery | gen.WithQueryInterface,
	})

	g.ApplyBasic(
		entity.User{},
	)

	g.Execute()
}
