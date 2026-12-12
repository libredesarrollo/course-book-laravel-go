import { Head } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import CategoryForm from './CategoryForm';

export default function Create() {
    return (
        <AppLayout>
            <Head title="Nueva categoría" />

            <div className="mb-6">
                <h1 className="text-2xl font-semibold tracking-tight">Nueva categoría</h1>
                <p className="mt-1 text-sm text-gray-500 dark:text-gray-400">
                    Completa los datos para crear una categoría.
                </p>
            </div>

            <CategoryForm action="/categories" method="post" submitLabel="Crear categoría" />
        </AppLayout>
    );
}
