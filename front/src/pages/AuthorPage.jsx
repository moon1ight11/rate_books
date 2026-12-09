import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { api } from '../lib/api';
import AuthorForm from '../components/AuthorForm';
import BookCard from '../components/BookCard';
import { useToast } from '../components/Toast';
import { Button, ConfirmModal, EmptyState, ErrorBanner, Loading, PageHeader, Pagination } from '../components/ui';
import { authorName, formatDate, plural } from '../lib/utils';

const LIMIT = 9;

export default function AuthorPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useAuth();
  const toast = useToast();

  const [author, setAuthor] = useState(null);
  const [books, setBooks] = useState({ items: [], total: 0, page: 1, limit: LIMIT });
  const [page, setPage] = useState(1);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [editOpen, setEditOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const [authorData, booksData] = await Promise.all([
        api.authors.get(id),
        api.authors.books(id, { page, limit: LIMIT }),
      ]);
      setAuthor(authorData?.author || null);
      setBooks({
        items: booksData?.items || [],
        total: booksData?.total ?? 0,
        page: booksData?.page ?? page,
        limit: booksData?.limit ?? LIMIT,
      });
    } catch (err) {
      setError(err);
    } finally {
      setLoading(false);
    }
  }, [id, page]);

  useEffect(() => {
    load();
  }, [load]);

  const deleteAuthor = async () => {
    setBusy(true);
    try {
      await api.authors.remove(id);
      toast.success('Автор удалён');
      navigate('/authors');
    } catch (err) {
      toast.error(err.message || 'Не удалось удалить автора');
      setBusy(false);
    }
  };

  if (loading) return <Loading />;
  if (error) {
    return (
      <div>
        <ErrorBanner error={error} onRetry={load} />
        <Link to="/authors" className="mt-4 inline-block text-sm text-indigo-600 hover:text-indigo-700">
          ← Все авторы
        </Link>
      </div>
    );
  }
  if (!author) return null;

  return (
    <div>
      <Link to="/authors" className="mb-4 inline-block text-sm text-indigo-600 hover:text-indigo-700">
        ← Все авторы
      </Link>

      <PageHeader
        title={authorName(author)}
        description={[author.country, author.birth_date ? formatDate(author.birth_date, author.birth_date_precision) : null].filter(Boolean).join(' · ') || 'Автор'}
        actions={
          user?.is_admin && (
            <>
              <Button variant="secondary" onClick={() => setEditOpen(true)}>
                Редактировать
              </Button>
              <Button variant="danger" onClick={() => setDeleteOpen(true)}>
                Удалить
              </Button>
            </>
          )
        }
      />

      <div className="mb-6 flex flex-col gap-4 rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200 sm:flex-row">
        {author.photo_path ? (
          <img
            src={author.photo_path}
            alt={`Фото ${authorName(author)}`}
            className="h-24 w-24 shrink-0 rounded-full bg-slate-100 object-cover ring-1 ring-slate-200"
          />
        ) : (
          <span className="flex h-24 w-24 shrink-0 items-center justify-center rounded-full bg-indigo-100 text-2xl font-semibold text-indigo-700">
            {(author.last_name || '?').slice(0, 1).toUpperCase()}
          </span>
        )}
        <div className="min-w-0">
          <p className="text-xs uppercase tracking-wide text-slate-400">Биография</p>
          <p className="mt-2 whitespace-pre-line text-sm text-slate-700">{author.bio || 'Биография не заполнена.'}</p>
          <p className="mt-4 text-xs text-slate-400">
            {author.books_count || 0} {plural(author.books_count || 0, 'книга', 'книги', 'книг')} в каталоге
          </p>
        </div>
      </div>

      <h2 className="mb-3 text-lg font-semibold text-slate-900">Книги автора</h2>

      {books.items.length === 0 ? (
        <EmptyState title="Книг пока нет" description="У этого автора ещё нет книг в каталоге." />
      ) : (
        <>
          <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
            {books.items.map((book) => (
              <BookCard key={book.id} book={book} author={author} />
            ))}
          </div>
          <Pagination page={books.page || page} limit={books.limit || LIMIT} total={books.total} onChange={setPage} />
        </>
      )}

      <AuthorForm open={editOpen} author={author} onClose={() => setEditOpen(false)} onSaved={load} />

      <ConfirmModal
        open={deleteOpen}
        title="Удалить автора?"
        message={`Автор «${authorName(author)}» и связанные книги будут удалены.`}
        busy={busy}
        onClose={() => setDeleteOpen(false)}
        onConfirm={deleteAuthor}
      />
    </div>
  );
}
