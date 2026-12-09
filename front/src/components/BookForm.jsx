import { useEffect, useMemo, useState } from 'react';
import { api } from '../lib/api';
import { authorName, dateInputValue, isPartialDate } from '../lib/utils';
import GenrePicker from './GenrePicker';
import { useToast } from './Toast';
import { Button, ErrorBanner, Field, Input, Modal, Select } from './ui';

export default function BookForm({ open, onClose, book, genres = [], authors = [], onSaved }) {
  const toast = useToast();
  const [title, setTitle] = useState('');
  const [authorId, setAuthorId] = useState('');
  const [releaseDate, setReleaseDate] = useState('');
  const [genreIds, setGenreIds] = useState([]);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  const isEdit = Boolean(book);

  useEffect(() => {
    if (!open) return;
    setTitle(book?.title || '');
    setAuthorId(book?.author_id || '');
    setReleaseDate(book?.release_date ? dateInputValue(book.release_date, book.release_date_precision) : '');
    setGenreIds((book?.genres || []).map((genre) => genre.id));
    setError(null);
  }, [open, book]);

  useEffect(() => {
    if (open && !isEdit && !authorId && authors.length) setAuthorId(authors[0].id);
  }, [open, isEdit, authorId, authors]);

  const sortedAuthors = useMemo(
    () => [...authors].sort((a, b) => authorName(a).localeCompare(authorName(b), 'ru')),
    [authors],
  );

  const submit = async (event) => {
    event.preventDefault();
    setError(null);
    if (!title.trim()) return setError(new Error('Укажите название книги'));
    if (!authorId) return setError(new Error('Выберите автора'));
    if (releaseDate.trim() && !isPartialDate(releaseDate.trim())) {
      return setError(new Error('Дата издания: ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД'));
    }

    const payload = {
      title: title.trim(),
      author_id: authorId,
      release_date: releaseDate.trim(),
      genre_ids: genreIds,
    };

    setBusy(true);
    try {
      const saved = isEdit ? await api.books.update(book.id, payload) : await api.books.create(payload);
      toast.success(isEdit ? 'Книга обновлена' : 'Книга создана');
      onSaved?.(saved);
      onClose?.();
    } catch (err) {
      setError(err);
    } finally {
      setBusy(false);
    }
  };

  return (
    <Modal
      open={open}
      onClose={busy ? undefined : onClose}
      title={isEdit ? 'Редактировать книгу' : 'Новая книга'}
      size="lg"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button type="submit" form="book-form" disabled={busy}>
            {busy ? 'Сохранение…' : 'Сохранить'}
          </Button>
        </>
      }
    >
      <form id="book-form" onSubmit={submit} className="space-y-4">
        <ErrorBanner error={error} />
        <Field label="Название">
          <Input value={title} onChange={(event) => setTitle(event.target.value)} placeholder="Война и мир" autoFocus />
        </Field>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Автор">
            <Select value={authorId} onChange={(event) => setAuthorId(event.target.value)}>
              <option value="">— выберите автора —</option>
              {sortedAuthors.map((author) => (
                <option key={author.id} value={author.id}>
                  {authorName(author)}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Дата издания" hint="ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД">
            <Input
              value={releaseDate}
              onChange={(event) => setReleaseDate(event.target.value)}
              placeholder="1869"
            />
          </Field>
        </div>
        <Field label="Жанры">
          <GenrePicker genres={genres} value={genreIds} onChange={setGenreIds} />
        </Field>
      </form>
    </Modal>
  );
}
