import * as server from './server';
import {expand} from './plan';
import {useEffect,useState} from 'react';
import {demoTemplates,preset} from '../components/templates';
import {monthCells,moveDay,money,hours} from '../date';
import type {useShifts} from '../hooks/useShifts';
import type {Pattern,Row} from './plan';
import './planner.css';

const modes=['2/2','3/3','5/2','1/3','6/1','Свой цикл','По датам'];
const samples=[
  preset({name:'День',start:'09:00',end:'18:00',minutes:30}),
  preset({name:'Ночь',start:'22:00',end:'07:00',minutes:30}),
];
type Props={preview:boolean;day:string;data:ReturnType<typeof useShifts>};
export function Planner({day,data,preview}:Props){
  const [open,toggle]=useState(false);
  return <section className="ws-plan">
    <button type="button" className="plan-toggle" aria-expanded={open} onClick={()=>toggle(!open)}>
      <span>График смен</span><span>{open?'Свернуть':'＋ Заполнить'}</span>
    </button>
    {open&&(preview?<Builder day={day} data={data} preview/>:<Connected day={day} data={data} preview={false}/>)}
  </section>;
}
function Connected(props:Props){
  const [state,set]=useState<server.Catalog|null>(null);
  const [version,reload]=useState(0);
  const [error,warn]=useState('');
  useEffect(()=>{
    const c=new AbortController();
    server.catalog(c.signal).then(result=>{if(!c.signal.aborted)set(result)})
      .catch(e=>{if(!c.signal.aborted)warn(e instanceof Error?e.message:String(e))});
    return ()=>c.abort();
  },[version]);
  return <>
    {error?<p role="alert">{error}</p>:state?<Builder {...props} connected={state}/>:<p>Загрузка графика…</p>}
    {(error||state)&&<button onClick={()=>{set(null);warn('');reload(v=>v+1)}}>Обновить шаблоны и серию</button>}
  </>;
}
type Review={
 pattern:Pattern;rows:Row[];input?:server.Selection;result?:server.Projection;
};
function Builder({day,data,preview,connected}:Props&{connected?:server.Catalog}){
  const stored=connected?.templates.items??demoTemplates().items;
  const [busy,lock]=useState(false);
  const [last,remember]=useState(connected?.last);
  const count=preview?data.lastBatch:(last?.count??0);
  const canPlan=preview||stored.length>0;
  const items=stored.length?stored:samples;
  const [mode,pick]=useState(modes[0]);
  const [start,from]=useState(day);
  const [end,to]=useState(moveDay(day.slice(0,7)+'-01',monthCells(day.slice(0,7)).filter(Boolean).length-1));
  const [main,select]=useState(0);
  const [cycle,setCycle]=useState([0,items.length>1?1:0,-1,-1]);
  const [dates,mark]=useState<string[]>([]);
  const [review,show]=useState<Review|null>(null);
  const [info,say]=useState('');
  const [undo,ask]=useState(false);
  const custom=mode==='Свой цикл', manual=mode==='По датам';
  const options=items.map((p,i)=><option value={i} key={p.name}>{p.name} · {p.start}–{p.end}</option>);
  async function inspect(){
    lock(true);ask(false);
    try{
      const [work,rest]=mode.split('/').map(Number);
      const pattern:Pattern={start,end,cycle:custom?cycle.map(n=>items[n]??null):
        manual?[items[main]]:Array.from({length:work+rest},(_,i)=>i<work?items[main]:null),
        dates:manual?dates:undefined};
      if(connected){
        const input=server.selection(pattern,connected.templates.revision);
        const result=await server.calculate(input);
        show({pattern,rows:[],input,result});
      }else if(preview)show({pattern,rows:data.plan(pattern)});
      say('');
    }catch(e){say(String(e instanceof Error?e.message:e))}
    finally{lock(false)}
  }
  async function commit(){
    if(!review||busy)return;
    lock(true);ask(false);
    try{
      if(preview)data.commitPlan(review.pattern,review.rows);
      else if(review.input&&review.result){
        const saved=await server.create(review.input,review.result.review);
        remember(saved.batch);
        data.refresh();
      }else throw Error('Повтори предпросмотр.');
      say('Добавлено смен — '+valid.length);
    }catch(e){say(e instanceof Error?e.message:String(e));if(!preview)data.refresh()}
    finally{show(null);lock(false)}
  }
  async function removeSeries(){
    if(!undo){ask(true);return}
    lock(true);
    try{
      if(preview){
        if(!data.undoPlan())throw Error('Серия менялась. Удаление отменено.');
      }else if(last?.ticket){
        await server.cancelBatch(last.ticket);
        remember(undefined);data.refresh();
      }else throw Error('Обнови список серий.');
      say('Серия удалена.');
    }catch(e){say(e instanceof Error?e.message:String(e));if(!preview)data.refresh()}
    finally{show(null);ask(false);lock(false)}
  }
  const choices=review?.result?expand(review.pattern):[];
  const rows=review?.result?review.result.rows.map((r,i)=>({...r,item:choices[i].item})):
    (review?.rows??[]).map(r=>({...r,hours:r.shift.hours}));
  const valid=rows.filter(x=>!x.blocked);
  return <fieldset className="plan-fields" disabled={busy} onChange={()=>{show(null);say('');ask(false)}}>
    {busy&&<p role="status">Обработка графика…</p>}
    {!canPlan&&<p>Сначала создай шаблон в разделе «Настройки → Шаблоны смен».</p>}
    {canPlan&&<>
    <p>{preview?'Демо · до':'До'} 93 дней. Первый день периода начинает цикл.</p>
    {!stored.length&&<p>Показаны примеры. Свои шаблоны можно добавить в настройках.</p>}
    <div className="plan-pair"><label>С<input type="date" min="2020-01-01" max="2036-12-31" value={start} onChange={e=>{from(e.target.value);mark([])}}/></label>
      <label>По включительно<input type="date" min={start} max="2036-12-31" value={end} onChange={e=>{to(e.target.value);mark([])}}/></label></div>
    <label>Повторение<select value={mode} onChange={e=>pick(e.target.value)}>{modes.map(m=><option key={m}>{m}</option>)}</select></label>
    {custom?<><div className="plan-cycle">{cycle.map((n,i)=><label key={i}>День {i+1}
      <select value={n} onChange={e=>setCycle(cycle.map((v,k)=>i===k?Number(e.target.value):v))}>
        <option value={-1}>Выходной</option>{options}</select></label>)}</div>
      <div className="plan-pair"><button disabled={cycle.length===1} onClick={()=>{setCycle(cycle.slice(0,-1));show(null)}}>− День</button>
      <button disabled={cycle.length>=31} onClick={()=>{setCycle([...cycle,-1]);show(null)}}>＋ День</button></div></>:
      <label>Шаблон<select value={main} onChange={e=>select(Number(e.target.value))}>{options}</select></label>}
    {manual&&start&&end&&start<=end&&end<=moveDay(start,92)&&
      <div className="plan-dates">{Array.from({length:1+(Date.parse(end)-Date.parse(start))/86400000},(_,i)=>{
        const d=moveDay(start,i),active=dates.includes(d);
        return <button key={d} aria-pressed={active} onClick={()=>{show(null);mark(active?dates.filter(v=>v!==d):[...dates,d])}}>{d.slice(8)}.{d.slice(5,7)}</button>
      })}</div>}
    {!review?<button className="plan-cta" disabled={data.loading||data.saving} onClick={inspect}>Предпросмотр графика</button>:<>
      {review.result&&<p>Часовой пояс · {review.result.zone}</p>}
      <div className="plan-totals"><b>{money(valid.reduce((s,x)=>s+x.pay,0)/100)}</b>
      <span>Смен к созданию — {valid.length} · {hours(valid.reduce((s,x)=>s+x.hours,0))}</span></div>
      <p>С учётом почасовых надбавок и работ, до месячных премий, переработок, коэффициентов и удержаний.</p>
      {rows.length>valid.length&&<p>Пропускаем пересечения — {rows.length-valid.length}. Приоритет у существующих и более ранних смен.</p>}
      <div className="plan-rows">{rows.map(x=><div key={x.date} data-skip={x.blocked}>
        <span>{x.date.slice(5).split('-').reverse().join('.')} · {x.item.name}<small>{x.item.start}–{x.item.end}{x.item.end<=x.item.start?' (+1)':''}</small></span>
        <b>{x.blocked?'Пропуск':money(x.pay/100)}</b></div>)}</div>
      <button className="plan-cta" disabled={!valid.length||data.saving||data.loading} onClick={()=>void commit()}>Создать смены ({valid.length})</button>
    </>}
    </>}
    {info&&<p role="status">{info}</p>}
    {count>0&&<>
      {last&&<p>Последняя серия · {last.first} — {last.last}. После создания новой серии отменить можно будет только её.</p>}
      <button disabled={data.loading||data.saving} onClick={()=>void removeSeries()}>{undo?'Подтвердить удаление серии':'Отменить последнюю серию ('+count+')'}</button>
    </>}
    {undo&&<button onClick={()=>ask(false)}>Оставить</button>}
  </fieldset>
}
