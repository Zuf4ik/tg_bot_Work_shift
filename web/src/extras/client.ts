import type { Shift } from '../api';
import { request } from '../api/client';
import { estimate, fields, terms } from './terms';
import type { Entry, Terms } from './terms';

const entry = (id: string, data: Terms, template = '0'): Entry =>
  ({ ...data, id, template_id: template, active: true, pay_kopecks: 0 });
let next = 4;
const demo = new Map<number, Entry[]>([[0, [
  entry('1', terms({ ...fields(), name: 'Разгрузка', kind: 'paid_minutes', minutes: '120' })),
  entry('2', terms({ ...fields(), name: 'Вынос мусора', kind: 'paid_minutes', minutes: '15' })),
  entry('3', terms({ ...fields(), name: 'Доставка', kind: 'base_percent', percent: '50' })),
]]]);
export function withDemoExtras(shifts: Shift[]): Shift[] {
  return shifts.map(s => {
    const report_extras = (demo.get(s.id) ?? []).map(x => ({
      name: x.name, kind: x.kind, minutes: x.minutes, amount_kopecks: x.amount_kopecks,
      rate_kopecks: x.rate_kopecks, quantity_milli: x.quantity_milli,
      unit: x.unit, percent_bp: x.percent_bp, pay_kopecks: estimate(x, s),
    }));
    const added = report_extras.reduce((sum, x) => sum + x.pay_kopecks, 0);
    return { ...s, report_extras, salary: s.salary + added / 100 };
  });
}

function path(s?: Shift, id?: string) {
  const base = s ? '/shift-extras?shift_id=' + s.id : '/extra-templates';
  return id ? base + (s ? '&' : '?') + 'id=' + encodeURIComponent(id) : base;
}
export async function list(preview: boolean, signal: AbortSignal, s?: Shift) {
  if (!preview) return request<Entry[]>(path(s), 'GET', undefined, signal);
  return (demo.get(s?.id ?? 0) ?? []).map(x => ({ ...x, pay_kopecks: s ? estimate(x, s) : 0 }));
}

type Action = { terms: Terms } | { template_id: string } | { active: boolean } | { remove: true };
export async function change(preview: boolean, s: Shift | undefined, action: Action, id?: string) {
  if (!preview) {
    const method = 'remove' in action ? 'DELETE' : 'active' in action ? 'PATCH' : id ? 'PUT' : 'POST';
    await request(path(s, id), method, method === 'DELETE' ? undefined : action);
    return;
  }
  const key = s?.id ?? 0;
  const rows = demo.get(key) ?? [];
  if ('template_id' in action) {
    const t = demo.get(0)?.find(x => x.active && x.id === action.template_id);
    if (!t || rows.some(x => x.template_id === t.id)) throw new Error('Шаблон уже добавлен или отключён');
    demo.set(key, [...rows, entry(String(next++), t, t.id)]);
  } else if ('remove' in action) {
    demo.set(key, rows.filter(x => x.id !== id));
  } else if ('active' in action) {
    demo.set(key, rows.map(x => x.id === id ? { ...x, active: action.active } : x));
  } else if (id) {
    demo.set(key, rows.map(x => x.id === id ? { ...x, ...action.terms } : x));
  } else {
    demo.set(key, [...rows, entry(String(next++), action.terms)]);
  }
}

export function demoJobs(ids:string[]) {
  return ids.map(id=>{
    const item=demo.get(0)?.find(x=>x.id===id && x.active);
    if(!item) throw Error('Работа отключена. Выбери другой шаблон.');
    return item;
  });
}
export function attachDemoExtras(shiftID:number, ids:string[]) {
  const rows=demoJobs(ids).map(item=>entry(String(next++),item,item.id));
  demo.set(shiftID,rows);
}
export function demoJobStamp(shiftID:number) {
  return JSON.stringify(demo.get(shiftID)??[]);
}
export function forgetDemoJobs(shiftID:number) {
  demo.delete(shiftID);
}
