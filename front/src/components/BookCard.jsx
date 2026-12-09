import { Link } from 'react-router-dom';
import { authorName, coverUrl, formatYear, plural } from '../lib/utils';
import { Badge } from './ui';

export default function BookCard({ book, author }) {
  return (
    <Link
      to={`/books/${book.id}`}
      className="group flex gap-4 rounded-xl bg-white p-3 shadow-sm ring-1 ring-slate-200 transition hover:ring-indigo-300"
    >
      <img
        src={coverUrl(book)}
        alt={`Обложка «${book.title}»`}
        loading="lazy"
        onError={(event) => {
          event.currentTarget.onerror = null;
          event.currentTarget.src = '/static/placeholder.jpg';
        }}
        className="h-28 w-[84px] shrink-0 rounded-lg bg-slate-100 object-cover"
      />
      <div className="flex min-w-0 flex-col">
        <h3 className="line-clamp-2 font-semibold text-slate-900 group-hover:text-indigo-700">{book.title}</h3>
        <p className="mt-1 text-sm text-slate-500">{authorName(book.author || author)}</p>
        <p className="mt-1 text-xs text-slate-400">
          {book.release_date ? `${formatYear(book.release_date)} г.` : 'Дата издания неизвестна'}
        </p>
        <div className="mt-auto flex flex-wrap items-center gap-1.5 pt-2">
          {(book.genres || []).slice(0, 3).map((genre) => (
            <Badge key={genre.id} tone="indigo">
              {genre.name}
            </Badge>
          ))}
          {book.readers_count > 0 && (
            <span className="text-xs text-slate-400">
              {book.readers_count} {plural(book.readers_count, 'читатель', 'читателя', 'читателей')}
            </span>
          )}
        </div>
      </div>
    </Link>
  );
}
