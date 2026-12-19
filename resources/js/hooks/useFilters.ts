import { router } from '@inertiajs/react';
import { useEffect, useRef, useState } from 'react';

export type SortDirection = 'asc' | 'desc';

export interface FilterValues {
    [key: string]: string | undefined;
    sortColumn: string;
    sortDirection: SortDirection;
}

export function useFilters<T extends FilterValues>(url: string, initialFilters: T) {
    const [filters, setFilters] = useState<T>(initialFilters);
    const timer = useRef<ReturnType<typeof setTimeout> | null>(null);

    useEffect(() => {
        return () => {
            if (timer.current) {
                clearTimeout(timer.current);
            }
        };
    }, []);

    function visit(next: T) {
        if (timer.current) {
            clearTimeout(timer.current);
            timer.current = null;
        }

        const params = Object.fromEntries(
            Object.entries(next).filter(([, value]) => value !== '' && value !== undefined),
        );

        router.get(url, params, {
            preserveScroll: true,
            preserveState: true,
            replace: true,
        });
    }

    function applyFilters(arg?: string | Partial<T>, delay = 0) {
        let next: T;

        if (typeof arg === 'string') {
            const sortDirection: SortDirection =
                arg === filters.sortColumn && filters.sortDirection === 'asc' ? 'desc' : 'asc';

            next = { ...filters, sortColumn: arg, sortDirection } as T;
        } else {
            next = { ...filters, ...arg } as T;
        }

        setFilters(next);

        if (delay > 0) {
            if (timer.current) {
                clearTimeout(timer.current);
            }
            timer.current = setTimeout(() => visit(next), delay);
        } else {
            visit(next);
        }
    }

    return { filters, applyFilters };
}
