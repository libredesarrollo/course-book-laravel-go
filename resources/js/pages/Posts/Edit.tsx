import { Head } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Category } from '../../types/category';
import type { Post } from '../../types/post';
import PostForm from './PostForm';

export default function Edit({ post, categories }: { post: Post; categories: Category[] }) {
    return (
        <AppLayout>
            <Head title={`Editar ${post.title}`} />

            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Editar post</h1>
                <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                    Actualiza el contenido y el estado del post.
                </p>
            </div>

            <PostForm
                action={`/posts/${post.id}`}
                method="put"
                categories={categories}
                initialValues={post}
                submitLabel="Guardar cambios"
            />
        </AppLayout>
    );
}
