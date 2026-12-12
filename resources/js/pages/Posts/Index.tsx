import { Head, Link, router } from '@inertiajs/react';

import { Button, ButtonLink, Table, TableWrapper, Td, Th } from '../../components/ui';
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

                <ButtonLink href="/posts/create" variant="primary">
                    Nuevo post
                </ButtonLink>
            </div>

            {posts.length === 0 ? (
                <div className="rounded-lg border border-dashed border-gray-300 bg-white px-6 py-12 text-center dark:border-gray-700 dark:bg-gray-900">
                    <p className="text-sm text-gray-500 dark:text-gray-400">Todavía no hay posts registrados.</p>
                    <ButtonLink href="/posts/create" variant="primary" className="mt-4">
                        Crear el primer post
                    </ButtonLink>
                </div>
            ) : (
                <TableWrapper>
                    <Table>
                        <thead>
                            <tr>
                                <Th>Título</Th>
                                <Th>Categoría</Th>
                                <Th>Estado</Th>
                                <Th className="text-right">Acciones</Th>
                            </tr>
                        </thead>
                        <tbody>
                            {posts.map((post) => (
                                <tr key={post.id}>
                                    <Td>
                                        <p className="font-medium">{post.title}</p>
                                        <p className="font-mono text-xs text-gray-500 dark:text-gray-400">
                                            {post.slug}
                                        </p>
                                    </Td>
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
                                            <ButtonLink
                                                href={`/posts/${post.id}`}
                                                variant="secondary"
                                                className="btn-sm"
                                            >
                                                Ver
                                            </ButtonLink>
                                            <ButtonLink
                                                href={`/posts/${post.id}/edit`}
                                                variant="primary"
                                                className="btn-sm"
                                            >
                                                Editar
                                            </ButtonLink>
                                            <Button variant="danger" className="btn-sm" onClick={() => destroy(post)}>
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
