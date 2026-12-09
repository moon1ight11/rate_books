export function cx(...parts) {
  return parts.filter(Boolean).join(' ');
}

export const STATUS_LABELS = {
  want_to_read: 'Хочу прочитать',
  read: 'Прочитана',
};

export const STATUS_OPTIONS = [
  { value: 'want_to_read', label: STATUS_LABELS.want_to_read },
  { value: 'read', label: STATUS_LABELS.read },
];

export const SORT_OPTIONS = [
  { value: '', label: 'По рейтингу (убыв.)' },
  { value: 'rating_asc', label: 'По рейтингу (возр.)' },
  { value: 'read_date_desc', label: 'По дате прочтения (новые)' },
  { value: 'read_date_asc', label: 'По дате прочтения (старые)' },
  { value: 'title_asc', label: 'По названию (А-Я)' },
  { value: 'title_desc', label: 'По названию (Я-А)' },
  { value: 'author_asc', label: 'По автору (А-Я)' },
  { value: 'author_desc', label: 'По автору (Я-А)' },
  { value: 'created_at_desc', label: 'По дате добавления' },
];

export function statusLabel(status) {
  return STATUS_LABELS[status] || status || '—';
}

export function formatDate(value, precision) {
  if (!value) return '—';
  const s = String(value);
  if (precision === 'year') return `${s.slice(0, 4)} г.`;
  if (precision === 'month') return `${s.slice(5, 7)}.${s.slice(0, 4)}`;
  return s.slice(0, 10);
}

export function dateInputValue(value, precision) {
  if (!value) return '';
  const s = String(value);
  if (precision === 'year') return s.slice(0, 4);
  if (precision === 'month') return s.slice(0, 7);
  return s.slice(0, 10);
}

export function isPartialDate(value) {
  return /^\d{4}(-\d{2}(-\d{2})?)?$/.test(value);
}

export function formatDateTime(value) {
  if (!value) return '—';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? String(value) : date.toLocaleString('ru-RU');
}

export function formatYear(value) {
  const date = formatDate(value);
  return date === '—' ? date : date.slice(0, 4);
}

export function formatNumber(value, digits = 2) {
  return typeof value === 'number' && Number.isFinite(value) ? value.toFixed(digits) : '—';
}

export function authorName(author) {
  if (!author) return 'Неизвестный автор';
  return [author.last_name, author.first_name, author.middle_name].filter(Boolean).join(' ') || 'Без имени';
}

export function coverUrl(book) {
  return book?.cover_path || '/static/placeholder.jpg';
}

export function plural(count, one, few, many) {
  const n = Math.abs(count) % 100;
  const n1 = n % 10;
  if (n > 10 && n < 20) return many;
  if (n1 > 1 && n1 < 5) return few;
  if (n1 === 1) return one;
  return many;
}

export function errorMessage(err) {
  if (!err) return '';
  return err.message || 'Неизвестная ошибка';
}
