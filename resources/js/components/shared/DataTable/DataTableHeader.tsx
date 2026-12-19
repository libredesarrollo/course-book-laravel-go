import { Th } from '../../ui';
import type { SortDirection } from '../../../hooks/useFilters';

interface DataTableHeaderProps {
    columns: Record<string, string>;
    sortColumn: string;
    sortDirection: SortDirection;
    onSort: (column: string) => void;
}

export function DataTableHeader({ columns, sortColumn, sortDirection, onSort }: DataTableHeaderProps) {
    return (
        <thead>
            <tr>
                {Object.entries(columns).map(([key, label]) => (
                    <Th key={key}>
                        <button
                            type="button"
                            className="inline-flex cursor-pointer items-center gap-2 select-none hover:text-gray-900 dark:hover:text-white"
                            onClick={() => onSort(key)}
                        >
                            {label}
                            {key === sortColumn && (
                                <span aria-hidden="true" className="text-blue-600 dark:text-blue-400">
                                    {sortDirection === 'asc' ? '↑' : '↓'}
                                </span>
                            )}
                        </button>
                    </Th>
                ))}
                <Th className="text-right">Acciones</Th>
            </tr>
        </thead>
    );
}
