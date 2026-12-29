import {previewPlan} from '../planner/plan';
import type {Pattern,Row} from '../planner/plan';
import {demoJobStamp,forgetDemoJobs} from '../extras/client';
import { demoSnapshot, demoReport, priced } from '../payroll/rules';
import { attachDemoExtras, withDemoExtras } from '../extras/client';
import { useCallback, useEffect, useRef, useState } from 'react';
import { moveMonth } from '../date';
import { client } from '../api';

import type {
  CurrentUser,
  Shift,
  ShiftDraft,
  Summary,

} from '../api';

import type { Editor } from '../components/ShiftEditor';

import { dayInTimezone } from '../date';

import {
  demoData,
  demoSummary,
  toDemoShift,
} from '../demo/demoData';

export function useShifts(
  month: string,
  preview: boolean,
  timezone: string,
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
  const demoHourlyRate = useRef(300);

  const [batch,remember]=useState<{shift:Shift;month:string;stamp:string}[]>([]);
  function plan(pattern:Pattern){
    if(!preview || mutationLock.current)throw Error('Планировщик доступен в деморежиме.');
    return previewPlan(pattern,demoMonths.current,demoHourlyRate.current,timezone,demoNextId.current+1);
  }
  function commitPlan(pattern:Pattern,review:Row[]){
    const fresh=plan(pattern);
    if(JSON.stringify(review)!==JSON.stringify(fresh))throw Error('Данные изменились. Проверь график ещё раз.');
    const ready=fresh.filter(x=>!x.blocked);
    if(!ready.length)throw Error('Нет свободных дат.');
    const next=new Map(demoMonths.current);
    const saved=ready.map(({shift,item,date})=>{
      const key=date.slice(0,7);
      demoSnapshot(shift.id,key,false);
      attachDemoExtras(shift.id,item.extras);
      next.set(key,[...(next.get(key)??demoData(key)),shift]);
      return {shift,month:key,stamp:demoJobStamp(shift.id)};
    });
    demoNextId.current+=fresh.length;
    demoMonths.current=next;
    remember(saved);
    refresh();
  }
  function undoPlan(){
    if(!preview||mutationLock.current||!batch.length)return false;
    if(batch.some(x=>!demoMonths.current.get(x.month)?.includes(x.shift)||demoJobStamp(x.shift.id)!==x.stamp))return false;
    for(const x of batch){
      const rows=demoMonths.current.get(x.month)??[];
      demoMonths.current.set(x.month,rows.filter(s=>s!==x.shift));
      forgetDemoJobs(x.shift.id);
    }
    remember([]);
    refresh();
    return true;
  }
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
            hourly_rate: demoHourlyRate.current,
          });

          const withExtras = withDemoExtras(sample.map(priced));
          setShifts(withExtras);
          const totals = demoSummary(month, withExtras);
    const payroll = demoReport(month, withExtras);
    const updatedTotals = payroll ? {...totals, payroll,
       salary:(payroll.Actual.Total-payroll.Actual.Awards)/100,
       planned_salary:(payroll.Forecast.Total-payroll.Forecast.Awards-payroll.Actual.Total+payroll.Actual.Awards)/100,
       norm_hours:payroll.Norm/60,bonus:payroll.Actual.Awards/100} : totals;
    setSummary(updatedTotals);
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
          editor.shift?.timezone ?? timezone,
        );
 demoSnapshot(nextShift.id,draft.start_time.slice(0,7),!!editor.shift);

        const monthsToCheck = [
          moveMonth(targetMonth, -1),
          targetMonth,
          moveMonth(targetMonth, 1),
        ];

        const existingShifts = monthsToCheck.flatMap(
          (m) => demoMonths.current.get(m) ?? demoData(m),
        );

        const overlaps = existingShifts.some(
          (shift) =>
            shift.id !== editor.shift?.id &&
            Date.parse(shift.start_time) <
            Date.parse(nextShift.end_time) &&
            Date.parse(shift.end_time) >
            Date.parse(nextShift.start_time),
        );

        if (overlaps) {
          throw new Error(
            'Эта смена пересекается с уже сохранённой сменой',
          );
        }

        if (editor.shift) {
          const originalMonth = dayInTimezone(
            editor.shift.start_time,
            editor.shift.timezone,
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

        if (!editor.shift) attachDemoExtras(nextShift.id, draft.extra_ids ?? []);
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

  async function remove(shift: Shift): Promise<boolean> {
    if (mutationLock.current) return false;

    mutationLock.current = true;
    setSaving(true);
    setError('');

    try {
      if (preview) {
        const targetMonth = dayInTimezone(
          shift.start_time,
          shift.timezone,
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

      return true;
    } catch (e) {
      setError(
        e instanceof Error
          ? e.message
          : 'Не удалось удалить смену',
      );

      return false;
    } finally {
      mutationLock.current = false;
      setSaving(false);
    }
  }

  async function updateRate(rate: number): Promise<boolean> {
    if (mutationLock.current) return false;

    if (
      !Number.isFinite(rate) ||
      rate <= 0 ||
      rate > 10000
    ) {
      setError('Некорректная часовая ставка');
      return false;
    }

    mutationLock.current = true;
    setSaving(true);
    setError('');

    try {
      let savedRate = rate;

      if (preview) {
        demoHourlyRate.current = rate;
      } else {
        const response = await client.updateRate(rate);
        savedRate = response.hourly_rate;
      }

      setUser((previous) =>
        previous
          ? {
            ...previous,
            hourly_rate: savedRate,
          }
          : previous,
      );

      refresh();

      return true;
    } catch (e) {
      setError(
        e instanceof Error
          ? e.message
          : 'Не удалось сохранить часовую ставку',
      );

      return false;
    } finally {
      mutationLock.current = false;
      setSaving(false);
    }
  }

  const historySummary = useCallback(async (key: string, signal: AbortSignal): Promise<Summary> => {
    if (!preview) return client.summary(key, signal);
    const sample = demoMonths.current.get(key) ?? demoData(key);
    const rows = withDemoExtras(sample.map(priced));
    const totals = demoSummary(key, rows);
    const payroll = demoReport(key, rows);
    const result = {...totals, payroll};
    return result;
  }, [preview]);

  return {
    plan,commitPlan,undoPlan,lastBatch:batch.length,
    historySummary,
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
    updateRate,
  };
}
