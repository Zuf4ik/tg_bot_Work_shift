import type { Shift } from '../api';

export const kinds = {
  fixed_amount: 'Фиксированная сумма',
  paid_minutes: 'Оплата за время',
  unit_price: 'Цена за единицу',
  base_percent: 'Процент от базовой оплаты',
};
export type Kind = keyof typeof kinds;
export type Terms = {
  name: string; kind: Kind; amount_kopecks: number; minutes: number;
  rate_kopecks: number; quantity_milli: number; unit: string; percent_bp: number; note: string;
};
export type Entry = Terms & {
  id: string; template_id: string; active: boolean; pay_kopecks: number;
};
export type Fields = {
  name: string; kind: Kind; amount: string; minutes: string; rate: string;
  quantity: string; unit: string; percent: string; note: string;
};

export function fields(x?: Terms): Fields {
  const part = (n: number | undefined, scale: number) => n ? String(n / scale).replace('.', ',') : '';
  return {
    name: x?.name ?? '', kind: x?.kind ?? 'fixed_amount', amount: part(x?.amount_kopecks, 100),
    minutes: part(x?.minutes, 1), rate: part(x?.rate_kopecks, 100),
    quantity: part(x?.quantity_milli, 1000), unit: x?.unit ?? '',
    percent: part(x?.percent_bp, 100), note: x?.note ?? '',
  };
}

function scaled(s: string, digits: number, max: number, label: string, optional = false) {
  const text = s.trim().replace(',', '.');
  if (optional && !text) return 0;
  const [whole, fraction = ''] = text.split('.');
  const n = Number(whole + fraction.padEnd(digits, '0'));
  if (!/^\d+(?:\.\d+)?$/.test(text) || fraction.length > digits ||
      !Number.isSafeInteger(n) || n <= 0 || n > max * 10 ** digits) {
    throw new Error(label + ' — больше нуля, до ' + max + (digits ? ', знаков после запятой до ' + digits : ', целое число'));
  }
  return n;
}

export function terms(f: Fields): Terms {
  const name = f.name.trim();
  if (!name || [...name].length > 80) throw new Error('Введи название длиной до 80 символов');
  const byTime = f.kind === 'paid_minutes';
  const unit = f.kind === 'unit_price';
  return {
    name, kind: f.kind,
    amount_kopecks: unit || f.kind === 'fixed_amount' ? scaled(f.amount, 2, 100000, 'Сумма') : 0,
    minutes: scaled(f.minutes, 0, 1440, 'Минуты', !byTime),
    rate_kopecks: byTime ? scaled(f.rate, 2, 10000, 'Ставка', true) : 0,
    quantity_milli: unit ? scaled(f.quantity, 3, 10000, 'Количество') : 0,
    unit: unit ? f.unit.trim() : '',
    percent_bp: f.kind === 'base_percent' ? scaled(f.percent, 2, 1000, 'Процент') : 0,
    note: f.note.trim(),
  };
}

export function estimate(x: Terms, s: Shift) {
  if (x.kind === 'fixed_amount') return x.amount_kopecks;
  if (x.kind === 'unit_price') return Math.round(x.amount_kopecks * x.quantity_milli / 1000);
  if (x.kind === 'paid_minutes') return Math.round((x.rate_kopecks || 100 * s.hourly_rate) * x.minutes / 60);
  return Math.round(s.hours * s.hourly_rate * x.percent_bp / 100);
}

export function describe(x: Terms) {
  const rub = (v: number) => (v / 100).toLocaleString('ru-RU') + ' ₽';
  switch (x.kind) {
    case 'paid_minutes': return x.minutes + ' мин × ' + (x.rate_kopecks ? rub(x.rate_kopecks) + '/ч' : 'ставка смены');
    case 'fixed_amount': return rub(x.amount_kopecks);
    case 'unit_price': return (x.quantity_milli / 1000).toLocaleString('ru-RU') + ' ' + x.unit + ' × ' + rub(x.amount_kopecks);
    case 'base_percent': return (x.percent_bp / 100).toLocaleString('ru-RU') + '% от базовой оплаты';
  }
}
