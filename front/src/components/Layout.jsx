import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { useAuth } from '../auth/AuthContext';
import { useToast } from './Toast';
import { Button } from './ui';
import { cx } from '../lib/utils';

const LINKS = [
  { to: '/', label: 'Каталог', end: true },
  { to: '/my-books', label: 'Мои книги', end: true },
  { to: '/my-books/stats', label: 'Статистика' },
  { to: '/authors', label: 'Авторы' },
  { to: '/genres', label: 'Жанры' },
];

export default function Layout() {
  const { user, logout } = useAuth();
  const toast = useToast();
  const navigate = useNavigate();

  const handleLogout = async () => {
    try {
      await logout();
      toast.info('Вы вышли из аккаунта');
      navigate('/login', { replace: true });
    } catch (err) {
      toast.error(err.message || 'Не удалось выйти');
    }
  };

  return (
    <div className="flex min-h-screen flex-col">
      <header className="sticky top-0 z-40 border-b border-slate-200 bg-white/95 backdrop-blur">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3">
          <NavLink to="/" className="flex items-center gap-2 text-lg font-semibold text-slate-900">
            <span
              aria-hidden="true"
              className="flex h-8 w-8 items-center justify-center rounded-lg bg-indigo-700 font-serif text-lg font-bold text-white"
            >
              Ѣ
            </span>
            Rate Books
          </NavLink>

          <nav className="order-3 flex w-full flex-wrap gap-1 sm:order-none sm:w-auto">
            {LINKS.map((link) => (
              <NavLink
                key={link.to}
                to={link.to}
                end={link.end}
                className={({ isActive }) =>
                  cx(
                    'rounded-lg px-3 py-2 text-sm font-medium transition',
                    isActive ? 'bg-indigo-50 text-indigo-700' : 'text-slate-600 hover:bg-slate-100',
                  )
                }
              >
                {link.label}
              </NavLink>
            ))}
            {user?.is_admin && (
              <NavLink
                to="/admin"
                className={({ isActive }) =>
                  cx(
                    'rounded-lg px-3 py-2 text-sm font-medium transition',
                    isActive ? 'bg-indigo-50 text-indigo-700' : 'text-slate-600 hover:bg-slate-100',
                  )
                }
              >
                Админка
              </NavLink>
            )}
          </nav>

          <div className="ml-auto flex items-center gap-2">
            <NavLink
              to="/profile"
              className="flex items-center gap-2 rounded-lg px-2 py-1.5 text-sm text-slate-700 hover:bg-slate-100"
            >
              <span className="flex h-8 w-8 items-center justify-center rounded-full bg-indigo-100 text-sm font-semibold text-indigo-700">
                {(user?.username || '?').slice(0, 1).toUpperCase()}
              </span>
              <span className="hidden sm:inline">{user?.username}</span>
              {user?.is_admin && <span className="hidden rounded bg-amber-100 px-1.5 py-0.5 text-xs text-amber-700 sm:inline">admin</span>}
            </NavLink>
            <Button variant="ghost" size="sm" onClick={handleLogout}>
              Выйти
            </Button>
          </div>
        </div>
      </header>

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6">
        <Outlet />
      </main>
    </div>
  );
}
