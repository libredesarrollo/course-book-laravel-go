import { Head, Link, router } from '@inertiajs/react';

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

                <Link
                    href="/categories/create"
                    className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-gray-700 dark:bg-gray-100 dark:text-gray-900 dark:hover:bg-white"
                >
                    Nueva categoría
                </Link>
            </div>

            {categories.length === 0 ? (
                <div className="rounded-lg border border-dashed border-gray-300 bg-white px-6 py-12 text-center dark:border-gray-700 dark:bg-gray-900">
                    <p className="text-sm text-gray-500 dark:text-gray-400">Todavía no hay categorías registradas.</p>
                    <Link
                        href="/categories/create"
                        className="mt-3 inline-block text-sm font-medium text-gray-900 underline underline-offset-4 dark:text-gray-100"
                    >
                        Crear la primera categoría
                    </Link>
                </div>
            ) : (
                <div className="overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
                    <table className="min-w-full divide-y divide-gray-200 text-sm dark:divide-gray-800">
                        <thead className="bg-gray-50 text-left text-xs font-medium tracking-wide text-gray-500 uppercase dark:bg-gray-950 dark:text-gray-400">
                            <tr>
                                <th className="px-6 py-3">Título</th>
                                <th className="px-6 py-3">Slug</th>
                                <th className="px-6 py-3">Posts</th>
                                <th className="px-6 py-3 text-right">Acciones</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-200 dark:divide-gray-800">
                            {categories.map((category) => (
                                <tr key={category.id} className="hover:bg-gray-50 dark:hover:bg-gray-800/50">
                                    <td className="px-6 py-4 font-medium">{category.title}</td>
                                    <td className="px-6 py-4 font-mono text-xs text-gray-500 dark:text-gray-400">{category.slug}</td>
                                    <td className="px-6 py-4 text-gray-500 dark:text-gray-400">{category.posts_count ?? 0}</td>
                                    <td className="px-6 py-4">
                                        <div className="flex items-center justify-end gap-1">
                                            <Link
                                                href={`/categories/${category.id}`}
                                                className="rounded-md px-3 py-1.5 text-sm text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                                            >
                                                Ver
                                            </Link>
                                            <Link
                                                href={`/categories/${category.id}/edit`}
                                                className="rounded-md px-3 py-1.5 text-sm text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                                            >
                                                Editar
                                            </Link>
                                            <button
                                                type="button"
                                                onClick={() => destroy(category)}
                                                className="rounded-md px-3 py-1.5 text-sm text-red-600 transition hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-950"
                                            >
                                                Eliminar
                                            </button>
                                        </div>
                                    </td>
                                </tr>
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </AppLayout>
    );
}
