import { request } from './client';

interface RateResponse {
  hourly_rate: number;
}

export function updateRate(hourlyRate: number) {
  return request<RateResponse>(
    '/settings/rate',
    'PUT',
    {
      hourly_rate: hourlyRate,
    },
  );
}