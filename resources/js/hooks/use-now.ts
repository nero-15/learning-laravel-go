import { useEffect, useState } from 'react';

/** The current time, updated every `interval` ms while `active`. */
export function useNow(active: boolean, interval = 500): number {
    const [now, setNow] = useState(() => Date.now());

    useEffect(() => {
        if (!active) {
            return;
        }
        const timer = setInterval(() => setNow(Date.now()), interval);

        return () => clearInterval(timer);
    }, [active, interval]);

    return now;
}

export const secondsUntil = (time: string | null | undefined, now: number): number =>
    time ? Math.max(0, Math.ceil((Date.parse(time) - now) / 1000)) : 0;
