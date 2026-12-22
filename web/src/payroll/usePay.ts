import {useEffect,useState} from 'react';
import {request} from '../api/client';
import {demoRules} from './rules';
import type {Version,Rules} from './rules';

export function usePay(month:string,preview:boolean,refresh:()=>void){
 const [current,setCurrent]=useState<{key:string;v:Version}|null>(null);
 const [revision,retry]=useState(0);
 const [error,setError]=useState('');
 const key=month+String(preview);
 const path='/settings/payroll?month='+month;
 useEffect(()=>{
  const c=new AbortController();
  const load=async()=>preview?demoRules(month):await request<Version>(path,'GET',undefined,c.signal);
  load().then(v=>{if(!c.signal.aborted){setCurrent({key,v});setError('')}}).catch(()=>{if(!c.signal.aborted)setError('Не удалось получить настройки оплаты.')});
  return ()=>c.abort();
 },[key,path,month,preview,revision]);
 const value=current?.key===key?current.v:null;
 async function save(p:Rules){
  if(!value)throw Error('Обнови настройки');
  const v=preview?demoRules(month,p):await request<Version>(path,'PUT',{Rules:p,Version:value.Version});
  setCurrent(old=>old?.key===key?{key,v}:old);
  refresh();
  return v;
 }
 return {month,value,error,save,reload:()=>{setCurrent(null);setError('');retry(x=>x+1)}};
}
export type PayState=ReturnType<typeof usePay>;
