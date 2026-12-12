import { Head } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Category } from '../../types/category';
import PostForm from './PostForm';

export default function Create({ categories }: { categories: Category[] }) {
    return (
        <AppLayout>
            <Head title="Nuevo post" />

            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Nuevo post</h1>
                <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">Completa los datos para crear un post.</p>
            </div>

            <PostForm action="/posts" method="post" categories={categories} submitLabel="Crear post" />
        </AppLayout>
    );
}
