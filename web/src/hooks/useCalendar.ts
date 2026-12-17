import { useState } from 'react';

import {
  currentDay,
  currentMonth,
  moveMonth,
} from '../date';

export function useCalendar() {
  const [today] = useState(currentDay);
  const [month, setMonth] = useState(currentMonth);
  const [selectedDay, setSelectedDay] = useState(today);

  function changeMonth(delta: number) {
    const nextMonth = moveMonth(month, delta);

    if (nextMonth < '2020-01' || nextMonth > '2036-12') {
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