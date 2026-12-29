import {request} from '../api/client';
import type {Snapshot} from '../components/templates';
import {expand} from './plan';
import type {Pattern} from './plan';

export type Batch={ticket:string;count:number;first:string;last:string};
export type Catalog={templates:Snapshot;last:Batch};
export type Selection={revision:number;days:{name:string;date:string}[]};
export type Projection={review:string;zone:string;batch:Batch;rows:{date:string;pay:number;hours:number;blocked:boolean}[]};
const endpoint='/schedule';
export async function catalog(signal:AbortSignal):Promise<Catalog>{
  const [templates,last]=await Promise.all([
    request<Snapshot>('/shift-templates','GET',undefined,signal),
    request<Batch>(endpoint,'GET',undefined,signal),
  ]);
  return {templates,last};
}
export function selection(pattern:Pattern,revision:number):Selection{
  return {revision,days:expand(pattern).map(({date,item})=>({date,name:item.name}))};
}
export function calculate(input:Selection){
  return request<Projection>(endpoint,'PUT',input);
}
export function create(input:Selection,review:string){
  return request<Projection>(endpoint,'POST',{...input,review});
}
export function cancelBatch(ticket:string){
  return request<void>(endpoint,'DELETE',{ticket});
}
