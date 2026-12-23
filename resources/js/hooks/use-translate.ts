import { usePage } from '@inertiajs/react';

import ja from '../../../lang/ja.json';

export type Locale = 'ja' | 'en';
export type Text = keyof typeof ja;
type Values = Record<string, string | number>;

const fill = (text: string, values: Values) =>
    text.replace(/:([a-z_]+)/g, (placeholder, name: string) => String(values[name] ?? placeholder));

/** Reads the same lang/ja.json as the server; the English text is the key. */
export function useTranslate() {
    const locale = usePage<{ locale: Locale }>().props.locale;
    const lookup = (text: string): string => {
        const translation: unknown = locale === 'ja' ? (ja as Record<string, unknown>)[text] : undefined;

        return typeof translation === 'string' ? translation : text;
    };

    return {
        locale,
        t: (text: Text, values: Values = {}) => fill(lookup(text), values),
        /** Translates a team or a player, which come from the server as data. */
        name: lookup,
    };
}
