import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import { Toaster } from '@/components/ui/sonner';
import { initializeTheme } from '@/hooks/use-appearance';
import AppLayout from '@/layouts/app-layout';

const standalone = new Set(['Welcome', 'Error']);

void createInertiaApp({
    serverHead: true,
    layout: (name) => (standalone.has(name) ? null : AppLayout),
    withApp(app) {
        return (
            <>
                {app}
                <Toaster />
            </>
        );
    },
    progress: {
        color: '#F53003',
    },
});

initializeTheme();
