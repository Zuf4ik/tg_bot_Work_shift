import type {
  Shift,
  ShiftDraft,
  Summary,
} from '../api';

import { dayInUfa, moveDay } from '../date';

// Демонстрационные данные для просмотра вне Telegram.
export function demoData(month: string): Shift[] {
  const dates = [
    `${month}-03`,
    `${month}-12`,
    `${month}-20`,
  ];

  return dates.map((day, i) => ({
    id: i + 1 + Number(month.replace('-', '')) * 100,

    start_time: `${day}T16:00:00+05:00`,

    end_time:
      `${i === 2 ? moveDay(day, 1) : day}` +
      `T${i === 2 ? '00:00' : '23:00'}:00+05:00`,

    break_minutes: 30,
    hourly_rate: 300,

    hours: i === 2 ? 7.5 : 6.5,
    salary: i === 2 ? 2370 : 2040,
  }));
}

// Расчёт демонстрационной статистики.
export function demoSummary(
  month: string,
  shifts: Shift[],
): Summary {
  const now = Date.now();

  const thisMonth = shifts.filter(
    (shift) =>
      dayInUfa(shift.start_time).startsWith(month),
  );

  const completed = thisMonth.filter(
    (shift) => Date.parse(shift.end_time) <= now,
  );

  const planned = thisMonth.filter(
    (shift) => Date.parse(shift.end_time) > now,
  );

  return {
    month,

    worked_hours: completed.reduce(
      (total, shift) => total + shift.hours,
      0,
    ),

    planned_hours: planned.reduce(
      (total, shift) => total + shift.hours,
      0,
    ),

    salary: completed.reduce(
      (total, shift) => total + shift.salary,
      0,
    ),

    planned_salary: planned.reduce(
      (total, shift) => total + shift.salary,
      0,
    ),

    norm_hours: 160,
    bonus: 0,
  };
}

// Преобразование формы в демонстрационную смену.
export function toDemoShift(
  id: number,
  draft: ShiftDraft,
  hourlyRate: number,
): Shift {
  const start = `${draft.start_time}+05:00`;
  const end = `${draft.end_time}+05:00`;

  const totalHours =
    (Date.parse(end) - Date.parse(start)) /
      3_600_000 -
    draft.break_minutes / 60;

  return {
    id,
    start_time: start,
    end_time: end,
    break_minutes: draft.break_minutes,
    hourly_rate: hourlyRate,
    hours: totalHours,

    // Упрощённый расчёт только для деморежима.
    salary:
      Math.round(totalHours * hourlyRate * 100) / 100,
  };
}