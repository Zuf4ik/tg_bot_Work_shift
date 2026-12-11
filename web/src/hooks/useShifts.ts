import { useEffect, useRef, useState } from 'react';

import { client } from '../api';

import type {
  CurrentUser,
  Shift,
  ShiftDraft,
  Summary,
} from '../api';

import type { Editor } from '../components/ShiftEditor';

import { dayInUfa } from '../date';

import {
  demoData,
  demoSummary,
  toDemoShift,
} from '../demo/demoData';

export function useShifts(
  month: string,
  preview: boolean,
) {
  const [user, setUser] = useState<CurrentUser | null>(null);
  const [shifts, setShifts] = useState<Shift[]>([]);
  const [summary, setSummary] = useState<Summary | null>(null);
  const [loadedMonth, setLoadedMonth] = useState('');

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState('');
  const [revision, setRevision] = useState(0);

  const mutationLock = useRef(false);

  const demoMonths = useRef(new Map<string, Shift[]>());
  const demoNextId = useRef(900000);

  function refresh() {
    setRevision((value) => value + 1);
  }

  useEffect(() => {
    const controller = new AbortController();

    let active = true;

    async function load() {
      setError('');
      setLoading(true);

      try {
        if (preview) {
          if (!demoMonths.current.has(month)) {
            demoMonths.current.set(month, demoData(month));
          }

          const sample = demoMonths.current.get(month) ?? [];

          setUser({
            id: 0,
            first_name: 'Демо',
            username: '',
            hourly_rate: 300,
          });

          setShifts(sample);
          setSummary(demoSummary(month, sample));
          setLoadedMonth(month);

          return;
        }

        const [person, entries, monthSummary] =
          await Promise.all([
            client.me(controller.signal),
            client.shifts(month, controller.signal),
            client.summary(month, controller.signal),
          ]);

        if (!active) return;

        setUser(person);
        setShifts(entries);
        setSummary(monthSummary);
        setLoadedMonth(month);
      } catch (e) {
        if (!active || controller.signal.aborted) {
          return;
        }

        setError(
          e instanceof Error
            ? e.message
            : 'Ошибка загрузки данных',
        );
      } finally {
        if (active) {
          setLoading(false);
        }
      }
    }

    void load();

    return () => {
      active = false;
      controller.abort();
    };
  }, [month, preview, revision]);

  async function save(
    editor: Editor,
    draft: ShiftDraft,
  ): Promise<boolean> {
    if (mutationLock.current) return false;

    mutationLock.current = true;
    setSaving(true);
    setError('');

    try {
      if (preview) {
        const targetMonth = draft.start_time.slice(0, 7);

        const nextShift = toDemoShift(
          editor.shift?.id ?? ++demoNextId.current,
          draft,
          editor.shift?.hourly_rate ??
            user?.hourly_rate ?? 300,
        );

        if (editor.shift) {
          const originalMonth = dayInUfa(
            editor.shift.start_time,
          ).slice(0, 7);

          const previous =
            demoMonths.current.get(originalMonth) ?? [];

          demoMonths.current.set(
            originalMonth,
            previous.filter(
              (shift) => shift.id !== editor.shift?.id,
            ),
          );
        }

        const target =
          demoMonths.current.get(targetMonth) ??
          demoData(targetMonth);

        demoMonths.current.set(
          targetMonth,
          [...target, nextShift],
        );
      } else {
        if (editor.shift) {
          await client.edit(editor.shift.id, draft);
        } else {
          await client.add(draft);
        }
      }

      refresh();

      return true;
    } catch (e) {
      setError(
        e instanceof Error
          ? e.message
          : 'Не удалось сохранить смену',
      );

      return false;
    } finally {
      mutationLock.current = false;
      setSaving(false);
    }
  }

  async function remove(shift: Shift): Promise<void> {
    if (mutationLock.current) return;

    const confirmed = window.confirm(
      preview
        ? 'Убрать демосмену?'
        : 'Удалить эту смену? Действие необратимо.',
    );

    if (!confirmed) return;

    mutationLock.current = true;
    setSaving(true);
    setError('');

    try {
      if (preview) {
        const targetMonth = dayInUfa(
          shift.start_time,
        ).slice(0, 7);

        const entries =
          demoMonths.current.get(targetMonth) ?? [];

        demoMonths.current.set(
          targetMonth,
          entries.filter(
            (item) => item.id !== shift.id,
          ),
        );
      } else {
        await client.remove(shift.id);
      }

      refresh();
    } catch (e) {
      setError(
        e instanceof Error
          ? e.message
          : 'Не удалось удалить смену',
      );
    } finally {
      mutationLock.current = false;
      setSaving(false);
    }
  }

  return {
    user,
    shifts: loadedMonth === month ? shifts : [],
    summary: loadedMonth === month ? summary : null,
    loading: loading || (loadedMonth !== month && !error),
    saving,
    error,
    setError,
    save,
    remove,
    refresh,
  };
}