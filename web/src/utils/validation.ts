import type { Shift, ShiftDraft } from '../api';

export function hasOverlappingShift(
  shifts: Shift[],
  draft: ShiftDraft,
  excludeId?: number,
): boolean {
  const start = Date.parse(`${draft.start_time}+05:00`);
  const end = Date.parse(`${draft.end_time}+05:00`);

  if (
    !Number.isFinite(start) ||
    !Number.isFinite(end) ||
    end <= start
  ) {
    throw new Error('Некорректное время смены');
  }

  return shifts.some((shift) => {
    // При редактировании исключаем текущую смену.
    if (shift.id === excludeId) {
      return false;
    }

    const existingStart = Date.parse(shift.start_time);
    const existingEnd = Date.parse(shift.end_time);

    return start < existingEnd && end > existingStart;
  });
}