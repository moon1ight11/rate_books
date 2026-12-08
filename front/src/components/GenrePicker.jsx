import { cx } from '../lib/utils';

export default function GenrePicker({ genres = [], value = [], onChange }) {
  const toggle = (id) => {
    onChange(value.includes(id) ? value.filter((item) => item !== id) : [...value, id]);
  };

  if (!genres.length) {
    return <p className="text-sm text-slate-500">Жанры ещё не созданы.</p>;
  }

  return (
    <div className="flex flex-wrap gap-2">
      {genres.map((genre) => {
        const active = value.includes(genre.id);
        return (
          <button
            key={genre.id}
            type="button"
            onClick={() => toggle(genre.id)}
            className={cx(
              'rounded-full px-3 py-1 text-sm transition ring-1',
              active
                ? 'bg-indigo-600 text-white ring-indigo-600'
                : 'bg-white text-slate-600 ring-slate-300 hover:bg-slate-50',
            )}
          >
            {genre.name}
          </button>
        );
      })}
    </div>
  );
}
