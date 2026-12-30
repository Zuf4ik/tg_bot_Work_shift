import type { Shift } from '../api';

export type Band = { Name:string; Start:number; End:number; Percent:number; Active:boolean };
export type Award = { Name:string; Condition:'always'|'hours'|'norm'|'shifts'; Group:string; Target:number; Amount:number; Percent:number; Active:boolean; Manual:boolean; Confirmed:boolean; Once:boolean };
export type Rules = { Bands:Band[]; Awards:Award[]; Break:number; Norm:number; Overtime:number; Region:number; Deduction:number;
 RegionBase:boolean; RegionBands:boolean; RegionExtras:boolean; RegionAwards:boolean; RegionOvertime:boolean };
export type Version = { Rules:Rules; Version:string; Source:string; Calendar:number };
export type Line = {Name:string; Status:string; Progress:number; Amount:number; Paid:number};
export type Totals = {Hours:number; Count:number; Base:number; Bands:number; Extras:number; Overtime:number; Awards:number; Region:number; Total:number; Net:number; Withheld:number; Lines:Line[]};
export type Report = {Actual:Totals; Forecast:Totals; Norm:number};
export const newAward = ():Award => ({Name:'',Condition:'always',Group:'',Target:0,Amount:100000,Percent:0,Active:true,Manual:false,Confirmed:false,Once:false});
export function defaults():Rules{
 return {Bands:[{Name:'Вечерняя',Start:1320,End:0,Percent:2000,Active:true},{Name:'Ночная',Start:0,End:420,Percent:3000,Active:true}],
 Awards:[80,120,140,0].map((h,i)=>({...newAward(),Group:'Часы за месяц',Condition:h?'hours':'norm',Target:h?h*60:10000,Amount:[150000,300000,800000,1500000][i],Name:h?h+' часов':'Выполнение нормы'})),
 Break:30,Norm:0,Overtime:0,Region:0,Deduction:0,RegionBase:true,RegionBands:true,RegionExtras:false,RegionAwards:false,RegionOvertime:true};
}
export function problem(p:Rules){
 const valid=(x:number,max:number,min=0)=>Number.isInteger(x)&&x>=min&&x<=max;
 if(!valid(p.Norm,44640)||!valid(p.Break,360)||!valid(p.Deduction,10000)||!valid(p.Region,100000)||!valid(p.Overtime,100000))return 'Проверь норму, перерыв и проценты.';
 if(p.Region && !(p.RegionBase||p.RegionBands||p.RegionAwards||p.RegionOvertime||p.RegionExtras))return 'Выбери базу районной надбавки.';
 if(p.Bands.length>24||p.Awards.length>64)return 'Разрешено до 24 надбавок и 64 премий.';
 const used = new Set<number>();
 for(const b of p.Bands){
 if(!b.Name.trim()||!valid(b.Start,1439)||!valid(b.End,1439)||b.Start===b.End||!valid(b.Percent,100000,1))return 'Проверь название, время и процент надбавки.';
 if(b.Active)for(let i=b.Start;i!==b.End;i=(i+1)%1440){
 if(used.has(i))return 'Активные надбавки пересекаются. Измени время или отключи одну из них.';
 used.add(i);
 }
 }
 for(const a of p.Awards){
 const max={hours:44640,shifts:10000,norm:100000,always:0}[a.Condition];
 if(!a.Name.trim()||!valid(a.Target,max,max?1:0)||!valid(a.Amount,100000000)||!valid(a.Percent,100000)||(a.Amount>0)===(a.Percent>0))return 'Проверь название, порог и размер премии.';
 }
 return '';
}
const demo = new Map<string,Version>();
export function demoRules(month:string, p?:Rules):Version {
 if(p)demo.set(month,{Rules:structuredClone(p),Version:'demo',Source:month,Calendar:9600});
 const key=[...demo.keys()].filter(k=>k<=month).sort().pop();
 const value=key?demo.get(key):undefined;
 if(!value)return {Rules:defaults(),Version:'0',Source:'',Calendar:9600};
 const copy=structuredClone(value);
 if(copy.Source!==month)copy.Rules.Awards=copy.Rules.Awards.filter(a=>!a.Once).map(a=>({...a,Confirmed:false}));
 return copy;
}
const snapshots = new Map<number,Band[]>();
export function demoSnapshot(id:number,month:string,editing:boolean){
 if(!editing)snapshots.set(id,demoRules(month).Rules.Bands);
}
const cents=(x:number)=>Math.round(x*100+1e-8);
export function priced(s:Shift){
 return priceWithBands(s,snapshots.get(s.id)??defaults().Bands);
}
// Федеральные праздники РФ с 01.01.2027, как в service/holiday.go.
const holidaysRU = new Set([101,102,103,104,105,106,107,108,223,308,501,509,612,1104]);
export function isHolidayRU(year:number, month:number, day:number){
 return year>=2027 && holidaysRU.has(month*100+day);
}
export function priceWithBands(s:Shift,bands:Band[]){
 const fmt=new Intl.DateTimeFormat('en-GB',{timeZone:s.timezone,hourCycle:'h23',hour:'2-digit',minute:'2-digit'});
 const dateFmt=new Intl.DateTimeFormat('en-GB',{timeZone:s.timezone,year:'numeric',month:'2-digit',day:'2-digit'});
 let weighted=0, holidayMs=0;
 const start=Date.parse(s.start_time);
 const end=Date.parse(s.end_time);
 for(let ms=start;ms<end;ms=Math.floor(ms/60000)*60000+60000){
 const elapsed=Math.min(end,Math.floor(ms/60000)*60000+60000)-ms;
 const [day,month,year]=dateFmt.format(ms).split('/').map(Number);
 if(isHolidayRU(year,month,day))holidayMs+=elapsed;
 const [h,m]=fmt.format(ms).split(':').map(Number);
 const minute=h*60+m;
 const b=bands.find(x=>x.Active&&(x.Start<x.End?minute>=x.Start&&minute<x.End:minute>=x.Start||minute<x.End));
 if(b)weighted+=b.Percent*elapsed/60000;
 }
 const premium=holidayMs?cents((end-start-s.break_minutes*60000)/3600000*s.hourly_rate*holidayMs/(end-start)):0;
 return {...s,salary:(premium+cents(s.hours*s.hourly_rate)+cents(weighted*s.hourly_rate/600000))/100};
}
export function demoReport(month:string,shifts:Shift[],now=Date.now()):Report|undefined{
 const v=demoRules(month);
 if(!v.Source)return;
 const p=v.Rules;
 const Norm=p.Norm||v.Calendar;
 function totals(rows:Shift[]):Totals{
 const t:Totals={Hours:0,Count:0,Base:0,Bands:0,Extras:0,Overtime:0,Awards:0,Region:0,Total:0,Net:0,Withheld:0,Lines:[]};
 for(const s of [...rows].sort((a,b)=>Date.parse(a.start_time)-Date.parse(b.start_time))){
 t.Hours+=s.hours;t.Count++;
 const base=cents(s.hours*s.hourly_rate),pay=cents(priced(s).salary);
 t.Base+=base;t.Bands+=pay-base;t.Extras+=cents(s.salary)-pay;
 t.Overtime+=cents(Math.min(s.hours,Math.max(0,t.Hours-Norm/60))*s.hourly_rate*p.Overtime/10000);
 }
 const winners=new Map<string,Line>();
 for(const a of p.Awards.filter(x=>x.Active)){
 const ratio=a.Condition==='always'?1:a.Condition==='hours'?t.Hours*60/a.Target:a.Condition==='norm'?t.Hours*600000/Norm/a.Target:t.Count/a.Target;
 const Amount=a.Amount||Math.round(t.Base*a.Percent/10000);
 const line={Name:a.Name,Progress:Math.min(1,ratio),Amount,Paid:0,Status:'Порог не достигнут'};
 if(ratio+1e-10>=1){
 const key=a.Group.trim().toLowerCase(),prev=winners.get(key);
 if(a.Manual&&!a.Confirmed)line.Status='Ждёт подтверждения';
 else if(prev&&prev.Paid>=Amount)line.Status='Учтена другая премия';
 else{
 if(prev){prev.Paid=0;prev.Status='Учтена другая премия'}
 line.Paid=Amount;line.Status='Начислено';
 if(key)winners.set(key,line);
 }
 }
 t.Lines.push(line);
 }
 t.Awards=t.Lines.reduce((sum,x)=>sum+x.Paid,0);
 t.Region=Math.round(((p.RegionBase?t.Base:0)+(p.RegionBands?t.Bands:0)+(p.RegionAwards?t.Awards:0)+(p.RegionExtras?t.Extras:0)+(p.RegionOvertime?t.Overtime:0))*p.Region/10000);
 t.Total=t.Base+t.Bands+t.Extras+t.Awards+t.Overtime+t.Region;
 t.Withheld=Math.round(t.Total*p.Deduction/10000);t.Net=t.Total-t.Withheld;
 return t;
 }
 return {Norm,Actual:totals(shifts.filter(s=>Date.parse(s.end_time)<=now)),Forecast:totals(shifts)};
}
