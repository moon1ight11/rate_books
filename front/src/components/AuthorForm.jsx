import { useEffect, useRef, useState } from 'react';
import { api } from '../lib/api';
import { dateInputValue, isPartialDate } from '../lib/utils';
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
  const [photoFile, setPhotoFile] = useState(null);
  const [photoPreview, setPhotoPreview] = useState('');
  const photoInputRef = useRef(null);

  const isEdit = Boolean(author);

  useEffect(() => {
    if (!open) return;
    setForm({
      first_name: author?.first_name || '',
      last_name: author?.last_name || '',
      middle_name: author?.middle_name || '',
      birth_date: author?.birth_date ? dateInputValue(author.birth_date, author.birth_date_precision) : '',
      country: author?.country || '',
      bio: author?.bio || '',
    });
    setPhotoFile(null);
    setPhotoPreview(author?.photo_path || '');
    setError(null);
  }, [open, author]);

  const pickPhoto = (event) => {
    const file = event.target.files?.[0];
    event.target.value = '';
    if (!file) return;
    setPhotoFile(file);
    setPhotoPreview(URL.createObjectURL(file));
  };

  const removePhoto = async () => {
    if (!author?.id) return;
    setBusy(true);
    try {
      const res = await api.authors.removePhoto(author.id);
      setPhotoFile(null);
      setPhotoPreview('');
      toast.success('Фото удалено');
      onSaved?.(res?.author || res);
    } catch (err) {
      setError(err);
    } finally {
      setBusy(false);
    }
  };

  const update = (key) => (event) => setForm((current) => ({ ...current, [key]: event.target.value }));

  const submit = async (event) => {
    event.preventDefault();
    setError(null);
    if (!form.first_name.trim() || !form.last_name.trim()) {
      setError(new Error('Имя и фамилия обязательны'));
      return;
    }
    if (form.birth_date.trim() && !isPartialDate(form.birth_date.trim())) {
      setError(new Error('Дата рождения: ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД'));
      return;
    }

    const payload = {
      first_name: form.first_name.trim(),
      last_name: form.last_name.trim(),
      middle_name: nullable(form.middle_name),
      birth_date: form.birth_date.trim(),
      country: nullable(form.country),
      bio: nullable(form.bio),
    };

    setBusy(true);
    try {
      const saved = isEdit ? await api.authors.update(author.id, payload) : await api.authors.create(payload);
      let result = saved?.author || saved;
      if (photoFile && result?.id) {
        const uploaded = await api.authors.uploadPhoto(result.id, photoFile);
        result = uploaded?.author || uploaded;
      }
      toast.success(isEdit ? 'Автор обновлён' : 'Автор создан');
      onSaved?.(result);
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
          <Field label="Дата рождения" hint="ГГГГ, ГГГГ-ММ или ГГГГ-ММ-ДД">
            <Input value={form.birth_date} onChange={update('birth_date')} placeholder="1828" />
          </Field>
          <Field label="Страна" hint="Необязательно">
            <Input value={form.country} onChange={update('country')} placeholder="Россия" />
          </Field>
        </div>
        <Field label="Биография" hint="Необязательно">
          <Textarea value={form.bio} onChange={update('bio')} rows={4} />
        </Field>
        <Field label="Фото автора" hint="Необязательно">
          <div className="flex flex-wrap items-center gap-3">
            {photoPreview ? (
              <img
                src={photoPreview}
                alt="Фото автора"
                className="h-16 w-16 rounded-full bg-slate-100 object-cover ring-1 ring-slate-200"
              />
            ) : (
              <span className="flex h-16 w-16 items-center justify-center rounded-full bg-indigo-100 text-lg font-semibold text-indigo-700">
                {(form.last_name || '?').slice(0, 1).toUpperCase()}
              </span>
            )}
            <input ref={photoInputRef} type="file" accept="image/*" className="hidden" onChange={pickPhoto} />
            <Button type="button" variant="secondary" size="sm" disabled={busy} onClick={() => photoInputRef.current?.click()}>
              Выбрать фото
            </Button>
            {isEdit && author?.photo_path && photoPreview && (
              <Button type="button" variant="ghost" size="sm" disabled={busy} onClick={removePhoto}>
                Удалить фото
              </Button>
            )}
          </div>
        </Field>
      </form>
    </Modal>
  );
}
