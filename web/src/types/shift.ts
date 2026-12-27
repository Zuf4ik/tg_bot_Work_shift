export interface Shift {
  id: number;
  start_time: string;
  end_time: string;
  break_minutes: number;
  hourly_rate: number;
  hours: number;
  salary: number;
  timezone: string;
}

export interface ShiftDraft {
  extra_ids?: string[];
  start_time: string;
  end_time: string;
  break_minutes: number;
}
