export type Preset = { name:string; start:string; end:string; minutes:number };
const clock = /^([01]\d|2[0-3]):[0-5]\d$/;
const minute = (v:string) => Number(v.slice(0,2))*60 + Number(v.slice(3));
const key = (v:string) => v.trim().toLowerCase();
export function validate(p:Preset) {
  if (!p || typeof p.name !== 'string' || !p.name.trim() || p.name.length>40)
    return 'Введи название до 40 символов.';
  if (typeof p.start!=='string' || typeof p.end!=='string' || !clock.test(p.start) || !clock.test(p.end))
    return 'Проверь время начала и окончания.';
  const duration = (minute(p.end)-minute(p.start)+1440)%1440 || 1440;
  if (!Number.isInteger(p.minutes) || p.minutes<0 || p.minutes>360 || p.minutes>=duration)
    return 'Перерыв должен быть от 0 до 360 минут и короче смены.';
  return '';
}

export function checked(rows:Preset[]) {
  if (!Array.isArray(rows) || rows.some(p=>validate(p)) ||
      new Set(rows.map(p=>key(p.name))).size!==rows.length)
    throw Error('Проверь названия и параметры шаблонов. Названия должны быть уникальными.');
  return rows;
}

export const tones = {mint:'Мята',violet:'Сирень',blue:'Голубой',gold:'Золото',rose:'Розовый'};
export const icons = {sun:'День',moon:'Ночь',clock:'Часы',coffee:'Кофе',award:'Звезда'};
export type Template = Preset & {color:keyof typeof tones;icon:keyof typeof icons;extras:string[]};
export type Snapshot = {revision:number;items:Template[]};
export function preset(p:Preset):Template {
  return {name:p.name.trim(),start:p.start,end:p.end,minutes:p.minutes,color:'mint',icon:'clock',extras:[]};
}
export function legacy(owner:number):Template[] {
  if(!owner)return [];
  const raw=localStorage.getItem('workshift.templates.v1.'+owner);
  return checked(JSON.parse(raw??'[]')).map(preset);
}
export function candidates(rows:Template[],local:Template[]) {
  const names=new Set(rows.map(x=>key(x.name)));
  return local.filter(x=>!names.has(key(x.name)));
}
export function verify(rows:Template[]) {
  checked(rows);
  if(rows.length>100)throw Error('Можно сохранить до 100 шаблонов.');
  for(const p of rows){
    if(p.extras.length>12||new Set(p.extras).size!==p.extras.length)throw Error('Выбери до 12 разных работ.');
  }
}
let demo:Snapshot={revision:0,items:[]};
export function demoTemplates(change?:Snapshot):Snapshot {
  if(change){
    if(change.revision!==demo.revision)throw Error('Обнови шаблоны.');
    verify(change.items);
    demo={revision:demo.revision+1,items:change.items};
  }
  return demo;
}
