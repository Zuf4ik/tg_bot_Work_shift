interface ErrorMessageProps {
  message: string;
  onClose: () => void;
}

export function ErrorMessage({
  message,
  onClose,
}: ErrorMessageProps) {
  if (!message) {
    return null;
  }

  return (
    <div role="alert" className="error">
      <span>{message}</span>

      <button
        aria-label="Закрыть ошибку"
        onClick={onClose}
      >
        ×
      </button>
    </div>
  );
}