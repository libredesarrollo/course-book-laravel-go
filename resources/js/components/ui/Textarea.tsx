import type { TextareaHTMLAttributes } from 'react';

type Props = TextareaHTMLAttributes<HTMLTextAreaElement>;

export default function Textarea({ className = '', ...props }: Props) {
    return <textarea className={`form-input ${className}`.trim()} {...props} />;
}
