import { Link } from 'react-router-dom';

export default function NotFoundPage() {
  return (
    <div className="py-20 text-center">
      <p className="text-5xl" aria-hidden="true">
        🔍
      </p>
      <h1 className="mt-4 text-2xl font-semibold text-slate-900">Страница не найдена</h1>
      <p className="mt-1 text-sm text-slate-500">Возможно, ссылка устарела.</p>
      <Link to="/" className="mt-6 inline-block rounded-lg bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700">
        В каталог
      </Link>
    </div>
  );
}
