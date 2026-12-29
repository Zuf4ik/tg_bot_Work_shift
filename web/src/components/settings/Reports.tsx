import {useEffect,useState} from 'react';
import {request} from '../../api/client';
import './reports.css';

type Options={weekly:boolean;monthly:boolean;weekDay:number;weekHour:number;monthDay:number;monthHour:number;revision:number};
let demo:Options={weekly:false,monthly:false,weekDay:1,weekHour:9,monthDay:1,monthHour:10,revision:0};
const url='/settings/reports';
const weekdays=['Понедельник','Вторник','Среда','Четверг','Пятница','Суббота','Воскресенье'];
const times=Array.from({length:24},(_,i)=><option key={i} value={i}>{String(i).padStart(2,'0')}:00</option>);
const failure=(e:unknown)=>e instanceof Error?e.message:'Не удалось загрузить отчёты.';
const example=(week:boolean)=>week?
 '📊 Итоги недели · WorkShift\n07.12.2026 — 13.12.2026\n\nНачислено 13 500 ₽\nСмен — 5 · 40 ч 00 мин\n\nОсновная оплата · 12 000 ₽\nПочасовые надбавки · 900 ₽\nДополнительные работы · 600 ₽\nМесячные начисления в сумму недели не входят.\n\nБыло 12 500 ₽ · изменение +1 000 ₽ (+8%)\n\nНорма за 12.2026 на 13.12\n80 ч из 160 ч · осталось 80 ч':
 '📊 Итоги месяца · WorkShift\n01.11.2026 — 30.11.2026\n\nНачислено 68 000 ₽\nСмен — 20 · 160 ч 00 мин\n\nОсновная оплата · 48 000 ₽\nПочасовые надбавки · 3 000 ₽\nДополнительные работы · 2 000 ₽\nПереработки · 0 ₽\nПремии · 15 000 ₽\nРайонная надбавка · 0 ₽\n\nБыло 64 000 ₽ · изменение +4 000 ₽ (+6.3%)\n\nНорма за 11.2026\n160 ч из 160 ч · выполнена';
export function Reports({preview,zone}:{preview:boolean;zone:string|null|undefined}){
 const [saved,store]=useState<Options|null>(null);
 const [form,set]=useState<Options|null>(null);
 const [busy,lock]=useState(false);
 const [issue,warn]=useState('');
 const [status,tell]=useState('');
 const [text,show]=useState('');
 const [version,refresh]=useState(0);
 useEffect(()=>{
  const c=new AbortController();
  const promise=preview?Promise.resolve(demo):request<Options>(url,'GET',undefined,c.signal);
  promise.then(v=>{if(!c.signal.aborted){store(v);set(v)}}).catch(e=>{if(!c.signal.aborted)warn(failure(e))});
  return ()=>c.abort();
 },[preview,version]);
 function change(p:Partial<Options>){if(form){set({...form,...p});tell('');warn('')}}
 async function save(){
  if(!form||busy)return;
  lock(true);warn('');tell('');
  try{
   const next=preview?{...form,revision:form.revision+1}:await request<Options>(url,'PUT',form);
   if(preview)demo=next;
   store(next);set(next);tell(preview?'Сохранено в демо до обновления страницы.':'Настройки отчётов сохранены.');
  }catch(e){warn(failure(e))}finally{lock(false)}
 }
 async function view(kind:'week'|'month'){
  lock(true);show('');warn('');tell('');
  try{
   show(preview?example(kind==='week'):(await request<{text:string}>(url+'?preview='+kind)).text);
  }catch(e){warn(failure(e))}finally{lock(false)}
 }
 return <section className="settings-group ws-remind ws-reports">
  <h3>Отчёты в Telegram</h3>
  <p>{preview?'Демо · примеры на условных данных. Отправки нет.':'Время отправки · '+(zone??'часовой пояс профиля')+'. Учитываются только завершённые смены. Если смена заканчивается утром, выбери время после её окончания.'}</p>
  {!form&&!issue&&<p>Загрузка…</p>}
  {form&&<fieldset disabled={busy}>
   <label className="ws-finish"><input type="checkbox" checked={form.weekly} onChange={e=>change({weekly:e.target.checked})}/>За прошлую неделю</label>
   <p>Понедельник — воскресенье. Оплата смен с надбавками и дополнительными работами.</p>
   {form.weekly&&<div className="digest-pair">
    <label>День отправки<select value={form.weekDay} onChange={e=>change({weekDay:Number(e.target.value)})}>{weekdays.map((d,i)=><option key={d} value={i+1}>{d}</option>)}</select></label>
    <label>Время<select value={form.weekHour} onChange={e=>change({weekHour:Number(e.target.value)})}>{times}</select></label>
   </div>}
   <button className="digest-view" type="button" onClick={()=>void view('week')}>Посмотреть отчёт за неделю</button>
   <label className="ws-finish"><input type="checkbox" checked={form.monthly} onChange={e=>change({monthly:e.target.checked})}/>За прошлый месяц</label>
   <p>С премиями, переработками и оценкой удержаний.</p>
   {form.monthly&&<div className="digest-pair">
    <label>Число отправки<select value={form.monthDay} onChange={e=>change({monthDay:Number(e.target.value)})}>{Array.from({length:28},(_,i)=><option key={i} value={i+1}>{i+1}</option>)}</select></label>
    <label>Время<select value={form.monthHour} onChange={e=>change({monthHour:Number(e.target.value)})}>{times}</select></label>
   </div>}
   <button className="digest-view" type="button" onClick={()=>void view('month')}>Посмотреть отчёт за месяц</button>
   {text&&<div className="digest-message" role="status">{text}<button type="button" className="digest-view" onClick={()=>show('')}>Закрыть</button></div>}
   <button type="button" disabled={JSON.stringify(form)===JSON.stringify(saved)} onClick={()=>void save()}>{busy?'Подожди…':'Сохранить отчёты'}</button>
  </fieldset>}
  {status&&<p role="status">{status}</p>}
  {issue&&<><p role="alert">{issue}</p><button type="button" onClick={()=>{warn('');set(null);show('');refresh(v=>v+1)}}>Перезагрузить без правок</button></>}
 </section>
}
