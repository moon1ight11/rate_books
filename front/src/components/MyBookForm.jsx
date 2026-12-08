import { useEffect, useMemo, useState } from 'react';
import { useAuth } from '../auth/AuthContext';
import { api } from '../lib/api';
import { authorName, coverUrl, dateInputValue, isPartialDate, STATUS_OPTIONS } from '../lib/utils';
import GenrePicker from './GenrePicker';
import { useToast } from './Toast';
import { Button, ErrorBanner, Field, Input, Loading, Modal, Select, Textarea } from './ui';

const EMPTY_META = { status: 'want_to_read', rating: '', read_date: '', comment: '' };

function MetaFields({ meta, setMeta }) {
  const update = (key) => (event) => setMeta((current) => ({ ...current, [key]: event.target.value }));

  return (
    <div className="space-y-4">
      <div className="grid gap-4 sm:grid-cols-2">
        <Field label="Статус">
          <Select value={meta.status} onChange={update('status')}>
            {STATUS_OPTIONS.map((option) => (
              <option key={option.value} value={option.value}>
                {option.label}
              </option>
            ))}
          </Select>
        </Field>
        {meta.status === 'read' && (
          <Field label="Оценка (1–10)">
            <Input type="number" min="1" max="10" value={meta.rating} onChange={update('rating')} />
          </Field>
        )}
      </div>
      {meta.status === 'read' && (
        <Field label="Дата прочтения" hint="ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД">
          <Input value={meta.read_date} onChange={update('read_date')} placeholder="2024" />
        </Field>
      )}
      <Field label="Комментарий" hint="Необязательно">
        <Textarea rows={3} value={meta.comment} onChange={update('comment')} placeholder="Впечатления о книге" />
      </Field>
    </div>
  );
}

function validateMeta(meta) {
  if (meta.status === 'read') {
    const rating = Number(meta.rating);
    if (!Number.isInteger(rating) || rating < 1 || rating > 10) return 'Для прочитанной книги нужна оценка от 1 до 10';
    if (meta.read_date.trim() && !isPartialDate(meta.read_date.trim())) {
      return 'Дата прочтения: ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД';
    }
  }
  return null;
}

