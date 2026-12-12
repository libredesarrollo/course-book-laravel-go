import { Head } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Category } from '../../types/category';
import CategoryForm from './CategoryForm';

export default function Edit({ category }: { category: Category }) {
    return (
        <AppLayout>
            <Head title={`Editar ${category.title}`} />

            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Editar categoría</h1>
                <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                    Actualiza el título o el slug de la categoría.
                </p>
            </div>

            <CategoryForm
                action={`/categories/${category.id}`}
                method="put"
                initialValues={{ title: category.title, slug: category.slug }}
                submitLabel="Guardar cambios"
            />
        </AppLayout>
    );
}
