import type { SelectHTMLAttributes } from 'react';

type Props = SelectHTMLAttributes<HTMLSelectElement>;

export default function Select({ className = '', ...props }: Props) {
    return <select className={`form-input ${className}`.trim()} {...props} />;
}
