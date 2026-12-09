import { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { api } from '../lib/api';
import { useToast } from '../components/Toast';
import { Badge, Button, ConfirmModal, ErrorBanner, Field, Input, Loading, PageHeader } from '../components/ui';
import { formatDate, formatDateTime } from '../lib/utils';

export default function ProfilePage() {
  const { refresh, logout } = useAuth();
  const toast = useToast();
  const navigate = useNavigate();

  const [profile, setProfile] = useState(null);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState(null);

  const [profileForm, setProfileForm] = useState({ username: '', email: '', birth_date: '' });
  const [profileError, setProfileError] = useState(null);
  const [profileBusy, setProfileBusy] = useState(false);

  const [passwordForm, setPasswordForm] = useState({ old_password: '', new_password: '', confirm_password: '' });
  const [passwordError, setPasswordError] = useState(null);
  const [passwordBusy, setPasswordBusy] = useState(false);

  const [deletePassword, setDeletePassword] = useState('');
  const [deleteError, setDeleteError] = useState(null);
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteBusy, setDeleteBusy] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    setLoadError(null);
    try {
      const me = await api.me.get();
      setProfile(me);
      setProfileForm({
        username: me.username || '',
        email: me.email || '',
        birth_date: me.birth_date ? formatDate(me.birth_date) : '',
      });
    } catch (err) {
      setLoadError(err);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const updateProfile = async (event) => {
    event.preventDefault();
    setProfileError(null);
    if (!profileForm.username.trim() || !profileForm.email.trim()) {
      setProfileError(new Error('Имя пользователя и email обязательны'));
      return;
    }
    setProfileBusy(true);
    try {
      const updated = await api.me.update({
        username: profileForm.username.trim(),
        email: profileForm.email.trim(),
        birth_date: profileForm.birth_date || null,
      });
      setProfile(updated);
      await refresh();
      toast.success('Профиль сохранён');
    } catch (err) {
      setProfileError(err);
    } finally {
      setProfileBusy(false);
    }
  };

  const changePassword = async (event) => {
    event.preventDefault();
    setPasswordError(null);
    if (passwordForm.new_password.length < 6) {
      setPasswordError(new Error('Новый пароль должен быть не короче 6 символов'));
      return;
    }
    if (passwordForm.new_password !== passwordForm.confirm_password) {
      setPasswordError(new Error('Пароли не совпадают'));
      return;
    }
    setPasswordBusy(true);
    try {
      await api.auth.changePassword(passwordForm);
      setPasswordForm({ old_password: '', new_password: '', confirm_password: '' });
      toast.success('Пароль изменён');
    } catch (err) {
      setPasswordError(err);
    } finally {
      setPasswordBusy(false);
    }
  };

  const deleteAccount = async () => {
    setDeleteError(null);
    if (!deletePassword) {
      setDeleteError(new Error('Введите пароль для подтверждения'));
      return;
    }
    setDeleteBusy(true);
    try {
      await api.me.remove({ password: deletePassword });
      toast.info('Аккаунт удалён');
      await logout().catch(() => { });
      navigate('/login', { replace: true });
    } catch (err) {
      setDeleteError(err);
      setDeleteBusy(false);
    }
  };

  if (loading) return <Loading />;
  if (loadError) return <ErrorBanner error={loadError} onRetry={load} />;
  if (!profile) return null;

  return (
    <div>
      <PageHeader
        title="Профиль"
        description="Настройки аккаунта"
        actions={profile.is_admin ? <Badge tone="amber">Администратор</Badge> : null}
      />

      <div className="grid gap-4 lg:grid-cols-2">
        <form onSubmit={updateProfile} className="space-y-4 rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
          <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-500">Личные данные</h2>
          <ErrorBanner error={profileError} />
          <Field label="Имя пользователя">
            <Input
              value={profileForm.username}
              onChange={(event) => setProfileForm((current) => ({ ...current, username: event.target.value }))}
            />
          </Field>
          <Field label="Email">
            <Input
              type="email"
              value={profileForm.email}
              onChange={(event) => setProfileForm((current) => ({ ...current, email: event.target.value }))}
            />
          </Field>
          <Field label="Дата рождения" hint="Необязательно">
            <Input
              type="date"
              value={profileForm.birth_date}
              onChange={(event) => setProfileForm((current) => ({ ...current, birth_date: event.target.value }))}
            />
          </Field>
          <Button type="submit" disabled={profileBusy}>
            {profileBusy ? 'Сохранение…' : 'Сохранить'}
          </Button>
          <dl className="border-t border-slate-100 pt-3 text-xs text-slate-400">
            <div className="flex justify-between">
              <dt>Аккаунт создан</dt>
              <dd>{formatDateTime(profile.created_at)}</dd>
            </div>
            <div className="mt-1 flex justify-between">
              <dt>Обновлён</dt>
              <dd>{formatDateTime(profile.updated_at)}</dd>
            </div>
          </dl>
        </form>

        <div className="space-y-4">
          <form onSubmit={changePassword} className="space-y-4 rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
            <h2 className="text-sm font-semibold uppercase tracking-wide text-slate-500">Смена пароля</h2>
            <ErrorBanner error={passwordError} />
            <Field label="Текущий пароль">
              <Input
                type="password"
                autoComplete="current-password"
                value={passwordForm.old_password}
                onChange={(event) => setPasswordForm((current) => ({ ...current, old_password: event.target.value }))}
              />
            </Field>
            <Field label="Новый пароль">
              <Input
                type="password"
                autoComplete="new-password"
                value={passwordForm.new_password}
                onChange={(event) => setPasswordForm((current) => ({ ...current, new_password: event.target.value }))}
              />
            </Field>
            <Field label="Повторите новый пароль">
              <Input
                type="password"
                autoComplete="new-password"
                value={passwordForm.confirm_password}
                onChange={(event) => setPasswordForm((current) => ({ ...current, confirm_password: event.target.value }))}
              />
            </Field>
            <Button type="submit" variant="secondary" disabled={passwordBusy}>
              {passwordBusy ? 'Смена…' : 'Изменить пароль'}
            </Button>
          </form>

          <div className="space-y-3 rounded-xl bg-white p-5 shadow-sm ring-1 ring-rose-200">
            <h2 className="text-sm font-semibold uppercase tracking-wide text-rose-600">Удаление аккаунта</h2>
            <p className="text-sm text-slate-600">Действие необратимо: будут удалены профиль и все записи о книгах.</p>
            <ErrorBanner error={deleteError} />
            <Field label="Пароль для подтверждения">
              <Input
                type="password"
                value={deletePassword}
                onChange={(event) => setDeletePassword(event.target.value)}
              />
            </Field>
            <Button variant="danger" onClick={() => setDeleteOpen(true)}>
              Удалить аккаунт
            </Button>
          </div>
        </div>
      </div>

      <ConfirmModal
        open={deleteOpen}
        title="Удалить аккаунт?"
        message="Аккаунт и все ваши записи будут удалены безвозвратно."
        confirmLabel="Удалить аккаунт"
        busy={deleteBusy}
        onClose={() => setDeleteOpen(false)}
        onConfirm={deleteAccount}
      />
    </div>
  );
}
