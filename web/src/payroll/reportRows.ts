import type { Shift, Summary } from '../api';
import type { Sheet, Cell } from './workbook';
import type { Report } from './rules';

export const columns = [
  ['Base', 'Основная оплата'], ['Bands', 'Надбавки'],
  ['Extras', 'Доп. работы'], ['Overtime', 'Переработка'],
  ['Awards', 'Премии'], ['Region', 'Районная надбавка'],
  ['Total', 'Начислено'], ['Withheld', 'Удержания ≈'], ['Net', 'На руки ≈'],
] as const;


type Charge = {
  name: string; kind: string; minutes: number; pay_kopecks: number;
  amount_kopecks: number; rate_kopecks: number; quantity_milli: number;
  unit: string; percent_bp: number;
};
type Item = Shift & { report_extras?: Charge[] };
const cents = (x: number) => Math.round(x * 100 + 1e-8);

const total = (a: number[]) => a.reduce((x,y) => x+y, 0);
const amount = (n: number): Cell => ({ v: n/100, style: 'money' });
const hours = (n: number): Cell => ({ v: n, style: 'hours' });
const count = (n: number): Cell => ({ v: n, style: 'integer' });
const muted = (v: string): Cell => ({v, style:'note'});
const fmt = (n:number) => n.toLocaleString('ru-RU', {maximumFractionDigits: 3});

function calculation(x: Charge, rate: number) {
  switch (x.kind) {
    case 'paid_minutes': return x.minutes+' мин × '+fmt(x.rate_kopecks ? x.rate_kopecks/100 : rate)+' ₽/ч';
    case 'unit_price': return fmt(x.quantity_milli/1000)+' '+(x.unit || 'ед.')+' × '+fmt(x.amount_kopecks/100)+' ₽';
    case 'base_percent': return fmt(x.percent_bp/100)+'% от основной оплаты';
    case 'fixed_amount': return 'Фиксированная сумма';
    default: return 'Дополнительная работа';
  }
}

// В Excel храним локальное показание часов как число. Длительность берём из расчёта смены.
function clock() {
  const formats = new Map<string,Intl.DateTimeFormat>();
  return (iso: string, zone: string): Cell => {
    try {
      if (!zone) throw Error();
      let f = formats.get(zone);
      if (!f) {
        f = new Intl.DateTimeFormat('en-GB', {timeZone: zone, year:'numeric',
          month:'2-digit', day:'2-digit', hour:'2-digit', minute:'2-digit', hourCycle:'h23'});
        formats.set(zone, f);
      }
      const p: Record<string,number> = {};
      for (const t of f.formatToParts(new Date(iso))) p[t.type] = Number(t.value);
      return { v: Date.UTC(p.year,p.month-1,p.day,p.hour,p.minute)/86400000+25569, style:'date' };
    } catch { return { v:iso, style:'text' }; }
  };
}

function sheet(name:string, title:string, period:string, widths:number[]):Sheet {
  const last = String.fromCharCode(64+widths.length);
  return { name, widths, merges:['A1:'+last+'1','A2:'+last+'2'], rows:[
    {cells:['Z U F O R A     /     WORKSHIFT                                      '+period.toUpperCase()],style:'brand',height:25},
    {cells:[title],style:'title',height:38}
  ] };
}
function note(s:Sheet, text:string) {
  const n=s.rows.length+1;
  s.merges.push('A'+n+':'+String.fromCharCode(64+s.widths.length)+n);
  s.rows.push({cells:[muted(text)],height:29});
}
function header(s:Sheet, labels:string[]) {
  s.rows.push({cells:labels,style:'head',height:28});
}
function finish(s:Sheet, cells:Cell[], empty:string) {
  if(s.rows.length===4) { note(s,empty); return; }
  s.filter = 'A4:'+String.fromCharCode(64+s.widths.length)+s.rows.length;
  s.rows.push({cells,style:'total',height:30});
}
const auto = (list: string[], min:number, max:number) =>
  list.reduce((w,s)=>Math.max(w,Math.min(max,s.length+6)),min);
function lineHeight(...values:[string,number][]) {
  return Math.min(240,Math.max(25,...values.map(([s,w])=>10+15*Math.ceil(s.length/(w*0.82)))));
}

