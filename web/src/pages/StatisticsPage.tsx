import { useState } from 'react';
import type { useShifts } from '../hooks/useShifts';
import { dayInTimezone, money, monthCells } from '../date';
import { asDuration } from '../overview/summary';
import { PayDetails } from '../payroll/Payroll';
import { ExcelButton } from '../payroll/ExcelButton';
import { incomeData } from '../payroll/reportRows';
import { IncomeHistory } from './IncomeHistory';
import './income.css';

const colors=['#73edbf','#b7a3ff','#ffcd83','#87c9ff','#f99bb4','#97a4bb'];
const rub=(v:number)=>money(Math.round(v)/100);
type Props={month:string;data:ReturnType<typeof useShifts>};

export function StatisticsPage({month,data}:Props) {
  const [plan,setPlan]=useState(false);
  const {summary,loading,shifts}=data;
  if (loading || !summary || (summary.month && summary.month!==month))
    return <div className="ws-wait">{loading?'Загрузка…':'Нет данных'}</div>;
  const info=incomeData(summary,shifts);
  const {r,parts,norm,reconciled}=info;
  const totals=plan?r?.Forecast:r?.Actual;
  const gross=plan?info.fPay:info.aPay;
  const hours=plan?info.fHours:info.aHours;
  const rows=info.items.slice(0,plan?info.items.length:info.done);
  const days=monthCells(month).filter(Boolean).length;
  const blocks=Array<number>(Math.ceil(days/7)).fill(0);
  const dates=new Set<string>();
  let sum=0, best=-1, bestDay='';
  for(const {x,pay} of rows){
    const day=dayInTimezone(x.start_time,x.timezone);
    dates.add(day);
    blocks[Math.floor((Number(day.slice(-2))-1)/7)]+=pay;
    sum+=pay;
    if(pay>best){best=pay;bestDay=day.slice(-2)+'.'+day.slice(5,7)}
  }
  const max=Math.max(1,...blocks);
  const lines=parts.map(([name,a,f],i)=>({name,value:plan?f:a,color:colors[i]}));
  let cursor=0;
  const stops=lines.filter(x=>x.value>0).map(x=>{
    const start=cursor;
    cursor+=100*x.value/Math.max(1,gross);
    return x.color+' '+start+'% '+cursor+'%';
  });
  const chart=gross>0 && stops.length && Math.abs(cursor-100)<0.001
    ? 'conic-gradient('+stops.join(',')+')':'#2a3442';
  const metrics=[
    ['Рабочие дни',dates.size],['Смены',rows.length],
    ['В среднем за смену',rows.length?rub(sum/rows.length):'—'],
    ['В среднем за час',hours>0?rub(sum/hours):'—'],
    ['Лучшая смена'+(bestDay?' · '+bestDay:''),best<0?'—':rub(best)]
  ];
  return <div className="ws-stack fin">
    <div className="ws-columns">
      <div className="ws-stack">
        <section className="ws-box ws-stat">
          <div className="ws-switch">
            <button aria-pressed={!plan} onClick={()=>setPlan(false)}>Факт</button>
            <button aria-pressed={plan} onClick={()=>setPlan(true)}>С планом</button>
          </div>
          <p>{plan?'Прогноз начислений':'Начислено за месяц'}</p>
          <strong className="ws-amount">{rub(gross)}</strong>
          <p>{asDuration(Math.round(hours*60))} · {norm?'Норма '+asDuration(Math.round(norm*60)):'Без нормы'}</p>
          {!!norm && <><div className="ws-progress"><i style={{width:Math.min(100,hours/norm*100)+'%'}} /></div>
          <p>{(hours/norm).toLocaleString('ru-RU',{style:'percent',maximumFractionDigits:1})} от нормы</p></>}
          {reconciled ? <>
            <h2>Оплата смен по датам</h2>
            <p>По дню начала, без месячных начислений</p>
            {blocks.map((v,i)=><div className="ws-band" key={i}>
              <span>{i*7+1}–{Math.min(days,(i+1)*7)}</span>
              <div><i style={{width:v/max*100+'%'}} /></div><strong>{rub(v)}</strong>
            </div>)}
          </> : <p>Список смен расходится со сводкой. <button className="link-button" onClick={data.refresh}>Обновить</button></p>}
        </section>
        <ExcelButton key={month} month={month} summary={summary} shifts={shifts} loading={loading} failed={!!data.error}/>
      </div>
      <div className="ws-stack">
        <section className="ws-box">
          <h2>Состав начислений</h2>
          <div className="fin-ring" aria-hidden="true" style={{background:chart}}>
            <span>{gross>0?(plan?'Прогноз':'Факт'):'Нет сумм'}</span>
          </div>
          {lines.map(x=><div className="fin-line" key={x.name}><i style={{background:x.color}}/>{x.name}<b>{rub(x.value)}</b></div>)}
          {totals ? <>
            <div className="fin-line">Удержания ≈<b>{rub(totals.Withheld)}</b></div>
            <div className="fin-line fin-net">На руки ≈<b>{rub(totals.Net)}</b></div>
            <p>Оценка по настройкам оплаты</p>
          </> : <p>Удержания не рассчитаны. В прогноз входит только начисленная премия.</p>}
        </section>
      </div>
    </div>
        {reconciled && <section className="ws-box fin-metrics"><h2>По сменам</h2>
          <div>{metrics.map(([key,value])=><div className="fin-line" key={key}>{key}<b>{value}</b></div>)}</div>
          <p>С доплатами за смены, без месячных начислений</p>
        </section>}
    <IncomeHistory key={month} month={month} summary={summary} load={data.historySummary}/>
    {r && <details className="ws-box"><summary>Сравнение с планом и прогресс премий</summary>
      <PayDetails month={month} summary={summary}/></details>}
  </div>;
}
