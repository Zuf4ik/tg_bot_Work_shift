import { Extras } from '../extras/Extras';
import { useMemo } from 'react';

import type { Shift } from '../api';
import type { Editor } from '../components/ShiftEditor';

import { dayInTimezone } from '../date';

import { MonthOverview } from '../components/MonthOverview';
import { ShiftCalendar } from '../components/ShiftCalendar';
import { ShiftList } from '../components/ShiftList';

import type { useCalendar } from '../hooks/useCalendar';
import type { useShifts } from '../hooks/useShifts';

interface CalendarPageProps {
  calendar: ReturnType<typeof useCalendar>;
  data: ReturnType<typeof useShifts>;
  preview: boolean;
  onEdit: (editor: Editor) => void;
  onChangeMonth: (delta: number) => void;
  onDelete: (shift: Shift) => void;
}

export function CalendarPage({
  calendar,
  data,
  preview,
  onEdit,
  onChangeMonth,
  onDelete,
}: CalendarPageProps) {
  const selectedShifts = useMemo(
    () =>
      data.shifts
        .filter(
          (shift) =>
            dayInTimezone(
              shift.start_time,
              shift.timezone,
            ) === calendar.selectedDay,
        )
        .sort(
          (a, b) =>
            Date.parse(a.start_time) -
            Date.parse(b.start_time),
        ),
    [data.shifts, calendar.selectedDay],
  );

  const daysWithShifts = useMemo(
    () =>
      new Set(
        data.shifts.map((shift) =>
          dayInTimezone(
            shift.start_time,
            shift.timezone,
          ),
        ),
      ),
    [data.shifts],
  );

  function openEditor(shift: Shift | null) {
    if (data.saving || data.loading) return;

    onEdit({
      shift,
      day: calendar.selectedDay,
    });
  }

  return (
    <>
      <MonthOverview
        month={calendar.month}
        summary={data.summary}
      />

      <ShiftCalendar
        month={calendar.month}
        selectedDay={calendar.selectedDay}
        today={calendar.today}
        daysWithShifts={daysWithShifts}
        onSelectDay={(day) => {
          if (!data.saving) {
            calendar.setSelectedDay(day);
          }
        }}
        onChangeMonth={onChangeMonth}
      />

      <ShiftList
        selectedDay={calendar.selectedDay}
        shifts={selectedShifts}
        loading={data.loading}
        canAdd={
          Boolean(data.user?.hourly_rate) &&
          !data.saving &&
          !data.loading
        }
        showRateHint={
          !preview &&
          data.user !== null &&
          data.user.hourly_rate <= 0
        }
        onAdd={() => openEditor(null)}
        onEdit={openEditor}
        onDelete={(shift) => {
          if (!data.saving && !data.loading) {
            onDelete(shift);
          }
        }}
      />
      {selectedShifts.map(shift => (
        <Extras key={shift.id} shift={shift} preview={preview} refresh={data.refresh} />
      ))}
    </>
  );
}