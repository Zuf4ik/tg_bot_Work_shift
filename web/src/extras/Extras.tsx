import { useEffect, useRef, useState } from 'react';
import type { Shift } from '../api';
import { money } from '../date';
import { change, list } from './client';
import { kinds, fields, terms, estimate, describe } from './terms';
import type { Kind, Entry, Fields, Terms } from './terms';
import './extras.css';

type Props = { preview: boolean; shift?: Shift; refresh?: () => void };
function message(err: unknown) {
  return err instanceof Error ? err.message : 'Не удалось сохранить работу';
}
function Editor({ value, shift, save, close, busy }: {
  value?: Entry; shift?: Shift; save: (terms: Terms) => void; close: () => void; busy: boolean;
}) {
  const [form, set] = useState<Fields>(() => fields(value));
  const [error, fail] = useState('');
  function input(key: Exclude<keyof Fields, 'kind'>, title: string, size?: number) {
    return <label>{title}
      <input value={form[key]} maxLength={size ?? 15}
        inputMode={size ? 'text' : key === 'minutes' ? 'numeric' : 'decimal'}
        onChange={e => { set({ ...form, [key]: e.target.value }); fail(''); }} />
    </label>;
  }
  let result = '';
  try {
    const x = terms(form);
    result = shift ? 'Доплата ≈ ' + money(estimate(x, shift) / 100) : describe(x);
  } catch { /* Подсказка появляется при отправке. */ }
  const timed = form.kind === 'paid_minutes';
  const units = form.kind === 'unit_price';
  return <form onSubmit={e => {
    e.preventDefault();
    try { save(terms(form)); } catch (err) { fail(message(err)); }
  }}>
    <fieldset disabled={busy}>
      <legend>{value ? 'Изменить' : 'Добавить'} {shift ? 'работу' : 'шаблон'}</legend>
      {input('name', 'Название', 80)}
      <label>Как оплачивается
        <select value={form.kind} onChange={e => {
          set({ ...form, kind: e.target.value as Kind }); fail('');
        }}>
          {Object.entries(kinds).map(([k, v]) => <option key={k} value={k}>{v}</option>)}
        </select>
      </label>
      {(units || form.kind === 'fixed_amount') && input('amount', units ? 'Цена за единицу, ₽' : 'Сумма, ₽')}
      {units && <div className="wx-pair">{input('quantity', 'Количество')}{input('unit', 'Единица, например шт.', 20)}</div>}
      {timed && <>{input('rate', 'Ставка за час, ₽')}<small>Оставь пустым, чтобы взять ставку смены.</small></>}
      {form.kind === 'base_percent' && <>{input('percent', 'Процент, %')}<small>От оплаты часов за вычетом перерыва, без надбавок.</small></>}
      {input('minutes', timed ? 'Оплачиваемое время, мин' : 'Время для учёта, мин · необязательно')}
      <label>Комментарий · необязательно
        <textarea maxLength={500} rows={2} value={form.note} onChange={e => set({ ...form, note: e.target.value })} />
      </label>
      {result && <output>{result}</output>}
      {error && <p role="alert">{error}</p>}
      <div className="wx-actions"><button type="button" onClick={close}>Отмена</button>
        <button className="wx-main" type="submit">{busy ? 'Сохраняем…' : 'Сохранить'}</button>
      </div>
    </fieldset>
  </form>;
}

