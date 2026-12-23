import { Form } from '@inertiajs/react';
import { PlayIcon } from 'lucide-react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useTranslate } from '@/hooks/use-translate';

export function StartTournament() {
    const { t } = useTranslate();
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button />}>
                <PlayIcon />
                {t('Start a tournament')}
            </DialogTrigger>
            <DialogContent>
                <Form action="/tournaments" method="post" onSuccess={() => setOpen(false)} className="space-y-5">
                    {({ errors, processing }) => (
                        <>
                            <DialogHeader>
                                <DialogTitle>{t('Start a tournament')}</DialogTitle>
                                <DialogDescription>
                                    {t('The same seed always plays the same tournament.')}
                                </DialogDescription>
                            </DialogHeader>
                            <div className="space-y-2">
                                <Label htmlFor="seed">{t('Seed (optional)')}</Label>
                                <Input id="seed" name="seed" inputMode="numeric" placeholder="42" autoComplete="off" />
                                {errors.seed && <p className="text-sm text-destructive">{errors.seed}</p>}
                            </div>
                            <DialogFooter>
                                <Button type="submit" disabled={processing}>
                                    {processing ? t('Starting') : t('Start')}
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
