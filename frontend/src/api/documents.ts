import { apiClient } from './client';
import type { Document, QueryInput, AggregateInput, QueryHistory } from '../types';

export function getDocuments(
  connId: string,
  dbName: string,
  collName: string,
  params: {
    page?: number;
    pageSize?: number;
    filter?: string;
    sort?: string;
    projection?: string;
  } = {}
) {
  const searchParams = new URLSearchParams();
  searchParams.set('connId', connId);
  if (params.page) searchParams.set('page', String(params.page));
  if (params.pageSize) searchParams.set('pageSize', String(params.pageSize));
  if (params.filter) searchParams.set('filter', params.filter);
  if (params.sort) searchParams.set('sort', params.sort);
  if (params.projection) searchParams.set('projection', params.projection);

  return apiClient.get<Document[]>(`/databases/${dbName}/collections/${collName}/documents?${searchParams}`);
}

export function getDocument(connId: string, dbName: string, collName: string, id: string) {
  return apiClient.get<Document>(`/databases/${dbName}/collections/${collName}/documents/${id}?connId=${connId}`);
}

export function createDocument(connId: string, dbName: string, collName: string, doc: Record<string, unknown>) {
  return apiClient.post<Document>(`/databases/${dbName}/collections/${collName}/documents?connId=${connId}`, doc);
}

export function updateDocument(connId: string, dbName: string, collName: string, id: string, doc: Record<string, unknown>) {
  return apiClient.put<{ message: string }>(`/databases/${dbName}/collections/${collName}/documents/${id}?connId=${connId}`, doc);
}

export function deleteDocument(connId: string, dbName: string, collName: string, id: string) {
  return apiClient.delete<{ message: string }>(`/databases/${dbName}/collections/${collName}/documents/${id}?connId=${connId}`);
}

export function bulkDeleteDocuments(connId: string, dbName: string, collName: string, ids: string[]) {
  return apiClient.post<{ deletedCount: number }>(`/databases/${dbName}/collections/${collName}/documents/bulk-delete?connId=${connId}`, { ids });
}

export function queryDocuments(connId: string, dbName: string, collName: string, query: QueryInput) {
  return apiClient.post<Document[]>(`/databases/${dbName}/collections/${collName}/query?connId=${connId}`, query);
}

export function aggregateDocuments(connId: string, dbName: string, collName: string, input: AggregateInput) {
  return apiClient.post<Document[]>(`/databases/${dbName}/collections/${collName}/aggregate?connId=${connId}`, input);
}

export function exportDocuments(connId: string, dbName: string, collName: string, format: 'json' | 'csv', filter?: string) {
  const searchParams = new URLSearchParams();
  searchParams.set('connId', connId);
  searchParams.set('format', format);
  if (filter) searchParams.set('filter', filter);

  return `/api/v1/databases/${dbName}/collections/${collName}/export?${searchParams}`;
}

export function getQueryHistory(connId: string, limit = 50) {
  return apiClient.get<QueryHistory[]>(`/databases/_/collections/_/query-history?connId=${connId}&limit=${limit}`);
}