function Panel({ preview, shift, refresh }: Props) {
  const [rows, update] = useState<Entry[]>([]);
  const [templates, catalog] = useState<Entry[]>([]);
  const [editing, edit] = useState<Entry | 'new' | null>(null);
  const [confirm, ask] = useState('');
  const [pending, wait] = useState(true);
  const [busy, lock] = useState(false);
  const [error, fail] = useState('');
  const [loaded, ready] = useState(false);
  const [revision, retry] = useState(0);
  const sending = useRef(false);

  useEffect(() => {
    const ac = new AbortController();
    wait(true); fail(''); ready(false);
    Promise.all([list(preview, ac.signal, shift), shift ? list(preview, ac.signal) : Promise.resolve([] as Entry[])])
      .then(([items, types]) => {
        if (!ac.signal.aborted) { update(items); catalog(types); ready(true); }
      })
      .catch(e => { if (!ac.signal.aborted) fail(message(e)); })
      .finally(() => { if (!ac.signal.aborted) wait(false); });
    return () => ac.abort();
  }, [preview, shift, revision]);

  async function apply(action: Parameters<typeof change>[2], id?: string) {
    if (sending.current || pending) return;
    sending.current = true; lock(true); fail('');
    try {
      await change(preview, shift, action, id);
      edit(null); ask(''); wait(true); retry(n => n + 1);
      if (shift) refresh?.();
    } catch (err) { fail(message(err)); }
    finally { sending.current = false; lock(false); }
  }
  const options = templates.filter(t => t.active && !rows.some(x => x.template_id === t.id));
  return <div className="wx-body" aria-busy={pending || busy}>
    {pending && <small>Загрузка…</small>}
    {error && <div role="alert">{error} <button type="button" disabled={busy || pending} onClick={() => retry(n => n+1)}>Обновить</button></div>}
    {loaded && !pending && (editing ?
      <Editor value={editing === 'new' ? undefined : editing} busy={busy} shift={shift}
        close={() => { edit(null); fail(''); }} save={x => void apply({ terms: x }, editing === 'new' ? undefined : editing.id)} /> :
      <>
        {rows.map(x => <div className="wx-item" key={x.id}>
          <div className="wx-line"><strong>{x.name}</strong>
            {shift ? <b>+{money(x.pay_kopecks / 100)}</b> : !x.active && <small>Отключён</small>}
          </div>
          <small>{describe(x)}{x.minutes && x.kind !== 'paid_minutes' ? ' · ' + x.minutes + ' мин' : ''}</small>
          {x.note && <small>{x.note}</small>}
          <div className="wx-actions">
            {confirm === x.id ? <>
              <button type="button" disabled={busy} onClick={() => ask('')}>Отмена</button>
              <button type="button" className="wx-danger" disabled={busy} onClick={() => void apply({remove: true}, x.id)}>Удалить из смены</button>
            </> : <>
              <button type="button" disabled={busy} onClick={() => { ask(''); edit(x); }}>Изменить</button>
              {shift ? <button type="button" className="wx-danger" disabled={busy} onClick={() => ask(x.id)}>Удалить</button>
              : <button type="button" disabled={busy} onClick={() => void apply({active: !x.active}, x.id)}>{x.active ? 'Отключить' : 'Включить'}</button>}
            </>}
          </div>
        </div>)}
        {shift && rows.length > 0 && <output>Доплаты за смену · {money(rows.reduce((n,x) => n+x.pay_kopecks,0)/100)}</output>}
        {options.length > 0 && <div className="wx-options">
          {options.map(t => <button key={t.id} type="button" disabled={busy} onClick={() => void apply({template_id:t.id})}>
            + {t.name}<small>{describe(t)}</small></button>)}
        </div>}
        <button type="button" className="wx-main" disabled={busy} onClick={() => {ask(''); edit('new');}}>
          {shift ? 'Добавить разовую работу' : 'Создать шаблон'}
        </button>
        {!shift && <small>Изменения применятся при следующем добавлении работы к смене.</small>}
      </>)}
  </div>;
}

export function Extras({ preview, shift, refresh }: Props) {
  const [open, toggle] = useState(false);
  function clock(iso: string) {
    return new Date(iso).toLocaleTimeString('ru-RU',{timeZone:shift?.timezone, hour:'2-digit',minute:'2-digit'});
  }
  return <section className="wx-extras">
    <button className="wx-trigger" type="button" aria-expanded={open} onClick={() => toggle(!open)}>
      <span>{shift ? 'Доплаты · ' + clock(shift.start_time) + ' – ' + clock(shift.end_time) : 'Дополнительные работы'}</span>
      <span aria-hidden="true">{open ? '−' : '+'}</span>
    </button>
    {open && <Panel preview={preview} shift={shift} refresh={refresh} />}
  </section>;
}
