import { Link } from '@inertiajs/react';
import type { ButtonHTMLAttributes, ComponentProps, ReactNode } from 'react';

export type ButtonVariant = 'primary' | 'success' | 'danger' | 'secondary';

const variantClasses: Record<ButtonVariant, string> = {
    primary: 'btn-primary',
    success: 'btn-success',
    danger: 'btn-danger',
    secondary: 'btn-secondary',
};

type ButtonProps = ButtonHTMLAttributes<HTMLButtonElement> & {
    variant?: ButtonVariant;
};

type ButtonLinkProps = ComponentProps<typeof Link> & {
    href: string;
    variant?: ButtonVariant;
    children: ReactNode;
};

export function Button({ variant = 'primary', className = '', type = 'button', ...props }: ButtonProps) {
    return <button type={type} className={`btn ${variantClasses[variant]} ${className}`.trim()} {...props} />;
}

export function ButtonLink({ variant = 'primary', className = '', href, ...props }: ButtonLinkProps) {
    return <Link href={href} className={`btn ${variantClasses[variant]} ${className}`.trim()} {...props} />;
}
