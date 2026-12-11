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

const REQUEST_TIMEOUT = 30_000;

async function request<T>(
  path: string,
  method = 'GET',
  body?: unknown,
  signal?: AbortSignal,
): Promise<T> {
  if (!telegram?.initData) {
    throw new Error('Открой Mini App через Telegram');
  }

  const controller = new AbortController();

  const abortRequest = () => controller.abort();

  signal?.addEventListener(
    'abort',
    abortRequest,
    { once: true },
  );

  if (signal?.aborted) {
    controller.abort();
  }

  const timeout = window.setTimeout(
    () => controller.abort(),
    REQUEST_TIMEOUT,
  );

  try {
    const res = await fetch('/api/miniapp' + path, {
      method,

      headers: {
        'X-Telegram-Init-Data': telegram.initData,

        ...(body === undefined
          ? {}
          : { 'Content-Type': 'application/json' }),
      },

      body: body === undefined
        ? undefined
        : JSON.stringify(body),

      cache: 'no-store',
      signal: controller.signal,
    });

    if (!res.ok) {
      if (res.status === 401) {
        throw new Error(
          'Сессия Telegram истекла. Закрой и открой приложение заново.',
        );
      }

      const message = (await res.text()).trim();

      throw new Error(
        message || `Ошибка сервера (${res.status})`,
      );
    }

    if (res.status === 204) {
      return undefined as T;
    }

    return await res.json() as T;
  } catch (error) {
    if (controller.signal.aborted && !signal?.aborted) {
      throw new Error(
        'Сервер не ответил вовремя. Обнови данные перед повторной попыткой.',
      );
    }

    throw error;
  } finally {
    window.clearTimeout(timeout);

    signal?.removeEventListener(
      'abort',
      abortRequest,
    );
  }
}

export const client = {
  me: (signal?: AbortSignal) =>
    request<CurrentUser>(
      '/me', 'GET', undefined, signal,
    ),

  shifts: (month: string, signal?: AbortSignal) =>
    request<Shift[]>(
      `/shifts?month=${encodeURIComponent(month)}`,
      'GET',
      undefined,
      signal,
    ),

  summary: (month: string, signal?: AbortSignal) =>
    request<Summary>(
      `/summary?month=${encodeURIComponent(month)}`,
      'GET',
      undefined,
      signal,
    ),

  add: (draft: ShiftDraft) =>
    request<Shift>('/shifts', 'POST', draft),

  edit: (id: number, draft: ShiftDraft) =>
    request<Shift>(`/shifts/${id}`, 'PUT', draft),

  remove: (id: number) =>
    request<void>(`/shifts/${id}`, 'DELETE'),
};