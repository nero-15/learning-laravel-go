import type { ReactNode } from 'react';

import { cn } from '@/lib/utils';

export function Panel({ title, children, className }: { title: ReactNode; children: ReactNode; className?: string }) {
    return (
        <section className={cn('rounded-lg border bg-card p-4', className)}>
            <h2 className="mb-3 text-sm font-semibold">{title}</h2>
            {children}
        </section>
    );
}

export const Quiet = ({ children }: { children: ReactNode }) => (
    <p className="text-sm text-muted-foreground">{children}</p>
);
