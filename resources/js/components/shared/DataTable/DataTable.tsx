import type { ReactNode } from 'react';

import { DataTableHeader } from './DataTableHeader';
import { Table, TableWrapper, Td } from '../../ui';
import type { SortDirection } from '../../../hooks/useFilters';

interface DataTableProps<T> {
    columns: Record<string, string>;
    data: T[];
    sortColumn: string;
    sortDirection: SortDirection;
    onSort: (column: string) => void;
    emptyMessage?: string;
    children: (row: T, index: number) => ReactNode;
}

export function DataTable<T>({
    columns,
    data,
    sortColumn,
    sortDirection,
    onSort,
    emptyMessage = 'No hay datos registrados.',
    children,
}: DataTableProps<T>) {
    return (
        <TableWrapper>
            <Table>
                <DataTableHeader
                    columns={columns}
                    sortColumn={sortColumn}
                    sortDirection={sortDirection}
                    onSort={onSort}
                />
                <tbody>
                    {data.map((row, index) => (
                        <tr key={index}>{children(row, index)}</tr>
                    ))}
                    {data.length === 0 && (
                        <tr>
                            <Td
                                colSpan={Object.keys(columns).length + 1}
                                className="py-12 text-center text-gray-500 dark:text-gray-400"
                            >
                                {emptyMessage}
                            </Td>
                        </tr>
                    )}
                </tbody>
            </Table>
        </TableWrapper>
    );
}
