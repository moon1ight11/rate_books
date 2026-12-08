import { useCallback, useEffect, useState } from 'react';
import { api } from '../lib/api';
import { EmptyState, ErrorBanner, Loading, PageHeader } from '../components/ui';
import { formatDate, formatNumber } from '../lib/utils';

function StatCard({ label, value, hint }) {
  return (
    <div className="rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
      <p className="text-xs uppercase tracking-wide text-slate-400">{label}</p>
      <p className="mt-2 text-3xl font-semibold text-slate-900">{value}</p>
      {hint && <p className="mt-1 text-xs text-slate-400">{hint}</p>}
    </div>
  );
}

function Card({ title, children }) {
  return (
    <div className="rounded-xl bg-white p-5 shadow-sm ring-1 ring-slate-200">
      <h2 className="mb-4 text-sm font-semibold uppercase tracking-wide text-slate-500">{title}</h2>
      {children}
    </div>
  );
}

function Bars({ items, getLabel, getValue, getHint, emptyText }) {
  if (!Array.isArray(items) || items.length === 0) return <p className="text-sm text-slate-500">{emptyText}</p>;
  const max = Math.max(...items.map((item) => getValue(item) || 0), 1);
  return (
    <ul className="space-y-2">
      {items.map((item, index) => (
        <li key={`${getLabel(item)}-${index}`}>
          <div className="mb-1 flex items-baseline justify-between gap-2 text-sm">
            <span className="truncate text-slate-700">{getLabel(item)}</span>
            <span className="shrink-0 text-xs text-slate-500">
              {getValue(item)}
              {getHint ? ` · ${getHint(item)}` : ''}
            </span>
          </div>
          <div className="h-2 rounded-full bg-slate-100">
            <div
              className="h-2 rounded-full bg-indigo-500"
              style={{ width: `${Math.max(4, (getValue(item) / max) * 100)}%` }}
            />
          </div>
        </li>
      ))}
    </ul>
  );
}

export default function StatsPage() {
  const [stats, setStats] = useState(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState(null);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);
    try {
      setStats(await api.myBooks.stats());
    } catch (err) {
      setError(err);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  if (loading) return <Loading />;
  if (error) return <ErrorBanner error={error} onRetry={load} />;
  if (!stats) return null;

  const isEmpty =
    !stats.total_read && !stats.total_want_to_read && !(stats.books_by_genre || []).length;

  return (
    <div>
      <PageHeader title="Моя статистика" description="Сводка по вашей библиотеке" />

      <div className="grid gap-4 sm:grid-cols-3">
        <StatCard label="Прочитано" value={stats.total_read ?? 0} hint="книг со статусом «Прочитана»" />
        <StatCard label="Хочу прочитать" value={stats.total_want_to_read ?? 0} hint="книг в планах" />
        <StatCard
          label="Средняя оценка"
          value={stats.avg_rating ? formatNumber(stats.avg_rating) : '—'}
          hint="по прочитанным книгам"
        />
      </div>

      {isEmpty ? (
        <div className="mt-6">
          <EmptyState
            title="Статистики пока нет"
            description="Добавьте книги и оценки, чтобы увидеть сводку."
          />
        </div>
      ) : (
        <div className="mt-6 grid gap-4 lg:grid-cols-2">
          <Card title="Книги по жанрам">
            <Bars
              items={stats.books_by_genre}
              getLabel={(item) => item.genre || 'Без жанра'}
              getValue={(item) => item.count}
              emptyText="Жанры не указаны."
            />
          </Card>

          <Card title="Книги по годам прочтения">
            <Bars
              items={stats.books_by_year}
              getLabel={(item) => item.year}
              getValue={(item) => item.count}
              getHint={(item) => (item.avg_rating ? `★ ${formatNumber(item.avg_rating, 1)}` : '')}
              emptyText="Нет прочитанных книг."
            />
          </Card>

          <Card title="Топ авторов по количеству">
            <Bars
              items={stats.top_authors_by_count}
              getLabel={(item) => item.author}
              getValue={(item) => item.count}
              emptyText="Пока нет данных."
            />
          </Card>

          <Card title="Топ авторов по средней оценке">
            <Bars
              items={stats.top_authors_by_rating}
              getLabel={(item) => item.author}
              getValue={(item) => item.count}
              getHint={(item) => (item.avg_rating ? `★ ${formatNumber(item.avg_rating, 1)}` : '')}
              emptyText="Пока нет оценок."
            />
          </Card>

          <Card title="Книги по году издания">
            <Bars
              items={stats.books_by_release_year}
              getLabel={(item) => item.year}
              getValue={(item) => item.count}
              emptyText="Даты издания не указаны."
            />
          </Card>

          <Card title="Новейшая и старейшая книги">
            <div className="grid gap-3 sm:grid-cols-2">
              {[
                { label: 'Новейшая', book: stats.newest_book },
                { label: 'Старейшая', book: stats.oldest_book },
              ].map(({ label, book }) => (
                <div key={label} className="rounded-lg bg-slate-50 p-3">
                  <p className="text-xs uppercase tracking-wide text-slate-400">{label}</p>
                  {book ? (
                    <>
                      <p className="mt-1 text-sm font-medium text-slate-900">{book.title}</p>
                      <p className="text-xs text-slate-500">{book.author}</p>
                      <p className="mt-1 text-xs text-slate-400">{formatDate(book.release_date, book.release_date_precision)}</p>
                    </>
                  ) : (
                    <p className="mt-1 text-sm text-slate-500">Нет данных</p>
                  )}
                </div>
              ))}
            </div>
          </Card>
        </div>
      )}
    </div>
  );
}