export function incomeData(s:Summary & { payroll?: Report }, shifts:Shift[]) {
  const r = s.payroll;
  const stamp=clock();
  const ordered: Item[] = [...shifts].sort((a,b)=>Date.parse(a.start_time)-Date.parse(b.start_time));
  const detailed = ordered.every(x=>Array.isArray(x.report_extras));
  const items = ordered.map(x=>{
    const start = stamp(x.start_time,x.timezone);
    const end = stamp(x.end_time,x.timezone);
    const pay = cents(x.salary);
    const exactHours = (Date.parse(x.end_time)-Date.parse(x.start_time))/3600000 - x.break_minutes/60;
    const paidHours = Math.abs(exactHours-x.hours)<0.0051 ? exactHours : x.hours;
    const base = cents(paidHours*x.hourly_rate);
    const extras = total((x.report_extras??[]).map(e=>e.pay_kopecks));
    return { x, start, end, pay, base, extras, bands:pay-base-extras };
  });
  const aHours=r?.Actual.Hours??s.worked_hours;
  const fHours=r?.Forecast.Hours??(s.worked_hours+s.planned_hours);
  const aPay=r?.Actual.Total??cents(s.salary+s.bonus);
  const fPay=r?.Forecast.Total??cents(s.salary+s.planned_salary+s.bonus);
  const norm=r ? r.Norm/60 : s.norm_hours;
  const allPay=total(items.map(i=>i.pay));
  const allBase=total(items.map(i=>i.base));
  const allExtras=total(items.map(i=>i.extras));
  const allHours=total(items.map(i=>i.x.hours));
  // Смены не пересекаются. Сверяем завершённую часть с сервером, без часов устройства.
  let done=0, sumHours=0, sumPay=0;
  while(done<items.length && sumHours+0.005<aHours) {
    const i=items[done++];
    sumHours+=i.x.hours; sumPay+=i.pay;
  }
  const reconciled=Math.abs(sumHours-aHours)<0.005 && Math.abs(allHours-fHours)<0.005 &&
    (r ? r.Actual.Count===done && r.Forecast.Count===items.length &&
      allPay===r.Forecast.Base+r.Forecast.Bands+r.Forecast.Extras &&
      sumPay===r.Actual.Base+r.Actual.Bands+r.Actual.Extras :
      sumPay===cents(s.salary) && allPay===cents(s.salary+s.planned_salary));
  const act=items.slice(0,done);
  const base=total(act.map(i=>i.base)), extras=total(act.map(i=>i.extras));
  const split=reconciled && items.every(i=>i.bands>=0);
  const parts: [string,number,number][] = [];
  if(r) {
    for(const [key,label] of columns.slice(0,6)) parts.push([label,r.Actual[key],r.Forecast[key]]);
  } else {
    if(split) {
      parts.push(['Основная оплата',base,allBase],
        [detailed?'Надбавки':'Надбавки и доплаты',sumPay-base-(detailed?extras:0),allPay-allBase-(detailed?allExtras:0)]);
      if(detailed) parts.push(['Доп. работы',extras,allExtras]);
    } else parts.push(['Смены с доплатами',cents(s.salary),cents(s.salary+s.planned_salary)]);
    parts.push(['Текущая премия',cents(s.bonus),cents(s.bonus)]);
  }
  return {r,ordered,items,detailed,aHours,fHours,aPay,fPay,norm,allPay,allBase,allHours,done,reconciled,parts};
}

