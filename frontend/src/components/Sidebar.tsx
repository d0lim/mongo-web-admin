import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  Database,
  ChevronRight,
  ChevronDown,
  Folder,
  Table,
  Plus,
  RefreshCw,
  Server,
} from 'lucide-react';
import { useAppStore } from '../stores/appStore';
import { getDatabases, getCollections } from '../api/databases';
import { getConnections, connectToConnection } from '../api/connections';
import type { Database as DatabaseType, Collection } from '../types';
import toast from 'react-hot-toast';

export default function Sidebar() {
  const navigate = useNavigate();
  const {
    currentConnection,
    currentDatabase,
    currentCollection,
    sidebarOpen,
    setCurrentConnection,
    setCurrentDatabase,
    setCurrentCollection,
  } = useAppStore();

  const [expandedDbs, setExpandedDbs] = useState<Set<string>>(new Set());

  const { data: connectionsData, refetch: refetchConnections } = useQuery({
    queryKey: ['connections'],
    queryFn: getConnections,
  });

  const { data: databasesData, refetch: refetchDatabases } = useQuery({
    queryKey: ['databases', currentConnection?.id],
    queryFn: () => getDatabases(currentConnection!.id),
    enabled: !!currentConnection,
  });

  const connections = connectionsData?.data || [];
  const databases = databasesData?.data || [];

  const handleConnectionSelect = async (conn: typeof connections[0]) => {
    try {
      await connectToConnection(conn.id);
      setCurrentConnection(conn);
      toast.success(`Connected to ${conn.name}`);
    } catch {
      toast.error('Failed to connect');
    }
  };

  const toggleDb = (dbName: string) => {
    const newExpanded = new Set(expandedDbs);
    if (newExpanded.has(dbName)) {
      newExpanded.delete(dbName);
    } else {
      newExpanded.add(dbName);
    }
    setExpandedDbs(newExpanded);
    setCurrentDatabase(dbName);
  };

  const handleCollectionSelect = (dbName: string, collName: string) => {
    setCurrentDatabase(dbName);
    setCurrentCollection(collName);
    navigate(`/${dbName}/${collName}`);
  };

  if (!sidebarOpen) return null;

  return (
    <aside className="fixed left-0 top-0 w-64 h-full bg-gray-900 text-gray-100 overflow-hidden flex flex-col">
      {/* Logo */}
      <div className="h-14 flex items-center px-4 border-b border-gray-800">
        <Database className="w-6 h-6 text-mongo-green mr-2" />
        <span className="font-semibold text-lg">MongoDB Admin</span>
      </div>

      {/* Connection Selector */}
      <div className="p-3 border-b border-gray-800">
        <div className="flex items-center justify-between mb-2">
          <span className="text-xs font-medium text-gray-400 uppercase">
            Connections
          </span>
          <div className="flex gap-1">
            <button
              onClick={() => refetchConnections()}
              className="p-1 hover:bg-gray-800 rounded"
              title="Refresh"
            >
              <RefreshCw className="w-3.5 h-3.5 text-gray-400" />
            </button>
            <button
              onClick={() => navigate('/connections/new')}
              className="p-1 hover:bg-gray-800 rounded"
              title="Add Connection"
            >
              <Plus className="w-3.5 h-3.5 text-gray-400" />
            </button>
          </div>
        </div>
        <select
          value={currentConnection?.id || ''}
          onChange={(e) => {
            const conn = connections.find((c) => c.id === e.target.value);
            if (conn) handleConnectionSelect(conn);
          }}
          className="w-full bg-gray-800 text-gray-200 text-sm rounded px-2 py-1.5 border border-gray-700 focus:outline-none focus:border-mongo-green"
        >
          <option value="">Select connection...</option>
          {connections.map((conn) => (
            <option key={conn.id} value={conn.id}>
              {conn.name}
            </option>
          ))}
        </select>
      </div>

      {/* Database Tree */}
      <div className="flex-1 overflow-y-auto p-2">
        {currentConnection ? (
          <>
            <div className="flex items-center justify-between px-2 py-1">
              <span className="text-xs font-medium text-gray-400 uppercase">
                Databases
              </span>
              <button
                onClick={() => refetchDatabases()}
                className="p-1 hover:bg-gray-800 rounded"
                title="Refresh"
              >
                <RefreshCw className="w-3.5 h-3.5 text-gray-400" />
              </button>
            </div>

            {databases.map((db: DatabaseType) => (
              <DatabaseItem
                key={db.name}
                database={db}
                isExpanded={expandedDbs.has(db.name)}
                isSelected={currentDatabase === db.name}
                onToggle={() => toggleDb(db.name)}
                onSelectCollection={(coll) =>
                  handleCollectionSelect(db.name, coll)
                }
                selectedCollection={
                  currentDatabase === db.name ? currentCollection : null
                }
                connectionId={currentConnection.id}
              />
            ))}
          </>
        ) : (
          <div className="flex flex-col items-center justify-center h-full text-gray-500 text-sm">
            <Server className="w-12 h-12 mb-3 opacity-50" />
            <p>No connection selected</p>
            <button
              onClick={() => navigate('/connections/new')}
              className="mt-3 text-mongo-green hover:underline"
            >
              Add a connection
            </button>
          </div>
        )}
      </div>
    </aside>
  );
}

function DatabaseItem({
  database,
  isExpanded,
  isSelected,
  onToggle,
  onSelectCollection,
  selectedCollection,
  connectionId,
}: {
  database: DatabaseType;
  isExpanded: boolean;
  isSelected: boolean;
  onToggle: () => void;
  onSelectCollection: (coll: string) => void;
  selectedCollection: string | null;
  connectionId: string;
}) {
  const { data: collectionsData } = useQuery({
    queryKey: ['collections', connectionId, database.name],
    queryFn: () => getCollections(connectionId, database.name),
    enabled: isExpanded,
  });

  const collections = collectionsData?.data || [];

  return (
    <div className="mb-1">
      <button
        onClick={onToggle}
        className={`w-full flex items-center gap-2 px-2 py-1.5 rounded text-sm hover:bg-gray-800 ${
          isSelected ? 'bg-gray-800' : ''
        }`}
      >
        {isExpanded ? (
          <ChevronDown className="w-4 h-4 text-gray-500" />
        ) : (
          <ChevronRight className="w-4 h-4 text-gray-500" />
        )}
        <Folder className="w-4 h-4 text-yellow-500" />
        <span className="flex-1 text-left truncate">{database.name}</span>
        <span className="text-xs text-gray-500">
          {formatBytes(database.sizeOnDisk)}
        </span>
      </button>

      {isExpanded && collections.length > 0 && (
        <div className="ml-6 mt-1 space-y-0.5">
          {collections.map((coll: Collection) => (
            <button
              key={coll.name}
              onClick={() => onSelectCollection(coll.name)}
              className={`w-full flex items-center gap-2 px-2 py-1 rounded text-sm hover:bg-gray-800 ${
                selectedCollection === coll.name
                  ? 'bg-mongo-green/20 text-mongo-green'
                  : 'text-gray-300'
              }`}
            >
              <Table className="w-3.5 h-3.5" />
              <span className="flex-1 text-left truncate">{coll.name}</span>
              <span className="text-xs text-gray-500">
                {coll.documentCount.toLocaleString()}
              </span>
            </button>
          ))}
        </div>
      )}
    </div>
  );
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(1)) + ' ' + sizes[i];
}