export function AddMyBookModal({ open, onClose, book, onSaved, genres = [], authors = [] }) {
  const { user } = useAuth();
  const toast = useToast();
  const [mode, setMode] = useState('new');
  const [selectedBook, setSelectedBook] = useState(null);
  const [search, setSearch] = useState('');
  const [results, setResults] = useState([]);
  const [searchLoading, setSearchLoading] = useState(false);
  const [meta, setMeta] = useState(EMPTY_META);
  const [newBook, setNewBook] = useState({
    title: '',
    authorMode: 'existing',
    authorId: '',
    first_name: '',
    last_name: '',
    release_date: '',
    genreIds: [],
  });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  const sortedAuthors = useMemo(
    () => [...authors].sort((a, b) => authorName(a).localeCompare(authorName(b), 'ru')),
    [authors],
  );

  useEffect(() => {
    if (!open) return;
    setMode(book ? 'existing' : user?.is_admin ? 'existing' : 'new');
    setSelectedBook(book || null);
    setSearch('');
    setResults([]);
    setMeta(EMPTY_META);
    setNewBook({
      title: '',
      authorMode: 'existing',
      authorId: '',
      first_name: '',
      last_name: '',
      release_date: '',
      genreIds: [],
    });
    setError(null);
  }, [open, book, user?.is_admin]);

  useEffect(() => {
    if (open && mode === 'new' && !newBook.authorId && authors.length) {
      setNewBook((current) => ({ ...current, authorId: authors[0].id }));
    }
  }, [open, mode, newBook.authorId, authors]);

  useEffect(() => {
    if (!open || mode !== 'existing' || book) return undefined;
    let cancelled = false;
    setSearchLoading(true);
    const timer = window.setTimeout(async () => {
      try {
        const data = await api.books.list({ search: search.trim() || undefined, page: 1, limit: 20 });
        if (!cancelled) setResults(data?.items || []);
      } catch (err) {
        if (!cancelled) setError(err);
      } finally {
        if (!cancelled) setSearchLoading(false);
      }
    }, 300);
    return () => {
      cancelled = true;
      window.clearTimeout(timer);
    };
  }, [open, mode, book, search]);

  const setNewField = (key) => (event) => setNewBook((current) => ({ ...current, [key]: event.target.value }));

  const submit = async (event) => {
    event.preventDefault();
    setError(null);

    const metaError = validateMeta(meta);
    if (metaError) {
      setError(new Error(metaError));
      return;
    }

    const payload = { status: meta.status };
    if (meta.status === 'read') {
      payload.rating = Number(meta.rating);
      payload.read_date = meta.read_date.trim();
    }
    if (meta.comment.trim()) payload.comment = meta.comment.trim();

    if (mode === 'existing') {
      if (!selectedBook) {
        setError(new Error('Выберите книгу из списка'));
        return;
      }
      payload.book_id = selectedBook.id;
    } else {
      if (!newBook.title.trim()) {
        setError(new Error('Укажите название книги'));
        return;
      }
      if (newBook.release_date.trim() && !isPartialDate(newBook.release_date.trim())) {
        setError(new Error('Дата издания: ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД'));
        return;
      }
      const newPayload = {
        title: newBook.title.trim(),
        release_date: newBook.release_date.trim(),
        genre_ids: newBook.genreIds,
      };
      if (newBook.authorMode === 'new') {
        if (!newBook.first_name.trim() || !newBook.last_name.trim()) {
          setError(new Error('Для нового автора нужны имя и фамилия'));
          return;
        }
        newPayload.new_author = {
          first_name: newBook.first_name.trim(),
          last_name: newBook.last_name.trim(),
        };
      } else {
        if (!newBook.authorId) {
          setError(new Error('Выберите автора'));
          return;
        }
        newPayload.author_id = newBook.authorId;
      }
      payload.new_book = newPayload;
    }

    setBusy(true);
    try {
      const saved = await api.myBooks.add(payload);
      toast.success('Книга добавлена');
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
      title="Добавить книгу"
      size="lg"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button type="submit" form="add-my-book-form" disabled={busy}>
            {busy ? 'Добавление…' : 'Добавить'}
          </Button>
        </>
      }
    >
      <form id="add-my-book-form" onSubmit={submit} className="space-y-5">
        <ErrorBanner error={error} />

        {book ? (
          <div className="flex items-center gap-3 rounded-lg bg-slate-50 p-3">
            <img
              src={coverUrl(book)}
              alt=""
              className="h-16 w-12 rounded object-cover"
              onError={(event) => {
                event.currentTarget.onerror = null;
                event.currentTarget.src = '/static/placeholder.jpg';
              }}
            />
            <div>
              <p className="font-medium text-slate-900">{book.title}</p>
              <p className="text-sm text-slate-500">{authorName(book.author)}</p>
            </div>
          </div>
        ) : (
          <>
            <div className="flex gap-2 rounded-lg bg-slate-100 p-1">
              <button
                type="button"
                onClick={() => setMode('existing')}
                className={`flex-1 rounded-md px-3 py-1.5 text-sm font-medium transition ${
                  mode === 'existing' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-600'
                }`}
              >
                Из каталога
              </button>
              <button
                type="button"
                onClick={() => setMode('new')}
                className={`flex-1 rounded-md px-3 py-1.5 text-sm font-medium transition ${
                  mode === 'new' ? 'bg-white text-slate-900 shadow-sm' : 'text-slate-600'
                }`}
              >
                Новая книга
              </button>
            </div>

            {mode === 'existing' ? (
              <div className="space-y-3">
                <Input
                  value={search}
                  onChange={(event) => setSearch(event.target.value)}
                  placeholder="Поиск книги по названию"
                />
                <div className="max-h-60 space-y-1 overflow-y-auto rounded-lg border border-slate-200 p-1">
                  {searchLoading && <Loading label="Поиск…" />}
                  {!searchLoading && results.length === 0 && (
                    <p className="px-3 py-4 text-sm text-slate-500">
                      Ничего не найдено. Добавьте книгу через вкладку «Новая книга».
                    </p>
                  )}
                  {!searchLoading &&
                    results.map((item) => (
                      <button
                        key={item.id}
                        type="button"
                        onClick={() => setSelectedBook(item)}
                        className={`flex w-full items-center gap-3 rounded-md px-3 py-2 text-left transition ${
                          selectedBook?.id === item.id ? 'bg-indigo-50 ring-1 ring-indigo-200' : 'hover:bg-slate-50'
                        }`}
                      >
                        <img
                          src={coverUrl(item)}
                          alt=""
                          className="h-12 w-9 rounded object-cover"
                          onError={(event) => {
                            event.currentTarget.onerror = null;
                            event.currentTarget.src = '/static/placeholder.jpg';
                          }}
                        />
                        <span className="min-w-0">
                          <span className="block truncate text-sm font-medium text-slate-900">{item.title}</span>
                          <span className="block truncate text-xs text-slate-500">{authorName(item.author)}</span>
                        </span>
                      </button>
                    ))}
                </div>
              </div>
            ) : (
              <div className="space-y-4">
                <Field label="Название">
                  <Input value={newBook.title} onChange={setNewField('title')} placeholder="Новая книга" />
                </Field>
                <Field label="Автор">
                  <div className="space-y-2">
                    <Select
                      value={newBook.authorMode === 'new' ? '__new__' : newBook.authorId}
                      onChange={(event) => {
                        if (event.target.value === '__new__') {
                          setNewBook((current) => ({ ...current, authorMode: 'new' }));
                        } else {
                          setNewBook((current) => ({ ...current, authorMode: 'existing', authorId: event.target.value }));
                        }
                      }}
                    >
                      <option value="">— выберите автора —</option>
                      {sortedAuthors.map((author) => (
                        <option key={author.id} value={author.id}>
                          {authorName(author)}
                        </option>
                      ))}
                      <option value="__new__">+ Новый автор</option>
                    </Select>
                    {newBook.authorMode === 'new' && (
                      <div className="grid gap-2 sm:grid-cols-2">
                        <Input
                          value={newBook.last_name}
                          onChange={setNewField('last_name')}
                          placeholder="Фамилия"
                        />
                        <Input value={newBook.first_name} onChange={setNewField('first_name')} placeholder="Имя" />
                      </div>
                    )}
                  </div>
                </Field>
                <Field label="Дата издания" hint="ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД">
                  <Input value={newBook.release_date} onChange={setNewField('release_date')} placeholder="1869" />
                </Field>
                <Field label="Жанры">
                  <GenrePicker
                    genres={genres}
                    value={newBook.genreIds}
                    onChange={(genreIds) => setNewBook((current) => ({ ...current, genreIds }))}
                  />
                </Field>
              </div>
            )}
          </>
        )}

        <div className="border-t border-slate-200 pt-4">
          <MetaFields meta={meta} setMeta={setMeta} />
        </div>
      </form>
    </Modal>
  );
}

