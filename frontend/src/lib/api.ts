import type { DocumentSearchResult, LoadResponse, StatusResponse } from './types';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, options);
  const body = await res.json();
  if (!res.ok) {
    throw new Error((body as { error?: string }).error ?? `HTTP ${res.status}`);
  }
  return body as T;
}

export function getStatus(): Promise<StatusResponse> {
  return request('/status');
}

export async function search(query: string, topDocuments: number): Promise<DocumentSearchResult[]> {
  const data = await request<{ results: DocumentSearchResult[] }>('/search', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ query, limit: topDocuments }),
  });
  return data.results ?? [];
}

export function loadDocuments(folder: string, chunkSize: number): Promise<LoadResponse> {
  return request('/load', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ folder, chunk_size: chunkSize }),
  });
}
