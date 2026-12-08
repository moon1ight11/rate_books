import { useCallback, useEffect, useState } from 'react';
import { useAuth } from '../auth/AuthContext';
import { api } from '../lib/api';
import { useToast } from '../components/Toast';
import {
  Button,
  ConfirmModal,
  EmptyState,
  ErrorBanner,
  Field,
  Input,
  Loading,
  Modal,
  PageHeader,
} from '../components/ui';
import { plural } from '../lib/utils';

function GenreForm({ open, genre, onClose, onSaved }) {
  const toast = useToast();
  const [name, setName] = useState('');
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  const isEdit = Boolean(genre);

  useEffect(() => {
    if (!open) return;
    setName(genre?.name || '');
    setError(null);
  }, [open, genre]);

  const submit = async (event) => {
    event.preventDefault();
    setError(null);
    if (!name.trim()) {
      setError(new Error('Укажите название жанра'));
      return;
    }
    setBusy(true);
    try {
      const saved = isEdit ? await api.genres.update(genre.id, { name: name.trim() }) : await api.genres.create({ name: name.trim() });
      toast.success(isEdit ? 'Жанр обновлён' : 'Жанр создан');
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
      title={isEdit ? 'Редактировать жанр' : 'Новый жанр'}
      size="sm"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button type="submit" form="genre-form" disabled={busy}>
            {busy ? 'Сохранение…' : 'Сохранить'}
          </Button>
        </>
      }
    >
      <form id="genre-form" onSubmit={submit} className="space-y-4">
        <ErrorBanner error={error} />
        <Field label="Название">
          <Input value={name} onChange={(event) => setName(event.target.value)} autoFocus placeholder="Фантастика" />
        </Field>
      </form>
    </Modal>
  );
}

export default function GenresPage() {
  const { user } = useAuth();
  const toast = useToast();
  const [genres, setGenres] = useState([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);
  const [createOpen, setCreateOpen] = useState(false);
  const [editing, setEditing] = useState(null);
  const [deleting, setDeleting] = useState(null);
  const [busy, setBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      const res = await api.genres.list();
      setGenres(res?.items || []);
    } catch (err) {
      setError(err);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const removeGenre = async () => {
    if (!deleting) return;
    setBusy(true);
    try {
      await api.genres.remove(deleting.id);
      toast.success('Жанр удалён');
      setDeleting(null);
      await load();
    } catch (err) {
      toast.error(err.message || 'Не удалось удалить жанр');
    } finally {
      setBusy(false);
    }
  };

  return (
    <div>
      <PageHeader
        title="Жанры"
        description={genres.length ? `${genres.length} ${plural(genres.length, 'жанр', 'жанра', 'жанров')}` : 'Список жанров каталога'}
        actions={user?.is_admin && <Button onClick={() => setCreateOpen(true)}>+ Добавить жанр</Button>}
      />

      <ErrorBanner error={error} onRetry={load} className="mb-4" />

      {loading ? (
        <Loading />
      ) : genres.length === 0 ? (
        <EmptyState title="Жанров пока нет" description="Добавьте первый жанр." />
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
          {genres.map((genre) => (
            <div key={genre.id} className="rounded-xl bg-white p-4 shadow-sm ring-1 ring-slate-200">
              <div className="flex items-start justify-between gap-2">
                <div>
                  <p className="font-semibold text-slate-900">{genre.name}</p>
                  <p className="mt-1 text-xs text-slate-400">
                    {genre.books_count ?? 0} {plural(genre.books_count ?? 0, 'книга', 'книги', 'книг')}
                  </p>
                </div>
                {user?.is_admin && (
                  <div className="flex gap-1">
                    <Button variant="secondary" size="sm" onClick={() => setEditing(genre)}>
                      Изменить
                    </Button>
                    <Button variant="ghost" size="sm" onClick={() => setDeleting(genre)}>
                      Удалить
                    </Button>
                  </div>
                )}
              </div>
            </div>
          ))}
        </div>
      )}

      <GenreForm open={createOpen} onClose={() => setCreateOpen(false)} onSaved={load} />
      <GenreForm open={Boolean(editing)} genre={editing} onClose={() => setEditing(null)} onSaved={load} />

      <ConfirmModal
        open={Boolean(deleting)}
        title="Удалить жанр?"
        message={deleting ? `Жанр «${deleting.name}» будет удалён.` : 'Жанр будет удалён.'}
        busy={busy}
        onClose={() => setDeleting(null)}
        onConfirm={removeGenre}
      />
    </div>
  );
}
