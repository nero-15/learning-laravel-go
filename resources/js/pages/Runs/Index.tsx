import { Head, Link, usePoll } from '@inertiajs/react';

import { Quiet } from '@/components/matchday/panel';
import { secondsUntil, useNow } from '@/hooks/use-now';
import { type Text, useTranslate } from '@/hooks/use-translate';
import { cn } from '@/lib/utils';
import type { Run, RunStep } from '@/types/matchday';

const legend: { kind: string; label: Text; color: string }[] = [
    { kind: 'step', label: 'Work', color: 'bg-(--work)' },
    { kind: 'sleep', label: 'Sleep', color: 'bg-muted' },
    { kind: 'wait', label: 'Wait', color: 'bg-(--review)' },
];

const colorOf = (step: RunStep) =>
    step.kind === 'step' ? 'bg-(--work)' : step.kind === 'sleep' ? 'bg-muted' : 'bg-(--review)';

const elapsed = (from: string, to: string | undefined, now: number) =>
    Math.max(0, (to ? Date.parse(to) : now) - Date.parse(from));

export default function Index({ runs }: { runs: Run[] }) {
    const { t } = useTranslate();
    usePoll(2000, { only: ['runs'] });

    return (
        <>
            <Head title={t('Behind the scenes')} />
            <div className="flex max-w-5xl flex-col gap-6 p-4 lg:p-6">
                <header>
                    <h1 className="text-2xl font-semibold tracking-tight">{t('Behind the scenes')}</h1>
                    <p className="mt-2 max-w-2xl text-muted-foreground">
                        {t(
                            'Every match is a workflow. It sleeps between plays, so a worker is busy only for the moments in blue.',
                        )}
                    </p>
                    <ul className="mt-3 flex gap-4 text-xs">
                        {legend.map(({ kind, label, color }) => (
                            <li key={kind} className="flex items-center gap-1.5">
                                <span aria-hidden className={cn('size-3 rounded-sm', color)} />
                                {t(label)}
                            </li>
                        ))}
                    </ul>
                </header>
                {runs.length === 0 && <Quiet>{t('No workflow has run yet.')}</Quiet>}
                <ul className="flex flex-col gap-4">
                    {runs.map((run) => (
                        <li key={run.id}>
                            <RunCard run={run} />
                        </li>
                    ))}
                </ul>
            </div>
        </>
    );
}

function RunCard({ run }: { run: Run }) {
    const { t } = useTranslate();
    const now = useNow(!run.finished_at, 1000);
    const steps = run.steps;
    const total = elapsed(run.created_at, run.finished_at, now);
    const busy = steps
        .filter((step) => step.kind === 'step')
        .reduce((sum, step) => sum + elapsed(step.started_at, step.finished_at, now), 0);

    return (
        <article className="rounded-lg border bg-card p-4">
            <header className="flex flex-wrap items-baseline justify-between gap-x-4 gap-y-1">
                <h2 className="font-mono text-sm font-semibold">
                    {run.workflow.split('.').at(-1)}
                    {run.match_id && ` #${run.match_id}`}
                </h2>
                <p className="text-sm">
                    <State run={run} now={now} />
                </p>
            </header>
            <div className="relative mt-3 h-6 overflow-hidden rounded-sm border" aria-hidden>
                {steps.map((step) => (
                    <span
                        key={`${step.kind}:${step.name}`}
                        title={step.name}
                        className={cn('absolute inset-y-0', colorOf(step), step.kind === 'step' && 'min-w-[3px]')}
                        style={{
                            left: `${(elapsed(run.created_at, step.started_at, now) / total) * 100}%`,
                            width: `${(elapsed(step.started_at, step.finished_at, now) / total) * 100}%`,
                            zIndex: step.kind === 'step' ? 1 : 0,
                        }}
                    />
                ))}
            </div>
            <footer className="mt-2 flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground tabular-nums">
                <span>
                    {t('Worked :busy of :total', {
                        busy: `${(busy / 1000).toFixed(2)}s`,
                        total: `${(total / 1000).toFixed(0)}s`,
                    })}
                </span>
                {run.match_id && (
                    <Link href={`/matches/${run.match_id}`} className="underline underline-offset-2">
                        {t('See the match')}
                    </Link>
                )}
            </footer>
            <Steps steps={steps} />
        </article>
    );
}

function State({ run, now }: { run: Run; now: number }) {
    const { t } = useTranslate();

    if (run.status === 'completed') {
        return t('Done');
    }
    if (run.status === 'failed') {
        return <span className="text-destructive">{t('Failed')}</span>;
    }
    if (run.status === 'cancelled') {
        return t('Cancelled');
    }

    const current = run.steps.findLast((step) => step.status === 'pending');
    const seconds = secondsUntil(current?.wake_at, now);
    if (current?.kind === 'sleep') {
        return t('Sleeping, wakes in :seconds s', { seconds });
    }
    if (current?.kind === 'wait') {
        return t('Waiting for a decision, :seconds s left', { seconds });
    }
    if (current?.kind === 'inbox') {
        return t('Waiting for match results');
    }

    return t('Working');
}

function Steps({ steps }: { steps: RunStep[] }) {
    const { t } = useTranslate();
    const work = steps.filter((step) => step.kind !== 'sleep');

    return (
        <details className="mt-2 text-xs">
            <summary className="cursor-pointer">{t('Show :count steps', { count: work.length })}</summary>
            <table className="mt-2 w-full text-left">
                <thead className="text-muted-foreground">
                    <tr>
                        <th className="py-1 font-medium">{t('Step')}</th>
                        <th className="w-16 py-1 text-right font-medium">{t('Tries')}</th>
                    </tr>
                </thead>
                <tbody className="font-mono">
                    {work.map((step) => (
                        <tr key={`${step.kind}:${step.name}`} className="border-t">
                            <td className="py-1">{step.name}</td>
                            <td className="py-1 text-right tabular-nums">{step.tries}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </details>
    );
}

Index.layout = { breadcrumbs: [{ title: 'Behind the scenes', href: '/runs' }] };
