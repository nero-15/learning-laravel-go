import { useSyncExternalStore } from 'react';

export type Appearance = 'light' | 'dark';

const STORAGE_KEY = 'appearance';
const listeners = new Set<() => void>();

const prefersDark = (): boolean => window.matchMedia('(prefers-color-scheme: dark)').matches;

const stored = (): Appearance | null => {
    const value = localStorage.getItem(STORAGE_KEY);

    return value === 'light' || value === 'dark' ? value : null;
};

const current = (): Appearance => stored() ?? (prefersDark() ? 'dark' : 'light');

const apply = (appearance: Appearance): void => {
    document.documentElement.classList.toggle('dark', appearance === 'dark');
    document.documentElement.style.colorScheme = appearance;
};

const subscribe = (listener: () => void) => {
    listeners.add(listener);

    return () => listeners.delete(listener);
};

export function initializeTheme(): void {
    apply(current());
    window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', () => {
        if (!stored()) {
            apply(current());
            listeners.forEach((listener) => listener());
        }
    });
}

export function useAppearance(): { appearance: Appearance; toggle: () => void } {
    const appearance = useSyncExternalStore(subscribe, current, () => 'light' as const);

    const toggle = (): void => {
        const next: Appearance = appearance === 'dark' ? 'light' : 'dark';
        localStorage.setItem(STORAGE_KEY, next);
        apply(next);
        listeners.forEach((listener) => listener());
    };

    return { appearance, toggle };
}
