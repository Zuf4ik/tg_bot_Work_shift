import { me } from './user';
import { shifts, add, edit, remove } from './shifts';
import { summary } from './summary';
import { updateRate } from './settings';

export type { CurrentUser } from '../types/user';
export type { Shift, ShiftDraft } from '../types/shift';
export type { Summary } from '../types/summary';

export {
  telegram,
  hasTelegramSession,
} from '../telegram/webApp';

export const client = {
  me,
  shifts,
  summary,
  add,
  edit,
  remove,
  updateRate,
};