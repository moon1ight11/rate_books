import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { api } from '../lib/api';
import { AddMyBookModal, EditMyBookModal } from '../components/MyBookForm';
import { useToast } from '../components/Toast';
import {
  Badge,
  Button,
  ConfirmModal,
  EmptyState,
  ErrorBanner,
  Field,
  Input,
  Loading,
  PageHeader,
  Pagination,
  Select,
} from '../components/ui';
import {
  authorName,
  coverUrl,
  cx,
  formatDate,
  plural,
  SORT_OPTIONS,
  STATUS_OPTIONS,
  statusLabel,
} from '../lib/utils';

const LIMIT = 10;

const EMPTY_FILTERS = {
  status: '',
  sort: '',
  genre_id: '',
  author_id: '',
  rating_from: '',
  rating_to: '',
  read_date_from: '',
  read_date_to: '',
};

export default function MyBooksPage() {
  const toast = useToast();
  const [searchInput, setSearchInput] = useState('');
  const [search, setSearch] = useState('');
  const [filters, setFilters] = useState(EMPTY_FILTERS);
  const [page, setPage] = useState(1);
  const [data, setData] = useState({ items: [], total: 0, page: 1, limit: LIMIT });
  const [genres, setGenres] = useState([]);
  const [authors, setAuthors] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [addOpen, setAddOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [deleting, setDeleting] = useState(null);
  const [busy, setBusy] = useState(false);
  const [filtersOpen, setFiltersOpen] = useState(false);

  useEffect(() => {
    api.genres.list().then((res) => setGenres(res?.items || [])).catch(() => { });
    api.authors
      .list({ limit: 100 })
      .then((res) => setAuthors(res?.items || []))
      .catch(() => { });
  }, []);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch(searchInput.trim());
      setPage(1);
    }, 350);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  const setFilter = (key) => (event) => {
    setFilters((current) => ({ ...current, [key]: event.target.value }));
    setPage(1);
  };

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.myBooks.list({
        search: search || undefined,
        status: filters.status || undefined,
        sort: filters.sort || undefined,
        genre_ids: filters.genre_id || undefined,
        author_id: filters.author_id || undefined,
        rating_from: filters.rating_from || undefined,
        rating_to: filters.rating_to || undefined,
        read_date_from: filters.read_date_from || undefined,
        read_date_to: filters.read_date_to || undefined,
        page,
        limit: LIMIT,
      });
      setData({
        items: res?.items || [],
        total: res?.total ?? 0,
        page: res?.page ?? page,
        limit: res?.limit ?? LIMIT,
      });
    } catch (err) {
      setError(err);
    } finally {
      setLoading(false);
    }
  }, [search, filters, page]);

  useEffect(() => {
    load();
  }, [load]);

  const removeRecord = async () => {
    if (!deleting) return;
    setBusy(true);
    try {
      await api.myBooks.remove(deleting.id);
      toast.success('Запись удалена');
      setDeleting(null);
      await load();
    } catch (err) {
      toast.error(err.message || 'Не удалось удалить запись');
    } finally {
      setBusy(false);
    }
  };

  const sortedAuthors = [...authors].sort((a, b) => authorName(a).localeCompare(authorName(b), 'ru'));

  return (
    <div>
      <PageHeader
        title="Мои книги"
        description={data.total > 0 ? `${data.total} ${plural(data.total, 'запись', 'записи', 'записей')}` : 'Ваш список чтения'}
        actions={<Button onClick={() => setAddOpen(true)}>+ Добавить книгу</Button>}
      />

      <div className="mb-4 space-y-3 rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200">
        <button
          type="button"
          onClick={() => setFiltersOpen((open) => !open)}
          className="flex w-full items-center justify-between text-sm font-medium text-indigo-600 md:hidden"
          aria-expanded={filtersOpen}
        >
          Фильтры
          <span aria-hidden="true">{filtersOpen ? '−' : '+'}</span>
        </button>
        <div className={cx('gap-3 sm:grid-cols-2 lg:grid-cols-4', filtersOpen ? 'grid' : 'hidden md:grid')}>
          <Field label="Поиск">
            <Input value={searchInput} onChange={(event) => setSearchInput(event.target.value)} placeholder="Название книги" />
          </Field>
          <Field label="Статус">
            <Select value={filters.status} onChange={setFilter('status')}>
              <option value="">Все статусы</option>
              {STATUS_OPTIONS.map((option) => (
                <option key={option.value} value={option.value}>
                  {option.label}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Сортировка">
            <Select value={filters.sort} onChange={setFilter('sort')}>
              {SORT_OPTIONS.map((option) => (
                <option key={option.value || 'default'} value={option.value}>
                  {option.label}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Жанр">
            <Select value={filters.genre_id} onChange={setFilter('genre_id')}>
              <option value="">Все жанры</option>
              {genres.map((genre) => (
                <option key={genre.id} value={genre.id}>
                  {genre.name}
                </option>
              ))}
            </Select>
          </Field>
        </div>

        <details className="group">
          <summary className="cursor-pointer text-sm font-medium text-indigo-600 hover:text-indigo-700">
            Дополнительные фильтры
          </summary>
          <div className="mt-3 grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            <Field label="Автор">
              <Select value={filters.author_id} onChange={setFilter('author_id')}>
                <option value="">Все авторы</option>
                {sortedAuthors.map((author) => (
                  <option key={author.id} value={author.id}>
                    {authorName(author)}
                  </option>
                ))}
              </Select>
            </Field>
            <Field label="Оценка от">
              <Input type="number" min="1" max="10" value={filters.rating_from} onChange={setFilter('rating_from')} />
            </Field>
            <Field label="Оценка до">
              <Input type="number" min="1" max="10" value={filters.rating_to} onChange={setFilter('rating_to')} />
            </Field>
            <Field label="Прочитано с">
              <Input type="date" value={filters.read_date_from} onChange={setFilter('read_date_from')} />
            </Field>
            <Field label="Прочитано по">
              <Input type="date" value={filters.read_date_to} onChange={setFilter('read_date_to')} />
            </Field>
            <div className="flex items-end">
              <Button
                variant="secondary"
                onClick={() => {
                  setFilters(EMPTY_FILTERS);
                  setSearchInput('');
                  setSearch('');
                  setPage(1);
                }}
              >
                Сбросить фильтры
              </Button>
            </div>
          </div>
        </details>
      </div>

      <ErrorBanner error={error} onRetry={load} className="mb-4" />

      {loading ? (
        <Loading />
      ) : data.items.length === 0 ? (
        <EmptyState
          title="Здесь пока пусто"
          description="Добавьте первую книгу — из каталога или создав новую."
          action={<Button onClick={() => setAddOpen(true)}>Добавить книгу</Button>}
        />
      ) : (
        <>
          <div className="divide-y divide-slate-100 rounded-xl bg-white shadow-sm ring-1 ring-slate-200">
            {data.items.map((record) => (
              <div key={record.id} className="flex flex-wrap gap-4 p-4 sm:flex-nowrap">
                <img
                  src={coverUrl(record.book)}
                  alt=""
                  className="h-24 w-[72px] shrink-0 rounded-lg bg-slate-100 object-cover"
                  onError={(event) => {
                    event.currentTarget.onerror = null;
                    event.currentTarget.src = '/static/placeholder.jpg';
                  }}
                />
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <Link
                      to={`/books/${record.book_id}`}
                      className="font-semibold text-slate-900 hover:text-indigo-700"
                    >
                      {record.book?.title || 'Без названия'}
                    </Link>
                    <Badge tone={record.status === 'read' ? 'green' : 'amber'}>{statusLabel(record.status)}</Badge>
                    {record.rating != null && <Badge tone="indigo">★ {record.rating}/10</Badge>}
                  </div>
                  <p className="mt-0.5 text-sm text-slate-500">{authorName(record.book?.author)}</p>
                  {record.read_date && (
                    <p className="mt-1 text-xs text-slate-400">Прочитано: {formatDate(record.read_date, record.read_date_precision)}</p>
                  )}
                  {record.comment && <p className="mt-2 text-sm text-slate-600">{record.comment}</p>}
                </div>
                <div className="flex shrink-0 gap-2 self-start">
                  <Button variant="secondary" size="sm" onClick={() => setEditing(record)}>
                    Изменить
                  </Button>
                  <Button variant="ghost" size="sm" onClick={() => setDeleting(record)}>
                    Удалить
                  </Button>
                </div>
              </div>
            ))}
          </div>
          <Pagination page={data.page || page} limit={data.limit || LIMIT} total={data.total} onChange={setPage} />
        </>
      )}

      <AddMyBookModal
        open={addOpen}
        genres={genres}
        authors={authors}
        onClose={() => setAddOpen(false)}
        onSaved={load}
      />

      <EditMyBookModal
        open={Boolean(editing)}
        record={editing}
        onClose={() => setEditing(null)}
        onSaved={load}
      />

      <ConfirmModal
        open={Boolean(deleting)}
        title="Удалить запись?"
        message={deleting?.book?.title ? `Книга «${deleting.book.title}» будет удалена из вашего списка.` : 'Запись будет удалена.'}
        busy={busy}
        onClose={() => setDeleting(null)}
        onConfirm={removeRecord}
      />
    </div>
  );
}
