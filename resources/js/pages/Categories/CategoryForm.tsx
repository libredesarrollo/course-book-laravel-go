import { Form, Link } from '@inertiajs/react';

interface Props {
    action: string;
    method: 'post' | 'put';
    initialValues?: {
        title: string;
        slug: string;
    };
    submitLabel: string;
}

const inputClasses =
    'mt-1 block w-full rounded-md border border-gray-300 bg-white px-3 py-2 text-sm shadow-sm outline-none focus:border-gray-900 focus:ring-1 focus:ring-gray-900 dark:border-gray-700 dark:bg-gray-900 dark:focus:border-gray-300 dark:focus:ring-gray-300';

export default function CategoryForm({ action, method, initialValues, submitLabel }: Props) {
    return (
        <Form action={action} method={method} className="max-w-xl space-y-5">
            {({ errors, processing }) => (
                <>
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

                    <div className="flex items-center gap-3">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-gray-900 px-4 py-2 text-sm font-medium text-white transition hover:bg-gray-700 disabled:opacity-50 dark:bg-gray-100 dark:text-gray-900 dark:hover:bg-white"
                        >
                            {processing ? 'Guardando...' : submitLabel}
                        </button>
                        <Link
                            href="/categories"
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
