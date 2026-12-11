import { useMemo, useState } from 'react';

import type { ShiftDraft } from './api';
import type { Editor } from './components/ShiftEditor';

import { dayInUfa } from './date';

import { AppHeader } from './components/AppHeader';
import { Footer } from './components/Footer';
import { DemoNotice } from './components/DemoNotice';
import { ErrorMessage } from './components/ErrorMessage';
import { MonthOverview } from './components/MonthOverview';
import { ShiftCalendar } from './components/ShiftCalendar';
import { ShiftList } from './components/ShiftList';
import { ShiftEditor } from './components/ShiftEditor';

import { useTelegram } from './hooks/useTelegram';
import { useCalendar } from './hooks/useCalendar';
import { useShifts } from './hooks/useShifts';

export default function App() {
  const { preview } = useTelegram();
  const calendar = useCalendar();
  const data = useShifts(calendar.month, preview);

  const [editor, setEditor] = useState<Editor | null>(null);

  const selectedShifts = useMemo(
    () => data.shifts
      .filter(
        (shift) =>
          dayInUfa(shift.start_time) === calendar.selectedDay,
      )
      .sort(
        (a, b) => a.start_time.localeCompare(b.start_time),
      ),
    [data.shifts, calendar.selectedDay],
  );

  const daysWithShifts = useMemo(
    () => new Set(
      data.shifts.map(
        (shift) => dayInUfa(shift.start_time),
      ),
    ),
    [data.shifts],
  );

  async function handleSave(draft: ShiftDraft) {
    if (!editor || data.saving) return;

    const success = await data.save(editor, draft);

    if (!success) return;

    const targetDay = draft.start_time.slice(0, 10);

    calendar.setMonth(targetDay.slice(0, 7));
    calendar.setSelectedDay(targetDay);

    setEditor(null);
  }

  function handleChangeMonth(delta: number) {
    if (data.saving) return;

    calendar.changeMonth(delta);
    setEditor(null);
  }

  return (
    <div className="app-shell">
      <AppHeader firstName={data.user?.first_name} />

      {preview && <DemoNotice />}

      <ErrorMessage
        message={data.error}
        onClose={() => data.setError('')}
      />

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
          if (!data.saving) calendar.setSelectedDay(day);
        }}
        onChangeMonth={handleChangeMonth}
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
        onAdd={() => {
          if (!data.saving) {
            setEditor({
              shift: null,
              day: calendar.selectedDay,
            });
          }
        }}
        onEdit={(shift) => {
          if (!data.saving) {
            setEditor({
              shift,
              day: calendar.selectedDay,
            });
          }
        }}
        onDelete={(shift) => void data.remove(shift)}
      />

      <Footer />

      {editor && (
        <ShiftEditor
          key={`${editor.shift?.id ?? 'new'}-${editor.day}`}
          editor={editor}
          busy={data.saving}
          onClose={() => setEditor(null)}
          onSave={handleSave}
        />
      )}
    </div>
  );
}