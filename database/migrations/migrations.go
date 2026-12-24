package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_12_143653_create_categories_table", Run: createCategoriesTable},
	{Name: "2026_12_12_143655_create_posts_table", Run: createPostsTable},
	{Name: "2026_12_19_120000_add_role_to_users_table", Run: addRoleToUsersTable},
	{Name: "2026_12_19_130000_create_contact_generals_table", Run: createContactGeneralsTable},
	{Name: "2026_12_19_130001_create_contact_companies_table", Run: createContactCompaniesTable},
	{Name: "2026_12_19_130002_create_contact_people_table", Run: createContactPeopleTable},
	{Name: "2026_12_19_130003_create_contact_details_table", Run: createContactDetailsTable},
	{Name: "2026_12_20_090000_add_blog_fields_to_posts_table", Run: addBlogFieldsToPostsTable},
	{Name: "2026_12_20_100000_create_todos_table", Run: createTodosTable},
	{Name: "2026_12_22_120000_create_shopping_carts_table", Run: createShoppingCartsTable},
	{Name: "2026_12_24_000000_create_personal_access_tokens_table", Run: createPersonalAccessTokensTable},
}
