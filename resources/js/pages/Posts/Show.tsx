import { Head, Link, router } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Post } from '../../types/post';

export default function Show({ post }: { post: Post }) {
    function destroy() {
        if (window.confirm(`¿Eliminar el post "${post.title}"?`)) {
            router.delete(`/posts/${post.id}`);
        }
    }

    return (
        <AppLayout>
            <Head title={post.title} />

            <div className="mb-6 flex flex-wrap items-start justify-between gap-4">
                <div>
                    <Link
                        href="/posts"
                        className="text-sm text-gray-500 transition hover:text-gray-900 dark:text-gray-400 dark:hover:text-gray-100"
                    >
                        &larr; Volver a posts
                    </Link>
                    <h1 className="mt-2 text-2xl font-semibold tracking-tight">{post.title}</h1>
                    <div className="mt-2 flex flex-wrap items-center gap-2 text-sm text-gray-500 dark:text-gray-400">
                        <span className="font-mono text-xs">{post.slug}</span>
                        <span aria-hidden="true">&middot;</span>
                        {post.category ? (
                            <Link
                                href={`/categories/${post.category.id}`}
                                className="font-medium text-gray-700 hover:underline hover:underline-offset-4 dark:text-gray-300"
                            >
                                {post.category.title}
                            </Link>
                        ) : (
                            <span>Sin categoría</span>
                        )}
                        <span
                            className={`rounded-full px-2.5 py-1 text-xs font-medium ${
                                post.posted
                                    ? 'bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-200'
                                    : 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-300'
                            }`}
                        >
                            {post.posted ? 'Publicado' : 'Borrador'}
                        </span>
                    </div>
                </div>

                <div className="flex items-center gap-1">
                    <Link
                        href={`/posts/${post.id}/edit`}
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
                <article className="rounded-lg border border-gray-200 bg-white p-6 text-sm leading-relaxed whitespace-pre-line lg:col-span-2 dark:border-gray-800 dark:bg-gray-900">
                    {post.description ? post.description : <span className="text-gray-500 dark:text-gray-400">Sin descripción.</span>}
                </article>

                <dl className="space-y-4 rounded-lg border border-gray-200 bg-white p-6 text-sm dark:border-gray-800 dark:bg-gray-900">
                    <div>
                        <dt className="text-gray-500 dark:text-gray-400">ID</dt>
                        <dd className="mt-1 font-medium">{post.id}</dd>
                    </div>
                    <div>
                        <dt className="text-gray-500 dark:text-gray-400">Creado</dt>
                        <dd className="mt-1 font-medium">{post.created_at.slice(0, 10)}</dd>
                    </div>
                    <div>
                        <dt className="text-gray-500 dark:text-gray-400">Actualizado</dt>
                        <dd className="mt-1 font-medium">{post.updated_at.slice(0, 10)}</dd>
                    </div>
                </dl>
            </div>
        </AppLayout>
    );
}
