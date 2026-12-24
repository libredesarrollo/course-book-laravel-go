# API REST (equivalente a `curso-libro-laravel-inertia-3/api`)

Port de los 3 controladores PHP a Laravel for Go:

| PHP | Go |
| --- | --- |
| `api/CategoryController.php` | `handlers/api/categories.go` |
| `api/PostController.php` | `handlers/api/posts.go` |
| `api/UserController.php` | `handlers/api/users.go` |

Rutas en `routes/api.go` (prefijo de nombre `api.`, sin sesión ni CSRF):

| Método | URI | Handler | Auth |
| --- | --- | --- | --- |
| `GET` | `/api/version` | `version` | pública |
| `POST` | `/api/login` | `apis.Login` | pública |
| `DELETE` | `/api/logout/{token_id}` | `apis.Logout` | bearer token |
| `GET` | `/api/categories/all` | `apis.AllCategories` | pública (cache 120 min) |
| `GET` | `/api/categories` | `apis.IndexCategories` | pública (paginación 10) |
| `GET` | `/api/categories/{category}` | `apis.ShowCategory` | pública |
| `POST` | `/api/categories` | `apis.StoreCategory` | bearer token |
| `PUT/PATCH` | `/api/categories/{category}` | `apis.UpdateCategory` | bearer token |
| `DELETE` | `/api/categories/{category}` | `apis.DestroyCategory` | bearer token |
| `GET` | `/api/posts/all` | `apis.AllPosts` | pública |
| `GET` | `/api/posts` | `apis.IndexPosts` | pública (paginación 10) |
| `GET` | `/api/posts/{post}` | `apis.ShowPost` | pública |
| `POST` | `/api/posts` | `apis.StorePost` | bearer token |
| `PUT/PATCH` | `/api/posts/{post}` | `apis.UpdatePost` | bearer token |
| `DELETE` | `/api/posts/{post}` | `apis.DestroyPost` | bearer token |

## Autenticación

`POST /api/login` valida `email` y `password`, comprueba el hash bcrypt con `hash.Check` y devuelve un token plano de 40 caracteres (`str.Random(40)`). En `personal_access_tokens` se guarda solo `SHA-256(token)` (`apitokens.HashToken`), con `name = "myapptoken"`. Si las credenciales no coinciden responde `401` con `"Invalid credentials"`.

`handlers/apitokens.User` es el guard de `auth.Via`: lee `Authorization: Bearer <token>`, busca el hash en `personal_access_tokens`, descarta tokens expirados y devuelve el `models.User`. Las escrituras (Store/Update/Destroy y Logout) usan ese middleware; sin token responden `401`.

`DELETE /api/logout/{token_id}` borra únicamente el token indicado del usuario autenticado y devuelve `204`.

## Slug opcional

En Rust se resuelve con un middleware (`generate_slug`) que inyecta `slug` antes de validar. En Go no hace falta middleware: `r.Transform` solo transforma claves existentes y no puede crear `slug` cuando falta. En su lugar, `handlers/api/input.go` centraliza `validateInput`:

1. `r.BindInto(&form)` decodifica el cuerpo y aplica `transform:"lowercase"` al slug recibido.
2. `form.Prepare()` calcula `slugFromTitle(title, slug)`: si `slug` viene vacío o ausente usa `str.Slug(title)`; si viene informado lo respeta (en minúsculas).
3. `validation.Validate(r, &form, rules...)` valida el struct ya preparado con reglas oficiales (`rule.Required`, `rule.Min(3)`, `rule.Max(255)`, `rule.AlphaDash`, `model.Unique[...]().Ignore(...)` en update) y devuelve `422` en `web.Fail`.

Esto equivale a `prepareForValidation()` de `CategoryRequest`/`PostRequest` en PHP, sin separar la generación del slug de las reglas que lo validan.

## Caché

`GET /api/categories/all` usa `cache.Remember(r, "api:categories:all", 120*time.Minute, ...)`. `Store`, `Update` y `Destroy` invalidan esa clave con `cache.Forget`.

## Pruebas

`tests/feature/api_rest_test.go` cubre login, tokens, CRUD de categorías y posts, caché, validación de slug y logout.
