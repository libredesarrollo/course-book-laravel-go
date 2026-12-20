import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

export default function WebLayout({ children }: { children: ReactNode }) {
    return (
        <div className="min-h-screen bg-gray-50 text-gray-900 dark:bg-gray-950 dark:text-gray-100">
            <header className="border-b border-gray-200 bg-white dark:border-gray-800 dark:bg-gray-900">
                <nav className="mx-auto flex max-w-5xl items-center justify-between px-6 py-4">
                    <Link href="/" className="font-semibold tracking-tight">
                        Laravel Go
                    </Link>
                    <div className="flex items-center gap-1">
                        <Link
                            href="/todo"
                            className="rounded-md px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                        >
                            Todo
                        </Link>
                        <Link
                            href="/blog"
                            className="rounded-md px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                        >
                            Blog
                        </Link>
                        <Link
                            href="/blog/infinite-scroll/posts"
                            className="rounded-md px-3 py-1.5 text-sm font-medium text-gray-700 transition hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-800"
                        >
                            Infinite scroll
                        </Link>
                    </div>
                </nav>
            </header>
            <main className="mx-auto max-w-5xl px-6 py-8">{children}</main>
        </div>
    );
}
