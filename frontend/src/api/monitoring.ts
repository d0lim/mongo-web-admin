import { apiClient } from './client';
import type { ServerStatus, Operation, AuditLog } from '../types';

export function getServerStatus(connId: string) {
  return apiClient.get<ServerStatus>(`/connections/${connId}/server-status`);
}

export function getCurrentOperations(connId: string) {
  return apiClient.get<Operation[]>(`/connections/${connId}/operations`);
}

export function getAuditLogs(page = 1, pageSize = 50) {
  return apiClient.get<AuditLog[]>(`/audit-logs?page=${page}&pageSize=${pageSize}`);
}
