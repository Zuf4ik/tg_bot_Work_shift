export interface CurrentUser {
  id: number;
  first_name: string;
  username: string;
  hourly_rate: number;
}

export interface Shift {
  id: number;
  start_time: string;
  end_time: string;
  break_minutes: number;
  hourly_rate: number;
  hours: number;
  salary: number;
}

export interface Summary {
  month: string;
  worked_hours: number;
  planned_hours: number;
  salary: number;
  planned_salary: number;
  norm_hours: number | null;
  bonus: number;
}

export interface ShiftDraft {
  start_time: string;
  end_time: string;
  break_minutes: number;
}

interface TelegramWebApp {
  initData: string;
  ready: () => void;
  expand: () => void;
  colorScheme?: 'dark' | 'light';
}

declare global {
  interface Window { Telegram?: { WebApp?: TelegramWebApp } }
}

export const telegram = window.Telegram?.WebApp;
export const hasTelegramSession = Boolean(telegram?.initData);

async function request<T>(path: string, method = 'GET', body?: unknown): Promise<T> {
  if (!telegram?.initData) throw new Error('Открой Mini App через Telegram');
  const res = await fetch('/api/miniapp' + path, {
    method,
    headers: {
      'X-Telegram-Init-Data': telegram.initData,
      ...(body === undefined ? {} : { 'Content-Type': 'application/json' }),
    },
    body: body === undefined ? undefined : JSON.stringify(body),
    cache: 'no-store',
  });
  if (!res.ok) {
    if (res.status === 401) throw new Error('Сессия Telegram истекла. Закрой и открой приложение заново.');
    const message = (await res.text()).trim();
    throw new Error(message || `Ошибка сервера (${res.status})`);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export const client = {
  me: () => request<CurrentUser>('/me'),
  shifts: () => request<Shift[]>('/shifts'),
  summary: (month: string) => request<Summary>(`/summary?month=${encodeURIComponent(month)}`),
  add: (draft: ShiftDraft) => request<Shift>('/shifts', 'POST', draft),
  edit: (id: number, draft: ShiftDraft) => request<Shift>(`/shifts/${id}`, 'PUT', draft),
  remove: (id: number) => request<void>(`/shifts/${id}`, 'DELETE'),
};
