import { useCallback, useEffect, useRef, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { api } from '../lib/api';
import BookForm from '../components/BookForm';
import { AddMyBookModal } from '../components/MyBookForm';
import { useToast } from '../components/Toast';
import { Badge, Button, ConfirmModal, ErrorBanner, Loading, PageHeader } from '../components/ui';
import { authorName, coverUrl, cx, formatDate, formatDateTime, plural } from '../lib/utils';

export default function BookPage() {
  const { id } = useParams();
  const navigate = useNavigate();
  const { user } = useAuth();
  const toast = useToast();
  const fileInputRef = useRef(null);

  const [book, setBook] = useState(null);
  const [genres, setGenres] = useState([]);
  const [authors, setAuthors] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [editOpen, setEditOpen] = useState(false);
  const [addOpen, setAddOpen] = useState(false);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteCoverOpen, setDeleteCoverOpen] = useState(false);
  const [busy, setBusy] = useState(false);
  const [candidates, setCandidates] = useState([]);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const data = await api.books.get(id);
      setBook(data);
    } catch (err) {
      setError(err);
    } finally {
      setLoading(false);
    }
  }, [id]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    if (!user?.is_admin) return;
    api.genres.list().then((res) => setGenres(res?.items || [])).catch(() => { });
    api.authors
      .list({ limit: 100 })
      .then((res) => setAuthors(res?.items || []))
      .catch(() => { });
  }, [user?.is_admin]);

  useEffect(() => {
    if (!user?.is_admin || !book?.id) {
      setCandidates([]);
      return;
    }
    api.covers
      .candidates(book.id)
      .then((res) => setCandidates(res?.items || []))
      .catch(() => setCandidates([]));
  }, [user?.is_admin, book?.id]);

  const selectCandidate = async (idx) => {
    setBusy(true);
    try {
      await api.covers.selectCandidate(id, idx);
      toast.success('Обложка выбрана');
      await load();
    } catch (err) {
      toast.error(err.message || 'Не удалось выбрать обложку');
    } finally {
      setBusy(false);
    }
  };

  const uploadCover = async (event) => {
    const file = event.target.files?.[0];
    event.target.value = '';
    if (!file) return;
    setBusy(true);
    try {
      await api.covers.upload(id, file);
      toast.success('Обложка загружена');
      await load();
    } catch (err) {
      toast.error(err.message || 'Не удалось загрузить обложку');
    } finally {
      setBusy(false);
    }
  };

  const deleteCover = async () => {
    setBusy(true);
    try {
      await api.covers.remove(id);
      toast.success('Обложка удалена');
      setDeleteCoverOpen(false);
      await load();
    } catch (err) {
      toast.error(err.message || 'Не удалось удалить обложку');
    } finally {
      setBusy(false);
    }
  };

  const deleteBook = async () => {
    setBusy(true);
    try {
      await api.books.remove(id);
      toast.success('Книга удалена');
      navigate('/');
    } catch (err) {
      toast.error(err.message || 'Не удалось удалить книгу');
      setBusy(false);
    }
  };

  if (loading) return <Loading />;
  if (error) {
    return (
      <div>
        <ErrorBanner error={error} onRetry={load} />
        <Link to="/" className="mt-4 inline-block text-sm text-indigo-600 hover:text-indigo-700">
          ← Назад в каталог
        </Link>
      </div>
    );
  }
  if (!book) return null;

  return (
    <div>
      <Link to="/" className="mb-4 inline-block text-sm text-indigo-600 hover:text-indigo-700">
        ← Назад в каталог
      </Link>

      <PageHeader
        title={book.title}
        description={
          <Link to={`/authors/${book.author_id}`} className="text-indigo-600 hover:text-indigo-700">
            {authorName(book.author)}
          </Link>
        }
        actions={
          <>
            <Button variant="secondary" onClick={() => setAddOpen(true)}>
              + В мои книги
            </Button>
            {user?.is_admin && (
              <>
                <Button variant="secondary" onClick={() => setEditOpen(true)}>
                  Редактировать
                </Button>
                <Button variant="danger" onClick={() => setDeleteOpen(true)}>
                  Удалить
                </Button>
              </>
            )}
          </>
        }
      />

      <div className="grid gap-6 md:grid-cols-[240px_1fr]">
        <div className="space-y-3">
          <img
            src={coverUrl(book)}
            alt={`Обложка «${book.title}»`}
            className="w-full rounded-xl bg-slate-100 object-cover shadow-sm ring-1 ring-slate-200"
            onError={(event) => {
              event.currentTarget.onerror = null;
              event.currentTarget.src = '/static/placeholder.jpg';
            }}
          />
          {user?.is_admin && (
            <div className="flex flex-wrap gap-2">
              <input ref={fileInputRef} type="file" accept="image/*" className="hidden" onChange={uploadCover} />
              <Button
                variant="secondary"
                size="sm"
                disabled={busy}
                onClick={() => fileInputRef.current?.click()}
              >
                Загрузить обложку
              </Button>
              {book.cover_path && (
                <Button variant="ghost" size="sm" disabled={busy} onClick={() => setDeleteCoverOpen(true)}>
                  Удалить обложку
                </Button>
              )}
            </div>
          )}
          {user?.is_admin && candidates.length > 0 && (
            <div className="rounded-xl bg-white p-3 shadow-sm ring-1 ring-slate-200">
              <p className="mb-2 text-xs uppercase tracking-wide text-slate-400">Варианты обложки</p>
              <div className="grid grid-cols-4 gap-2">
                {candidates.map((candidate) => (
                  <button
                    key={candidate.idx}
                    type="button"
                    disabled={busy}
                    onClick={() => selectCandidate(candidate.idx)}
                    title="Выбрать эту обложку"
                    className={cx(
                      'overflow-hidden rounded outline outline-2 outline-offset-1 transition',
                      book.cover_path === candidate.file_path
                        ? 'outline-indigo-500'
                        : 'outline-transparent hover:outline-indigo-200',
                    )}
                  >
                    <img src={candidate.file_path} alt="" className="aspect-[3/4] w-full object-cover" />
                  </button>
                ))}
              </div>
            </div>
          )}
        </div>

        <div className="space-y-4 rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
          <dl className="grid gap-4 sm:grid-cols-2">
            <div>
              <dt className="text-xs uppercase tracking-wide text-slate-400">Автор</dt>
              <dd className="mt-1 text-sm text-slate-800">{authorName(book.author)}</dd>
            </div>
            <div>
              <dt className="text-xs uppercase tracking-wide text-slate-400">Дата издания</dt>
              <dd className="mt-1 text-sm text-slate-800">{formatDate(book.release_date, book.release_date_precision)}</dd>
            </div>
            {book.readers_count > 0 && (
              <div>
                <dt className="text-xs uppercase tracking-wide text-slate-400">Читателей</dt>
                <dd className="mt-1 text-sm text-slate-800">
                  {book.readers_count} {plural(book.readers_count, 'читатель', 'читателя', 'читателей')}
                </dd>
              </div>
            )}
            <div>
              <dt className="text-xs uppercase tracking-wide text-slate-400">Добавлена</dt>
              <dd className="mt-1 text-sm text-slate-800">{formatDateTime(book.created_at)}</dd>
            </div>
          </dl>

          <div>
            <p className="text-xs uppercase tracking-wide text-slate-400">Жанры</p>
            <div className="mt-1 flex flex-wrap gap-1.5">
              {(book.genres || []).length === 0 && <span className="text-sm text-slate-500">Без жанров</span>}
              {(book.genres || []).map((genre) => (
                <Badge key={genre.id} tone="indigo">
                  {genre.name}
                </Badge>
              ))}
            </div>
          </div>

          {user?.is_admin && book.created_by && (
            <p className="border-t border-slate-100 pt-3 text-xs text-slate-400">ID создателя: {book.created_by}</p>
          )}
        </div>
      </div>

      <BookForm
        open={editOpen}
        book={book}
        genres={genres}
        authors={authors}
        onClose={() => setEditOpen(false)}
        onSaved={load}
      />

      <AddMyBookModal open={addOpen} book={book} genres={genres} authors={authors} onClose={() => setAddOpen(false)} />

      <ConfirmModal
        open={deleteOpen}
        title="Удалить книгу?"
        message={`Книга «${book.title}» будет удалена из каталога.`}
        busy={busy}
        onClose={() => setDeleteOpen(false)}
        onConfirm={deleteBook}
      />

      <ConfirmModal
        open={deleteCoverOpen}
        title="Удалить обложку?"
        message="Обложка книги будет удалена."
        confirmLabel="Удалить"
        busy={busy}
        onClose={() => setDeleteCoverOpen(false)}
        onConfirm={deleteCover}
      />
    </div>
  );
}
