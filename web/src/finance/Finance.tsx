import {useEffect,useState} from 'react';
import {request} from '../api/client';
import type {Summary,Shift} from '../api';
import {currentDay,monthLabel} from '../date';
import {demoLedger,kinds,metrics,parseMoney,rub} from './ledger';
import type {Ledger,Payment} from './ledger';
import './finance.css';

type Props={month:string;preview:boolean;zone:string;summary:Summary|null;shifts:Shift[];hidden:boolean};
const message=(e:unknown)=>e instanceof Error?e.message:'Не удалось загрузить выплаты.';
function estimate(n:number){
 const unit=n%100>=11&&n%100<=14?'смен':n%10===1?'смена':n%10>=2&&n%10<=4?'смены':'смен';
 return ' · примерно '+n+' '+unit+' по среднему заработку за смену';
}
const inputValue=(sum:number)=>sum?String(sum/100).replace('.',','):'';
export function Finance({month,preview,zone,summary,shifts,hidden}:Props){
 const url='/finance?month='+month;
 const today=currentDay(zone);
 const empty:Payment={date:today,amount:0,kind:'advance',note:''};
 const [ledger,store]=useState<Ledger|null>(null);
 const [busy,lock]=useState(false);
 const [error,warn]=useState('');
 const [status,tell]=useState('');
 const [version,refresh]=useState(0);
 const [mode,open]=useState<'goal'|'payment'|'history'|''>('');
 const [sum,enter]=useState('');
 const [alert,notify]=useState(false);
 const [index,choose]=useState(-1);
 const [draft,set]=useState<Payment>(empty);
 const [deleting,confirm]=useState(-1);
 useEffect(()=>{
  const c=new AbortController();
  const load=preview?Promise.resolve(demoLedger(month)):request<Ledger>(url,'GET',undefined,c.signal);
  load.then(v=>{if(!c.signal.aborted)store(v)}).catch(e=>{if(!c.signal.aborted)warn(message(e))});
  return ()=>c.abort();
 },[url,month,preview,version]);
 function reset(){
  open('');warn('');tell('');confirm(-1);choose(-1);enter('');
 }
 function reload(){
  reset();store(null);refresh(n=>n+1);
 }
 async function save(next:Ledger,note:string){
  if(busy)return;
  lock(true);warn('');tell('');
  try{
   const result=preview?demoLedger(month,next):await request<Ledger>(url,'PUT',next);
   store(result);reset();tell(note);
  }catch(e){warn(message(e))}finally{lock(false)}
 }
 function editPayment(i:number){
  const item=ledger?.payments[i]??empty;
  reset();set(item);choose(i);enter(inputValue(item.amount));open('payment');
 }
 function submit(){
  if(!ledger||busy)return;
  try{
   const amount=parseMoney(sum);
   if(mode==='goal'){
    void save({...ledger,goal:amount,alert},'Цель сохранена.');
    return;
   }
   if(!draft.date||draft.date>today||draft.date<'2020-01-01')throw Error('Выбери дату получения не позднее сегодняшней.');
   const payments=ledger.payments.slice();
   if(index<0&&payments.length>=200)throw Error('За месяц можно записать до 200 выплат.');
   payments[index<0?payments.length:index]={...draft,amount,note:draft.note.trim()};
   void save({...ledger,payments},index<0?'Выплата добавлена.':'Выплата изменена.');
  }catch(e){warn(message(e))}
 }
 const m=ledger?metrics(month,summary,shifts,ledger):null;
 if(hidden)return <section className="ws-box"><h2>Цель и выплаты</h2><p>Суммы скрыты. Нажми на глаз рядом с заработком, чтобы их показать.</p></section>;
 return <section className="ws-box ws-fin">
  <h2>Цель и выплаты <button disabled={busy} onClick={reload}>Обновить</button></h2>
  {!ledger&&!error&&<p>Загрузка…</p>}
  {ledger&&m&&<fieldset disabled={busy}>
   {ledger.goal>0?<><div className="fin-row"><strong>{rub(m.gross)} <small>из {rub(ledger.goal)}</small></strong><b>{m.percent}%</b></div>
    <div className="fin-track"><span style={{width:m.percent+'%'}}/></div>
    <p>{!m.left?'Цель достигнута!':'До цели '+rub(m.left)+(m.more?estimate(m.more):'')}</p>
    <p>Прогноз {rub(m.forecast)} · {m.forecast>=ledger.goal?'цель в плане':'до цели по плану '+rub(ledger.goal-m.forecast)}</p></>:<p>Задай цель по начислениям за {monthLabel(month)}.</p>}
   <button className="fin-link" onClick={()=>{reset();enter(inputValue(ledger.goal));notify(ledger.alert);open('goal')}}>{ledger.goal?'Изменить цель':'＋ Задать цель'}</button>
   <div className="fin-values">
    <span>Получено<b>{rub(m.paid)}</b></span>
    <span>{m.balance<0?'Сверх начисленного':'К получению'}<b>{rub(Math.abs(m.balance))}</b></span>
   </div>
   <p>{m.net!==m.gross?'После оценки удержаний — '+rub(m.net)+'. ':''}Выплаты не уменьшают заработок и прогресс цели.</p>
   <div className="fin-actions"><button onClick={()=>editPayment(-1)}>＋ Выплата</button>
    <button className="fin-link" onClick={()=>{reset();open('history')}}>История · {ledger.payments.length}</button></div>
   {(mode==='goal'||mode==='payment')&&<div className="fin-edit">
    <h3>{mode==='goal'?'Цель по начислениям':index<0?'Новая выплата':'Изменить выплату'} · {monthLabel(month)}</h3>
    {mode==='payment'&&<>
     <label>Вид выплаты<select value={draft.kind} onChange={e=>set({...draft,kind:e.target.value as Payment['kind']})}>{Object.entries(kinds).map(([k,v])=><option key={k} value={k}>{v}</option>)}</select></label>
     <label>Когда получил<input type="date" min="2020-01-01" max={today} value={draft.date} onChange={e=>set({...draft,date:e.target.value})}/></label>
     <p>Выплата относится к выбранному месяцу, даже если деньги пришли позже.</p>
    </>}
    <label>Сумма, ₽<input inputMode="decimal" maxLength={14} placeholder="0,00" value={sum} onChange={e=>enter(e.target.value)}/></label>
    {mode==='goal'?<>
     <label className="fin-check"><input type="checkbox" checked={alert} onChange={e=>notify(e.target.checked)}/>Сообщить в Telegram о достижении цели</label>
     <p>До удержаний. Одно уведомление за месяц, даже если изменить цель. Проверяем текущий месяц и первые два дня следующего.</p>
    </>:<label>Примечание<input maxLength={120} value={draft.note} onChange={e=>set({...draft,note:e.target.value})}/></label>}
    <div className="fin-actions"><button onClick={submit}>Сохранить</button><button className="fin-link" onClick={reset}>Отмена</button></div>
    {mode==='goal'&&ledger.goal>0&&<button className="fin-remove" onClick={()=>deleting===-2?void save({...ledger,goal:0,alert:false},'Цель убрана.'):confirm(-2)}>{deleting===-2?'Подтвердить удаление цели':'Убрать цель'}</button>}
   </div>}
   {mode==='history'&&<div className="fin-edit">
    <h3>Выплаты за {monthLabel(month)}</h3>
    {!ledger.payments.length&&<p>За этот месяц выплат пока нет.</p>}
    {ledger.payments.map((p,i)=>({p,i})).sort((a,b)=>b.p.date.localeCompare(a.p.date)||b.i-a.i).map(({p,i})=><div className="fin-entry" key={i}>
     <div className="fin-row"><strong>{kinds[p.kind]}</strong><b>{rub(p.amount)}</b></div>
     <p>{p.date.split('-').reverse().join('.')}{p.note?' · '+p.note:''}</p>
     <div className="fin-actions">{deleting===i?<><button className="fin-remove" onClick={()=>void save({...ledger,payments:ledger.payments.filter((_,k)=>k!==i)},'Выплата удалена.')}>Удалить запись?</button><button className="fin-link" onClick={()=>confirm(-1)}>Отмена</button></>:<>
      <button className="fin-link" onClick={()=>editPayment(i)}>Изменить</button><button className="fin-remove" onClick={()=>confirm(i)}>Удалить</button></>}</div>
    </div>)}
    <button className="fin-link" onClick={reset}>Закрыть</button>
   </div>}
   {preview&&<p>Демо · до перезагрузки. Уведомления не отправляются.</p>}
  </fieldset>}
  {busy&&<p role="status">Сохранение…</p>}
  {status&&<p role="status">{status}</p>}
  {error&&<p role="alert">{error} Обнови данные перед повтором.</p>}
 </section>
}
