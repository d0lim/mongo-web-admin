import { useState, useEffect } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowLeft, Loader2, Trash2, TestTube } from 'lucide-react';
import {
  getConnection,
  createConnection,
  updateConnection,
  deleteConnection,
  testConnection,
} from '../api/connections';
import type { ConnectionInput } from '../types';
import toast from 'react-hot-toast';

export default function ConnectionPage() {
  const navigate = useNavigate();
  const { id } = useParams();
  const queryClient = useQueryClient();
  const isEdit = !!id;

  const [formData, setFormData] = useState<ConnectionInput>({
    name: '',
    uri: '',
    host: 'localhost',
    port: 27017,
    database: '',
    username: '',
    password: '',
    authSource: 'admin',
    tls: false,
    tlsInsecure: false,
    replicaSet: '',
    directConnect: false,
  });

  const [useUri, setUseUri] = useState(true);
  const [testing, setTesting] = useState(false);

  const { data: connectionData } = useQuery({
    queryKey: ['connection', id],
    queryFn: () => getConnection(id!),
    enabled: isEdit,
  });

  useEffect(() => {
    if (connectionData?.data) {
      const conn = connectionData.data;
      setFormData({
        name: conn.name,
        host: conn.host,
        port: conn.port,
        database: conn.database || '',
        username: conn.username || '',
        password: '',
        authSource: conn.authSource || 'admin',
        tls: conn.tls,
        tlsInsecure: conn.tlsInsecure,
        replicaSet: conn.replicaSet || '',
        directConnect: conn.directConnect,
      });
      setUseUri(false);
    }
  }, [connectionData]);

  const createMutation = useMutation({
    mutationFn: createConnection,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['connections'] });
      toast.success('Connection created');
      navigate('/');
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to create connection');
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, data }: { id: string; data: ConnectionInput }) =>
      updateConnection(id, data),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['connections'] });
      queryClient.invalidateQueries({ queryKey: ['connection', id] });
      toast.success('Connection updated');
      navigate('/');
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to update connection');
    },
  });

  const deleteMutation = useMutation({
    mutationFn: deleteConnection,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['connections'] });
      toast.success('Connection deleted');
      navigate('/');
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to delete connection');
    },
  });

  const handleTest = async () => {
    setTesting(true);
    try {
      const result = await testConnection(formData);
      if (result.success) {
        toast.success('Connection successful!');
      } else {
        toast.error(result.error?.message || 'Connection failed');
      }
    } catch (error) {
      toast.error('Connection test failed');
    } finally {
      setTesting(false);
    }
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();

    if (!formData.name) {
      toast.error('Connection name is required');
      return;
    }

    if (useUri && !formData.uri) {
      toast.error('Connection URI is required');
      return;
    }

    if (!useUri && !formData.host) {
      toast.error('Host is required');
      return;
    }

    if (isEdit) {
      updateMutation.mutate({ id: id!, data: formData });
    } else {
      createMutation.mutate(formData);
    }
  };

  const handleDelete = () => {
    if (window.confirm('Are you sure you want to delete this connection?')) {
      deleteMutation.mutate(id!);
    }
  };

  const loading = createMutation.isPending || updateMutation.isPending;

  return (
    <div className="max-w-2xl mx-auto">
      <button
        onClick={() => navigate('/')}
        className="flex items-center gap-2 text-gray-600 hover:text-gray-900 mb-6"
      >
        <ArrowLeft className="w-4 h-4" />
        Back to Dashboard
      </button>

      <div className="bg-white rounded-xl border border-gray-200 p-6">
        <h1 className="text-xl font-bold text-gray-900 mb-6">
          {isEdit ? 'Edit Connection' : 'New Connection'}
        </h1>

        <form onSubmit={handleSubmit} className="space-y-6">
          {/* Connection Name */}
          <div>
            <label className="block text-sm font-medium text-gray-700 mb-1">
              Connection Name *
            </label>
            <input
              type="text"
              value={formData.name}
              onChange={(e) =>
                setFormData({ ...formData, name: e.target.value })
              }
              className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent"
              placeholder="My MongoDB"
            />
          </div>

          {/* Connection Method Toggle */}
          <div className="flex gap-4">
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="radio"
                checked={useUri}
                onChange={() => setUseUri(true)}
                className="text-mongo-green focus:ring-mongo-green"
              />
              <span className="text-sm text-gray-700">Connection URI</span>
            </label>
            <label className="flex items-center gap-2 cursor-pointer">
              <input
                type="radio"
                checked={!useUri}
                onChange={() => setUseUri(false)}
                className="text-mongo-green focus:ring-mongo-green"
              />
              <span className="text-sm text-gray-700">Manual Configuration</span>
            </label>
          </div>

          {useUri ? (
            <div>
              <label className="block text-sm font-medium text-gray-700 mb-1">
                Connection URI *
              </label>
              <input
                type="text"
                value={formData.uri || ''}
                onChange={(e) =>
                  setFormData({ ...formData, uri: e.target.value })
                }
                className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent font-mono text-sm"
                placeholder="mongodb://username:password@host:27017/database"
              />
            </div>
          ) : (
            <>
              {/* Host & Port */}
              <div className="grid grid-cols-3 gap-4">
                <div className="col-span-2">
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Host *
                  </label>
                  <input
                    type="text"
                    value={formData.host || ''}
                    onChange={(e) =>
                      setFormData({ ...formData, host: e.target.value })
                    }
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent"
                    placeholder="localhost"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Port
                  </label>
                  <input
                    type="number"
                    value={formData.port || 27017}
                    onChange={(e) =>
                      setFormData({
                        ...formData,
                        port: parseInt(e.target.value) || 27017,
                      })
                    }
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent"
                  />
                </div>
              </div>

              {/* Database */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Database
                </label>
                <input
                  type="text"
                  value={formData.database || ''}
                  onChange={(e) =>
                    setFormData({ ...formData, database: e.target.value })
                  }
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent"
                  placeholder="Optional"
                />
              </div>

              {/* Authentication */}
              <div className="grid grid-cols-2 gap-4">
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Username
                  </label>
                  <input
                    type="text"
                    value={formData.username || ''}
                    onChange={(e) =>
                      setFormData({ ...formData, username: e.target.value })
                    }
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent"
                    autoComplete="off"
                  />
                </div>
                <div>
                  <label className="block text-sm font-medium text-gray-700 mb-1">
                    Password
                  </label>
                  <input
                    type="password"
                    value={formData.password || ''}
                    onChange={(e) =>
                      setFormData({ ...formData, password: e.target.value })
                    }
                    className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent"
                    autoComplete="new-password"
                  />
                </div>
              </div>

              {/* Auth Source */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-1">
                  Auth Source
                </label>
                <input
                  type="text"
                  value={formData.authSource || ''}
                  onChange={(e) =>
                    setFormData({ ...formData, authSource: e.target.value })
                  }
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent"
                  placeholder="admin"
                />
              </div>

              {/* Options */}
              <div className="space-y-3">
                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={formData.tls}
                    onChange={(e) =>
                      setFormData({ ...formData, tls: e.target.checked })
                    }
                    className="rounded text-mongo-green focus:ring-mongo-green"
                  />
                  <span className="text-sm text-gray-700">Use TLS/SSL</span>
                </label>

                {formData.tls && (
                  <label className="flex items-center gap-2 cursor-pointer ml-6">
                    <input
                      type="checkbox"
                      checked={formData.tlsInsecure}
                      onChange={(e) =>
                        setFormData({ ...formData, tlsInsecure: e.target.checked })
                      }
                      className="rounded text-mongo-green focus:ring-mongo-green"
                    />
                    <span className="text-sm text-gray-700">
                      Allow invalid certificates
                    </span>
                  </label>
                )}

                <label className="flex items-center gap-2 cursor-pointer">
                  <input
                    type="checkbox"
                    checked={formData.directConnect}
                    onChange={(e) =>
                      setFormData({ ...formData, directConnect: e.target.checked })
                    }
                    className="rounded text-mongo-green focus:ring-mongo-green"
                  />
                  <span className="text-sm text-gray-700">Direct Connection</span>
                </label>
              </div>
            </>
          )}

          {/* Actions */}
          <div className="flex items-center justify-between pt-4 border-t border-gray-200">
            <div className="flex gap-2">
              {isEdit && (
                <button
                  type="button"
                  onClick={handleDelete}
                  className="flex items-center gap-2 px-4 py-2 text-red-600 hover:bg-red-50 rounded-lg transition-colors"
                >
                  <Trash2 className="w-4 h-4" />
                  Delete
                </button>
              )}
            </div>

            <div className="flex gap-2">
              <button
                type="button"
                onClick={handleTest}
                disabled={testing}
                className="flex items-center gap-2 px-4 py-2 border border-gray-300 text-gray-700 rounded-lg hover:bg-gray-50 transition-colors disabled:opacity-50"
              >
                {testing ? (
                  <Loader2 className="w-4 h-4 animate-spin" />
                ) : (
                  <TestTube className="w-4 h-4" />
                )}
                Test Connection
              </button>

              <button
                type="submit"
                disabled={loading}
                className="flex items-center gap-2 px-4 py-2 bg-mongo-green text-gray-900 font-medium rounded-lg hover:bg-mongo-green/90 transition-colors disabled:opacity-50"
              >
                {loading && <Loader2 className="w-4 h-4 animate-spin" />}
                {isEdit ? 'Save Changes' : 'Create Connection'}
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>
  );
}
