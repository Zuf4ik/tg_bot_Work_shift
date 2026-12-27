import { useState } from 'react';
import { readTemplates, validate, writeTemplates } from './templates';
import type { Preset } from './templates';
import './templates.css';

type Props = {
  owner:number;
  busy:boolean;
  start:string;
  end:string;
  pause:string;
  apply:(p:Preset)=>void;
};

function load(owner:number) {
  try { return readTemplates(owner); }
  catch { return null; }
}

export function ShiftTemplates({owner,busy,start,end,pause,apply}:Props) {
  const [rows,setRows]=useState(()=>load(owner));
  const [name,setName]=useState('');
  const [editing,edit]=useState<number|null>(null);
  const [removing,remove]=useState<number|null>(null);
  const [status,tell]=useState('');
  const [error,warn]=useState('');

  if (!rows) return <p className="hint">Шаблоны недоступны. Смену можно заполнить вручную.</p>;
  const items=rows;
  function reset() {
    edit(null);
    remove(null);
    setName('');
    tell('');
    warn('');
  }
  function save(next:Preset[],message:string) {
    try {
      writeTemplates(owner,items,next);
      setRows(next);
      reset();
      tell(message);
    } catch(e) {
      warn(e instanceof Error && e.name==='Error' ? e.message : 'Не удалось сохранить шаблоны на устройстве.');
    }
  }
  function submit() {
    const item={start,end,name:name.trim(),minutes:pause.trim()?Number(pause):NaN};
    const issue=validate(item);
    if(issue) {warn(issue);return}
    const next=items.slice();
    next[editing??items.length]=item;
    save(next,'Шаблон сохранён. Смена пока не сохранена.');
  }
  return <section className="tpl" aria-label="Шаблоны смен">
    {items.length>0 && <div className="tpl-list">
      {items.map(p=><button type="button" disabled={busy} key={p.name} onClick={()=>{
        reset();apply(p);tell('Применён шаблон «'+p.name+'». Проверь дату и сохрани смену.');
      }}>
        <strong>{p.name}</strong>
        <span>{p.start} – {p.end}{p.end<=p.start?' (+1)':''} · {p.minutes} мин</span>
      </button>)}
    </div>}
    <details onToggle={e=>{if(!e.currentTarget.open)reset()}}>
      <summary>{items.length?'Управление шаблонами':'＋ Создать шаблон смены'}</summary>
      <p className="hint">Используются начало, окончание и перерыв из полей ниже. {owner===0?'В демо шаблоны действуют до перезагрузки.':'Шаблоны хранятся только на этом устройстве.'}</p>
      {items.map((p,i)=><div className="tpl-line" key={p.name}>
        <span>{p.name}</span>
        {removing===i ? <>
          <button type="button" disabled={busy} onClick={()=>save(items.filter((_,k)=>k!==i),'Шаблон удалён. Смены сохранены без изменений.')}>Подтвердить удаление</button>
          <button type="button" onClick={reset}>Отмена</button>
        </> : <>
          <button type="button" disabled={busy} onClick={()=>{reset();edit(i);setName(p.name);apply(p)}}>Изменить</button>
          <button type="button" disabled={busy} onClick={()=>{reset();remove(i)}}>Удалить</button>
        </>}
      </div>)}
      {removing===null && <>
        <label>{editing===null?'Новый шаблон':'Изменение шаблона'}
          <input value={name} placeholder="Например, вечерняя" maxLength={40} disabled={busy}
            onChange={e=>{setName(e.target.value);warn('');tell('')}} />
        </label>
        <div className="tpl-line">
          <button type="button" disabled={busy} onClick={submit}>
            {editing===null?'Сохранить как шаблон':'Обновить шаблон'} · {start} – {end} · {pause} мин
          </button>
          {editing!==null && <button type="button" onClick={reset}>Отмена</button>}
        </div>
      </>}
    </details>
    {error && <p role="alert" className="form-error">{error}</p>}
    {status && <p role="status">{status}</p>}
  </section>;
}
