import { Head, router } from '@inertiajs/react';

import { DataTable } from '../../components/shared/DataTable';
import { Pagination } from '../../components/shared/Pagination';
import { Button, ButtonLink, Input, Td } from '../../components/ui';
import { useFilters } from '../../hooks/useFilters';
import type { FilterValues } from '../../hooks/useFilters';
import type { Category } from '../../types/category';
import type { PaginatedData } from '../../types/pagination';
import AppLayout from '../../layouts/AppLayout';

interface CategoryFilters extends FilterValues {
    search: string;
}

interface IndexProps {
    categories: PaginatedData<Category>;
    filters: CategoryFilters;
}

const columns: Record<string, string> = {
    id: 'ID',
    title: 'Título',
    slug: 'Slug',
    posts_count: 'Posts',
};

export default function Index({ categories, filters: serverFilters }: IndexProps) {
    const { filters, applyFilters } = useFilters<CategoryFilters>('/categories', {
        search: serverFilters.search ?? '',
        sortColumn: serverFilters.sortColumn || 'id',
        sortDirection: serverFilters.sortDirection || 'desc',
    });

    function destroy(category: Category) {
        if (window.confirm(`¿Eliminar la categoría "${category.title}"?`)) {
            router.delete(`/categories/${category.id}`, { preserveScroll: true });
        }
    }

    return (
        <AppLayout>
            <Head title="Categorías" />

            <div className="mb-6 flex items-center justify-between gap-4">
                <div>
                    <h1 className="text-2xl font-semibold tracking-tight">Categorías</h1>
                    <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Administra las categorías del blog.</p>
                </div>

                <ButtonLink href="/categories/create" variant="primary">
                    Nueva categoría
                </ButtonLink>
            </div>

            <div className="mb-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
                <div>
                    <label className="form-label" htmlFor="filter-search">
                        Buscar
                    </label>
                    <Input
                        id="filter-search"
                        type="search"
                        value={filters.search}
                        placeholder="Título o slug"
                        onChange={(event) => applyFilters({ search: event.target.value }, 300)}
                    />
                </div>

                <div className="flex items-end">
                    <Button
                        variant="secondary"
                        onClick={() =>
                            applyFilters({
                                search: '',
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
                {categories.total > 0
                    ? `Mostrando ${categories.from} a ${categories.to} de ${categories.total} categorías`
                    : 'No hay categorías registradas'}
            </p>

            <DataTable
                columns={columns}
                data={categories.data}
                sortColumn={filters.sortColumn}
                sortDirection={filters.sortDirection}
                onSort={(column) => applyFilters(column)}
                emptyMessage="No hay categorías que coincidan con la búsqueda."
            >
                {/* Render Props (o Children as a Function / hijos como función) en React. */}
                {(category) => (
                    <>
                        <Td>{category.id}</Td>
                        <Td className="font-medium">{category.title}</Td>
                        <Td className="font-mono text-xs text-gray-500 dark:text-gray-400">{category.slug}</Td>
                        <Td className="text-gray-500 dark:text-gray-400">{category.posts_count ?? 0}</Td>
                        <Td>
                            <div className="flex items-center justify-end gap-2">
                                <ButtonLink href={`/categories/${category.id}`} variant="secondary" className="btn-sm">
                                    Ver
                                </ButtonLink>
                                <ButtonLink
                                    href={`/categories/${category.id}/edit`}
                                    variant="primary"
                                    className="btn-sm"
                                >
                                    Editar
                                </ButtonLink>
                                <Button variant="danger" className="btn-sm" onClick={() => destroy(category)}>
                                    Eliminar
                                </Button>
                            </div>
                        </Td>
                    </>
                )}
            </DataTable>

            <Pagination links={categories.links} />
        </AppLayout>
    );
}
