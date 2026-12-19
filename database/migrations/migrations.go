package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_12_143653_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_12_143655_create_posts_table", Run: createPostsTable},
	{Name: "2026_12_19_120000_add_role_to_users_table", Run: addRoleToUsersTable},
}
