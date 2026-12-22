package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var ShoppingCart = factory.New(func(fake *factory.Faker) models.ShoppingCart {
	return models.ShoppingCart{
		Count:   1,
		Control: 0,
	}
}).For("user", User).For("post", Post)
