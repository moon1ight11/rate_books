import { useEffect, useState } from 'react';
import { api } from '../lib/api';
import { formatDate } from '../lib/utils';
import { useToast } from './Toast';
import { Button, ErrorBanner, Field, Input, Modal, Textarea } from './ui';

function nullable(value) {
  const trimmed = value.trim();
  return trimmed ? trimmed : null;
}

export default function AuthorForm({ open, onClose, author, onSaved }) {
  const toast = useToast();
  const [form, setForm] = useState({
    first_name: '',
    last_name: '',
    middle_name: '',
    birth_date: '',
    country: '',
    bio: '',
  });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  const isEdit = Boolean(author);

  useEffect(() => {
    if (!open) return;
    setForm({
      first_name: author?.first_name || '',
      last_name: author?.last_name || '',
      middle_name: author?.middle_name || '',
      birth_date: author?.birth_date ? formatDate(author.birth_date) : '',
      country: author?.country || '',
      bio: author?.bio || '',
    });
    setError(null);
  }, [open, author]);

  const update = (key) => (event) => setForm((current) => ({ ...current, [key]: event.target.value }));

  const submit = async (event) => {
    event.preventDefault();
    setError(null);
    if (!form.first_name.trim() || !form.last_name.trim()) {
      setError(new Error('Имя и фамилия обязательны'));
      return;
    }

    const payload = {
      first_name: form.first_name.trim(),
      last_name: form.last_name.trim(),
      middle_name: nullable(form.middle_name),
      birth_date: nullable(form.birth_date),
      country: nullable(form.country),
      bio: nullable(form.bio),
    };

    setBusy(true);
    try {
      const saved = isEdit ? await api.authors.update(author.id, payload) : await api.authors.create(payload);
      toast.success(isEdit ? 'Автор обновлён' : 'Автор создан');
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
      title={isEdit ? 'Редактировать автора' : 'Новый автор'}
      size="lg"
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={busy}>
            Отмена
          </Button>
          <Button type="submit" form="author-form" disabled={busy}>
            {busy ? 'Сохранение…' : 'Сохранить'}
          </Button>
        </>
      }
    >
      <form id="author-form" onSubmit={submit} className="space-y-4">
        <ErrorBanner error={error} />
        <div className="grid gap-4 sm:grid-cols-3">
          <Field label="Фамилия">
            <Input value={form.last_name} onChange={update('last_name')} autoFocus />
          </Field>
          <Field label="Имя">
            <Input value={form.first_name} onChange={update('first_name')} />
          </Field>
          <Field label="Отчество" hint="Необязательно">
            <Input value={form.middle_name} onChange={update('middle_name')} />
          </Field>
        </div>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label="Дата рождения" hint="Необязательно">
            <Input type="date" value={form.birth_date} onChange={update('birth_date')} />
          </Field>
          <Field label="Страна" hint="Необязательно">
            <Input value={form.country} onChange={update('country')} placeholder="Россия" />
          </Field>
        </div>
        <Field label="Биография" hint="Необязательно">
          <Textarea value={form.bio} onChange={update('bio')} rows={4} />
        </Field>
      </form>
    </Modal>
  );
}
