import { Head, Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '../types/auth';

interface Props {
    title: string;
    subtitle: string;
    children: ReactNode;
}

export default function AuthLayout({ title, subtitle, children }: Props) {
    const { props, flash } = usePage<SharedProps>();
    const notice = typeof flash.toast === 'string' ? flash.toast : props.status;

    return (
        <div className="flex min-h-screen items-center justify-center bg-gray-50 px-6 py-12 text-gray-900 dark:bg-gray-950 dark:text-gray-100">
            <Head title={title} />

            <div className="w-full max-w-md">
                <Link href="/" className="mb-8 block text-center text-lg font-semibold tracking-tight">
                    Laravel Go
                </Link>

                <div className="rounded-lg border border-gray-200 bg-white p-8 shadow-sm dark:border-gray-800 dark:bg-gray-900">
                    <h1 className="text-2xl font-semibold tracking-tight">{title}</h1>
                    <p className="mt-1 mb-6 text-sm text-gray-500 dark:text-gray-400">{subtitle}</p>

                    {typeof notice === 'string' && notice !== '' && (
                        <div
                            role="status"
                            className="mb-6 rounded-md border border-green-200 bg-green-50 px-4 py-3 text-sm text-green-800 dark:border-green-900 dark:bg-green-950 dark:text-green-200"
                        >
                            {notice}
                        </div>
                    )}

                    {children}
                </div>
            </div>
        </div>
    );
}
