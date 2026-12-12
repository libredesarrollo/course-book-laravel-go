import { Form, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import { Button, ButtonLink } from '../components/ui';
import type { SharedProps } from '../types/auth';

export default function AppLayout({ children }: { children: ReactNode }) {
    const { props, flash } = usePage<SharedProps>();
    const user = props.auth.user;
    const toast = flash.toast;

    return (
        <div className="min-h-screen bg-gray-50 text-gray-900 dark:bg-gray-950 dark:text-gray-100">
            <header className="border-b border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
                <nav className="mx-auto flex max-w-5xl items-center justify-between px-6 py-4">
                    <Link href="/" className="font-semibold tracking-tight">
                        Laravel Go
                    </Link>
                    <div className="flex items-center gap-1">
                        <Link
                            href="/posts"
                            className="rounded-md px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                        >
                            Posts
                        </Link>
                        <Link
                            href="/categories"
                            className="rounded-md px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                        >
                            Categorías
                        </Link>

                        {user ? (
                            <div className="ml-2 flex items-center gap-2">
                                <Link
                                    href="/dashboard"
                                    className="text-sm font-medium text-gray-700 transition hover:text-gray-900 dark:text-gray-300 dark:hover:text-white"
                                >
                                    {user.name}
                                </Link>
                                <Form action="/logout" method="post">
                                    {({ processing }) => (
                                        <Button
                                            type="submit"
                                            variant="secondary"
                                            className="btn-sm"
                                            disabled={processing}
                                        >
                                            {processing ? 'Saliendo...' : 'Salir'}
                                        </Button>
                                    )}
                                </Form>
                            </div>
                        ) : (
                            <div className="ml-2 flex items-center gap-2">
                                <ButtonLink href="/login" variant="secondary" className="btn-sm">
                                    Entrar
                                </ButtonLink>
                                <ButtonLink href="/register" variant="primary" className="btn-sm">
                                    Registrarse
                                </ButtonLink>
                            </div>
                        )}
                    </div>
                </nav>
            </header>

            <main className="mx-auto max-w-5xl px-6 py-8">
                {typeof toast === 'string' && (
                    <div
                        role="status"
                        className="mb-6 rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800 dark:border-green-900 dark:bg-green-950 dark:text-green-200"
                    >
                        {toast}
                    </div>
                )}

                {children}
            </main>
        </div>
    );
}
