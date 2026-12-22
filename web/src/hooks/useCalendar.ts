import { useEffect, useRef, useState } from 'react';

import {
  currentDay,
  currentMonth,
  moveMonth,
  DEFAULT_TIMEZONE,
} from '../date';

export function useCalendar(
  timezone = DEFAULT_TIMEZONE,
) {
  const today = currentDay(timezone);

  const [month, setMonth] = useState(
    () => currentMonth(timezone),
  );

  const [selectedDay, setSelectedDay] = useState(today);

  const previousToday = useRef(today);

  useEffect(() => {
    const oldToday = previousToday.current;

    if (oldToday === today) return;

    previousToday.current = today;

    if (selectedDay === oldToday) {
      setSelectedDay(today);
      setMonth(today.slice(0, 7));
    }
  }, [today, selectedDay]);

  function changeMonth(delta: number) {
    const nextMonth = moveMonth(month, delta);

    if (nextMonth < '2020-01' ||
        nextMonth > '2036-12') {
      return;
    }

    setMonth(nextMonth);
    setSelectedDay(`${nextMonth}-01`);
  }

  return {
    today,
    month,
    selectedDay,
    setMonth,
    setSelectedDay,
    changeMonth,
  };
}