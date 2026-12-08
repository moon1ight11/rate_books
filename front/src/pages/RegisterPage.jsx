import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { Button, ErrorBanner, Field, Input } from '../components/ui';

export default function RegisterPage() {
  const { register } = useAuth();
  const navigate = useNavigate();
  const [form, setForm] = useState({ username: '', email: '', password: '', confirm_password: '' });
  const [error, setError] = useState(null);
  const [busy, setBusy] = useState(false);

  const update = (key) => (event) => setForm((current) => ({ ...current, [key]: event.target.value }));

  const submit = async (event) => {
    event.preventDefault();
    setError(null);
    if (!form.username.trim() || !form.email.trim()) {
      setError(new Error('Заполните имя пользователя и email'));
      return;
    }
    if (form.password.length < 6) {
      setError(new Error('Пароль должен быть не короче 6 символов'));
      return;
    }
    if (form.password !== form.confirm_password) {
      setError(new Error('Пароли не совпадают'));
      return;
    }

    setBusy(true);
    try {
      await register({
        username: form.username.trim(),
        email: form.email.trim(),
        password: form.password,
        confirm_password: form.confirm_password,
      });
      navigate('/', { replace: true });
    } catch (err) {
      setError(err);
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="flex min-h-screen items-center justify-center bg-gradient-to-br from-indigo-50 via-slate-50 to-white px-4 py-10">
      <div className="w-full max-w-md">
        <div className="mb-6 text-center">
          <span
            className="mx-auto flex h-14 w-14 items-center justify-center rounded-full bg-indigo-700 font-serif text-3xl font-bold text-white"
            aria-hidden="true"
          >
            ѣ
          </span>
          <h1 className="mt-3 font-display text-3xl font-semibold text-slate-900">Rate Books</h1>
          <p className="text-sm text-slate-500">Создайте личный каталог прочитанного</p>
        </div>

        <form onSubmit={submit} className="space-y-4 rounded-2xl bg-white p-6 shadow-sm ring-1 ring-slate-200">
          <h2 className="text-lg font-semibold text-slate-900">Регистрация</h2>
          <ErrorBanner error={error} />
          <Field label="Имя пользователя">
            <Input value={form.username} onChange={update('username')} placeholder="reader" autoComplete="username" />
          </Field>
          <Field label="Email">
            <Input
              type="email"
              value={form.email}
              onChange={update('email')}
              placeholder="reader@example.com"
              autoComplete="email"
            />
          </Field>
          <Field label="Пароль">
            <Input
              type="password"
              value={form.password}
              onChange={update('password')}
              autoComplete="new-password"
            />
          </Field>
          <Field label="Повторите пароль">
            <Input
              type="password"
              value={form.confirm_password}
              onChange={update('confirm_password')}
              autoComplete="new-password"
            />
          </Field>
          <Button type="submit" className="w-full" disabled={busy}>
            {busy ? 'Создание…' : 'Создать аккаунт'}
          </Button>
          <p className="text-center text-sm text-slate-500">
            Уже есть аккаунт?{' '}
            <Link to="/login" className="font-medium text-indigo-600 hover:text-indigo-700">
              Войти
            </Link>
          </p>
        </form>
      </div>
    </div>
  );
}
