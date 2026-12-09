const API_BASE = (import.meta.env.VITE_API_BASE || '').replace(/\/$/, '');

export class ApiError extends Error {
  constructor(message, status = 0, code, details) {
    super(message);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

function readCookie(name) {
  return document.cookie.split('; ').reduce((acc, part) => {
    const idx = part.indexOf('=');
    if (idx === -1) return acc;
    return part.slice(0, idx) === name ? decodeURIComponent(part.slice(idx + 1)) : acc;
  }, '');
}

function buildQuery(query) {
  if (!query) return '';
  const params = new URLSearchParams();
  Object.entries(query).forEach(([key, value]) => {
    if (value === undefined || value === null || value === '') return;
    params.set(key, String(value));
  });
  const result = params.toString();
  return result ? `?${result}` : '';
}

async function request(path, { method = 'GET', body, form, query } = {}) {
  const upper = method.toUpperCase();
  const headers = { Accept: 'application/json' };

  if (upper !== 'GET' && upper !== 'HEAD') {
    headers['X-CSRF-Token'] = readCookie('csrf_token');
  }

  let payload;
  if (form) {
    payload = form;
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json';
    payload = JSON.stringify(body);
  }

  let response;
  try {
    response = await fetch(`${API_BASE}${path}${buildQuery(query)}`, {
      method: upper,
      headers,
      credentials: 'include',
      body: payload,
    });
  } catch {
    throw new ApiError('Не удалось связаться с сервером');
  }

  if (response.status === 204) return null;

  const text = await response.text();
  let data = null;
  if (text) {
    try {
      data = JSON.parse(text);
    } catch {
      data = null;
    }
  }

  if (!response.ok) {
    const appError = data?.error;
    if (response.status === 401) {
      window.dispatchEvent(new Event('auth:unauthorized'));
    }
    throw new ApiError(appError?.message || `Ошибка ${response.status}`, response.status, appError?.code, appError?.details);
  }

  return data;
}

export const api = {
  auth: {
    login: (body) => request('/api/auth/login', { method: 'POST', body }),
    register: (body) => request('/api/auth/register', { method: 'POST', body }),
    logout: () => request('/api/auth/logout', { method: 'POST' }),
    changePassword: (body) => request('/api/auth/password', { method: 'PUT', body }),
  },
  me: {
    get: () => request('/api/users/me'),
    update: (body) => request('/api/users/me', { method: 'PUT', body }),
    remove: (body) => request('/api/users/me', { method: 'DELETE', body }),
  },
  users: {
    list: (query) => request('/api/users', { query }),
    remove: (id) => request(`/api/users/${id}`, { method: 'DELETE' }),
  },
  books: {
    list: (query) => request('/api/books', { query }),
    get: (id) => request(`/api/books/${id}`),
    create: (body) => request('/api/books', { method: 'POST', body }),
    update: (id, body) => request(`/api/books/${id}`, { method: 'PUT', body }),
    remove: (id) => request(`/api/books/${id}`, { method: 'DELETE' }),
    merge: (body) => request('/api/books/merge', { method: 'POST', body }),
  },
  myBooks: {
    list: (query) => request('/api/my-books', { query }),
    get: (id) => request(`/api/my-books/${id}`),
    add: (body) => request('/api/my-books', { method: 'POST', body }),
    update: (id, body) => request(`/api/my-books/${id}`, { method: 'PUT', body }),
    remove: (id) => request(`/api/my-books/${id}`, { method: 'DELETE' }),
    stats: () => request('/api/my-books/stats'),
  },
  authors: {
    list: (query) => request('/api/authors', { query }),
    get: (id) => request(`/api/authors/${id}`),
    books: (id, query) => request(`/api/authors/${id}/books`, { query }),
    create: (body) => request('/api/authors', { method: 'POST', body }),
    update: (id, body) => request(`/api/authors/${id}`, { method: 'PUT', body }),
    remove: (id) => request(`/api/authors/${id}`, { method: 'DELETE' }),
    merge: (body) => request('/api/authors/merge', { method: 'POST', body }),
    uploadPhoto: (id, file) => {
      const form = new FormData();
      form.append('file', file);
      return request(`/api/authors/${id}/photo`, { method: 'POST', form });
    },
    removePhoto: (id) => request(`/api/authors/${id}/photo`, { method: 'DELETE' }),
  },
  genres: {
    list: () => request('/api/genres'),
    create: (body) => request('/api/genres', { method: 'POST', body }),
    update: (id, body) => request(`/api/genres/${id}`, { method: 'PUT', body }),
    remove: (id) => request(`/api/genres/${id}`, { method: 'DELETE' }),
  },
  covers: {
    get: (bookId) => request(`/api/covers/${bookId}`),
    candidates: (bookId) => request(`/api/covers/${bookId}/candidates`),
    selectCandidate: (bookId, idx) =>
      request(`/api/covers/${bookId}/candidates/${idx}/select`, { method: 'POST' }),
    upload: (bookId, file) => {
      const form = new FormData();
      form.append('file', file);
      return request(`/api/covers/${bookId}`, { method: 'POST', form });
    },
    remove: (bookId) => request(`/api/covers/${bookId}`, { method: 'DELETE' }),
  },
  admin: {
    stats: () => request('/api/admin/stats'),
  },
  health: () => request('/health'),
};
