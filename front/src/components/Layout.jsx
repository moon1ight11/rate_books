import { useEffect, useState } from 'react';
import { NavLink, Outlet, useLocation, useNavigate } from 'react-router-dom';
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

const navLinkClass = ({ isActive }) =>
  cx(
    'rounded-lg px-3 py-2 text-sm font-medium transition',
    isActive ? 'bg-indigo-50 text-indigo-700' : 'text-slate-600 hover:bg-slate-100',
  );

const drawerLinkClass = ({ isActive }) =>
  cx(
    'rounded-lg px-3 py-2.5 text-sm font-medium transition',
    isActive ? 'bg-indigo-50 text-indigo-700' : 'text-slate-700 hover:bg-slate-100',
  );

function Logo() {
  return (
    <>
      <span
        aria-hidden="true"
        className="flex h-8 w-8 items-center justify-center rounded-lg bg-indigo-700 font-serif text-lg font-bold text-white"
      >
        <img
          src="/favicon.svg"
          alt=""
          className="h-5 w-5 object-contain"
        />
      </span>
      <span className="font-display text-xl font-semibold tracking-wide">
        Rate Books
      </span>
    </>
  );
}

export default function Layout() {
  const { user, logout } = useAuth();
  const toast = useToast();
  const navigate = useNavigate();
  const location = useLocation();
  const [menuOpen, setMenuOpen] = useState(false);

  useEffect(() => {
    setMenuOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    if (!menuOpen) return undefined;
    const previous = document.body.style.overflow;
    document.body.style.overflow = 'hidden';
    return () => {
      document.body.style.overflow = previous;
    };
  }, [menuOpen]);

  const handleLogout = async () => {
    try {
      await logout();
      toast.info('Вы вышли из аккаунта');
      setMenuOpen(false);
      navigate('/login', { replace: true });
    } catch (err) {
      toast.error(err.message || 'Не удалось выйти');
    }
  };

  const links = user?.is_admin ? [...LINKS, { to: '/admin', label: 'Админка' }] : LINKS;

  return (
    <div className="flex min-h-screen flex-col">
      <header className="sticky top-0 z-40 border-b border-slate-200 bg-white/95 backdrop-blur">
        <div className="mx-auto flex max-w-6xl items-center gap-3 px-4 py-3">
          <button
            type="button"
            onClick={() => setMenuOpen(true)}
            className="rounded-lg p-2 text-slate-600 transition hover:bg-slate-100 md:hidden"
            aria-label="Открыть меню"
          >
            <svg className="h-5 w-5" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" aria-hidden="true">
              <path strokeLinecap="round" d="M4 6h16M4 12h16M4 18h16" />
            </svg>
          </button>

          <NavLink to="/" className="flex items-center gap-2 text-slate-900">
            <Logo />
          </NavLink>

          <nav className="ml-4 hidden flex-wrap gap-1 md:flex">
            {links.map((link) => (
              <NavLink key={link.to} to={link.to} end={link.end} className={navLinkClass}>
                {link.label}
              </NavLink>
            ))}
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
              {user?.is_admin && (
                <span className="hidden rounded bg-amber-100 px-1.5 py-0.5 text-xs text-amber-700 sm:inline">
                  admin
                </span>
              )}
            </NavLink>
            <Button variant="ghost" size="sm" className="hidden sm:inline-flex" onClick={handleLogout}>
              Выйти
            </Button>
          </div>
        </div>
      </header>

      {menuOpen && (
        <div className="fixed inset-0 z-50 md:hidden">
          <div className="absolute inset-0 bg-slate-900/50" onClick={() => setMenuOpen(false)} />
          <aside className="absolute inset-y-0 left-0 flex w-72 max-w-[85%] flex-col bg-white shadow-xl">
            <div className="flex items-center justify-between border-b border-slate-200 px-4 py-3">
              <span className="flex items-center gap-2 text-slate-900">
                <Logo />
              </span>
              <button
                type="button"
                onClick={() => setMenuOpen(false)}
                className="rounded p-1 text-slate-400 transition hover:bg-slate-100 hover:text-slate-600"
                aria-label="Закрыть меню"
              >
                ✕
              </button>
            </div>
            <nav className="flex flex-1 flex-col gap-1 overflow-y-auto p-3">
              {links.map((link) => (
                <NavLink key={link.to} to={link.to} end={link.end} className={drawerLinkClass}>
                  {link.label}
                </NavLink>
              ))}
            </nav>
            <div className="space-y-2 border-t border-slate-200 p-3">
              <p className="px-1 text-sm text-slate-500">
                {user?.username}
                {user?.is_admin && <span className="ml-2 rounded bg-amber-100 px-1.5 py-0.5 text-xs text-amber-700">admin</span>}
              </p>
              <Button variant="secondary" className="w-full" onClick={handleLogout}>
                Выйти
              </Button>
            </div>
          </aside>
        </div>
      )}

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6">
        <Outlet />
      </main>
    </div>
  );
}
