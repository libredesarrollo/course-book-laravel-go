import { Head, router } from '@inertiajs/react';

import { Button, ButtonLink, Table, TableWrapper, Td, Th } from '../../components/ui';
import AppLayout from '../../layouts/AppLayout';
import type { Category } from '../../types/category';

export default function Index({ categories }: { categories: Category[] }) {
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

            {categories.length === 0 ? (
                <div className="rounded-lg border border-dashed border-gray-300 bg-white px-6 py-12 text-center dark:border-gray-700 dark:bg-gray-900">
                    <p className="text-sm text-gray-500 dark:text-gray-400">Todavía no hay categorías registradas.</p>
                    <ButtonLink href="/categories/create" variant="primary" className="mt-4">
                        Crear la primera categoría
                    </ButtonLink>
                </div>
            ) : (
                <TableWrapper>
                    <Table>
                        <thead>
                            <tr>
                                <Th>Título</Th>
                                <Th>Slug</Th>
                                <Th>Posts</Th>
                                <Th className="text-right">Acciones</Th>
                            </tr>
                        </thead>
                        <tbody>
                            {categories.map((category) => (
                                <tr key={category.id}>
                                    <Td className="font-medium">{category.title}</Td>
                                    <Td className="font-mono text-xs text-gray-500 dark:text-gray-400">
                                        {category.slug}
                                    </Td>
                                    <Td className="text-gray-500 dark:text-gray-400">{category.posts_count ?? 0}</Td>
                                    <Td>
                                        <div className="flex items-center justify-end gap-2">
                                            <ButtonLink
                                                href={`/categories/${category.id}`}
                                                variant="secondary"
                                                className="btn-sm"
                                            >
                                                Ver
                                            </ButtonLink>
                                            <ButtonLink
                                                href={`/categories/${category.id}/edit`}
                                                variant="primary"
                                                className="btn-sm"
                                            >
                                                Editar
                                            </ButtonLink>
                                            <Button
                                                variant="danger"
                                                className="btn-sm"
                                                onClick={() => destroy(category)}
                                            >
                                                Eliminar
                                            </Button>
                                        </div>
                                    </Td>
                                </tr>
                            ))}
                        </tbody>
                    </Table>
                </TableWrapper>
            )}
        </AppLayout>
    );
}
