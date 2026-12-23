import { useConnectionStatus } from '@laravel/echo-react';
import { useEffect, useEffectEvent } from 'react';

/** Runs `catchUp` once connected, since broadcasts sent before that are gone. */
export function useReconnect(catchUp: () => void): void {
    const connected = useConnectionStatus() === 'connected';
    const onConnected = useEffectEvent(catchUp);

    useEffect(() => {
        if (connected) {
            onConnected();
        }
    }, [connected]);
}
