import { useNavigate } from 'react-router-dom';
import { Menu, Settings, LogOut, Activity, User } from 'lucide-react';
import { useAuthStore } from '../stores/authStore';
import { useAppStore } from '../stores/appStore';
import { logout } from '../api/auth';
import toast from 'react-hot-toast';

export default function Header() {
  const navigate = useNavigate();
  const { user, clearAuth } = useAuthStore();
  const { currentConnection, toggleSidebar } = useAppStore();

  const handleLogout = async () => {
    try {
      await logout();
      clearAuth();
      navigate('/login');
      toast.success('Logged out successfully');
    } catch {
      clearAuth();
      navigate('/login');
    }
  };

  return (
    <header className="h-14 bg-white border-b border-gray-200 flex items-center justify-between px-4">
      <div className="flex items-center gap-4">
        <button
          onClick={toggleSidebar}
          className="p-2 hover:bg-gray-100 rounded-lg transition-colors"
        >
          <Menu className="w-5 h-5 text-gray-600" />
        </button>

        {currentConnection && (
          <div className="flex items-center gap-2 text-sm">
            <span className="text-gray-500">Connection:</span>
            <span className="font-medium text-gray-800">
              {currentConnection.name}
            </span>
            <span className="text-gray-400">|</span>
            <span className="text-gray-500">{currentConnection.host}:{currentConnection.port}</span>
          </div>
        )}
      </div>

      <div className="flex items-center gap-2">
        <button
          onClick={() => navigate('/monitoring')}
          className="p-2 hover:bg-gray-100 rounded-lg transition-colors"
          title="Monitoring"
        >
          <Activity className="w-5 h-5 text-gray-600" />
        </button>

        <button
          onClick={() => navigate('/settings')}
          className="p-2 hover:bg-gray-100 rounded-lg transition-colors"
          title="Settings"
        >
          <Settings className="w-5 h-5 text-gray-600" />
        </button>

        <div className="flex items-center gap-2 px-3 py-1.5 bg-gray-100 rounded-lg">
          <User className="w-4 h-4 text-gray-600" />
          <span className="text-sm font-medium text-gray-700">{user?.username}</span>
        </div>

        <button
          onClick={handleLogout}
          className="p-2 hover:bg-red-50 rounded-lg transition-colors"
          title="Logout"
        >
          <LogOut className="w-5 h-5 text-gray-600 hover:text-red-600" />
        </button>
      </div>
    </header>
  );
}
