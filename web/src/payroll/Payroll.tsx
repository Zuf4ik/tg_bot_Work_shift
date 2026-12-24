import {columns} from './reportRows';
import {useState} from 'react';
import {money,monthLabel} from '../date';
import type {PayState} from './usePay';
import type {Award,Band,Rules,Report,Version} from './rules';
import {newAward,problem} from './rules';
import './payroll.css';

const rub=(n:number)=>money(n/100);
const clock=(n:number)=>Number.isInteger(n)?String(Math.floor(n/60)).padStart(2,'0')+':'+String(n%60).padStart(2,'0'):'';
function minutes(t:string){const [h,m]=t.split(':').map(Number);return h*60+m}
type Field={label:string;value:number;change:(n:number)=>void;max:number;scale?:number;min?:number};
function Num({label,value,change,max,scale=1,min=0}:Field){
 return <label>{label}<input type="number" inputMode={scale===1?'numeric':'decimal'} required min={min} max={max} step={1/scale}
 value={Number.isFinite(value)?value/scale:''} onChange={e=>change(e.target.validity.stepMismatch?Number.NaN:Math.round(e.target.valueAsNumber*scale))}/></label>
}
function Duration({value,change,label}:{value:number;change:(v:number)=>void;label:string}){
 const n=Number.isFinite(value)?value:0;
 return <div className="wp-pair"><Num label={label+' · ч'} value={Math.floor(n/60)} max={744} change={h=>change((h||0)*60+n%60)}/>
 <Num label="Минуты" value={n%60} max={59} change={m=>change(Math.floor(n/60)*60+(m||0))}/></div>
}
function Toggle({label,on,change}:{label:string;on:boolean;change:(v:boolean)=>void}){
 return <label className="wp-check"><input type="checkbox" checked={on} onChange={e=>change(e.target.checked)}/>{label}</label>
}
function BandRow({b,set}:{b:Band;set:(v:Partial<Band>)=>void}){
 return <>
 <label>Название<input required maxLength={80} value={b.Name} onChange={e=>set({Name:e.target.value})}/></label>
 <div className="wp-pair">
 <label>С<input type="time" required value={clock(b.Start)} onChange={e=>set({Start:minutes(e.target.value)})}/></label>
 <label>До<input type="time" required value={clock(b.End)} onChange={e=>set({End:minutes(e.target.value)})}/></label>
 </div>
 <Num label="Надбавка, %" min={0.01} max={1000} value={b.Percent} scale={100} change={Percent=>set({Percent})}/>
 <Toggle label="Активна" on={b.Active} change={Active=>set({Active})}/>
 </>
}
function AwardRow({a,set,groups}:{a:Award;groups:string[];set:(v:Partial<Award>)=>void}){
 const percentMode=a.Percent!==0;
 return <>
 <label>Название<input required maxLength={80} value={a.Name} onChange={e=>set({Name:e.target.value})}/></label>
 <label>Условие<select value={a.Condition} onChange={e=>{
 const Condition=e.target.value as Award['Condition'];
 set({Condition,Target:{always:0,hours:4800,shifts:20,norm:10000}[Condition]});
 }}>
 <option value="always">Без порога</option><option value="hours">Оплаченные часы</option>
 <option value="shifts">Количество смен</option><option value="norm">Процент нормы</option></select></label>
 {a.Condition==='hours'&&<Duration label="Порог" value={a.Target} change={Target=>set({Target})}/>}
 {a.Condition==='shifts'&&<Num label="Смен" value={a.Target} min={1} max={10000} change={Target=>set({Target})}/>}
 {a.Condition==='norm'&&<Num label="Норма, %" value={a.Target} scale={100} min={0.01} max={1000} change={Target=>set({Target})}/>}
 <label>Как считать<select value={percentMode?'pct':'fixed'} onChange={e=>{
 const pct=e.target.value==='pct';set({Amount:pct?0:100000,Percent:pct?1000:0});
 }}><option value="fixed">Фиксированная сумма</option><option value="pct">Процент основной оплаты</option></select></label>
 {percentMode?<Num label="Процент, %" value={a.Percent} scale={100} max={1000} min={0.01} change={Percent=>set({Percent:Percent||Number.NaN})}/>:
 <Num label="Сумма, ₽" value={a.Amount} scale={100} max={1000000} min={0.01} change={Amount=>set({Amount})}/>}
 <label>Как учитывать с другими премиями
   <select value={a.Group ? 'highest' : 'sum'}
     onChange={e=>set({Group:e.target.value==='highest' ? ' ' : ''})}>
     <option value="sum">Прибавлять к остальным</option>
     <option value="highest">Только наибольшая в группе</option>
   </select>
 </label>
 {a.Group ? <>
   <label>Название группы
     <input list="wp-award-groups" placeholder="Например, Часы за месяц" maxLength={80}
       value={a.Group.trim() ? a.Group : ''}
       onChange={e=>set({Group:e.target.value||' '})}/>
   </label>
   {groups.length>0&&<div className="wp-groups">
     {groups.map(name=><button type="button" key={name}
       aria-pressed={a.Group.trim().toLowerCase()===name.toLowerCase()}
       onClick={()=>set({Group:name})}>{name}</button>)}
   </div>}
   <p>Укажи одинаковое название у премий, из которых нужно выбрать одну. Если подходят 1 500 и 3 000 ₽, начислим 3 000 ₽.</p>
 </> : <p>Если условия выполнены, эта премия прибавится к другим. Например, 1 500 и 3 000 ₽ дадут 4 500 ₽.</p>}
 <Toggle label="Активна" on={a.Active} change={Active=>set({Active})}/>
 <Toggle label="Только в выбранном месяце" on={a.Once} change={Once=>set({Once})}/>
 <Toggle label="Требовать подтверждения" on={a.Manual} change={Manual=>set({Manual,Confirmed:false})}/>
 {a.Manual&&<Toggle label="Подтверждаю за выбранный месяц" on={a.Confirmed} change={Confirmed=>set({Confirmed})}/>}
 </>
}
const components=[['RegionBase','Основная оплата'],['RegionBands','Почасовые надбавки'],['RegionExtras','Дополнительные работы'],['RegionAwards','Премии'],['RegionOvertime','Переработка']] as const;
function Form({state,initial}:{state:PayState;initial:Version}){
 const [p,setP]=useState(initial.Rules);
 const [manualNorm,setManualNorm]=useState(initial.Rules.Norm>0);
 const groups=Array.from(new Set(p.Awards.map(a=>a.Group.trim()).filter(Boolean)));
 const fromCalendar=initial.Calendar;
 const durationText=(n:number)=>Math.floor(n/60)+' ч '+n%60+' мин';
 const [busy,lock]=useState(false);
 const [message,tell]=useState('');
 const [saved,done]=useState(false);
 const dirty=(manualNorm&&p.Norm===0)||JSON.stringify(initial.Rules)!==JSON.stringify(p);
 const change=(x:Partial<Rules>)=>{setP({...p,...x});tell('');done(false)};
 const warning=manualNorm&&p.Norm===0 ? 'Укажи норму больше нуля или выбери календарь.'
   : p.Awards.some(a=>a.Group!==''&&!a.Group.trim()) ? 'Введи название группы премий или выбери «Прибавлять к остальным».'
   : problem(p);
 const norm=manualNorm?p.Norm:fromCalendar;
 return <form noValidate onSubmit={async e=>{
 e.preventDefault();if(busy||warning)return;
 lock(true);tell('');
 try{const v=await state.save({...p,Awards:p.Awards.map(a=>({...a,Group:a.Group.trim()}))});setP(v.Rules);done(true)}
 catch{tell('Сохранить не удалось. Проверь соединение и миграцию. Если настройки менялись на другом устройстве, загрузи их заново.')}
 finally{lock(false)}
 }}>
 <fieldset disabled={busy}>
 <p>Месячные премии и коэффициенты пересчитаются с выбранного месяца до следующей сохранённой настройки. Для другого месяца переключи календарь.</p>
 {!initial.Source&&<p>Показаны начальные правила. Они вступят в силу после сохранения.</p>}
 <details><summary>Почасовые надбавки · {p.Bands.filter(x=>x.Active).length}</summary>
 <p>Новые условия получат только новые смены. Интервал может переходить через полночь.</p>
 {p.Bands.map((b,i)=><div className="wp-row" key={i}>
 <BandRow b={b} set={x=>change({Bands:p.Bands.map((r,j)=>i===j?{...r,...x}:r)})}/>
 <button className="wp-remove" type="button" onClick={()=>change({Bands:p.Bands.filter((_,j)=>j!==i)})}>Удалить надбавку</button>
 </div>)}
 <button type="button" className="wp-add" disabled={p.Bands.length>=24} onClick={()=>change({Bands:[...p.Bands,{Name:'',Start:720,End:780,Percent:1500,Active:true}]})}>+ Добавить надбавку</button></details>
 <details><summary>Премии · {p.Awards.filter(x=>x.Active).length}</summary>
 <p>Премия без порога начисляется даже без смен. В каждой группе выплачивается одна самая большая из подходящих премий.</p>
 <datalist id="wp-award-groups">{groups.map(name=><option key={name} value={name}/>)}</datalist>
 {p.Awards.map((a,i)=><details className="wp-row" key={i}>
 <summary>{a.Name||'Новая премия'} · {a.Active?(a.Percent?a.Percent/100+'%':rub(a.Amount)):'выключена'}</summary>
 <AwardRow a={a} groups={groups} set={x=>change({Awards:p.Awards.map((r,j)=>i===j?{...r,...x}:r)})}/>
 <button type="button" className="wp-remove" onClick={()=>change({Awards:p.Awards.filter((_,j)=>j!==i)})}>Удалить премию</button>
 </details>)}
 <button className="wp-add" type="button" disabled={p.Awards.length>=64} onClick={e=>{
 const section=e.currentTarget.closest('details');
 change({Awards:[...p.Awards,newAward()]});
 requestAnimationFrame(()=>{const last=section?.querySelector<HTMLDetailsElement>('details:last-of-type');if(last){last.open=true;last.querySelector('input')?.focus()}});
 }}>+ Добавить премию</button></details>
 <details><summary>Перерыв, норма и переработки</summary>
 <Num label="Перерыв новой смены, мин" value={p.Break} max={360} change={Break=>change({Break})}/>
 <label>Норма рабочего времени
   <select value={manualNorm?'manual':'auto'} onChange={e=>{
     const custom=e.target.value==='manual';
     setManualNorm(custom);
     change({Norm:custom?(initial.Rules.Norm||fromCalendar||0):0});
   }}>
     <option value="auto">По производственному календарю</option>
     <option value="manual">Указать вручную</option>
   </select>
 </label>
 {manualNorm ? <>
   <Duration label="Своя норма" value={p.Norm} change={Norm=>change({Norm})}/>
   <p>Эта норма будет действовать и в следующих месяцах, пока её не изменишь.</p>
 </> : fromCalendar>0
   ? <p className="wp-example">В выбранном месяце по календарю {durationText(fromCalendar)}.</p>
   : <p className="wp-warn">В календаре нет нормы за этот месяц. Для расчёта переработок и премий за норму укажи её вручную.</p>}
 <Num label="Доплата за каждый час сверх нормы, %" max={1000} scale={100} value={p.Overtime} change={Overtime=>change({Overtime})}/>
 {Number.isFinite(p.Overtime)&&p.Overtime>=0&&p.Overtime<=100000&&<p className="wp-example">
   {p.Overtime===0?'Доплата за переработку выключена.':
     <>Ставка ×{(1+p.Overtime/10000).toLocaleString('ru-RU',{maximumFractionDigits:4})}. При ставке 300 ₽/ч сверхурочный час стоит {money(300*(1+p.Overtime/10000))} до других надбавок.</>}
 </p>}
 </details>
 <details><summary>Районный коэффициент · ×{(1+p.Region/10000).toLocaleString('ru-RU',{maximumFractionDigits:4})}</summary>
 <Num label="Надбавка, % (15 для ×1,15)" max={1000} scale={100} value={p.Region} change={Region=>change({Region})}/>
 {components.map(([k,label])=><Toggle key={k} label={label} on={p[k]} change={v=>change({[k]:v})}/>)}
 </details>
 <details><summary>Оценка удержаний · {p.Deduction/100}%</summary>
 <Num label="Доля всех начислений, %" value={p.Deduction} max={100} scale={100} change={Deduction=>change({Deduction})}/>
 <p>Простой процент для оценки суммы на руки. Без налоговых вычетов и прогрессивных ставок.</p></details>
 {!norm&&!manualNorm&&(p.Overtime>0||p.Awards.some(a=>a.Active&&a.Condition==='norm'))&&<p className="wp-warn">Без нормы часть начислений пропускается. Открой «Перерыв, норма и переработки».</p>}
 {warning&&<p role="alert">{warning}</p>}
 {message&&<><p role="alert">{message}</p><button className="wp-add" type="button" onClick={state.reload}>Загрузить заново и сбросить правки</button></>}
 {(dirty||!initial.Source)&&<button type="submit" className="add-button" disabled={!!warning}>{busy?'Сохраняем…':'Сохранить с '+state.month}</button>}
 {dirty&&<button type="button" className="wp-remove" onClick={()=>{setP(initial.Rules);setManualNorm(initial.Rules.Norm>0);tell('')}}>Отменить правки</button>}
 {saved&&!dirty&&<p role="status">Условия сохранены</p>}
 {dirty&&<p>Сохрани изменения перед выходом из настроек.</p>}
 </fieldset></form>
}
export function PaySettings({state}:{state:PayState}){
 return <section className="wp">
 <h3>Условия оплаты · {monthLabel(state.month)}</h3>
 {state.value?<Form key={state.month} state={state} initial={state.value}/>:state.error?<><p role="alert">{state.error}</p><button type="button" className="wp-add" onClick={state.reload}>Повторить</button></>:<p>Загрузка условий…</p>}
 </section>
}
export function PayDetails({summary,month}:{summary:unknown;month:string}){
 const r=(summary as {payroll?:Report}|null)?.payroll;
 if(!r)return null;
 return <section className="wp"><h3>Начисления · {monthLabel(month)}</h3>
 <p>{r.Actual.Count} смен · {r.Actual.Hours.toFixed(2)} ч · {r.Norm?'норма '+(r.Norm/60).toFixed(2)+' ч':'без нормы'}</p>
 <div className="wp-grid"><span/><b>Факт</b><b>С планом</b></div>
 {columns.filter(([key])=>!(key==='Withheld'||key==='Net')||r.Forecast.Withheld>0||r.Actual.Withheld>0).map(([key,label])=><div key={key} className="wp-grid"><span>{label}</span><b>{rub(r.Actual[key])}</b><b>{rub(r.Forecast[key])}</b></div>)}
 {r.Actual.Lines.length>0&&<h3>Прогресс премий</h3>}
 {r.Actual.Lines.map((x,i)=><div key={i} className="wp-line"><strong>{x.Name} · {rub(x.Amount)}</strong>
 <progress value={x.Progress} max={1} aria-label={x.Name}/>
 <p>{Math.floor(x.Progress*100+1e-8)}% · {x.Status} · с планом {rub(r.Forecast.Lines[i].Paid)}</p></div>)}

 </section>
}
