import type {Summary,Shift} from '../api';
import type {Report} from '../payroll/rules';
import {readOverview} from '../overview/summary';

export const kinds={advance:'Аванс',salary:'Зарплата',other:'Другая выплата'};
export type Payment={amount:number;date:string;kind:keyof typeof kinds;note:string};
export type Ledger={revision:number;goal:number;alert:boolean;payments:Payment[]};
const samples=new Map<string,Ledger>();
export function demoLedger(month:string,next?:Ledger):Ledger{
 const current=samples.get(month)??{revision:0,goal:0,alert:false,payments:[]};
 if(!next)return current;
 if(current.revision!==next.revision)throw Error('Обнови данные.');
 const updated={...next,revision:current.revision+1};
 samples.set(month,updated);
 return updated;
}
export function parseMoney(raw:string){
 const text=raw.trim().replace(',','.');
 if(!/^\d{1,9}(?:\.\d{1,2})?$/.test(text))throw Error('Введи сумму в рублях, например 12500,50.');
 const [part,tail='']=text.split('.');
 const amount=Number(part)*100+Number(tail.padEnd(2,'0'));
 if(amount<1||amount>10000000000)throw Error('Сумма должна быть от 0,01 до 100 000 000 ₽.');
 return amount;
}
export const rub=(n:number)=>new Intl.NumberFormat('ru-RU',{maximumFractionDigits:2}).format(n/100)+' ₽';
export function metrics(month:string,summary:(Summary&{payroll?:Report|null})|null,shifts:Shift[],ledger:Ledger,now=Date.now()){
 const overview=readOverview(month,summary);
 if(!overview)return null;
 const gross=Math.round(overview.actual*100);
 const forecast=Math.round(overview.planned*100);
 const net=summary?.payroll?.Actual.Net??gross;
 const paid=ledger.payments.reduce((a,p)=>a+p.amount,0);
 const left=Math.max(0,ledger.goal-gross);
 const done=shifts.filter(s=>Date.parse(s.end_time)<=now);
 const total=done.reduce((a,s)=>a+Math.round(s.salary*100),0);
 return {gross,forecast,net,paid,left,balance:net-paid,
  percent:ledger.goal?Math.min(100,Math.floor(gross*100/ledger.goal)):0,
  more:total>0?Math.ceil(left*done.length/total):null};
}
