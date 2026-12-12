import { Form, Link } from '@inertiajs/react';

import { Button, ButtonLink, Input, Label, Select, Textarea } from '../../components/ui';
import type { Category } from '../../types/category';
import type { Post } from '../../types/post';

interface Props {
    action: string;
    method: 'post' | 'put';
    categories: Category[];
    initialValues?: Post;
    submitLabel: string;
}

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
                        <Label htmlFor="category_id">Categoría</Label>
                        <Select
                            id="category_id"
                            name="category_id"
                            defaultValue={initialValues?.category_id ?? ''}
                            required
                        >
                            <option value="" disabled>
                                Selecciona una categoría
                            </option>
                            {categories.map((category) => (
                                <option key={category.id} value={category.id}>
                                    {category.title}
                                </option>
                            ))}
                        </Select>
                        {errors.category_id && (
                            <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.category_id}</p>
                        )}
                    </div>

                    <div>
                        <Label htmlFor="title">Título</Label>
                        <Input
                            id="title"
                            name="title"
                            type="text"
                            defaultValue={initialValues?.title}
                            required
                            autoFocus
                        />
                        {errors.title && <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.title}</p>}
                    </div>

                    <div>
                        <Label htmlFor="slug">Slug</Label>
                        <Input id="slug" name="slug" type="text" defaultValue={initialValues?.slug} required />
                        {errors.slug && <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.slug}</p>}
                    </div>

                    <div>
                        <Label htmlFor="description">Descripción</Label>
                        <Textarea
                            id="description"
                            name="description"
                            rows={5}
                            defaultValue={initialValues?.description ?? ''}
                        />
                        {errors.description && (
                            <p className="mt-1 text-sm text-red-600 dark:text-red-400">{errors.description}</p>
                        )}
                    </div>

                    <label className="flex items-center gap-2 text-sm font-medium text-gray-700 dark:text-gray-200">
                        <input
                            type="checkbox"
                            name="posted"
                            defaultChecked={initialValues?.posted}
                            className="h-4 w-4 rounded border-gray-300 text-emerald-600 focus:ring-emerald-600 dark:border-gray-700"
                        />
                        Publicado
                    </label>

                    <div className="flex items-center gap-3">
                        <Button type="submit" variant="success" disabled={processing}>
                            {processing ? 'Guardando...' : submitLabel}
                        </Button>
                        <ButtonLink href="/posts" variant="secondary">
                            Cancelar
                        </ButtonLink>
                    </div>
                </>
            )}
        </Form>
    );
}
