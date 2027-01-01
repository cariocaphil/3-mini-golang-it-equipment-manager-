export function formatDate(value: string | null): string {
  if (!value) {
    return '';
  }
  return new Intl.DateTimeFormat('fr-FR', { dateStyle: 'medium' }).format(
    new Date(`${value}T00:00:00`),
  );
}

export function borrowerName(item: {
  borrowerFirstName: string | null;
  borrowerLastName: string | null;
}): string {
  return [item.borrowerFirstName, item.borrowerLastName].filter(Boolean).join(' ');
}
