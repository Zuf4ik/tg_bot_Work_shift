import { useEffect } from 'react';
import { telegram, hasTelegramSession } from '../api';

export function useTelegram() {
  useEffect(() => {
    telegram?.ready();
    telegram?.expand();
  }, []);

  return {
    preview: !hasTelegramSession,
  };
}