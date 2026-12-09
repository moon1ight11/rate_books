import { useCallback, useEffect, useState } from 'react';
import { api } from '../lib/api';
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
import { authorName, formatDateTime } from '../lib/utils';

const USERS_LIMIT = 10;

function StatTile({ label, value }) {
  return (
    <div className="rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200">
      <p className="text-xs uppercase tracking-wide text-slate-400">{label}</p>
      <p className="mt-1 text-2xl font-semibold text-slate-900">{value ?? '—'}</p>
    </div>
  );
}

export default function AdminPage() {
  const toast = useToast();

  const [stats, setStats] = useState(null);
  const [statsError, setStatsError] = useState(null);

  const [searchInput, setSearchInput] = useState('');
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);
  const [users, setUsers] = useState({ items: [], total: 0, page: 1, limit: USERS_LIMIT });
  const [usersLoading, setUsersLoading] = useState(true);
  const [usersError, setUsersError] = useState(null);
  const [deletingUser, setDeletingUser] = useState(null);
  const [deleteBusy, setDeleteBusy] = useState(false);

  const [authors, setAuthors] = useState([]);
  const [merge, setMerge] = useState({ primary_author_id: '', duplicate_author_id: '' });
  const [mergeError, setMergeError] = useState(null);
  const [mergeBusy, setMergeBusy] = useState(false);

  const [books, setBooks] = useState([]);
  const [mergeBooks, setMergeBooks] = useState({ primary_book_id: '', duplicate_book_id: '' });
  const [mergeBooksError, setMergeBooksError] = useState(null);
  const [mergeBooksBusy, setMergeBooksBusy] = useState(false);

  const loadStats = useCallback(async () => {
    setStatsError(null);
    try {
      setStats(await api.admin.stats());
    } catch (err) {
      setStatsError(err);
    }
  }, []);

  const loadUsers = useCallback(async () => {
    setUsersLoading(true);
    setUsersError(null);
    try {
      const res = await api.users.list({ search: search || undefined, page, limit: USERS_LIMIT });
      setUsers({
        items: res?.items || [],
        total: res?.total ?? 0,
        page: res?.page ?? page,
        limit: res?.limit ?? USERS_LIMIT,
      });
    } catch (err) {
      setUsersError(err);
    } finally {
      setUsersLoading(false);
    }
  }, [search, page]);

  const loadAuthors = useCallback(async () => {
    try {
      const res = await api.authors.list({ limit: 100 });
      setAuthors(res?.items || []);
    } catch {
      setAuthors([]);
    }
  }, []);

  const loadBooks = useCallback(async () => {
    try {
      const res = await api.books.list({ limit: 100 });
      setBooks(res?.items || []);
    } catch {
      setBooks([]);
    }
  }, []);

  useEffect(() => {
    loadStats();
    loadAuthors();
    loadBooks();
  }, [loadStats, loadAuthors, loadBooks]);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setSearch(searchInput.trim());
      setPage(1);
    }, 350);
    return () => window.clearTimeout(timer);
  }, [searchInput]);

  const removeUser = async () => {
    if (!deletingUser) return;
    setDeleteBusy(true);
    try {
      await api.users.remove(deletingUser.id);
      toast.success('Пользователь удалён');
      setDeletingUser(null);
      await Promise.all([loadUsers(), loadStats()]);
    } catch (err) {
      toast.error(err.message || 'Не удалось удалить пользователя');
    } finally {
      setDeleteBusy(false);
    }
  };

  const submitMerge = async (event) => {
    event.preventDefault();
    setMergeError(null);
    if (!merge.primary_author_id || !merge.duplicate_author_id) {
      setMergeError(new Error('Выберите обоих авторов'));
      return;
    }
    if (merge.primary_author_id === merge.duplicate_author_id) {
      setMergeError(new Error('Авторы должны различаться'));
      return;
    }
    setMergeBusy(true);
    try {
      const res = await api.authors.merge(merge);
      toast.success(
        `Авторы объединены: перенесено книг — ${res?.books_moved ?? 0}, объединено — ${res?.books_merged ?? 0}`,
      );
      setMerge({ primary_author_id: '', duplicate_author_id: '' });
      await Promise.all([loadAuthors(), loadStats()]);
    } catch (err) {
      setMergeError(err);
    } finally {
      setMergeBusy(false);
    }
  };

  const sortedAuthors = [...authors].sort((a, b) => authorName(a).localeCompare(authorName(b), 'ru'));
  const sortedBooks = [...books].sort((a, b) => (a.title || '').localeCompare(b.title || '', 'ru'));

  const submitMergeBooks = async (event) => {
    event.preventDefault();
    setMergeBooksError(null);
    if (!mergeBooks.primary_book_id || !mergeBooks.duplicate_book_id) {
      setMergeBooksError(new Error('Выберите обе книги'));
      return;
    }
    if (mergeBooks.primary_book_id === mergeBooks.duplicate_book_id) {
      setMergeBooksError(new Error('Книги должны различаться'));
      return;
    }
    setMergeBooksBusy(true);
    try {
      const res = await api.books.merge(mergeBooks);
      toast.success(res?.message || 'Книги объединены');
      setMergeBooks({ primary_book_id: '', duplicate_book_id: '' });
      await Promise.all([loadBooks(), loadStats()]);
    } catch (err) {
      setMergeBooksError(err);
    } finally {
      setMergeBooksBusy(false);
    }
  };

  return (
    <div>
      <PageHeader title="Админка" description="Управление каталогом и пользователями" />

      <section>
        <h2 className="mb-3 text-sm font-semibold uppercase tracking-wide text-slate-500">Сводная статистика</h2>
        <ErrorBanner error={statsError} onRetry={loadStats} className="mb-3" />
        {stats ? (
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-5">
            <StatTile label="Пользователи" value={stats.total_users} />
            <StatTile label="Книги" value={stats.total_books} />
            <StatTile label="Авторы" value={stats.total_authors} />
            <StatTile label="Жанры" value={stats.total_genres} />
            <StatTile label="Записи о книгах" value={stats.total_user_books} />
          </div>
        ) : (
          !statsError && <Loading label="Загрузка статистики…" />
        )}
      </section>

      <section className="mt-8">
        <div className="mb-3 flex flex-wrap items-end justify-between gap-3">
          <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-500">Пользователи</h2>
          <div className="w-full sm:w-64">
            <Input
              value={searchInput}
              onChange={(event) => setSearchInput(event.target.value)}
              placeholder="Поиск по имени или email"
            />
          </div>
        </div>

        <ErrorBanner error={usersError} onRetry={loadUsers} className="mb-3" />

        {usersLoading ? (
          <Loading />
        ) : users.items.length === 0 ? (
          <EmptyState title="Пользователи не найдены" />
        ) : (
          <div className="hidden overflow-hidden rounded-xl bg-white shadow-sm ring-1 ring-slate-200 md:block">
            <table className="min-w-full divide-y divide-slate-100 text-sm">
              <thead className="bg-slate-50 text-left text-xs uppercase tracking-wide text-slate-500">
                <tr>
                  <th className="px-4 py-3">Пользователь</th>
                  <th className="px-4 py-3">Email</th>
                  <th className="px-4 py-3">Роль</th>
                  <th className="px-4 py-3">Создан</th>
                  <th className="px-4 py-3 text-right">Действия</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {users.items.map((user) => (
                  <tr key={user.id}>
                    <td className="px-4 py-3 font-medium text-slate-900">{user.username}</td>
                    <td className="px-4 py-3 text-slate-600">{user.email}</td>
                    <td className="px-4 py-3">
                      {user.is_admin ? <Badge tone="amber">admin</Badge> : <Badge>user</Badge>}
                    </td>
                    <td className="px-4 py-3 text-slate-500">{formatDateTime(user.created_at)}</td>
                    <td className="px-4 py-3 text-right">
                      <Button variant="ghost" size="sm" onClick={() => setDeletingUser(user)}>
                        Удалить
                      </Button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {!usersLoading && users.items.length > 0 && (
          <div className="space-y-3 md:hidden">
            {users.items.map((user) => (
              <div key={user.id} className="rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200">
                <div className="flex items-start justify-between gap-2">
                  <div className="min-w-0">
                    <p className="truncate font-medium text-slate-900">{user.username}</p>
                    <p className="truncate text-sm text-slate-600">{user.email}</p>
                  </div>
                  {user.is_admin ? <Badge tone="amber">admin</Badge> : <Badge>user</Badge>}
                </div>
                <p className="mt-2 text-xs text-slate-400">Создан: {formatDateTime(user.created_at)}</p>
                <Button variant="ghost" size="sm" className="mt-2" onClick={() => setDeletingUser(user)}>
                  Удалить
                </Button>
              </div>
            ))}
          </div>
        )}

        <Pagination
          page={users.page || page}
          limit={users.limit || USERS_LIMIT}
          total={users.total}
          onChange={setPage}
        />
      </section>

      <section className="mt-8">
        <h2 className="mb-3 text-sm font-semibold uppercase tracking-wide text-slate-500">Слияние авторов</h2>
        <form onSubmit={submitMerge} className="space-y-4 rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
          <p className="text-sm text-slate-600">
            Книги дубликата будут перенесены к основному автору, дубликат удалён.
          </p>
          <ErrorBanner error={mergeError} />
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Основной автор">
              <Select
                value={merge.primary_author_id}
                onChange={(event) => setMerge((current) => ({ ...current, primary_author_id: event.target.value }))}
              >
                <option value="">— выберите автора —</option>
                {sortedAuthors.map((author) => (
                  <option key={author.id} value={author.id}>
                    {authorName(author)}
                  </option>
                ))}
              </Select>
            </Field>
            <Field label="Дубликат (будет удалён)">
              <Select
                value={merge.duplicate_author_id}
                onChange={(event) => setMerge((current) => ({ ...current, duplicate_author_id: event.target.value }))}
              >
                <option value="">— выберите автора —</option>
                {sortedAuthors.map((author) => (
                  <option key={author.id} value={author.id}>
                    {authorName(author)}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
          <Button type="submit" disabled={mergeBusy}>
            {mergeBusy ? 'Объединение…' : 'Объединить авторов'}
          </Button>
        </form>
      </section>

      <section className="mt-8">
        <h2 className="mb-3 text-sm font-semibold uppercase tracking-wide text-slate-500">Слияние книг</h2>
        <form onSubmit={submitMergeBooks} className="space-y-4 rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
          <p className="text-sm text-slate-600">
            Читатели, жанры и обложка дубликата будут перенесены к основной книге, дубликат удалён.
          </p>
          <ErrorBanner error={mergeBooksError} />
          <div className="grid gap-4 sm:grid-cols-2">
            <Field label="Основная книга">
              <Select
                value={mergeBooks.primary_book_id}
                onChange={(event) =>
                  setMergeBooks((current) => ({ ...current, primary_book_id: event.target.value }))
                }
              >
                <option value="">— выберите книгу —</option>
                {sortedBooks.map((book) => (
                  <option key={book.id} value={book.id}>
                    {book.title}
                    {book.author ? ` — ${authorName(book.author)}` : ''}
                  </option>
                ))}
              </Select>
            </Field>
            <Field label="Дубликат (будет удалён)">
              <Select
                value={mergeBooks.duplicate_book_id}
                onChange={(event) =>
                  setMergeBooks((current) => ({ ...current, duplicate_book_id: event.target.value }))
                }
              >
                <option value="">— выберите книгу —</option>
                {sortedBooks.map((book) => (
                  <option key={book.id} value={book.id}>
                    {book.title}
                    {book.author ? ` — ${authorName(book.author)}` : ''}
                  </option>
                ))}
              </Select>
            </Field>
          </div>
          <Button type="submit" disabled={mergeBooksBusy}>
            {mergeBooksBusy ? 'Объединение…' : 'Объединить книги'}
          </Button>
        </form>
      </section>

      <ConfirmModal
        open={Boolean(deletingUser)}
        title="Удалить пользователя?"
        message={deletingUser ? `Пользователь «${deletingUser.username}» будет удалён вместе с его записями.` : ''}
        busy={deleteBusy}
        onClose={() => setDeletingUser(null)}
        onConfirm={removeUser}
      />
    </div>
  );
}
