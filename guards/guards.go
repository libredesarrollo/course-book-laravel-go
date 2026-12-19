package guards

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

type RequireAdmin struct{}

func (RequireAdmin) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || !user.IsAdmin() {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
