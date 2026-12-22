export const DEFAULT_TIMEZONE = 'Asia/Yekaterinburg';

export function dayInTimezone(
  iso: string,
  timezone = DEFAULT_TIMEZONE,
) {
  return new Intl.DateTimeFormat('sv-SE', {
    timeZone: timezone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(new Date(iso));
}

export function timeInTimezone(
  iso: string,
  timezone = DEFAULT_TIMEZONE,
) {
  return new Intl.DateTimeFormat('ru-RU', {
    timeZone: timezone,
    hour: '2-digit',
    minute: '2-digit',
    hourCycle: 'h23',
  }).format(new Date(iso));
}

export const currentDay = (
  timezone = DEFAULT_TIMEZONE,
) => dayInTimezone(new Date().toISOString(), timezone);

export const currentMonth = (
  timezone = DEFAULT_TIMEZONE,
) => currentDay(timezone).slice(0, 7);

// Временно сохраняем совместимость со старым кодом.
export const dayInUfa = (iso: string) =>
  dayInTimezone(iso);

export const timeInUfa = (iso: string) =>
  timeInTimezone(iso);
export const monthLabel = (month: string) => {
  const [year, num] = month.split('-').map(Number);
  return new Intl.DateTimeFormat('ru-RU', { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(Date.UTC(year, num - 1, 1)));
};
export const moveMonth = (month: string, delta: number) => {
  const [year, num] = month.split('-').map(Number);
  return new Date(Date.UTC(year, num - 1 + delta, 1)).toISOString().slice(0, 7);
};
export const moveDay = (day: string, delta: number) => {
  const [year, month, date] = day.split('-').map(Number);
  return new Date(Date.UTC(year, month - 1, date + delta)).toISOString().slice(0, 10);
};
export const monthCells = (month: string): Array<string | null> => {
  const [year, num] = month.split('-').map(Number);
  const first = new Date(Date.UTC(year, num - 1, 1));
  const offset = (first.getUTCDay() + 6) % 7;
  const daysCount = new Date(Date.UTC(year, num, 0)).getUTCDate();
  return [...Array<null>(offset).fill(null), ...Array.from({ length: daysCount }, (_, i) => `${month}-${String(i + 1).padStart(2, '0')}`)];
};
export const money = (value: number) => new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 }).format(value) + ' ₽';
export const hours = (value: number) => new Intl.NumberFormat('ru-RU', { maximumFractionDigits: 2 }).format(value) + ' ч';

export function localDateTimeToIso(
  value: string,
  timezone: string,
): string {
  const naive = Date.parse(`${value}Z`);

  if (
    !Number.isFinite(naive) ||
    new Date(naive).toISOString().slice(0, 19) !== value
  ) {
    throw new Error('Некорректная дата');
  }

  const formatter = new Intl.DateTimeFormat('en-GB', {
    timeZone: timezone,
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hourCycle: 'h23',
  });

  function localValue(timestamp: number) {
    const parts = formatter.formatToParts(
      new Date(timestamp),
    );

    const get = (type: string) =>
      parts.find((part) => part.type === type)?.value;

    return `${get('year')}-${get('month')}-${get('day')}` +
      `T${get('hour')}:${get('minute')}:${get('second')}`;
  }

  const candidates = new Set<number>();

  for (const delta of [-36, 0, 36]) {
    const sample = naive + delta * 3_600_000;

    const offset =
      Date.parse(`${localValue(sample)}Z`) - sample;

    const candidate = naive - offset;

    if (localValue(candidate) === value) {
      candidates.add(candidate);
    }
  }

  if (candidates.size !== 1) {
    throw new Error(
      candidates.size
        ? 'Неоднозначное местное время'
        : 'Несуществующее местное время',
    );
  }

  const [instant] = candidates;

  return new Date(instant).toISOString();
}
