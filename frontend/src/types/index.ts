export interface Connection {
  id: string;
  name: string;
  host: string;
  port: number;
  database?: string;
  username?: string;
  authSource?: string;
  tls: boolean;
  tlsInsecure: boolean;
  replicaSet?: string;
  directConnect: boolean;
  createdAt: string;
  updatedAt: string;
  lastConnectedAt?: string;
}

export interface ConnectionInput {
  name: string;
  uri?: string;
  host?: string;
  port?: number;
  database?: string;
  username?: string;
  password?: string;
  authSource?: string;
  tls?: boolean;
  tlsInsecure?: boolean;
  replicaSet?: string;
  directConnect?: boolean;
}

export interface Database {
  name: string;
  sizeOnDisk: number;
  empty: boolean;
}

export interface Collection {
  name: string;
  type: string;
  documentCount: number;
  stats?: CollectionStats;
}

export interface CollectionStats {
  size: number;
  storageSize: number;
  indexSize: number;
  totalSize: number;
  avgObjSize: number;
  indexCount: number;
}

export interface Document {
  _id: string | { $oid: string };
  [key: string]: unknown;
}

export interface Index {
  name: string;
  key: Record<string, number | string>;
  unique: boolean;
  sparse: boolean;
  ttl?: number;
  background: boolean;
  size?: number;
  accesses?: {
    ops: number;
    since: string;
  };
}

export interface IndexInput {
  keys: Record<string, number>;
  unique?: boolean;
  sparse?: boolean;
  ttl?: number;
  background?: boolean;
  name?: string;
}

export interface QueryInput {
  filter?: Record<string, unknown>;
  projection?: Record<string, unknown>;
  sort?: Record<string, number>;
  skip?: number;
  limit?: number;
}

export interface AggregateInput {
  pipeline: Record<string, unknown>[];
}

export interface ExplainResult {
  queryPlanner: Record<string, unknown>;
  executionStats?: Record<string, unknown>;
  serverInfo?: Record<string, unknown>;
}

export interface ServerStatus {
  host: string;
  version: string;
  uptime: number;
  connections: Record<string, unknown>;
  network: Record<string, unknown>;
  opcounters: Record<string, unknown>;
  mem: Record<string, unknown>;
}

export interface Operation {
  opid: string | number;
  active: boolean;
  type: string;
  ns: string;
  secs_running: number;
  query?: Record<string, unknown>;
  client: string;
}

export interface QueryHistory {
  id: string;
  connectionId: string;
  database: string;
  collection: string;
  query: Record<string, unknown>;
  createdAt: string;
}

export interface AuditLog {
  id: string;
  timestamp: string;
  user: string;
  action: string;
  resource: string;
  resourceId?: string;
  details?: Record<string, unknown>;
  ip: string;
}

export interface User {
  username: string;
  role: string;
}

export interface LoginInput {
  username: string;
  password: string;
}

export interface LoginResponse {
  accessToken: string;
  refreshToken: string;
  expiresIn: number;
}

export interface ApiResponse<T> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
    details?: string;
  };
  meta?: {
    total: number;
    page: number;
    pageSize: number;
    totalPages: number;
  };
}
