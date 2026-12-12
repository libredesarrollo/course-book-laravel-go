import { Head, Link, router } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Category } from '../../types/category';

export default function Show({ category }: { category: Category }) {
    const posts = category.posts ?? [];

    function destroy() {
        if (window.confirm(`¿Eliminar la categoría "${category.title}"?`)) {
            router.delete(`/categories/${category.id}`);
        }
    }

    return (
        <AppLayout>
            <Head title={category.title} />

            <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <Link
                        href="/categories"
                        className="text-sm text-gray-500 transition hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-100"
                    >
                        &larr; Volver a categorías
                    </Link>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight">{category.title}</h1>
                    <p className="mt-1 font-mono text-sm text-gray-500 dark:text-gray-400">{category.slug}</p>
                </div>

                <div className="flex items-center gap-1">
                    <Link
                        href={`/categories/${category.id}/edit`}
                        className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-gray-700 dark:bg-gray-100 dark:text-gray-900 dark:hover:bg-white"
                    >
                        Editar
                    </Link>
                    <button
                        type="button"
                        onClick={destroy}
                        className="rounded-md px-4 py-2 text-sm font-medium text-red-600 transition hover:bg-red-50 dark:text-red-400 dark:hover:bg-red-950"
                    >
                        Eliminar
                    </button>
                </div>
            </div>

            <div className="grid gap-6 lg:grid-cols-3">
                <dl className="space-y-4 rounded-lg border border-gray-200 bg-white p-6 text-sm lg:col-span-1 dark:border-gray-800 dark:bg-gray-900">
                    <div>
                        <dt className="text-gray-500 dark:text-gray-400">ID</dt>
                        <dd className="mt-1 font-medium">{category.id}</dd>
                    </div>
                    <div>
                        <dt className="text-gray-500 dark:text-gray-400">Creada</dt>
                        <dd className="mt-1 font-medium">{category.created_at.slice(0, 10)}</dd>
                    </div>
                    <div>
                        <dt className="text-gray-500 dark:text-gray-400">Actualizada</dt>
                        <dd className="mt-1 font-medium">{category.updated_at.slice(0, 10)}</dd>
                    </div>
                </dl>

                <section className="rounded-lg border border-gray-200 bg-white p-6 lg:col-span-2 dark:border-gray-800 dark:bg-gray-900">
                    <h2 className="text-sm font-semibold tracking-wide text-gray-500 uppercase dark:text-gray-400">
                        Posts en esta categoría ({posts.length})
                    </h2>

                    {posts.length === 0 ? (
                        <p className="mt-4 text-sm text-gray-500 dark:text-gray-400">Esta categoría todavía no tiene posts.</p>
                    ) : (
                        <ul className="mt-4 divide-y divide-gray-200 dark:divide-gray-800">
                            {posts.map((post) => (
                                <li key={post.id} className="flex items-center justify-between gap-4 py-3">
                                    <div>
                                        <p className="font-medium">{post.title}</p>
                                        <p className="font-mono text-xs text-gray-500 dark:text-gray-400">{post.slug}</p>
                                    </div>
                                    <span
                                        className={`rounded-full px-2.5 py-1 text-xs font-medium ${
                                            post.posted
                                                ? 'bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-200'
                                                : 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-300'
                                        }`}
                                    >
                                        {post.posted ? 'Publicado' : 'Borrador'}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    )}
                </section>
            </div>
        </AppLayout>
    );
}
