import { Head, Link, usePage } from '@inertiajs/react';

import Cart from '../../fragment/Cart';
import CartItem from '../../fragment/CartItem';
import WebLayout from '../../layouts/WebLayout';
import type { SharedProps } from '../../types/auth';
import type { Post } from '../../types/post';

export default function BlogShow({ post }: { post: Post }) {
    const { props } = usePage<SharedProps>();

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

                {post.type === 'advert' && (
                    <>
                        <div className="mb-5 ml-auto block max-w-96 rounded-xl border border-gray-200 bg-white p-5 shadow-lg dark:border-gray-800 dark:bg-gray-900">
                            <h3 className="mb-3 text-xl font-semibold">Mis productos</h3>
                            <Cart myItemId={post.id} />
                        </div>

                        {!props.cart[String(post.id)] && (
                            <div className="mb-5 block max-w-96 rounded-xl border border-gray-200 border-l-4 border-l-violet-600 bg-white p-4 shadow-sm dark:border-gray-800 dark:bg-gray-900">
                                <h3 className="mb-3 text-xl font-semibold">Añadir este artículo</h3>
                                <CartItem post={post} />
                            </div>
                        )}
                    </>
                )}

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