export function EditMyBookModal({ open, onClose, record, onSaved }) {
  const toast = useToast();
  const [meta, setMeta] = useState(EMPTY_META);
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    if (!open || !record) return;
    setMeta({
      status: record.status || 'want_to_read',
      rating: record.rating ?? '',
      read_date: record.read_date ? dateInputValue(record.read_date, record.read_date_precision) : '',
      comment: record.comment || '',
    });
    setError(null);
  }, [open, record]);

  const submit = async (event) => {
    event.preventDefault();
    setError(null);

    const metaError = validateMeta(meta);
    if (metaError) {
      setError(new Error(metaError));
      return;
    }

    const payload = { status: meta.status };
    if (meta.status === 'read') {
      payload.rating = Number(meta.rating);
      payload.read_date = meta.read_date.trim();
    } else {
      payload.clear_rating = true;
      payload.clear_read_date = true;
    }
    if (meta.comment.trim()) {
      payload.comment = meta.comment.trim();
    } else {
      payload.clear_comment = true;
    }

    setBusy(true);
    try {
      const saved = await api.myBooks.update(record.id, payload);
      toast.success('Запись обновлена');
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
      title="Редактировать запись"
      size="lg"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button type="submit" form="edit-my-book-form" disabled={busy}>
            {busy ? 'Сохранение…' : 'Сохранить'}
          </Button>
        </>
      }
    >
      <form id="edit-my-book-form" onSubmit={submit} className="space-y-5">
        <ErrorBanner error={error} />
        {record?.book && (
          <div className="flex items-center gap-3 rounded-lg bg-slate-50 p-3">
            <img
              src={coverUrl(record.book)}
              alt=""
              className="h-16 w-12 rounded object-cover"
              onError={(event) => {
                event.currentTarget.onerror = null;
                event.currentTarget.src = '/static/placeholder.jpg';
              }}
            />
            <div>
              <p className="font-medium text-slate-900">{record.book.title}</p>
              <p className="text-sm text-slate-500">{authorName(record.book.author)}</p>
            </div>
          </div>
        )}
        <MetaFields meta={meta} setMeta={setMeta} />
      </form>
    </Modal>
  );
}
