import { Head, Link, router } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Post } from '../../types/post';

export default function Index({ posts }: { posts: Post[] }) {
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

                <Link
                    href="/posts/create"
                    className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-gray-700 dark:bg-gray-100 dark:text-gray-900 dark:hover:bg-white"
                >
                    Nuevo post
                </Link>
            </div>

            {posts.length === 0 ? (
                <div className="rounded-lg border border-dashed border-gray-300 bg-white px-6 py-12 text-center dark:border-gray-700 dark:bg-gray-900">
                    <p className="text-sm text-gray-500 dark:text-gray-400">Todavía no hay posts registrados.</p>
                    <Link
                        href="/posts/create"
                        className="mt-3 inline-block text-sm font-medium text-gray-900 underline underline-offset-4 dark:text-gray-100"
                    >
                        Crear el primer post
                    </Link>
                </div>
            ) : (
                <div className="overflow-hidden rounded-lg border border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
                    <table className="min-w-full divide-y divide-gray-200 text-sm dark:divide-gray-800">
                        <thead className="bg-gray-50 text-left text-xs font-medium tracking-wide text-gray-500 uppercase dark:bg-gray-950 dark:text-gray-400">
                            <tr>
                                <th className="px-6 py-3">Título</th>
                                <th className="px-6 py-3">Categoría</th>
                                <th className="px-6 py-3">Estado</th>
                                <th className="px-6 py-3 text-right">Acciones</th>
                            </tr>
                        </thead>
                        <tbody className="divide-y divide-gray-200 dark:divide-gray-800">
                            {posts.map((post) => (
                                <tr key={post.id} className="hover:bg-gray-50 dark:hover:bg-gray-800/50">
                                    <td className="px-6 py-4">
                                        <p className="font-medium">{post.title}</p>
                                        <p className="font-mono text-xs text-gray-500 dark:text-gray-400">{post.slug}</p>
                                    </td>
                                    <td className="px-6 py-4 text-gray-500 dark:text-gray-400">
                                        {post.category ? (
                                            <Link
                                                href={`/categories/${post.category.id}`}
                                                className="hover:underline hover:underline-offset-4"
                                            >
                                                {post.category.title}
                                            </Link>
                                        ) : (
                                            '—'
                                        )}
                                    </td>
                                    <td className="px-6 py-4">
                                        <span
                                            className={`rounded-full px-2.5 py-1 text-xs font-medium ${
                                                post.posted
                                                    ? 'bg-green-100 text-green-800 dark:bg-green-950 dark:text-green-200'
                                                    : 'bg-gray-100 text-gray-600 dark:bg-gray-800 dark:text-gray-300'
                                            }`}
                                        >
                                            {post.posted ? 'Publicado' : 'Borrador'}
                                        </span>
                                    </td>
                                    <td className="px-6 py-4">
                                        <div className="flex items-center justify-end gap-1">
                                            <Link
                                                href={`/posts/${post.id}`}
                                                className="rounded-md px-3 py-1.5 text-sm text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                                            >
                                                Ver
                                            </Link>
                                            <Link
                                                href={`/posts/${post.id}/edit`}
                                                className="rounded-md px-3 py-1.5 text-sm text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                                            >
                                                Editar
                                            </Link>
                                            <button
                                                type="button"
                                                onClick={() => destroy(post)}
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
