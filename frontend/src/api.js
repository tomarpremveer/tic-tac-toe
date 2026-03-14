export const API_BASE = 'http://localhost:8080';

export function getUserId() {
  return localStorage.getItem('tie_tac_toe_user_id') || '';
}

export function setUserId(id) {
  localStorage.setItem('tie_tac_toe_user_id', id);
}

export async function fetchWithAuth(endpoint, options = {}) {
  const userId = getUserId();
  const headers = {
    'Content-Type': 'application/json',
    ...(userId ? { 'X-User-Id': userId } : {}),
    ...(options.headers || {})
  };

  const response = await fetch(`${API_BASE}${endpoint}`, {
    ...options,
    headers
  });

  if (!response.ok) {
    const err = await response.json().catch(() => ({}));
    throw new Error(err.error || `HTTP Error ${response.status}`);
  }

  return response.json();
}

export async function createGame() {
  return fetchWithAuth('/games', { method: 'POST' });
}

export async function listGames() {
  return fetchWithAuth('/games');
}

export async function getGame(gameId) {
  return fetchWithAuth(`/games/${gameId}`);
}
