import type { HTMLAttributes, TableHTMLAttributes, TdHTMLAttributes, ThHTMLAttributes } from 'react';

export function TableWrapper({ className = '', ...props }: HTMLAttributes<HTMLDivElement>) {
    return <div className={`table-wrap ${className}`.trim()} {...props} />;
}

export function Table({ className = '', ...props }: TableHTMLAttributes<HTMLTableElement>) {
    return <table className={`app-table ${className}`.trim()} {...props} />;
}

export function Th({ className = '', ...props }: ThHTMLAttributes<HTMLTableCellElement>) {
    return <th className={className} {...props} />;
}

export function Td({ className = '', ...props }: TdHTMLAttributes<HTMLTableCellElement>) {
    return <td className={className} {...props} />;
}
