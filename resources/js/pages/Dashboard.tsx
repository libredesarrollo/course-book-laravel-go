import { Head, usePage } from '@inertiajs/react';

import { ButtonLink } from '../components/ui';
import AppLayout from '../layouts/AppLayout';
import type { SharedProps } from '../types/auth';

export default function Dashboard() {
    const { props } = usePage<SharedProps>();
    const user = props.auth.user;

    return (
        <AppLayout>
            <Head title="Panel" />

            <div className="rounded-lg border border-gray-200 bg-white p-8 dark:border-gray-800 dark:bg-gray-900">
                <h1 className="text-2xl font-semibold tracking-tight">Hola, {user?.name}</h1>
                <p className="mt-2 text-sm text-gray-500 dark:text-gray-400">
                    Has iniciado sesión como <span className="font-medium">{user?.email}</span>.
                </p>

                <div className="mt-6 flex flex-wrap gap-3">
                    <ButtonLink href="/posts" variant="primary">
                        Ver posts
                    </ButtonLink>
                    <ButtonLink href="/categories" variant="secondary">
                        Ver categorías
                    </ButtonLink>
                </div>
            </div>
        </AppLayout>
    );
}
