import { useState, useEffect, useRef } from 'react';
import { money, moveMonth, monthLabel } from '../date';
import type { Summary } from '../api';
import { readOverview } from '../overview/summary';

type Props = {
  month: string;
  summary: Summary;
  load: (key:string, signal:AbortSignal) => Promise<Summary>;
};

export function IncomeHistory({month, summary, load}: Props) {
  const [range, setRange] = useState(6);
  const [retry, setRetry] = useState(0);
  const [selected, select] = useState(month);
  const cache = useRef(new Map<string,number>());
  const [values,setValues] = useState<Record<string,number>>({});
  const [failed, fail] = useState(false);
  const [pending, wait] = useState(true);
  useEffect(() => {
    const control = new AbortController();
    const signal = control.signal;
    async function fetchHistory() {
      wait(true);
      fail(false);
      for (let i=1;i<range;i++) {
        const key = moveMonth(month,-i);
        if (key < '2020-01') break;
        if (cache.current.has(key)) continue;
        try {
          const result = readOverview(key, await load(key,signal));
          if (signal.aborted) return;
          if (!result || !Number.isFinite(result.actual)) throw Error();
          cache.current.set(key,result.actual);
          setValues(Object.fromEntries(cache.current));
        } catch {
          if (signal.aborted) return;
          fail(true);
          break;
        }
      }
      wait(false);
    }
    const timer = window.setTimeout(() => void fetchHistory(), 350);
    return () => {window.clearTimeout(timer);control.abort()};
  },[month,range,load,retry]);
  const actual = readOverview(month,summary)?.actual ?? 0;
  const keys = Array.from({length:range},(_,i)=>moveMonth(month,i-range+1)).filter(k=>k>='2020-01');
  const current = keys.includes(selected) ? selected : month;
  const amount = (key:string):number|undefined => key===month ? actual : values[key];
  const max = Math.max(1,...keys.map(k=>amount(k)??0));
  const previous = amount(moveMonth(month,-1));
  const delta = Math.round((actual-(previous??0))*100)/100;
  const chosen = amount(current);
  return <section className="ws-box fin-history">
    <div className="fin-head"><h2>Начисления по месяцам</h2>
      <div className="ws-switch">{[6,12].map(n=>
        <button key={n} aria-pressed={range===n} onClick={()=>setRange(n)}>{n} мес.</button>)}</div>
    </div>
    <p>Фактические начисления за каждый месяц. Текущий месяц может быть неполным.</p>
    {previous!==undefined && <p>К предыдущему месяцу <b>{delta>0?'+':''}{money(delta)}
      {previous>0 && ' ('+(delta/previous).toLocaleString('ru-RU',{style:'percent',maximumFractionDigits:1})+')'}</b></p>}
    <div className="fin-bars">{keys.map(k=>{
      const v=amount(k);
      const label=monthLabel(k)+' · '+(v===undefined?'нет данных':money(v));
      return <button key={k} aria-label={label} title={label} aria-pressed={current===k} onClick={()=>select(k)}>
        <span>{v===undefined?'—':<i style={{height:(v/max*100)+'%'}}/>}</span>
        {k.slice(5)}<small>{k.slice(2,4)}</small>
      </button>;
    })}</div>
    <div className="fin-selection" aria-live="polite">{monthLabel(current)} · {chosen===undefined?'—':money(chosen)}</div>
    {pending && <p role="status">Загружаем историю…</p>}
    {failed && <p>История загружена частично. <button className="link-button" onClick={()=>setRetry(x=>x+1)}>Повторить</button></p>}
  </section>;
}
