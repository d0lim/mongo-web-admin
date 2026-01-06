import { apiClient } from './client';
import type { Index, IndexInput, ExplainResult, QueryInput } from '../types';

export function getIndexes(connId: string, dbName: string, collName: string) {
  return apiClient.get<Index[]>(`/databases/${dbName}/collections/${collName}/indexes?connId=${connId}`);
}

export function createIndex(connId: string, dbName: string, collName: string, input: IndexInput) {
  return apiClient.post<{ name: string; message: string }>(`/databases/${dbName}/collections/${collName}/indexes?connId=${connId}`, input);
}

export function dropIndex(connId: string, dbName: string, collName: string, indexName: string) {
  return apiClient.delete<{ message: string }>(`/databases/${dbName}/collections/${collName}/indexes/${indexName}?connId=${connId}`);
}

export function getIndexStats(connId: string, dbName: string, collName: string) {
  return apiClient.get<Record<string, unknown>[]>(`/databases/${dbName}/collections/${collName}/indexes/stats?connId=${connId}`);
}

export function explainQuery(connId: string, dbName: string, collName: string, query: QueryInput) {
  return apiClient.post<ExplainResult>(`/databases/${dbName}/collections/${collName}/explain?connId=${connId}`, query);
}
