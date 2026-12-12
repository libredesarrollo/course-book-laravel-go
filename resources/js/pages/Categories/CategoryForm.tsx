import { Form } from '@inertiajs/react';

import { Button, ButtonLink, Input, Label } from '../../components/ui';

interface Props {
    action: string;
    method: 'post' | 'put';
    initialValues?: {
        title: string;
        slug: string;
    };
    submitLabel: string;
}

export default function CategoryForm({ action, method, initialValues, submitLabel }: Props) {
    return (
        <Form action={action} method={method} className="max-w-xl space-y-5">
            {({ errors, processing }) => (
                <>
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

                    <div className="flex items-center gap-3">
                        <Button type="submit" variant="success" disabled={processing}>
                            {processing ? 'Guardando...' : submitLabel}
                        </Button>
                        <ButtonLink href="/categories" variant="secondary">
                            Cancelar
                        </ButtonLink>
                    </div>
                </>
            )}
        </Form>
    );
}
