import { Modal } from './Modal';

interface ConfirmModalProps {
  title: string;
  message: string;
  confirmText?: string;
  busy?: boolean;
  onConfirm: () => void;
  onClose: () => void;
}

export function ConfirmModal({
  title,
  message,
  confirmText = 'Подтвердить',
  busy = false,
  onConfirm,
  onClose,
}: ConfirmModalProps) {
  return (
    <Modal
      title={title}
      type="warning"
      busy={busy}
      onClose={onClose}
    >
      <p className="app-modal-message">
        {message}
      </p>

      <div className="modal-actions">
        <button
          type="button"
          className="modal-button modal-button-secondary"
          disabled={busy}
          onClick={onClose}
          autoFocus
        >
          Отмена
        </button>

        <button
          type="button"
          className="modal-button modal-button-danger"
          disabled={busy}
          onClick={onConfirm}
        >
          {busy ? 'Выполняется…' : confirmText}
        </button>
      </div>
    </Modal>
  );
}