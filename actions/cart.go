package actions

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func CartOf(r *web.Request) models.Cart {
	cart, ok := r.Session().Value[models.Cart]("cart")
	if !ok {
		return models.Cart{}
	}

	return cart
}

func SyncCart(r *web.Request, cart models.Cart) error {
	user := models.CurrentUser(r)
	if user == nil {
		return nil
	}

	control := date.Now(r).Unix()
	postIDs := make([]int64, 0, len(cart))
	for _, item := range cart {
		exists, err := model.Query[models.Post]().WhereEq("id", item.Post.ID).Exists(r)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}

		_, _, err = model.UpdateOrCreate[models.ShoppingCart](r,
			db.Values{"post_id": item.Post.ID, "user_id": user.ID},
			db.Values{"post_id": item.Post.ID, "user_id": user.ID, "count": item.Count, "control": control},
		)
		if err != nil {
			return err
		}
		postIDs = append(postIDs, item.Post.ID)
	}

	query := model.Query[models.ShoppingCart]().WhereEq("user_id", user.ID)
	if len(postIDs) > 0 {
		query = query.WhereNotIn("post_id", postIDs)
	}

	_, err := query.Delete(r)

	return err
}
