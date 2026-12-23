import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';
import { echo } from '@inertiajs/react/echo';
import { configureEcho } from '@laravel/echo-react';

import { Toaster } from '@/components/ui/sonner';
import { initializeTheme } from '@/hooks/use-appearance';
import AppLayout from '@/layouts/app-layout';

configureEcho({ broadcaster: 'reverb', namespace: false });

const standalone = new Set(['Welcome', 'Error']);

void createInertiaApp({
    serverHead: true,
    live: echo(),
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
