import { useConnectionStatus } from '@laravel/echo-react';

import { type Text, useTranslate } from '@/hooks/use-translate';
import { cn } from '@/lib/utils';

const labels: Record<ReturnType<typeof useConnectionStatus>, Text> = {
    connected: 'Live',
    connecting: 'Connecting',
    reconnecting: 'Connecting',
    disconnected: 'Offline',
    failed: 'Offline',
};

export function Connection() {
    const { t } = useTranslate();
    const status = useConnectionStatus();

    return (
        <span role="status" className="flex items-center gap-1.5 text-xs text-muted-foreground">
            <span
                aria-hidden
                className={cn('size-2 rounded-full', status === 'connected' ? 'bg-(--live)' : 'bg-muted-foreground/40')}
            />
            {t(labels[status])}
        </span>
    );
}
