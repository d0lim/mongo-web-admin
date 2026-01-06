import { apiClient } from './client';
import type { Connection, ConnectionInput } from '../types';

export function getConnections() {
  return apiClient.get<Connection[]>('/connections');
}

export function getConnection(id: string) {
  return apiClient.get<Connection>(`/connections/${id}`);
}

export function createConnection(input: ConnectionInput) {
  return apiClient.post<Connection>('/connections', input);
}

export function updateConnection(id: string, input: ConnectionInput) {
  return apiClient.put<Connection>(`/connections/${id}`, input);
}

export function deleteConnection(id: string) {
  return apiClient.delete<{ message: string }>(`/connections/${id}`);
}

export function testConnection(input: ConnectionInput) {
  return apiClient.post<{ message: string }>('/connections/test', input);
}

export function testExistingConnection(id: string) {
  return apiClient.post<{ message: string }>(`/connections/${id}/test`);
}

export function connectToConnection(id: string) {
  return apiClient.post<{ message: string }>(`/connections/${id}/connect`);
}

export function disconnectFromConnection(id: string) {
  return apiClient.post<{ message: string }>(`/connections/${id}/disconnect`);
}
