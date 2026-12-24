package apitokens

import (
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}

	record, err := model.Query[models.PersonalAccessToken]().
		WhereEq("token", HashToken(plain)).
		First(r)
	token, err := auth.Found(&record, err)
	if err != nil || token == nil {
		return nil, err
	}
	if token.ExpiresAt != nil && !token.ExpiresAt.After(date.Now(r)) {
		return nil, nil
	}

	user, err := model.Find[models.User](r, token.UserID)

	return auth.Found(&user, err)
}
