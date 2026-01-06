import { useQuery } from '@tanstack/react-query';
import { Settings, Shield, Clock, ChevronRight } from 'lucide-react';
import { getAuditLogs } from '../api/monitoring';
import { formatDistanceToNow } from 'date-fns';

export default function SettingsPage() {
  const { data: logsData } = useQuery({
    queryKey: ['auditLogs', 1],
    queryFn: () => getAuditLogs(1, 20),
  });

  const logs = logsData?.data || [];

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-bold text-gray-900">Settings</h1>
        <p className="text-gray-500 mt-1">Manage your application settings</p>
      </div>

      {/* App Info */}
      <div className="bg-white rounded-xl border border-gray-200 p-6">
        <div className="flex items-center gap-3 mb-4">
          <div className="w-10 h-10 bg-mongo-green/10 rounded-lg flex items-center justify-center">
            <Settings className="w-5 h-5 text-mongo-green" />
          </div>
          <div>
            <h2 className="text-lg font-semibold text-gray-900">
              MongoDB Web Admin
            </h2>
            <p className="text-sm text-gray-500">Version 1.0.0</p>
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4 text-sm">
          <div>
            <p className="text-gray-500">Backend</p>
            <p className="font-medium">Go + Fiber</p>
          </div>
          <div>
            <p className="text-gray-500">Frontend</p>
            <p className="font-medium">React + TailwindCSS</p>
          </div>
          <div>
            <p className="text-gray-500">Database</p>
            <p className="font-medium">SQLite (local storage)</p>
          </div>
          <div>
            <p className="text-gray-500">Editor</p>
            <p className="font-medium">Monaco Editor</p>
          </div>
        </div>
      </div>

      {/* Security */}
      <div className="bg-white rounded-xl border border-gray-200 p-6">
        <div className="flex items-center gap-3 mb-4">
          <div className="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center">
            <Shield className="w-5 h-5 text-blue-600" />
          </div>
          <div>
            <h2 className="text-lg font-semibold text-gray-900">Security</h2>
            <p className="text-sm text-gray-500">
              Authentication and encryption settings
            </p>
          </div>
        </div>

        <div className="space-y-3">
          <div className="flex items-center justify-between py-3 border-b border-gray-100">
            <div>
              <p className="font-medium text-gray-900">JWT Authentication</p>
              <p className="text-sm text-gray-500">
                Token-based authentication with refresh tokens
              </p>
            </div>
            <span className="px-2 py-1 bg-green-100 text-green-700 rounded text-xs font-medium">
              Enabled
            </span>
          </div>

          <div className="flex items-center justify-between py-3 border-b border-gray-100">
            <div>
              <p className="font-medium text-gray-900">Connection Encryption</p>
              <p className="text-sm text-gray-500">
                AES-256-GCM encryption for stored credentials
              </p>
            </div>
            <span className="px-2 py-1 bg-green-100 text-green-700 rounded text-xs font-medium">
              Enabled
            </span>
          </div>

          <div className="flex items-center justify-between py-3">
            <div>
              <p className="font-medium text-gray-900">Rate Limiting</p>
              <p className="text-sm text-gray-500">
                Login: 5/min, API: 100/min
              </p>
            </div>
            <span className="px-2 py-1 bg-green-100 text-green-700 rounded text-xs font-medium">
              Enabled
            </span>
          </div>
        </div>
      </div>

      {/* Audit Logs */}
      <div className="bg-white rounded-xl border border-gray-200">
        <div className="p-4 border-b border-gray-200 flex items-center justify-between">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 bg-purple-100 rounded-lg flex items-center justify-center">
              <Clock className="w-5 h-5 text-purple-600" />
            </div>
            <div>
              <h2 className="text-lg font-semibold text-gray-900">
                Recent Activity
              </h2>
              <p className="text-sm text-gray-500">Audit log of recent actions</p>
            </div>
          </div>
        </div>

        {logs.length > 0 ? (
          <div className="divide-y divide-gray-100">
            {logs.map((log) => (
              <div
                key={log.id}
                className="p-4 flex items-center justify-between hover:bg-gray-50"
              >
                <div className="flex items-center gap-3">
                  <div
                    className={`w-2 h-2 rounded-full ${
                      log.action.includes('delete')
                        ? 'bg-red-500'
                        : log.action.includes('create')
                        ? 'bg-green-500'
                        : 'bg-blue-500'
                    }`}
                  />
                  <div>
                    <p className="text-sm font-medium text-gray-900">
                      {log.action}
                    </p>
                    <p className="text-xs text-gray-500">
                      {log.resource}
                      {log.resourceId && ` (${log.resourceId})`}
                    </p>
                  </div>
                </div>
                <div className="text-right">
                  <p className="text-xs text-gray-500">{log.user}</p>
                  <p className="text-xs text-gray-400">
                    {formatDistanceToNow(new Date(log.timestamp), {
                      addSuffix: true,
                    })}
                  </p>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="p-8 text-center text-gray-500">
            <Clock className="w-12 h-12 mx-auto mb-3 opacity-50" />
            <p>No activity logged yet</p>
          </div>
        )}
      </div>

      {/* Links */}
      <div className="bg-white rounded-xl border border-gray-200">
        <a
          href="https://github.com"
          target="_blank"
          rel="noopener noreferrer"
          className="flex items-center justify-between p-4 hover:bg-gray-50"
        >
          <span className="font-medium text-gray-900">GitHub Repository</span>
          <ChevronRight className="w-4 h-4 text-gray-400" />
        </a>
        <a
          href="https://www.mongodb.com/docs/"
          target="_blank"
          rel="noopener noreferrer"
          className="flex items-center justify-between p-4 border-t border-gray-100 hover:bg-gray-50"
        >
          <span className="font-medium text-gray-900">MongoDB Documentation</span>
          <ChevronRight className="w-4 h-4 text-gray-400" />
        </a>
      </div>
    </div>
  );
}
