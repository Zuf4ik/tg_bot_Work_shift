import { useEffect, useRef } from 'react';
import type { ReactNode } from 'react';

interface ModalProps {
  title: string;
  children: ReactNode;
  onClose: () => void;
  busy?: boolean;
  type?: 'error' | 'warning' | 'success';
}

export function Modal({
  title,
  children,
  onClose,
  busy = false,
  type = 'warning',
}: ModalProps) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;

    if (!dialog) return;

    if (!dialog.open) {
      dialog.showModal();
    }

    return () => {
      if (dialog.open) {
        dialog.close();
      }
    };
  }, []);

  return (
    <dialog
      ref={ref}
      className={`app-modal app-modal--${type}`}
      aria-label={title}
      onCancel={(event) => {
        event.preventDefault();

        if (!busy) onClose();
      }}
      onClick={(event) => {
        if (
          event.target === event.currentTarget &&
          !busy
        ) {
          onClose();
        }
      }}
    >
      <div className="app-modal-content">
        <div className="app-modal-icon">
          <svg
            width="28"
            height="28"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            {type === 'success' ? (
              <>
                <circle cx="12" cy="12" r="9" />
                <path d="m8 12 3 3 5-6" />
              </>
            ) : (
              <>
                <circle cx="12" cy="12" r="9" />
                <path d="M12 7v6M12 16h.01" />
              </>
            )}
          </svg>
        </div>

        <h2>{title}</h2>

        {children}
      </div>
    </dialog>
  );
}