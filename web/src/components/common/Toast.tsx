import { useEffect } from 'react';

interface ToastProps {
  message: string;
  onClose: () => void;
}

export function Toast({
  message,
  onClose,
}: ToastProps) {
  useEffect(() => {
    if (!message) return;

    const timer = window.setTimeout(
      onClose,
      3000,
    );

    return () => window.clearTimeout(timer);
  }, [message, onClose]);

  if (!message) return null;

  return (
    <div className="app-toast" role="status">
      <div className="toast-icon">
        ✓
      </div>

      <span>{message}</span>

      <button
        type="button"
        aria-label="Закрыть уведомление"
        onClick={onClose}
      >
        ×
      </button>
    </div>
  );
}