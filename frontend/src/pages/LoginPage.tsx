import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Database, Loader2 } from 'lucide-react';
import { useAuthStore } from '../stores/authStore';
import { login, getMe } from '../api/auth';
import toast from 'react-hot-toast';

export default function LoginPage() {
  const navigate = useNavigate();
  const setAuth = useAuthStore((state) => state.setAuth);

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (!username || !password) {
      toast.error('Please enter username and password');
      return;
    }

    setLoading(true);

    try {
      const result = await login({ username, password });

      if (result.success && result.data) {
        const userResult = await getMe(result.data.accessToken);

        if (userResult.success && userResult.data) {
          setAuth(result.data.accessToken, userResult.data);
          toast.success('Login successful');
          navigate('/');
        }
      } else {
        toast.error(result.error?.message || 'Login failed');
      }
    } catch (error) {
      toast.error('Login failed');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="min-h-screen bg-gray-900 flex items-center justify-center p-4">
      <div className="w-full max-w-md">
        <div className="text-center mb-8">
          <div className="inline-flex items-center justify-center w-16 h-16 bg-mongo-green/20 rounded-2xl mb-4">
            <Database className="w-8 h-8 text-mongo-green" />
          </div>
          <h1 className="text-2xl font-bold text-white">MongoDB Web Admin</h1>
          <p className="text-gray-400 mt-2">Sign in to manage your databases</p>
        </div>

        <form
          onSubmit={handleSubmit}
          className="bg-gray-800 rounded-xl p-6 shadow-xl"
        >
          <div className="mb-4">
            <label className="block text-sm font-medium text-gray-300 mb-2">
              Username
            </label>
            <input
              type="text"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className="w-full px-4 py-2.5 bg-gray-700 border border-gray-600 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:border-mongo-green focus:ring-1 focus:ring-mongo-green"
              placeholder="Enter username"
              autoComplete="username"
            />
          </div>

          <div className="mb-6">
            <label className="block text-sm font-medium text-gray-300 mb-2">
              Password
            </label>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className="w-full px-4 py-2.5 bg-gray-700 border border-gray-600 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:border-mongo-green focus:ring-1 focus:ring-mongo-green"
              placeholder="Enter password"
              autoComplete="current-password"
            />
          </div>

          <button
            type="submit"
            disabled={loading}
            className="w-full py-2.5 bg-mongo-green hover:bg-mongo-green/90 text-gray-900 font-semibold rounded-lg transition-colors flex items-center justify-center gap-2 disabled:opacity-50"
          >
            {loading && <Loader2 className="w-4 h-4 animate-spin" />}
            Sign In
          </button>
        </form>

        <p className="text-center text-gray-500 text-sm mt-6">
          MongoDB Web Admin v1.0
        </p>
      </div>
    </div>
  );
}
