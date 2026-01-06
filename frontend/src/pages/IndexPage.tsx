import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { ArrowLeft, Plus, Trash2, BarChart3, Loader2 } from 'lucide-react';
import { useAppStore } from '../stores/appStore';
import { getIndexes, createIndex, dropIndex, getIndexStats } from '../api/indexes';
import type { IndexInput } from '../types';
import toast from 'react-hot-toast';

export default function IndexPage() {
  const { db, coll } = useParams<{ db: string; coll: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const currentConnection = useAppStore((state) => state.currentConnection);

  const [showCreate, setShowCreate] = useState(false);
  const [showStats, setShowStats] = useState(false);
  const [newIndex, setNewIndex] = useState<IndexInput>({
    keys: {},
    unique: false,
    sparse: false,
    background: true,
  });
  const [keyInput, setKeyInput] = useState({ field: '', order: 1 });

  const connId = currentConnection?.id || '';

  const { data: indexesData, isLoading } = useQuery({
    queryKey: ['indexes', connId, db, coll],
    queryFn: () => getIndexes(connId, db!, coll!),
    enabled: !!connId && !!db && !!coll,
  });

  const { data: statsData } = useQuery({
    queryKey: ['indexStats', connId, db, coll],
    queryFn: () => getIndexStats(connId, db!, coll!),
    enabled: !!connId && !!db && !!coll && showStats,
  });

  const indexes = indexesData?.data || [];
  const stats = statsData?.data || [];

  const createMutation = useMutation({
    mutationFn: (input: IndexInput) => createIndex(connId, db!, coll!, input),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['indexes', connId, db, coll] });
      toast.success('Index created');
      setShowCreate(false);
      setNewIndex({ keys: {}, unique: false, sparse: false, background: true });
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to create index');
    },
  });

  const dropMutation = useMutation({
    mutationFn: (indexName: string) => dropIndex(connId, db!, coll!, indexName),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['indexes', connId, db, coll] });
      toast.success('Index dropped');
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to drop index');
    },
  });

  const handleAddKey = () => {
    if (!keyInput.field) return;
    setNewIndex({
      ...newIndex,
      keys: { ...newIndex.keys, [keyInput.field]: keyInput.order },
    });
    setKeyInput({ field: '', order: 1 });
  };

  const handleRemoveKey = (field: string) => {
    const { [field]: _, ...rest } = newIndex.keys;
    setNewIndex({ ...newIndex, keys: rest });
  };

  const handleCreate = () => {
    if (Object.keys(newIndex.keys).length === 0) {
      toast.error('At least one key is required');
      return;
    }
    createMutation.mutate(newIndex);
  };

  const handleDrop = (indexName: string) => {
    if (indexName === '_id_') {
      toast.error('Cannot drop the _id index');
      return;
    }
    if (window.confirm(`Are you sure you want to drop index "${indexName}"?`)) {
      dropMutation.mutate(indexName);
    }
  };

  const getStatForIndex = (indexName: string) => {
    return stats.find((s) => s.name === indexName);
  };

  if (!currentConnection) {
    return (
      <div className="flex items-center justify-center h-full text-gray-500">
        Please select a connection first
      </div>
    );
  }

  return (
    <div className="space-y-4">
      {/* Header */}
      <div className="flex items-center justify-between">
        <div className="flex items-center gap-4">
          <button
            onClick={() => navigate(`/${db}/${coll}`)}
            className="p-2 hover:bg-gray-100 rounded-lg"
          >
            <ArrowLeft className="w-5 h-5" />
          </button>
          <div>
            <h1 className="text-xl font-bold text-gray-900">Indexes</h1>
            <p className="text-sm text-gray-500">
              {db}.{coll}
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() => setShowStats(!showStats)}
            className={`flex items-center gap-2 px-3 py-2 border rounded-lg ${
              showStats ? 'bg-mongo-green/10 border-mongo-green text-mongo-green-dark' : 'border-gray-300 text-gray-700 hover:bg-gray-50'
            }`}
          >
            <BarChart3 className="w-4 h-4" />
            Stats
          </button>
          <button
            onClick={() => setShowCreate(true)}
            className="flex items-center gap-2 px-3 py-2 bg-mongo-green text-gray-900 font-medium rounded-lg hover:bg-mongo-green/90"
          >
            <Plus className="w-4 h-4" />
            Create Index
          </button>
        </div>
      </div>

      {/* Indexes List */}
      {isLoading ? (
        <div className="flex items-center justify-center h-64 text-gray-500">
          Loading...
        </div>
      ) : (
        <div className="bg-white rounded-xl border border-gray-200 overflow-hidden">
          <table className="w-full">
            <thead className="bg-gray-50 border-b border-gray-200">
              <tr>
                <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                  Name
                </th>
                <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                  Keys
                </th>
                <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                  Properties
                </th>
                {showStats && (
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                    Usage
                  </th>
                )}
                <th className="px-4 py-3 text-right text-xs font-semibold text-gray-500 uppercase">
                  Actions
                </th>
              </tr>
            </thead>
            <tbody className="divide-y divide-gray-100">
              {indexes.map((index) => {
                const stat = showStats ? getStatForIndex(index.name) : null;
                return (
                  <tr key={index.name} className="hover:bg-gray-50">
                    <td className="px-4 py-3">
                      <span className="font-mono text-sm">{index.name}</span>
                    </td>
                    <td className="px-4 py-3">
                      <div className="flex flex-wrap gap-1">
                        {Object.entries(index.key).map(([field, order]) => (
                          <span
                            key={field}
                            className="px-2 py-1 bg-gray-100 rounded text-xs font-mono"
                          >
                            {field}: {String(order)}
                          </span>
                        ))}
                      </div>
                    </td>
                    <td className="px-4 py-3">
                      <div className="flex flex-wrap gap-1">
                        {index.unique && (
                          <span className="px-2 py-1 bg-blue-100 text-blue-700 rounded text-xs">
                            unique
                          </span>
                        )}
                        {index.sparse && (
                          <span className="px-2 py-1 bg-yellow-100 text-yellow-700 rounded text-xs">
                            sparse
                          </span>
                        )}
                        {index.ttl && (
                          <span className="px-2 py-1 bg-purple-100 text-purple-700 rounded text-xs">
                            TTL: {index.ttl}s
                          </span>
                        )}
                      </div>
                    </td>
                    {showStats && (
                      <td className="px-4 py-3">
                        {stat ? (
                          <span className="text-sm">
                            {(stat.accesses as { ops?: number })?.ops?.toLocaleString() || 0} ops
                          </span>
                        ) : (
                          <span className="text-gray-400">-</span>
                        )}
                      </td>
                    )}
                    <td className="px-4 py-3 text-right">
                      {index.name !== '_id_' && (
                        <button
                          onClick={() => handleDrop(index.name)}
                          className="p-1 hover:bg-red-50 rounded"
                          title="Drop Index"
                        >
                          <Trash2 className="w-4 h-4 text-red-500" />
                        </button>
                      )}
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      {/* Create Index Modal */}
      {showCreate && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white rounded-xl w-full max-w-lg">
            <div className="p-4 border-b border-gray-200 flex items-center justify-between">
              <h2 className="text-lg font-semibold">Create Index</h2>
              <button
                onClick={() => setShowCreate(false)}
                className="text-gray-500 hover:text-gray-700 text-xl"
              >
                &times;
              </button>
            </div>

            <div className="p-4 space-y-4">
              {/* Keys */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Index Keys
                </label>
                <div className="flex gap-2 mb-2">
                  <input
                    type="text"
                    value={keyInput.field}
                    onChange={(e) =>
                      setKeyInput({ ...keyInput, field: e.target.value })
                    }
                    placeholder="Field name"
                    className="flex-1 px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green"
                  />
                  <select
                    value={keyInput.order}
                    onChange={(e) =>
                      setKeyInput({ ...keyInput, order: parseInt(e.target.value) })
                    }
                    className="px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green"
                  >
                    <option value={1}>ASC (1)</option>
                    <option value={-1}>DESC (-1)</option>
                  </select>
                  <button
                    onClick={handleAddKey}
                    className="px-3 py-2 bg-gray-100 rounded-lg hover:bg-gray-200"
                  >
                    Add
                  </button>
                </div>
                {Object.keys(newIndex.keys).length > 0 && (
                  <div className="flex flex-wrap gap-2">
                    {Object.entries(newIndex.keys).map(([field, order]) => (
                      <span
                        key={field}
                        className="flex items-center gap-1 px-2 py-1 bg-gray-100 rounded text-sm"
                      >
                        {field}: {order}
                        <button
                          onClick={() => handleRemoveKey(field)}
                          className="text-gray-500 hover:text-gray-700"
                        >
                          &times;
                        </button>
                      </span>
                    ))}
                  </div>
                )}
              </div>

              {/* Options */}
              <div className="space-y-2">
                <label className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    checked={newIndex.unique}
                    onChange={(e) =>
                      setNewIndex({ ...newIndex, unique: e.target.checked })
                    }
                    className="rounded text-mongo-green"
                  />
                  <span className="text-sm text-gray-700">Unique</span>
                </label>
                <label className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    checked={newIndex.sparse}
                    onChange={(e) =>
                      setNewIndex({ ...newIndex, sparse: e.target.checked })
                    }
                    className="rounded text-mongo-green"
                  />
                  <span className="text-sm text-gray-700">Sparse</span>
                </label>
                <label className="flex items-center gap-2">
                  <input
                    type="checkbox"
                    checked={newIndex.background}
                    onChange={(e) =>
                      setNewIndex({ ...newIndex, background: e.target.checked })
                    }
                    className="rounded text-mongo-green"
                  />
                  <span className="text-sm text-gray-700">Background</span>
                </label>
              </div>

              {/* TTL */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  TTL (seconds, optional)
                </label>
                <input
                  type="number"
                  value={newIndex.ttl || ''}
                  onChange={(e) =>
                    setNewIndex({
                      ...newIndex,
                      ttl: e.target.value ? parseInt(e.target.value) : undefined,
                    })
                  }
                  placeholder="e.g., 3600"
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green"
                />
              </div>
            </div>

            <div className="p-4 border-t border-gray-200 flex justify-end gap-2">
              <button
                onClick={() => setShowCreate(false)}
                className="px-4 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50"
              >
                Cancel
              </button>
              <button
                onClick={handleCreate}
                disabled={createMutation.isPending}
                className="flex items-center gap-2 px-4 py-2 bg-mongo-green text-gray-900 font-medium rounded-lg hover:bg-mongo-green/90 disabled:opacity-50"
              >
                {createMutation.isPending && (
                  <Loader2 className="w-4 h-4 animate-spin" />
                )}
                Create Index
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
