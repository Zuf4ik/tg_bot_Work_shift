import { request } from './client';
import type { Summary } from '../types/summary';

export const summary = (month: string, signal?: AbortSignal) =>
  request<Summary>(`/summary?month=${encodeURIComponent(month)}`, 'GET', undefined, signal);
