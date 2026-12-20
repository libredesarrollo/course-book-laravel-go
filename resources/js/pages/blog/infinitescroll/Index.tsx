import { Head, InfiniteScroll } from '@inertiajs/react';

import WebLayout from '../../../layouts/WebLayout';
import type { Post } from '../../../types/post';

type ScrollPosts = {
    data: Post[];
    current_page: number;
    last_page: number;
    per_page: number;
    total: number;
    next_page_url?: string | null;
    prev_page_url?: string | null;
};

export default function BlogInfiniteScroll({ posts }: { posts: ScrollPosts }) {
    return (
        <WebLayout>
            <Head title="Blog - Infinite Scroll" />

            <div className="mx-auto max-w-4xl">
                <h1 className="mb-2 text-3xl font-bold">Posts</h1>
                <p className="mb-8 text-gray-500">Ejemplo de Infinite Scroll con Inertia v3</p>

                <InfiniteScroll
                    data="posts"
                    buffer={300}
                    loading={() => (
                        <div className="flex justify-center py-8">
                            <div className="h-8 w-8 animate-spin rounded-full border-b-2 border-blue-600" />
                        </div>
                    )}
                >
                    <div className="space-y-6">
                        {posts.data.map((post) => (
                            <article key={post.id} className="rounded-lg border border-gray-100 bg-white p-6 shadow-md">
                                <div className="flex items-start justify-between">
                                    <div className="flex-1">
                                        <h2 className="text-xl font-semibold text-gray-800">{post.title}</h2>
                                        <p className="mt-1 text-sm text-gray-500">
                                            {post.date ? post.date.slice(0, 10) : post.created_at.slice(0, 10)} &bull;{' '}
                                            {post.type}
                                        </p>
                                    </div>
                                    <span
                                        className={`rounded px-2 py-1 text-xs font-medium ${
                                            post.posted ? 'bg-green-100 text-green-800' : 'bg-gray-100 text-gray-800'
                                        }`}
                                    >
                                        {post.posted ? 'Publicado' : 'Borrador'}
                                    </span>
                                </div>

                                {post.description && <p className="mt-3 text-gray-600">{post.description}</p>}

                                {post.image && (
                                    <div className="mt-4 overflow-hidden rounded-lg">
                                        <img
                                            src={`/image/post/${post.image}`}
                                            alt={post.title}
                                            className="h-48 w-full object-cover"
                                        />
                                    </div>
                                )}

                                {post.category && (
                                    <div className="mt-4">
                                        <span className="rounded bg-blue-100 px-2 py-1 text-xs text-blue-800">
                                            {post.category.title}
                                        </span>
                                    </div>
                                )}
                            </article>
                        ))}
                    </div>
                </InfiniteScroll>
            </div>
        </WebLayout>
    );
}
