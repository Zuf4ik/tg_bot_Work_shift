import { telegram } from '../telegram/webApp';

const REQUEST_TIMEOUT = 30_000;

function getErrorMessage(
  status: number,
  message: string,
): string {
  switch (status) {
    case 400:
      if(message==='future payment')return 'Проверь дату выплаты и часовой пояс профиля.';
      if(message==='invalid schedule')return 'Проверь даты, длительность смен и переходы на летнее или зимнее время.';
      return 'Проверь правильность введённых данных.';

    case 401:
      return 'Сессия Telegram истекла. Закрой и открой приложение заново.';

    case 403:
      return 'У тебя нет доступа к этому действию.';

    case 404:
      return 'Запись не найдена. Обнови данные и попробуй снова.';

    case 409:
      if(message==='finance conflict')return 'Выплаты или цель изменились на другом устройстве.';
      if(message==='schedule changed')return 'График, ставка, шаблоны или доплаты изменились. Обнови список и проверь данные. Изменённую серию отменить нельзя.';
      if (message.toLowerCase().includes('пересека')) {
        return 'Эта смена пересекается с уже сохранённой сменой.';
      }

      if (message.toLowerCase().includes('hourly rate')) {
        return 'Сначала установи часовую ставку в настройках.';
      }

      return 'Конфликт данных. Проверь введённые значения.';

    case 413:
      return 'Превышен допустимый размер запроса.';

    case 429:
      return 'Слишком много запросов. Подожди немного и попробуй снова.';

    default:
      if (status >= 500) {
        return 'Ошибка сервера. Попробуй немного позже.';
      }

      return `Не удалось выполнить запрос (${status}).`;
  }
}

export async function request<T>(
  path: string,
  method = 'GET',
  body?: unknown,
  signal?: AbortSignal,
): Promise<T> {
  if (!telegram?.initData) {
    throw new Error('Открой Mini App через Telegram.');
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
      const message = (await res.text()).trim();

      throw new Error(
        res.status===409 && message==='template conflict'
          ? 'Список изменился или работа отключена. Обнови шаблоны и проверь выбранные работы.'
          : res.status===409 && message==='extra unavailable'
            ? 'Работа отключена. Смена не сохранена. Проверь шаблон.'
            : getErrorMessage(res.status, message),
      );
    }

    if (res.status === 204) {
      return undefined as T;
    }

    return await res.json() as T;
  } catch (error) {
    if (signal?.aborted) {
      throw error;
    }

    if (controller.signal.aborted) {
      throw new Error(
        'Сервер не ответил вовремя. Обнови данные перед повторной попыткой.',
      );
    }

    if (error instanceof TypeError) {
      throw new Error(
        'Не удалось связаться с сервером. Проверь подключение к интернету и обнови данные.',
      );
    }

    if (error instanceof SyntaxError) {
      throw new Error(
        'Сервер вернул некорректный ответ. Обнови данные.',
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
