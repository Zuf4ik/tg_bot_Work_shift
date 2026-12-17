import { useCallback, useState } from 'react';

import type { Shift, ShiftDraft } from './api';
import type { Editor } from './components/ShiftEditor';
import type { Page } from './components/navigation/BottomNavigation';

import { dayInUfa, timeInUfa } from './date';

import { AppHeader } from './components/AppHeader';
import { Footer } from './components/Footer';
import { DemoNotice } from './components/DemoNotice';
import { ShiftEditor } from './components/ShiftEditor';

import { ErrorModal } from './components/common/ErrorModal';
import { ConfirmModal } from './components/common/ConfirmModal';
import { Toast } from './components/common/Toast';

import { BottomNavigation } from './components/navigation/BottomNavigation';

import { CalendarPage } from './pages/CalendarPage';
import { StatisticsPage } from './pages/StatisticsPage';
import { SettingsPage } from './pages/SettingsPage';

import { useTelegram } from './hooks/useTelegram';
import { useCalendar } from './hooks/useCalendar';
import { useShifts } from './hooks/useShifts';


export default function App() {
  const { preview, canAccess } = useTelegram();

  if (!canAccess) {
    return (
      <div className="app-shell">
        <main
          style={{
            padding: '32px 20px',
            textAlign: 'center',
          }}
        >
          <h1>WorkShift</h1>

          <h2>Требуется авторизация</h2>

          <p>
            Откройте WorkShift через Telegram,
            чтобы получить доступ к своим сменам
            и статистике заработка.
          </p>

          <p>
            <a href="https://t.me/Zuf4ik_bot">
              Открыть Telegram-бота
            </a>
          </p>

          <p>
            <a href="/?demo=1">
              Посмотреть демоверсию
            </a>
          </p>

          <p>
            В демоверсии используются
            исключительно вымышленные данные.
          </p>
        </main>

        <Footer />
      </div>
    );
  }

  return <AppContent preview={preview} />;
}

function AppContent({
  preview,
}: {
  preview: boolean;
}) {
  const calendar = useCalendar();
  const data = useShifts(calendar.month, preview);


  const [page, setPage] = useState<Page>('calendar');
  const [editor, setEditor] = useState<Editor | null>(null);

  const [deleteTarget, setDeleteTarget] =
    useState<Shift | null>(null);

  const [toast, setToast] = useState('');
  const [editorError, setEditorError] = useState('');

  const closeToast = useCallback(() => {
    setToast('');
  }, []);

  async function handleSave(draft: ShiftDraft) {
    if (!editor || data.saving) return;

    setToast('');

    const editing = editor.shift !== null;

    const success = await data.save(editor, draft);

    if (!success) return;

    const targetDay = draft.start_time.slice(0, 10);

    calendar.setMonth(targetDay.slice(0, 7));
    calendar.setSelectedDay(targetDay);

    setEditor(null);

    setToast(
      editing
        ? 'Смена успешно изменена'
        : 'Смена успешно добавлена',
    );
  }

  async function handleDelete() {
    if (!deleteTarget || data.saving) return;

    setToast('');

    const success = await data.remove(deleteTarget);

    setDeleteTarget(null);

    if (success) {
      setToast('Смена успешно удалена');
    }
  }

  async function handleUpdateRate(
    rate: number,
  ): Promise<boolean> {
    setToast('');

    const success = await data.updateRate(rate);

    if (success) {
      setToast('Часовая ставка сохранена');
    }

    return success;
  }

  function handleChangeMonth(delta: number) {
    if (data.saving) return;

    calendar.changeMonth(delta);
    setEditor(null);
  }

  function handleChangePage(nextPage: Page) {
    if (data.saving || editor || deleteTarget) return;

    setPage(nextPage);
  }

  return (
    <div className="app-shell">
      <AppHeader firstName={data.user?.first_name} />

      {preview && <DemoNotice />}

      <main>
        {page === 'calendar' && (
          <CalendarPage
            calendar={calendar}
            data={data}
            preview={preview}
            onEdit={setEditor}
            onChangeMonth={handleChangeMonth}
            onDelete={setDeleteTarget}
          />
        )}

        {page === 'statistics' && (
          <StatisticsPage
            month={calendar.month}
            summary={data.summary}
            loading={data.loading}
            onChangeMonth={handleChangeMonth}
          />
        )}

        {page === 'settings' && (
          <SettingsPage
            user={data.user}
            preview={preview}
            saving={data.saving}
            onUpdateRate={handleUpdateRate}
          />
        )}
      </main>

      <Footer />

      <BottomNavigation
        page={page}
        disabled={
          data.saving ||
          editor !== null ||
          deleteTarget !== null
        }
        onChange={handleChangePage}
      />

      {editor && (
        <ShiftEditor
          key={`${editor.shift?.id ?? 'new'}-${editor.day}`}
          editor={editor}
          busy={data.saving}
          onClose={() => {
            if (!data.saving) {
              setEditor(null);
            }
          }}
          onSave={handleSave}
          onError={setEditorError}
        />
      )}

      {deleteTarget && !data.error && (
        <ConfirmModal
          title="Удалить смену?"
          message={
            `Смена за ${dayInUfa(deleteTarget.start_time)}\n` +
            `${timeInUfa(deleteTarget.start_time)} — ` +
            `${timeInUfa(deleteTarget.end_time)}\n\n` +
            'Это действие нельзя отменить.'
          }
          confirmText="Удалить"
          busy={data.saving}
          onConfirm={() => void handleDelete()}
          onClose={() => setDeleteTarget(null)}
        />
      )}

      <ErrorModal
        message={editorError || data.error}
        onClose={() => {
          setEditorError('');
          data.setError('');
        }}
      />

      <Toast
        message={toast}
        onClose={closeToast}
      />
    </div>
  );
}