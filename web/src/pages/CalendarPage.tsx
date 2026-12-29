import { Planner } from '../planner/Planner';
import { Extras } from '../extras/Extras';
import { useMemo } from 'react';

import type { Shift } from '../api';
import type { Editor } from '../components/ShiftEditor';

import { dayInTimezone } from '../date';


import { ShiftCalendar } from '../components/ShiftCalendar';
import { ShiftList } from '../components/ShiftList';

import type { useCalendar } from '../hooks/useCalendar';
import type { useShifts } from '../hooks/useShifts';

interface CalendarPageProps {
  calendar: ReturnType<typeof useCalendar>;
  data: ReturnType<typeof useShifts>;
  preview: boolean;
  onEdit: (editor: Editor) => void;
  onAdd: () => void;
  onDelete: (shift: Shift) => void;
}

export function CalendarPage({
  calendar,
  data,
  preview,
  onEdit,
  onAdd,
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

  function openEditor(shift: Shift | null) {
    if (data.saving || data.loading) return;

    onEdit({
      shift,
      day: calendar.selectedDay,
    });
  }

  return (
    <div className="ws-columns">
      <ShiftCalendar
        month={calendar.month}
        selectedDay={calendar.selectedDay}
        today={calendar.today}
        shifts={data.shifts}
        onSelectDay={(day) => {
          if (!data.saving) {
            calendar.setSelectedDay(day);
          }
        }}
      />

      <div className="ws-day">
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
        onAdd={onAdd}
        onEdit={openEditor}
        onDelete={(shift) => {
          if (!data.saving && !data.loading) {
            onDelete(shift);
          }
        }}
      />
      {data.user && <Planner preview={preview} key={calendar.selectedDay+'-'+data.user.id} day={calendar.selectedDay} data={data}/> }
      {selectedShifts.map(shift => (
        <Extras key={shift.id} shift={shift} preview={preview} refresh={data.refresh} />
      ))}
      </div>
    </div>
  );
}
