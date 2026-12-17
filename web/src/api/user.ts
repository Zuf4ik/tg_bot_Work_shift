import { request } from './client';
import type { CurrentUser } from '../types/user';

export const me = (signal?: AbortSignal) =>
  request<CurrentUser>('/me', 'GET', undefined, signal);
