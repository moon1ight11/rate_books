import { useCallback, useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { api } from '../lib/api';
import AuthorForm from '../components/AuthorForm';
import { Button, EmptyState, ErrorBanner, Input, Loading, PageHeader, Pagination } from '../components/ui';
import { authorName, formatDate, plural } from '../lib/utils';

const LIMIT = 12;

export default function AuthorsPage() {
  const { user } = useAuth();
  const [searchInput, setSearchInput] = useState('');
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);
  const [data, setData] = useState({ items: [], total: 0, page: 1, limit: LIMIT });
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [createOpen, setCreateOpen] = useState(false);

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
      const res = await api.authors.list({ search: search || undefined, page, limit: LIMIT });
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
  }, [search, page]);

  useEffect(() => {
    load();
  }, [load]);

  return (
    <div>
      <PageHeader
        title="Авторы"
        description={data.total > 0 ? `${data.total} ${plural(data.total, 'автор', 'автора', 'авторов')}` : 'Все авторы каталога'}
        actions={user?.is_admin && <Button onClick={() => setCreateOpen(true)}>+ Добавить автора</Button>}
      />

      <div className="mb-4 max-w-sm">
        <Input value={searchInput} onChange={(event) => setSearchInput(event.target.value)} placeholder="Поиск по имени или фамилии" />
      </div>

      <ErrorBanner error={error} onRetry={load} className="mb-4" />

      {loading ? (
        <Loading />
      ) : data.items.length === 0 ? (
        <EmptyState title="Авторы не найдены" description="Измените запрос или добавьте автора." />
      ) : (
        <>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {data.items.map((author) => (
              <Link
                key={author.id}
                to={`/authors/${author.id}`}
                className="flex gap-3 rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200 transition hover:ring-indigo-300"
              >
                {author.photo_path ? (
                  <img
                    src={author.photo_path}
                    alt=""
                    className="h-11 w-11 shrink-0 rounded-full bg-slate-100 object-cover ring-1 ring-slate-200"
                  />
                ) : (
                  <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded-full bg-indigo-100 text-base font-semibold text-indigo-700">
                    {(author.last_name || '?').slice(0, 1).toUpperCase()}
                  </span>
                )}
                <span className="min-w-0">
                  <span className="block truncate font-semibold text-slate-900">{authorName(author)}</span>
                  <span className="block truncate text-sm text-slate-500">{author.country || 'Страна не указана'}</span>
                  <span className="mt-1 block text-xs text-slate-400">
                    {author.books_count || 0} {plural(author.books_count || 0, 'книга', 'книги', 'книг')}
                    {author.birth_date ? ` · ${formatDate(author.birth_date, author.birth_date_precision)}` : ''}
                  </span>
                </span>
              </Link>
            ))}
          </div>
          <Pagination page={data.page || page} limit={data.limit || LIMIT} total={data.total} onChange={setPage} />
        </>
      )}

      <AuthorForm open={createOpen} onClose={() => setCreateOpen(false)} onSaved={load} />
    </div>
  );
}
