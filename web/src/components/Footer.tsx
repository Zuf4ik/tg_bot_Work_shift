interface FooterProps {
  timezone?: string | null;
}

export function Footer({ timezone }: FooterProps) {
  return (
    <footer>
      WorkShift · Telegram Mini App
      {timezone && ` · ${timezone}`}
    </footer>
  );
}