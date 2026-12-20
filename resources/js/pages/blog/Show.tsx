import { Head, Link } from '@inertiajs/react';

import WebLayout from '../../layouts/WebLayout';
import type { Post } from '../../types/post';

export default function BlogShow({ post }: { post: Post }) {
    return (
        <WebLayout>
            <Head title={post.title} />

            <article className="mx-auto max-w-3xl">
                <img
                    className="mx-auto my-4 w-full max-w-[500px] rounded-md object-cover shadow-md"
                    src={post.image ? `/image/post/${post.image}` : '/image/default.jpg'}
                    alt={post.title}
                />

                <h1 className="mb-3 text-center text-4xl font-bold">{post.title}</h1>

                <p className="my-4 flex items-center justify-center gap-4">
                    <span className="text-sm font-bold uppercase tracking-widest text-gray-500">
                        {post.date ? post.date.slice(0, 10) : post.created_at.slice(0, 10)}
                    </span>
                    {post.category && (
                        <span className="rounded-md bg-purple-500 px-2 py-1 text-sm font-semibold text-white">
                            {post.category.title}
                        </span>
                    )}
                    <span className="rounded-md bg-purple-500 px-2 py-1 text-sm font-semibold capitalize text-white">
                        {post.type}
                    </span>
                </p>

                {post.text && (
                    <div
                        className="prose my-5 max-w-none dark:prose-invert"
                        dangerouslySetInnerHTML={{ __html: post.text }}
                    />
                )}

                {!post.text && post.description && <p className="my-5 whitespace-pre-line">{post.description}</p>}

                <hr className="border-gray-200 dark:border-gray-700" />

                <div className="mt-6">
                    <Link href="/blog" className="text-sm text-blue-600 hover:underline">
                        &larr; Volver al blog
                    </Link>
                </div>
            </article>
        </WebLayout>
    );
}
