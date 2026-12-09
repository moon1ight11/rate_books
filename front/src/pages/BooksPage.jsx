import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { api } from '../lib/api';
import BookCard from '../components/BookCard';
import BookForm from '../components/BookForm';
import {
  Button,
  EmptyState,
  ErrorBanner,
  Field,
  Input,
  Loading,
  PageHeader,
  Pagination,
  Select,
} from '../components/ui';
import { authorName, cx, plural } from '../lib/utils';

const LIMIT = 12;

export default function BooksPage() {
  const { user } = useAuth();
  const navigate = useNavigate();
  const [searchInput, setSearchInput] = useState('');
  const [search, setSearch] = useState('');
  const [genreId, setGenreId] = useState('');
  const [authorId, setAuthorId] = useState('');
  const [page, setPage] = useState(1);
  const [data, setData] = useState({ items: [], total: 0, page: 1, limit: LIMIT });
  const [genres, setGenres] = useState([]);
  const [authors, setAuthors] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [createOpen, setCreateOpen] = useState(false);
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

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.books.list({
        search: search || undefined,
        genre_id: genreId || undefined,
        author_id: authorId || undefined,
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
  }, [search, genreId, authorId, page]);

  useEffect(() => {
    load();
  }, [load]);

  const sortedAuthors = [...authors].sort((a, b) => authorName(a).localeCompare(authorName(b), 'ru'));

  return (
    <div>
      <PageHeader
        title="Каталог книг"
        description={
          data.total > 0
            ? `${data.total} ${plural(data.total, 'книга', 'книги', 'книг')} в каталоге`
            : 'Книги, доступные вам'
        }
        actions={
          user?.is_admin && (
            <Button onClick={() => setCreateOpen(true)}>+ Добавить книгу</Button>
          )
        }
      />

      <div className="mb-5 rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200">
        <button
          type="button"
          onClick={() => setFiltersOpen((open) => !open)}
          className="flex w-full items-center justify-between text-sm font-medium text-indigo-600 md:hidden"
          aria-expanded={filtersOpen}
        >
          Фильтры
          <span aria-hidden="true">{filtersOpen ? '−' : '+'}</span>
        </button>
        <div className={cx('gap-3 sm:grid-cols-3', filtersOpen ? 'mt-3 grid' : 'mt-3 hidden md:grid')}>
          <Field label="Поиск">
            <Input
              value={searchInput}
              onChange={(event) => setSearchInput(event.target.value)}
              placeholder="Название книги"
            />
          </Field>
          <Field label="Жанр">
            <Select
              value={genreId}
              onChange={(event) => {
                setGenreId(event.target.value);
                setPage(1);
              }}
            >
              <option value="">Все жанры</option>
              {genres.map((genre) => (
                <option key={genre.id} value={genre.id}>
                  {genre.name}
                </option>
              ))}
            </Select>
          </Field>
          <Field label="Автор">
            <Select
              value={authorId}
              onChange={(event) => {
                setAuthorId(event.target.value);
                setPage(1);
              }}
            >
              <option value="">Все авторы</option>
              {sortedAuthors.map((author) => (
                <option key={author.id} value={author.id}>
                  {authorName(author)}
                </option>
              ))}
            </Select>
          </Field>
        </div>
      </div>

      <ErrorBanner error={error} onRetry={load} className="mb-5" />

      {loading ? (
        <Loading />
      ) : data.items.length === 0 ? (
        <EmptyState
          title="Книг не найдено"
          description={
            'Попробуйте изменить фильтры или добавьте новую книгу в «Мои книги».'
          }
          action={<Button onClick={() => navigate('/my-books')}>Перейти к моим книгам</Button>}
        />
      ) : (
        <>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {data.items.map((book) => (
              <BookCard key={book.id} book={book} />
            ))}
          </div>
          <Pagination page={data.page || page} limit={data.limit || LIMIT} total={data.total} onChange={setPage} />
        </>
      )}

      <p className="mt-6 text-center text-sm text-slate-400">
        Нужна книга, которой нет в каталоге?{' '}
        <Link to="/my-books" className="font-medium text-indigo-600 hover:text-indigo-700">
          Добавьте её в своих книгах
        </Link>
      </p>

      <BookForm
        open={createOpen}
        onClose={() => setCreateOpen(false)}
        genres={genres}
        authors={authors}
        onSaved={load}
      />
    </div>
  );
}
