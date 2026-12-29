import {useState,useEffect} from 'react';
import {request} from '../../api/client';
import './reminders.css';

type Settings={lead:number;evening:number;finish:boolean;revision:number};
let sample:Settings={lead:0,evening:0,finish:false,revision:0};
const path='/settings/reminders';
const failure=(e:unknown)=>e instanceof Error?e.message:'Не удалось получить настройки.';
const leadLabel=(m:number)=>m===30?'За 30 минут':m?'За '+m/60+' ч':'Выключено';
export function Reminders({preview}:{preview:boolean}){
 const [saved,store]=useState<Settings|null>(null);
 const [form,set]=useState<Settings|null>(null);
 const [error,warn]=useState('');
 const [status,tell]=useState('');
 const [saving,lock]=useState(false);
 const [attempt,retry]=useState(0);
 useEffect(()=>{
   const c=new AbortController();
   const load=preview?Promise.resolve(sample):request<Settings>(path,'GET',undefined,c.signal);
   load.then(v=>{if(!c.signal.aborted){store(v);set(v)}})
    .catch(e=>{if(!c.signal.aborted)warn(failure(e))});
   return ()=>c.abort();
 },[attempt,preview]);
 function change(p:Partial<Settings>){
   if(form){set({...form,...p});tell('');warn('')}
 }
 async function save(){
   if(!form||saving)return;
   lock(true);warn('');tell('');
   try{
     const v=preview?{...form,revision:form.revision+1}:await request<Settings>(path,'PUT',form);
     if(preview)sample=v;
     store(v);set(v);tell(preview?'Сохранено в демо. Сообщения не отправляются.':'Настройки сохранены.');
   }catch(e){warn(failure(e))}finally{lock(false)}
 }
 const changed=form&&saved&&(form.lead!==saved.lead||form.evening!==saved.evening||form.finish!==saved.finish);
 return <section className="settings-group ws-remind">
   <h3>Напоминания в Telegram</h3>
   <p>{preview?'Демо действует до обновления страницы. Сообщения не отправляются.':'Бот пришлёт личное сообщение. Время указано в часовом поясе каждой смены.'}</p>
   {!form&&!error&&<p>Загрузка…</p>}
   {form&&<fieldset disabled={saving}>
     <label>Вечером накануне
       <select value={form.evening} onChange={e=>change({evening:Number(e.target.value)})}>
         <option value={0}>Выключено</option>
         {[18,19,20,21,22].map(h=><option key={h} value={h}>{h}:00</option>)}
       </select>
     </label>
     <label>Перед началом смены
       <select value={form.lead} onChange={e=>change({lead:Number(e.target.value)})}>
         {[0,30,60,120,180].map(m=><option key={m} value={m}>{leadLabel(m)}</option>)}
       </select>
     </label>
     <label className="ws-finish"><input type="checkbox" checked={form.finish} onChange={e=>change({finish:e.target.checked})}/>В конце смены</label>
     <button type="button" disabled={!changed} onClick={()=>void save()}>{saving?'Сохранение…':'Сохранить напоминания'}</button>
   </fieldset>}
   {status&&<p role="status">{status}</p>}
   {error&&<><p role="alert">{error}</p>
     <button type="button" onClick={()=>{set(null);store(null);warn('');tell('');retry(v=>v+1)}}>Загрузить заново без правок</button></>}
 </section>
}
