import {useEffect,useState} from 'react';
import {request} from '../api/client';
import {list} from '../extras/client';
import type {Entry} from '../extras/terms';
import {Icon} from '../overview/Icon';
import {tones,icons,preset,legacy,candidates,verify,demoTemplates} from './templates';
import type {Template,Snapshot} from './templates';
import './templates.css';

type Props={
  owner:number;busy:boolean;start:string;end:string;pause:string;
  existing:boolean;selected:string[];clear:()=>void;apply:(item:Template)=>void;
};
const path='/shift-templates';
const message=(e:unknown)=>e instanceof Error?e.message:'Не удалось загрузить шаблоны.';
export function TemplateSettings({owner}:{owner:number}) {
  return <section className="ws-box"><h2>Шаблоны смен</h2><Library owner={owner}/></section>;
}
export function ShiftTemplates(props:Props) {
  return <Library owner={props.owner} editor={props}/>;
}
function Library({owner,editor}:{owner:number;editor?:Props}) {
  const [book,setBook]=useState<Snapshot|null>(null);
  const [jobs,setJobs]=useState<Entry[]>([]);
  const [counter,refresh]=useState(0);
  const [error,warn]=useState('');
  const [note,tell]=useState('');
  const [loading,wait]=useState(true);
  const [saving,lock]=useState(false);
  const [draft,set]=useState<Template|null>(null);
  const [index,choose]=useState(-1);
  const [deleting,remove]=useState(-1);
  const [confirm,ask]=useState(false);
  const [local]=useState(()=>{try{return legacy(owner)}catch{return null}});
  const busy=loading||saving||!!editor?.busy;
  useEffect(()=>{
    const c=new AbortController();
    wait(true);warn('');
    Promise.all([owner===0?Promise.resolve(demoTemplates()):request<Snapshot>(path,'GET',undefined,c.signal),
      list(owner===0,c.signal)]).then(([b,j])=>{
        if(!c.signal.aborted){setBook(b);setJobs(j.filter(x=>x.active))}
      }).catch(e=>{if(!c.signal.aborted)warn(message(e))})
      .finally(()=>{if(!c.signal.aborted)wait(false)});
    return ()=>c.abort();
  },[owner,counter]);
  const rows=book?.items??[];
  const imports=candidates(rows,local??[]);
  const unavailable=(id:string)=>!jobs.some(x=>x.id===id);
  function reset(){
    choose(-1);set(null);remove(-1);ask(false);warn('');tell('');
  }
  async function save(items:Template[]){
    if(busy||!book)return;
    warn('');tell('');lock(true);
    try{
      verify(items);
      const body={items,revision:book.revision};
      const next=owner===0?demoTemplates(body):await request<Snapshot>(path,'PUT',body);
      setBook(next);reset();tell('Список обновлён. Сохранённые смены не изменились.');
    }catch(e){warn(message(e))}finally{lock(false)}
  }
  function start(i:number){
    reset();choose(i);
    set(rows[i]??preset({name:'',start:editor?.start??'09:00',end:editor?.end??'18:00',
      minutes:Number(editor?.pause||0)}));
  }
  function change(p:Partial<Template>){if(draft)set({...draft,...p})}
  return <section className="tpl" aria-label="Мои шаблоны">
    {loading && <p className="hint">Загрузка шаблонов…</p>}
    {editor && rows.length>0 && <div className="tpl-list">
      {rows.map(p=><button type="button" key={p.name} data-tone={p.color} disabled={busy}
        onClick={()=>{
          if(!editor.existing&&p.extras.some(unavailable)){warn('Работа отключена. Измени шаблон в настройках.');return}
          editor.apply(p);warn('');tell(editor.existing?'Время и перерыв подставлены. Доплаты этой смены не изменятся.':'Проверь дату и сохрани смену.');
        }}>
        <strong><Icon name={p.icon} size={17}/>{p.name}</strong>
        <span>{p.start} – {p.end}{p.end<=p.start?' (+1)':''} · {p.minutes} мин</span>
      </button>)}
    </div>}
    {editor && editor.selected.length>0 && <div className="tpl-line">
      <span>Добавятся работы — {editor.selected.map(id=>jobs.find(j=>j.id===id)?.name??'недоступна').join(', ')}</span>
      <button type="button" disabled={busy} onClick={editor.clear}>Убрать работы</button>
    </div>}
    {book && <details open={editor?undefined:true}>
      <summary>{editor?(rows.length?'Управление шаблонами':'＋ Создать шаблон смены'):'Мои шаблоны · '+rows.length}</summary>
      <p className="hint">{owner?'Синхронизация при открытии. Работы применяются по условиям на момент создания смены.':'Демо действует до перезагрузки.'}</p>
      {!local && <p className="hint">Старые шаблоны устройства недоступны.</p>}
      {imports.length>0 && <div className="tpl-line"><span>На устройстве — {imports.map(x=>x.name).join(', ')}. Совпадающие имена пропускаются. Копии останутся на устройстве.</span>
        {confirm?<><button type="button" disabled={busy} onClick={()=>void save([...rows,...imports])}>Подтвердить перенос</button>
          <button type="button" disabled={busy} onClick={reset}>Отмена</button></>:
          <button type="button" disabled={busy||!!draft} onClick={()=>ask(true)}>Импортировать ({imports.length})</button>}</div>}
      {!draft && !confirm && <>
        {rows.some(p=>p.extras.some(unavailable)) && <button type="button" disabled={busy} onClick={()=>{
          if(window.confirm('Убрать отключённые работы из всех шаблонов? Сохранённые смены не изменятся.'))
            void save(rows.map(p=>({...p,extras:p.extras.filter(id=>!unavailable(id))})));
        }}>Убрать отключённые работы из шаблонов</button>}
        {rows.map((p,i)=><div className="tpl-line" key={p.name} data-tone={p.color}>
          <span><strong><Icon name={p.icon} size={17}/>{p.name}</strong>{p.start} – {p.end} · {p.minutes} мин
          {p.extras.some(unavailable)&&' · Проверь доплаты'}</span>
          {deleting===i?<><button type="button" disabled={busy} onClick={()=>void save(rows.filter((_,k)=>i!==k))}>Удалить шаблон?</button>
          <button type="button" disabled={busy} onClick={reset}>Отмена</button></>:<>
          <button type="button" disabled={busy} onClick={()=>start(i)}>Изменить</button>
          <button type="button" disabled={busy} onClick={()=>remove(i)}>Удалить</button></>}
        </div>)}
        <button type="button" disabled={busy} onClick={()=>start(-1)}>{editor?'Создать из полей смены':'＋ Новый шаблон'}</button>
      </>}
      {draft && <fieldset className="tpl-edit" disabled={busy} data-tone={draft.color}>
        <strong><Icon name={draft.icon}/>{draft.name||'Мой шаблон'}</strong>
        <label>Название<input maxLength={40} value={draft.name} onChange={e=>change({name:e.target.value})}/></label>
        <div className="form-two">
          <label>Начало<input type="time" value={draft.start} onChange={e=>change({start:e.target.value})}/></label>
          <label>Окончание<input type="time" value={draft.end} onChange={e=>change({end:e.target.value})}/></label>
        </div>
        {draft.end && draft.end<=draft.start && <small>Окончание на следующий день</small>}
        <label>Перерыв, мин<input type="number" min={0} max={360} value={Number.isNaN(draft.minutes)?'':draft.minutes}
          onChange={e=>change({minutes:e.target.valueAsNumber})}/></label>
        <div className="form-two">
          <label>Цвет<select value={draft.color} onChange={e=>change({color:e.target.value as Template['color']})}>
            {Object.entries(tones).map(([v,n])=><option key={v} value={v}>{n}</option>)}</select></label>
          <label>Значок<select value={draft.icon} onChange={e=>change({icon:e.target.value as Template['icon']})}>
            {Object.entries(icons).map(([v,n])=><option key={v} value={v}>{n}</option>)}</select></label>
        </div>
        <b>Дополнительные работы</b>
        {jobs.map(j=><label key={j.id} className="tpl-job"><input type="checkbox" checked={draft.extras.includes(j.id)}
          onChange={e=>change({extras:e.target.checked?[...draft.extras,j.id]:draft.extras.filter(id=>id!==j.id)})}/>{j.name}</label>)}
        {draft.extras.some(unavailable)&&<button type="button" onClick={()=>change({extras:draft.extras.filter(id=>!unavailable(id))})}>Убрать отключённые работы</button>}
        <div className="tpl-line"><button type="button" onClick={()=>{const next=rows.slice();next[index<0?rows.length:index]=draft;void save(next)}}>Сохранить шаблон</button>
          <button type="button" onClick={reset}>Отмена</button></div>
      </fieldset>}
      <button className="tpl-refresh" type="button" disabled={busy||!!draft} onClick={()=>{reset();refresh(n=>n+1)}}>Обновить список и работы</button>
    </details>}
    {saving && <p role="status">Сохранение…</p>}
    {error && <p role="alert" className="form-error">{error}
      <button type="button" disabled={busy} onClick={()=>{reset();refresh(n=>n+1)}}>Перезагрузить без правок</button></p>}
    {note && <p role="status">{note}</p>}
  </section>;
}
