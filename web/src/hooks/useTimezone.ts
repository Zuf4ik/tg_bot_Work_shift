import { useEffect, useState } from 'react';
import { getTimezone, updateTimezone } from '../api/settings';

export function useTimezone(preview: boolean) {
    const [value, setValue] = useState<string | null>(
        preview ? 'Asia/Yekaterinburg' : null,
    );

    const [loading, setLoading] = useState(!preview);
    const [saving, setSaving] = useState(false);
    const [saved, setSaved] = useState(false);
    const [error, setError] = useState('');
    const [revision, setRevision] = useState(0);

    useEffect(() => {
        if (preview) return;

        const controller = new AbortController();

        getTimezone(controller.signal)
            .then((response) => {
                if (!controller.signal.aborted) {
                    setValue(response.timezone);
                }
            })
            .catch((err) => {
                if (!controller.signal.aborted) {
                    setError(err instanceof Error
                        ? err.message
                        : 'Не удалось получить часовой пояс');
                }
            })
            .finally(() => {
                if (!controller.signal.aborted) {
                    setLoading(false);
                }
            });

        return () => controller.abort();
    }, [preview, revision]);

    function reload() {
        setError('');
        setLoading(true);
        setRevision((current) => current + 1);
    }

    async function save(next: string) {
        if (saving || loading) return;

        setError('');
        setSaved(false);


        try {
            new Intl.DateTimeFormat('ru-RU', {
                timeZone: next,
            });
        } catch {
            setError('Некорректный часовой пояс');
            return;
        }

        // Деморежим не обращается к серверу.
        if (preview) {
            setValue(next);
            setSaved(true);
            return;
        }

        setSaving(true);

        try {
            const response = await updateTimezone(next);

            setValue(response.timezone);
            setSaved(true);
        } catch (err) {
            setError(
                err instanceof Error
                    ? err.message
                    : 'Не удалось сохранить часовой пояс',
            );
        } finally {
            setSaving(false);
        }
    }
    return {
        value,
        loading,
        saving,
        saved,
        error,
        reload,
        save,
    };
}

export type TimezoneState = ReturnType<typeof useTimezone>;