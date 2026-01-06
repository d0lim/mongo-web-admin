import { useQuery } from '@tanstack/react-query';
import { Activity, Server, Clock, Wifi, HardDrive, RefreshCw } from 'lucide-react';
import { useAppStore } from '../stores/appStore';
import { getServerStatus, getCurrentOperations } from '../api/monitoring';

export default function MonitoringPage() {
  const currentConnection = useAppStore((state) => state.currentConnection);
  const connId = currentConnection?.id || '';

  const { data: statusData, refetch: refetchStatus } = useQuery({
    queryKey: ['serverStatus', connId],
    queryFn: () => getServerStatus(connId),
    enabled: !!connId,
    refetchInterval: 5000,
  });

  const { data: opsData, refetch: refetchOps } = useQuery({
    queryKey: ['currentOperations', connId],
    queryFn: () => getCurrentOperations(connId),
    enabled: !!connId,
    refetchInterval: 5000,
  });

  const status = statusData?.data;
  const operations = opsData?.data || [];

  if (!currentConnection) {
    return (
      <div className="flex items-center justify-center h-full text-gray-500">
        <div className="text-center">
          <Server className="w-12 h-12 mx-auto mb-3 opacity-50" />
          <p>Please select a connection first</p>
        </div>
      </div>
    );
  }

  const connections = status?.connections as Record<string, number> | undefined;
  const opcounters = status?.opcounters as Record<string, number> | undefined;
  const network = status?.network as Record<string, number> | undefined;
  const mem = status?.mem as Record<string, number> | undefined;

  return (
    <div className="space-y-6">
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-gray-900">Monitoring</h1>
          <p className="text-gray-500 mt-1">
            Server status and current operations for {currentConnection.name}
          </p>
        </div>
        <button
          onClick={() => {
            refetchStatus();
            refetchOps();
          }}
          className="flex items-center gap-2 px-4 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50"
        >
          <RefreshCw className="w-4 h-4" />
          Refresh
        </button>
      </div>

      {/* Server Info */}
      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          icon={<Server className="w-5 h-5" />}
          label="Host"
          value={status?.host || '-'}
          subValue={`v${status?.version || '-'}`}
          color="blue"
        />
        <StatCard
          icon={<Clock className="w-5 h-5" />}
          label="Uptime"
          value={formatUptime(status?.uptime || 0)}
          color="green"
        />
        <StatCard
          icon={<Wifi className="w-5 h-5" />}
          label="Connections"
          value={connections?.current || 0}
          subValue={`${connections?.available || 0} available`}
          color="purple"
        />
        <StatCard
          icon={<HardDrive className="w-5 h-5" />}
          label="Memory"
          value={`${mem?.resident || 0} MB`}
          subValue={`Virtual: ${mem?.virtual || 0} MB`}
          color="orange"
        />
      </div>

      {/* Op Counters */}
      {opcounters && (
        <div className="bg-white rounded-xl border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">
            Operation Counters
          </h2>
          <div className="grid grid-cols-2 md:grid-cols-4 lg:grid-cols-6 gap-4">
            {Object.entries(opcounters).map(([key, value]) => (
              <div key={key} className="text-center">
                <p className="text-2xl font-bold text-gray-900">
                  {formatNumber(value)}
                </p>
                <p className="text-sm text-gray-500 capitalize">{key}</p>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* Network */}
      {network && (
        <div className="bg-white rounded-xl border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-4">Network</h2>
          <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
            <div>
              <p className="text-sm text-gray-500">Bytes In</p>
              <p className="text-xl font-semibold">
                {formatBytes(network.bytesIn || 0)}
              </p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Bytes Out</p>
              <p className="text-xl font-semibold">
                {formatBytes(network.bytesOut || 0)}
              </p>
            </div>
            <div>
              <p className="text-sm text-gray-500">Requests</p>
              <p className="text-xl font-semibold">
                {formatNumber(network.numRequests || 0)}
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Current Operations */}
      <div className="bg-white rounded-xl border border-gray-200">
        <div className="p-4 border-b border-gray-200 flex items-center justify-between">
          <h2 className="text-lg font-semibold text-gray-900">
            Current Operations ({operations.length})
          </h2>
        </div>

        {operations.length > 0 ? (
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-gray-50 border-b border-gray-200">
                <tr>
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                    OpID
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                    Type
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                    Namespace
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                    Running
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                    Client
                  </th>
                  <th className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase">
                    Status
                  </th>
                </tr>
              </thead>
              <tbody className="divide-y divide-gray-100">
                {operations.map((op) => (
                  <tr key={String(op.opid)} className="hover:bg-gray-50">
                    <td className="px-4 py-3 font-mono text-sm">
                      {String(op.opid)}
                    </td>
                    <td className="px-4 py-3">
                      <span className="px-2 py-1 bg-blue-100 text-blue-700 rounded text-xs">
                        {op.type}
                      </span>
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-600">
                      {op.ns || '-'}
                    </td>
                    <td className="px-4 py-3 text-sm">
                      {op.secs_running > 0 ? (
                        <span
                          className={`font-medium ${
                            op.secs_running > 10 ? 'text-red-600' : 'text-gray-900'
                          }`}
                        >
                          {op.secs_running}s
                        </span>
                      ) : (
                        <span className="text-gray-400">-</span>
                      )}
                    </td>
                    <td className="px-4 py-3 text-sm text-gray-600">
                      {op.client || '-'}
                    </td>
                    <td className="px-4 py-3">
                      {op.active ? (
                        <span className="flex items-center gap-1 text-green-600">
                          <Activity className="w-3 h-3" />
                          Active
                        </span>
                      ) : (
                        <span className="text-gray-400">Idle</span>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : (
          <div className="p-8 text-center text-gray-500">
            <Activity className="w-12 h-12 mx-auto mb-3 opacity-50" />
            <p>No active operations</p>
          </div>
        )}
      </div>
    </div>
  );
}

function StatCard({
  icon,
  label,
  value,
  subValue,
  color,
}: {
  icon: React.ReactNode;
  label: string;
  value: string | number;
  subValue?: string;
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
        <div
          className={`w-10 h-10 rounded-lg flex items-center justify-center ${colors[color]}`}
        >
          {icon}
        </div>
        <div>
          <p className="text-sm text-gray-500">{label}</p>
          <p className="text-xl font-semibold text-gray-900">{value}</p>
          {subValue && <p className="text-xs text-gray-400">{subValue}</p>}
        </div>
      </div>
    </div>
  );
}

function formatUptime(seconds: number): string {
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);

  if (days > 0) return `${days}d ${hours}h ${minutes}m`;
  if (hours > 0) return `${hours}h ${minutes}m`;
  return `${minutes}m`;
}

function formatNumber(num: number): string {
  if (num >= 1000000) {
    return (num / 1000000).toFixed(1) + 'M';
  }
  if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'K';
  }
  return num.toLocaleString();
}

function formatBytes(bytes: number): string {
  if (bytes === 0) return '0 B';
  const k = 1024;
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
}
