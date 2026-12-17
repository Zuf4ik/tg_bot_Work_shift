import { Modal } from './Modal';

interface ErrorModalProps {
  message: string;
  onClose: () => void;
}

export function ErrorModal({
  message,
  onClose,
}: ErrorModalProps) {
  if (!message) return null;

  const overlap = message
    .toLowerCase()
    .includes('пересека');

  return (
    <Modal
      title={
        overlap
          ? 'Смены пересекаются'
          : 'Произошла ошибка'
      }
      type="error"
      onClose={onClose}
    >
      <p className="app-modal-message">
        {overlap
          ? 'В указанное время уже существует другая смена. Измени время начала или окончания.'
          : message}
      </p>

      <button
        type="button"
        className="modal-button modal-button-primary"
        onClick={onClose}
        autoFocus
      >
        Понятно
      </button>
    </Modal>
  );
}