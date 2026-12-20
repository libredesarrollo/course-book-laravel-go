package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Todo = factory.New(func(fake *factory.Faker) models.Todo {
	return models.Todo{
		Name:  fake.Sentence(),
		Count: 0,
	}
}).For("user", User)
