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

interface TimezoneResponse {
  timezone: string;
}

export function getTimezone(signal?: AbortSignal) {
  return request<TimezoneResponse>(
    '/settings/timezone',
    'GET',
    undefined,
    signal,
  );
}

export function updateTimezone(timezone: string) {
  return request<TimezoneResponse>(
    '/settings/timezone',
    'PUT',
    { timezone },
  );
}