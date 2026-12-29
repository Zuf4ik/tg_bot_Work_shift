import type {Shift} from '../api';
import type {Template} from '../components/templates';
import {validate} from '../components/templates';
import {moveDay,moveMonth} from '../date';
import {demoData,toDemoShift} from '../demo/demoData';
import {priceWithBands,demoRules} from '../payroll/rules';
import {demoJobs} from '../extras/client';
import {estimate} from '../extras/terms';

export type Pattern={start:string;end:string;cycle:(Template|null)[];dates?:string[]};
export type Row={date:string;item:Template;shift:Shift;pay:number;blocked:boolean};
export function expand({start,end,cycle,dates}:Pattern){
  for(const d of [start,end]){
    if(!/^20(2[0-9]|3[0-6])-\d\d-\d\d$/.test(d)||moveDay(d,0)!==d)throw Error('Проверь даты периода.');
  }
  if(end<start||end>moveDay(start,92))throw Error('Выбери от 1 до 93 дней.');
  if(!cycle.length||!cycle.some(Boolean))throw Error('Выбери хотя бы один рабочий день.');
  const result:{date:string;item:Template}[]=[];
  for(let i=0,date=start;date<=end;i++,date=moveDay(date,1)){
    const item=cycle[i%cycle.length];
    if(item&&(!dates||dates.includes(date))){
      const reason=validate(item);
      if(reason)throw Error(reason);
      if(date==='2036-12-31'&&item.end<=item.start)throw Error('Смена заканчивается в 2037 году.');
      result.push({date,item});
    }
  }
  if(!result.length)throw Error('В выбранном периоде нет рабочих дней.');
  return result;
}

export function previewPlan(pattern:Pattern,months:Map<string,Shift[]>,rate:number,zone:string,firstID:number){
  if(!(rate>0))throw Error('Укажи часовую ставку.');
  const requested=expand(pattern);
  const taken:Shift[]=[];
  const last=moveMonth(pattern.end.slice(0,7),1);
  for(let m=moveMonth(pattern.start.slice(0,7),-1);m<=last;m=moveMonth(m,1)){
    taken.push(...(months.get(m)??demoData(m)));
  }
  return requested.map(({date,item},i):Row=>{
    const finish=item.end<=item.start?moveDay(date,1):date;
    const shift=toDemoShift(firstID+i,{
      start_time:date+'T'+item.start+':00',end_time:finish+'T'+item.end+':00',break_minutes:item.minutes,
    },rate,zone);
    const blocked=taken.some(s=>Date.parse(s.start_time)<Date.parse(shift.end_time)&&Date.parse(shift.start_time)<Date.parse(s.end_time));
    if(!blocked)taken.push(shift);
    const jobs=demoJobs(item.extras);
    const base=priceWithBands(shift,demoRules(date.slice(0,7)).Rules.Bands);
    const pay=Math.round(base.salary*100)+jobs.reduce((sum,j)=>sum+estimate(j,shift),0);
    return {date,item,shift,pay,blocked};
  });
}
