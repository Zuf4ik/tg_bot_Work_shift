const zone = 'Asia/Yekaterinburg';
const dateFormatter = new Intl.DateTimeFormat('sv-SE', {timeZone: zone, year:'numeric', month:'2-digit', day:'2-digit'});
const timeFormatter = new Intl.DateTimeFormat('ru-RU', {timeZone: zone, hour:'2-digit', minute:'2-digit', hour12:false});

export const dayInUfa = (iso: string) => dateFormatter.format(new Date(iso));
export const timeInUfa = (iso: string) => timeFormatter.format(new Date(iso));
export const currentDay = () => dateFormatter.format(new Date());
export const currentMonth = () => currentDay().slice(0, 7);
export const monthLabel = (month: string) => {
  const [year, num] = month.split('-').map(Number);
  return new Intl.DateTimeFormat('ru-RU', {month:'long', year:'numeric',timeZone:'UTC'}).format(new Date(Date.UTC(year, num-1, 1)));
};
export const moveMonth = (month: string, delta: number) => {
  const [year, num] = month.split('-').map(Number);
  return new Date(Date.UTC(year,num-1+delta,1)).toISOString().slice(0,7);
};
export const moveDay = (day: string, delta: number) => {
  const [year, month, date] = day.split('-').map(Number);
  return new Date(Date.UTC(year,month-1,date+delta)).toISOString().slice(0,10);
};
export const monthCells = (month: string): Array<string|null> => {
  const [year,num] = month.split('-').map(Number);
  const first = new Date(Date.UTC(year,num-1,1));
  const offset = (first.getUTCDay()+6)%7;
  const daysCount = new Date(Date.UTC(year,num,0)).getUTCDate();
  return [...Array<null>(offset).fill(null), ...Array.from({length:daysCount},(_,i) => `${month}-${String(i+1).padStart(2,'0')}`)];
};
export const money = (value: number) => new Intl.NumberFormat('ru-RU', {maximumFractionDigits:2}).format(value) + ' ₽';
export const hours = (value: number) => new Intl.NumberFormat('ru-RU', {maximumFractionDigits:2}).format(value) + ' ч';
