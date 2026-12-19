import type { PropsWithChildren } from 'react';

export default function ContactLayout({ children }: PropsWithChildren) {
    return <div className="mx-auto max-w-2xl px-4 py-8">{children}</div>;
}
