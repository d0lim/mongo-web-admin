import { apiClient } from './client';
import type { Database, Collection, CollectionStats } from '../types';

export function getDatabases(connId: string) {
  return apiClient.get<Database[]>(`/connections/${connId}/databases`);
}

export function getDatabaseStats(connId: string, dbName: string) {
  return apiClient.get<Record<string, unknown>>(`/databases/${dbName}/stats?connId=${connId}`);
}

export function getCollections(connId: string, dbName: string) {
  return apiClient.get<Collection[]>(`/databases/${dbName}/collections?connId=${connId}`);
}

export function getCollectionStats(connId: string, dbName: string, collName: string) {
  return apiClient.get<CollectionStats>(`/databases/${dbName}/collections/${collName}/stats?connId=${connId}`);
}

export function createCollection(connId: string, dbName: string, name: string) {
  return apiClient.post<{ message: string; name: string }>(`/databases/${dbName}/collections?connId=${connId}`, { name });
}

export function dropCollection(connId: string, dbName: string, collName: string) {
  return apiClient.delete<{ message: string }>(`/databases/${dbName}/collections/${collName}?connId=${connId}`);
}
