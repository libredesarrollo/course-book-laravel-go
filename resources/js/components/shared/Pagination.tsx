import { Link } from '@inertiajs/react';

import type { PaginationLink } from '../../types/pagination';

interface PaginationProps {
    links: PaginationLink[];
}

export function Pagination({ links }: PaginationProps) {
    if (!links.some((link) => link.url)) {
        return null;
    }

    return (
        <nav className="mt-4 flex flex-wrap items-center justify-center gap-1">
            {links.map((link, index) =>
                link.url ? (
                    <Link
                        key={index}
                        href={link.url}
                        preserveScroll
                        aria-current={link.active ? 'page' : undefined}
                        className={`rounded-md border px-3 py-1.5 text-sm ${
                            link.active
                                ? 'border-gray-900 bg-gray-900 text-white dark:border-gray-300 dark:bg-gray-300 dark:text-gray-900'
                                : 'border-gray-300 text-gray-700 hover:bg-gray-50 dark:border-gray-700 dark:text-gray-300 dark:hover:bg-gray-800'
                        }`}
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ) : (
                    <span
                        key={index}
                        className="px-3 py-1.5 text-sm text-gray-400 dark:text-gray-500"
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ),
            )}
        </nav>
    );
}
