import { Head } from '@inertiajs/react';
import { TrophyIcon } from 'lucide-react';

import { Card, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

export default function Dashboard() {
    return (
        <>
            <Head title="Dashboard" />
            <div className="flex flex-1 flex-col gap-4 p-4">
                <Card>
                    <CardHeader>
                        <CardTitle className="flex items-center gap-2">
                            <TrophyIcon className="size-5" />
                            大会はまだ無い
                        </CardTitle>
                        <CardDescription>大会が始まると、ここに進行中の試合と勝ち上がり表が出る。</CardDescription>
                    </CardHeader>
                </Card>
            </div>
        </>
    );
}

Dashboard.layout = { breadcrumbs: [{ title: 'Dashboard', href: '/' }] };
