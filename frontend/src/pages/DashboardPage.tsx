import { useQuery } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import {
  Server,
  Database,
  Table,
  Clock,
  Plus,
  Activity,
  HardDrive,
} from 'lucide-react';
import { useAppStore } from '../stores/appStore';
import { getConnections } from '../api/connections';
import { getDatabases } from '../api/databases';
import { getServerStatus } from '../api/monitoring';
import { formatDistanceToNow } from 'date-fns';

export default function DashboardPage() {
  const navigate = useNavigate();
  const currentConnection = useAppStore((state) => state.currentConnection);

  const { data: connectionsData } = useQuery({
    queryKey: ['connections'],
    queryFn: getConnections,
  });

  const { data: databasesData } = useQuery({
    queryKey: ['databases', currentConnection?.id],
    queryFn: () => getDatabases(currentConnection!.id),
    enabled: !!currentConnection,
  });

  const { data: serverStatusData } = useQuery({
    queryKey: ['serverStatus', currentConnection?.id],
    queryFn: () => getServerStatus(currentConnection!.id),
    enabled: !!currentConnection,
    refetchInterval: 10000,
  });

  const connections = connectionsData?.data || [];
  const databases = databasesData?.data || [];
  const serverStatus = serverStatusData?.data;

  const totalSize = databases.reduce((sum, db) => sum + db.sizeOnDisk, 0);

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Dashboard</h1>
          <p className="text-gray-500 mt-1">
            Overview of your MongoDB connections and databases
          </p>
        </div>
        <button
          onClick={() => navigate('/connections/new')}
          className="flex items-center gap-2 px-4 py-2 bg-mongo-green text-gray-900 font-medium rounded-lg hover:bg-mongo-green/90 transition-colors"
        >
          <Plus className="w-4 h-4" />
          New Connection
        </button>
      </div>

      {/* Stats Cards */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          icon={<Server className="w-5 h-5" />}
          label="Connections"
          value={connections.length}
          color="blue"
        />
        <StatCard
          icon={<Database className="w-5 h-5" />}
          label="Databases"
          value={databases.length}
          color="green"
        />
        <StatCard
          icon={<HardDrive className="w-5 h-5" />}
          label="Total Size"
          value={formatBytes(totalSize)}
          color="purple"
        />
        <StatCard
          icon={<Activity className="w-5 h-5" />}
          label="Version"
          value={serverStatus?.version || '-'}
          color="orange"
        />
      </div>

      {/* Server Status */}
      {currentConnection && serverStatus && (
        <div className="bg-white rounded-xl border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            Server Status
          </h2>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            <div>
              <p className="text-sm text-gray-500">Host</p>
              <p className="font-medium">{serverStatus.host}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Uptime</p>
              <p className="font-medium">{formatUptime(serverStatus.uptime)}</p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Connections</p>
              <p className="font-medium">
                {(serverStatus.connections as { current?: number })?.current || 0} current
              </p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Memory</p>
              <p className="font-medium">
                {(serverStatus.mem as { resident?: number })?.resident || 0} MB
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Recent Connections */}
      <div className="bg-white rounded-xl border border-gray-200">
        <div className="p-4 border-b border-gray-200">
          <h2 className="text-lg font-semibold text-gray-900">
            Recent Connections
          </h2>
        </div>
        <div className="divide-y divide-gray-100">
          {connections.length > 0 ? (
            connections.slice(0, 5).map((conn) => (
              <div
                key={conn.id}
                className="p-4 flex items-center justify-between hover:bg-gray-50 cursor-pointer"
                onClick={() => navigate(`/connections/${conn.id}`)}
              >
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 bg-mongo-green/10 rounded-lg flex items-center justify-center">
                    <Server className="w-5 h-5 text-mongo-green" />
                  </div>
                  <div>
                    <p className="font-medium text-gray-900">{conn.name}</p>
                    <p className="text-sm text-gray-500">
                      {conn.host}:{conn.port}
                    </p>
                  </div>
                </div>
                {conn.lastConnectedAt && (
                  <div className="flex items-center gap-2 text-sm text-gray-500">
                    <Clock className="w-4 h-4" />
                    {formatDistanceToNow(new Date(conn.lastConnectedAt), {
                      addSuffix: true,
                    })}
                  </div>
                )}
              </div>
            ))
          ) : (
            <div className="p-8 text-center text-gray-500">
              <Server className="w-12 h-12 mx-auto mb-3 opacity-50" />
              <p>No connections yet</p>
              <button
                onClick={() => navigate('/connections/new')}
                className="mt-3 text-mongo-green hover:underline"
              >
                Add your first connection
              </button>
            </div>
          )}
        </div>
      </div>

      {/* Databases */}
      {currentConnection && databases.length > 0 && (
        <div className="bg-white rounded-xl border border-gray-200">
          <div className="p-4 border-b border-gray-200">
            <h2 className="text-lg font-semibold text-gray-900">Databases</h2>
          </div>
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4 p-4">
            {databases.map((db) => (
              <div
                key={db.name}
                className="p-4 border border-gray-200 rounded-lg hover:border-mongo-green hover:bg-mongo-green/5 cursor-pointer transition-colors"
              >
                <div className="flex items-center gap-3">
                  <div className="w-10 h-10 bg-yellow-100 rounded-lg flex items-center justify-center">
                    <Table className="w-5 h-5 text-yellow-600" />
                  </div>
                  <div>
                    <p className="font-medium text-gray-900">{db.name}</p>
                    <p className="text-sm text-gray-500">
                      {formatBytes(db.sizeOnDisk)}
                    </p>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function StatCard({
  icon,
  label,
  value,
  color,
}: {
  icon: React.ReactNode;
  label: string;
  value: string | number;
  color: 'blue' | 'green' | 'purple' | 'orange';
}) {
  const colors = {
    blue: 'bg-blue-100 text-blue-600',
    green: 'bg-green-100 text-green-600',
    purple: 'bg-purple-100 text-purple-600',
    orange: 'bg-orange-100 text-orange-600',
  };

  return (
    <div className="bg-white rounded-xl border border-gray-200 p-4">
      <div className="flex items-center gap-3">
        <div className={`w-10 h-10 rounded-lg flex items-center justify-center ${colors[color]}`}>
          {icon}
        </div>
        <div>
          <p className="text-sm text-gray-500">{label}</p>
          <p className="text-xl font-semibold text-gray-900">{value}</p>
        </div>
      </div>
    </div>
  );
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}

function formatUptime(seconds: number): string {
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);

  if (days > 0) return `${days}d ${hours}h`;
  if (hours > 0) return `${hours}h ${minutes}m`;
  return `${minutes}m`;
}
