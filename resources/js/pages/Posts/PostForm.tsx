import { Form, Link } from '@inertiajs/react';

import type { Category } from '../../types/category';
import type { Post } from '../../types/post';

interface Props {
    action: string;
    method: 'post' | 'put';
    categories: Category[];
    initialValues?: Post;
    submitLabel: string;
}

const inputClasses =
    'mt-1 block w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm shadow-sm outline-none focus:border-gray-900 focus:ring-1 focus:ring-gray-900 dark:border-gray-700 dark:bg-gray-900 dark:focus:border-gray-300 dark:focus:ring-gray-300';

export default function PostForm({ action, method, categories, initialValues, submitLabel }: Props) {
    return (
        <Form action={action} method={method} className="max-w-xl space-y-5">
            {({ errors, processing }) => (
                <>
                    {categories.length === 0 && (
                        <div className="rounded-md border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-900 dark:bg-amber-950 dark:text-amber-200">
                            No hay categorías disponibles.{' '}
                            <Link href="/categories/create" className="font-medium underline underline-offset-4">
                                Crea una categoría
                            </Link>{' '}
                            antes de publicar un post.
                        </div>
                    )}

                    <div>
                        <label htmlFor="category_id" className="text-sm font-medium">
                            Categoría
                        </label>
                        <select
                            id="category_id"
                            name="category_id"
                            defaultValue={initialValues?.category_id ?? ''}
                            required
                            className={inputClasses}
                        >
                            <option value="" disabled>
                                Selecciona una categoría
                            </option>
                            {categories.map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.title}
                                </option>
                            ))}
                        </select>
                        {errors.category_id && (
                            <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.category_id}</p>
                        )}
                    </div>

                    <div>
                        <label htmlFor="title" className="text-sm font-medium">
                            Título
                        </label>
                        <input
                            id="title"
                            name="title"
                            type="text"
                            defaultValue={initialValues?.title}
                            required
                            autoFocus
                            className={inputClasses}
                        />
                        {errors.title && <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.title}</p>}
                    </div>

                    <div>
                        <label htmlFor="slug" className="text-sm font-medium">
                            Slug
                        </label>
                        <input
                            id="slug"
                            name="slug"
                            type="text"
                            defaultValue={initialValues?.slug}
                            required
                            className={inputClasses}
                        />
                        {errors.slug && <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.slug}</p>}
                    </div>

                    <div>
                        <label htmlFor="description" className="text-sm font-medium">
                            Descripción
                        </label>
                        <textarea
                            id="description"
                            name="description"
                            rows={5}
                            defaultValue={initialValues?.description ?? ''}
                            className={inputClasses}
                        />
                        {errors.description && (
                            <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.description}</p>
                        )}
                    </div>

                    <label className="flex items-center gap-2 text-sm font-medium">
                        <input
                            type="checkbox"
                            name="posted"
                            defaultChecked={initialValues?.posted}
                            className="h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900 dark:border-gray-700"
                        />
                        Publicado
                    </label>

                    <div className="flex items-center gap-3">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-gray-700 disabled:opacity-50 dark:bg-gray-100 dark:text-gray-900 dark:hover:bg-white"
                        >
                            {processing ? 'Guardando...' : submitLabel}
                        </button>
                        <Link
                            href="/posts"
                            className="rounded-md px-4 py-2 text-sm font-medium text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                        >
                            Cancelar
                        </Link>
                    </div>
                </>
            )}
        </Form>
    );
}
