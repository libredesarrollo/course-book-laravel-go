import { Head, Link, router } from '@inertiajs/react';

import { DataTable } from '../../components/shared/DataTable';
import { Pagination } from '../../components/shared/Pagination';
import { Button, ButtonLink, Input, Select, Td } from '../../components/ui';
import { useFilters } from '../../hooks/useFilters';
import type { FilterValues } from '../../hooks/useFilters';
import type { Category } from '../../types/category';
import type { PaginatedData } from '../../types/pagination';
import type { Post } from '../../types/post';
import AppLayout from '../../layouts/AppLayout';

interface PostFilters extends FilterValues {
    category_id: string;
    posted: string;
    search: string;
    from: string;
    to: string;
}

interface IndexProps {
    posts: PaginatedData<Post>;
    categories: Category[];
    filters: PostFilters;
}

const columns: Record<string, string> = {
    id: 'ID',
    title: 'Título',
    created_at: 'Fecha',
    category_id: 'Categoría',
    posted: 'Estado',
};

export default function Index({ posts, categories, filters: serverFilters }: IndexProps) {
    const { filters, applyFilters } = useFilters<PostFilters>('/posts', {
        category_id: serverFilters.category_id ?? '',
        posted: serverFilters.posted ?? '',
        search: serverFilters.search ?? '',
        from: serverFilters.from ?? '',
        to: serverFilters.to ?? '',
        sortColumn: serverFilters.sortColumn || 'id',
        sortDirection: serverFilters.sortDirection || 'desc',
    });

    function destroy(post: Post) {
        if (window.confirm(`¿Eliminar el post "${post.title}"?`)) {
            router.delete(`/posts/${post.id}`, { preserveScroll: true });
        }
    }

    return (
        <AppLayout>
            <Head title="Posts" />

            <div className="mb-6 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Posts</h1>
                    <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Administra los posts del blog.</p>
                </div>

                <ButtonLink href="/posts/create" variant="primary">
                    Nuevo post
                </ButtonLink>
            </div>

            <div className="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3">
                <div>
                    <label className="form-label" htmlFor="filter-posted">
                        Estado
                    </label>
                    <Select
                        id="filter-posted"
                        value={filters.posted}
                        onChange={(event) => applyFilters({ posted: event.target.value })}
                    >
                        <option value="">Todos</option>
                        <option value="yes">Publicado</option>
                        <option value="not">Borrador</option>
                    </Select>
                </div>

                <div>
                    <label className="form-label" htmlFor="filter-category">
                        Categoría
                    </label>
                    <Select
                        id="filter-category"
                        value={filters.category_id}
                        onChange={(event) => applyFilters({ category_id: event.target.value })}
                    >
                        <option value="">Todas</option>
                        {categories.map((category) => (
                            <option key={category.id} value={category.id}>
                                {category.title}
                            </option>
                        ))}
                    </Select>
                </div>

                <div>
                    <label className="form-label" htmlFor="filter-search">
                        Buscar
                    </label>
                    <Input
                        id="filter-search"
                        type="search"
                        value={filters.search}
                        placeholder="Título, slug o descripción"
                        onChange={(event) => applyFilters({ search: event.target.value }, 300)}
                    />
                </div>

                <div>
                    <label className="form-label" htmlFor="filter-from">
                        Desde
                    </label>
                    <Input
                        id="filter-from"
                        type="date"
                        value={filters.from}
                        onChange={(event) => applyFilters({ from: event.target.value })}
                    />
                </div>

                <div>
                    <label className="form-label" htmlFor="filter-to">
                        Hasta
                    </label>
                    <Input
                        id="filter-to"
                        type="date"
                        value={filters.to}
                        onChange={(event) => applyFilters({ to: event.target.value })}
                    />
                </div>

                <div className="flex items-end">
                    <Button
                        variant="secondary"
                        onClick={() =>
                            applyFilters({
                                category_id: '',
                                posted: '',
                                search: '',
                                from: '',
                                to: '',
                                sortColumn: 'id',
                                sortDirection: 'desc',
                            })
                        }
                    >
                        Limpiar filtros
                    </Button>
                </div>
            </div>

            <p className="mb-2 text-sm text-gray-500 dark:text-gray-400">
                {posts.total > 0
                    ? `Mostrando ${posts.from} a ${posts.to} de ${posts.total} posts`
                    : 'No hay posts registrados'}
            </p>

            <DataTable
                columns={columns}
                data={posts.data}
                sortColumn={filters.sortColumn}
                sortDirection={filters.sortDirection}
                onSort={(column) => applyFilters(column)}
                emptyMessage="No hay posts que coincidan con los filtros."
            >
                {(post) => (
                    <>
                        <Td>{post.id}</Td>
                        <Td>
                            <p className="font-medium">{post.title}</p>
                            <p className="font-mono text-xs text-gray-500 dark:text-gray-400">{post.slug}</p>
                        </Td>
                        <Td className="text-gray-500 dark:text-gray-400">{post.created_at.slice(0, 10)}</Td>
                        <Td className="text-gray-500 dark:text-gray-400">
                            {post.category ? (
                                <Link
                                    href={`/categories/${post.category.id}`}
                                    className="text-blue-600 hover:underline hover:underline-offset-4 dark:text-blue-400"
                                >
                                    {post.category.title}
                                </Link>
                            ) : (
                                '—'
                            )}
                        </Td>
                        <Td>
                            <span
                                className={`inline-flex rounded-full px-2.5 py-1 text-xs font-medium ${
                                    post.posted
                                        ? 'bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-200'
                                        : 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-300'
                                }`}
                            >
                                {post.posted ? 'Publicado' : 'Borrador'}
                            </span>
                        </Td>
                        <Td>
                            <div className="flex items-center justify-end gap-2">
                                <ButtonLink href={`/posts/${post.id}`} variant="secondary" className="btn-sm">
                                    Ver
                                </ButtonLink>
                                <ButtonLink href={`/posts/${post.id}/edit`} variant="primary" className="btn-sm">
                                    Editar
                                </ButtonLink>
                                <Button variant="danger" className="btn-sm" onClick={() => destroy(post)}>
                                    Eliminar
                                </Button>
                            </div>
                        </Td>
                    </>
                )}
            </DataTable>

            <Pagination links={posts.links} />
        </AppLayout>
    );
}
