import { request } from './client';
import type { Shift, ShiftDraft } from '../types/shift';

export const shifts = (month: string, signal?: AbortSignal) =>
  request<Shift[]>(`/shifts?month=${encodeURIComponent(month)}`, 'GET', undefined, signal);

export const add = (draft: ShiftDraft) =>
  request<Shift>('/shifts', 'POST', draft);

export const edit = (id: number, draft: ShiftDraft) =>
  request<Shift>(`/shifts/${id}`, 'PUT', draft);

export const remove = (id: number) =>
  request<void>(`/shifts/${id}`, 'DELETE');
