import type { LabelHTMLAttributes } from 'react';

type Props = LabelHTMLAttributes<HTMLLabelElement>;

export default function Label({ className = '', ...props }: Props) {
    return <label className={`form-label ${className}`.trim()} {...props} />;
}
