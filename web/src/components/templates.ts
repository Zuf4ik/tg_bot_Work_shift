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

let demo:Preset[]=[];
function storageKey(owner:number) {
  if (!Number.isSafeInteger(owner) || owner<=0) throw Error('Не удалось определить пользователя.');
  return 'workshift.templates.v1.'+owner;
}
export function readTemplates(owner:number):Preset[] {
  return owner===0 ? demo : checked(JSON.parse(localStorage.getItem(storageKey(owner)) ?? '[]'));
}
export function writeTemplates(owner:number, before:Preset[], after:Preset[]) {
  checked(after);
  if (JSON.stringify(readTemplates(owner))!==JSON.stringify(before))
    throw Error('Шаблоны изменились. Открой окно заново.');
  if (owner===0) demo=after;
  else localStorage.setItem(storageKey(owner),JSON.stringify(after));
}