export function reportRows(month:string, summary:Summary, shifts:Shift[]):Sheet[] {
  const s = summary as Summary & { payroll?: Report };
  if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(month) || (s.month && s.month!==month)) throw Error('Данные другого месяца');
  const period = new Intl.DateTimeFormat('ru-RU',{year:'numeric', month:'long', timeZone:'UTC'})
    .format(new Date(month+'-01T00:00:00Z')).replace(/\s*г\.$/,'');
  const {r,ordered,items,detailed,aHours,fHours,aPay,fPay,norm,allPay,allBase,allHours,done,reconciled,parts} = incomeData(s,shifts);
  const overview=sheet('Сводка','Начисления за '+period,period,[32,21,21,3,11,11,11,11,11,11,11]);
  const chartCol = aPay>0 ? 1 : 2;
  const top=(label:string,left:Cell,right:Cell,style:'plain'|'total'|'head'|'net'='plain')=>{
    overview.rows.push({cells:[label,left,right],style,height:style==='plain'?24:29});
  };
  overview.rows.push({cells:[],height:9});
  top('Начисления','Факт','С планом','head');
  overview.merges.push('E4:K4');
  overview.rows[3].cells.push('',chartCol===1?'Состав начислений по факту':'Состав начислений с планом');
  for(const [name,a,f] of parts) top(name,amount(a),amount(f));
  top('Начислено',amount(aPay),amount(fPay),'total');
  if(r) {
    top('Удержания ≈',amount(r.Actual.Withheld),amount(r.Forecast.Withheld));
    top('На руки ≈',amount(r.Actual.Net),amount(r.Forecast.Net),'net');
  }
  overview.rows.push({cells:[],height:10});
  top('Рабочее время','Факт','С планом','head');
  top('Часы',hours(aHours),hours(fHours));
  top('Смены',r?count(r.Actual.Count):reconciled?count(done):'—',count(r?.Forecast.Count??items.length));
  top('Норма, ч',norm?hours(norm):'Не задана',norm?hours(norm):'Не задана');
  if(norm) top('Осталось до нормы, ч',hours(Math.max(0,norm-aHours)),hours(Math.max(0,norm-fHours)));
  while(overview.rows.length<16) overview.rows.push({cells:[],height:22});
  if(parts.some(p=>p[chartCol]>0)) overview.chart={col:chartCol,parts};
  else {
    overview.merges.push('E7:K7');
    overview.rows[6].cells.push('',muted('За этот месяц начислений пока нет.'));
  }
  note(overview,r?'Факт учитывает завершённые смены. Прогноз включает все смены месяца и премии по заданным условиям.':
    'В колонке «С планом» учтены все смены месяца и только уже начисленная премия.');
  if(r) note(overview,'Удержания и сумма на руки рассчитаны приблизительно по настройкам оплаты.');
  if(!reconciled) note(overview,'Сводка и список смен расходятся. Обновите статистику и скачайте отчёт ещё раз.');
  const work=sheet('Смены','Смены за '+period,period,[23,23,auto(ordered.map(x=>x.timezone||''),25,42),21,13,18,20,21,21]);
  note(work,'Время указано в часовом поясе каждой смены. Сумма за смену включает доплаты. Месячные начисления показаны в сводке.');
  header(work,['Начало','Окончание','Часовой пояс','Перерыв, мин','Часы','Ставка, ₽/ч','База, ₽','Сверх базы, ₽','За смену, ₽']);
  const names=ordered.flatMap(x=>(x.report_extras??[]).map(e=>e.name));
  const nameW=auto(names,31,44);
  const plus=sheet('Доплаты','Доплаты по сменам',period,[24,nameW,40,17,20]);
  note(plus,'Эти суммы уже входят в оплату смен. Время работы в минутах указано для справки.');
  header(plus,['Начало смены','Работа или надбавка','Расчёт','Минуты','Сумма, ₽']);
  let shown=0;
  for(const {x,start,end,pay,base,bands} of items) {
    work.rows.push({cells:[start,end,x.timezone,count(x.break_minutes),hours(x.hours),amount(cents(x.hourly_rate)),amount(base),amount(pay-base),amount(pay)]});
    for(const e of x.report_extras??[]) {
      const how=calculation(e,x.hourly_rate);
      plus.rows.push({cells:[start,e.name,how,e.minutes?count(e.minutes):'—',amount(e.pay_kopecks)],
        height:lineHeight([e.name,nameW],[how,40])});
      shown+=e.pay_kopecks;
    }
    if(bands) {
      plus.rows.push({cells:[start,bands<0?'Разница с базой':Array.isArray(x.report_extras)?'Надбавки за время':'Надбавки и доплаты',
        Array.isArray(x.report_extras)?'За смену минус база и доп. работы':'За смену минус основная оплата','—',amount(bands)],height:38});
      shown+=bands;
    }
  }
  finish(work,['Всего с планом','','',count(total(items.map(i=>i.x.break_minutes))),hours(allHours),'',amount(allBase),amount(allPay-allBase),amount(allPay)],'Смен за этот месяц нет.');
  finish(plus,['Всего с планом','','','',amount(shown)],'В сменах за этот месяц нет доплат.');
  if(!detailed) note(plus,'Если нет данных об отдельных работах, все доплаты за смену показаны одной суммой.');
  const awards=r?.Actual.Lines??[];
  const aw=auto(awards.map(x=>x.Name),31,42);
  const bonus=sheet('Премии','Премии за '+period,period,[aw,17,30,19,30,19]);
  note(bonus,r?'В итог входят только начисленные премии. В каждой группе учитывается самая большая из подходящих премий.':
    'Стандартная премия зависит от отработанных часов. Будущая премия отдельно не прогнозируется.');
  header(bonus,['Премия','Выполнено','Статус сейчас','Факт, ₽','Статус с планом','С планом, ₽']);
  if(r) {
    awards.forEach((line,i)=>{
      const next=r.Forecast.Lines[i];
      if(!next||next.Name!==line.Name) throw Error('Изменились условия премий');
      bonus.rows.push({cells:[line.Name,{v:line.Progress,style:'percent'},line.Status,amount(line.Paid),next.Status,amount(next.Paid)],
        height:lineHeight([line.Name,aw],[line.Status,30],[next.Status,30])});
    });
  } else bonus.rows.push({cells:['За отработанные часы','—',s.bonus?'Начислено':'Не начислено',amount(cents(s.bonus)),'Текущая сумма',amount(cents(s.bonus))]});
  finish(bonus,['Итого','','',amount(r?.Actual.Awards??cents(s.bonus)),'',amount(r?.Forecast.Awards??cents(s.bonus))],'Активных премий за этот месяц нет.');
  return [overview,work,plus,bonus];
}
