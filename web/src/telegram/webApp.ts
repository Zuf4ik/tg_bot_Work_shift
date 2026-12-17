interface TelegramWebApp {
  initData: string;
  ready: () => void;
  expand: () => void;
  colorScheme?: 'dark' | 'light';
}

declare global {
  interface Window { Telegram?: { WebApp?: TelegramWebApp } }
}

export const telegram = window.Telegram?.WebApp;
export const hasTelegramSession = Boolean(telegram?.initData);
