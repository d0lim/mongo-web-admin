import { useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useMutation, useQuery } from '@tanstack/react-query';
import { ArrowLeft, Play, History, Loader2, FileJson, GitBranch } from 'lucide-react';
import Editor from '@monaco-editor/react';
import { useAppStore } from '../stores/appStore';
import { queryDocuments, aggregateDocuments, getQueryHistory } from '../api/documents';
import { explainQuery } from '../api/indexes';
import type { Document } from '../types';
import toast from 'react-hot-toast';

export default function QueryPage() {
  const { db, coll } = useParams<{ db: string; coll: string }>();
  const navigate = useNavigate();
  const currentConnection = useAppStore((state) => state.currentConnection);

  const [mode, setMode] = useState<'find' | 'aggregate'>('find');
  const [findQuery, setFindQuery] = useState('{\n  \n}');
  const [aggregateQuery, setAggregateQuery] = useState('[\n  {\n    "$match": {}\n  }\n]');
  const [results, setResults] = useState<Document[]>([]);
  const [explainResult, setExplainResult] = useState<unknown | null>(null);
  const [showHistory, setShowHistory] = useState(false);

  const connId = currentConnection?.id || '';

  const { data: historyData } = useQuery({
    queryKey: ['queryHistory', connId],
    queryFn: () => getQueryHistory(connId, 50),
    enabled: !!connId && showHistory,
  });

  const history = historyData?.data || [];

  const findMutation = useMutation({
    mutationFn: async () => {
      const parsed = JSON.parse(findQuery);
      return queryDocuments(connId, db!, coll!, {
        filter: parsed,
        limit: 100,
      });
    },
    onSuccess: (result) => {
      if (result.success && result.data) {
        setResults(result.data);
        setExplainResult(null);
        toast.success(`Found ${result.data.length} documents`);
      } else {
        toast.error(result.error?.message || 'Query failed');
      }
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Invalid query');
    },
  });

  const aggregateMutation = useMutation({
    mutationFn: async () => {
      const parsed = JSON.parse(aggregateQuery);
      return aggregateDocuments(connId, db!, coll!, { pipeline: parsed });
    },
    onSuccess: (result) => {
      if (result.success && result.data) {
        setResults(result.data);
        setExplainResult(null);
        toast.success(`Got ${result.data.length} results`);
      } else {
        toast.error(result.error?.message || 'Aggregation failed');
      }
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Invalid aggregation pipeline');
    },
  });

  const explainMutation = useMutation({
    mutationFn: async () => {
      const parsed = JSON.parse(findQuery);
      return explainQuery(connId, db!, coll!, { filter: parsed });
    },
    onSuccess: (result) => {
      if (result.success && result.data) {
        setExplainResult(result.data);
        setResults([]);
        toast.success('Explain plan generated');
      } else {
        toast.error(result.error?.message || 'Explain failed');
      }
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Invalid query');
    },
  });

  const handleRun = () => {
    if (mode === 'find') {
      findMutation.mutate();
    } else {
      aggregateMutation.mutate();
    }
  };

  const handleExplain = () => {
    if (mode === 'find') {
      explainMutation.mutate();
    }
  };

  const handleHistorySelect = (query: Record<string, unknown>) => {
    setFindQuery(JSON.stringify(query, null, 2));
    setMode('find');
    setShowHistory(false);
  };

  const isLoading = findMutation.isPending || aggregateMutation.isPending || explainMutation.isPending;

  if (!currentConnection) {
    return (
      <div className="flex items-center justify-center h-full text-gray-500">
        Please select a connection first
      </div>
    );
  }

  return (
    <div className="h-full flex flex-col">
      {/* Header */}
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center gap-4">
          <button
            onClick={() => navigate(`/${db}/${coll}`)}
            className="p-2 hover:bg-gray-100 rounded-lg"
          >
            <ArrowLeft className="w-5 h-5" />
          </button>
          <div>
            <h1 className="text-xl font-bold text-gray-900">Query</h1>
            <p className="text-sm text-gray-500">
              {db}.{coll}
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() => setShowHistory(!showHistory)}
            className={`flex items-center gap-2 px-3 py-2 border rounded-lg ${
              showHistory ? 'bg-gray-100 border-gray-400' : 'border-gray-300 hover:bg-gray-50'
            }`}
          >
            <History className="w-4 h-4" />
            History
          </button>
        </div>
      </div>

      <div className="flex-1 flex gap-4 min-h-0">
        {/* Query Editor */}
        <div className="w-1/2 flex flex-col bg-white rounded-xl border border-gray-200 overflow-hidden">
          {/* Mode Tabs */}
          <div className="flex border-b border-gray-200">
            <button
              onClick={() => setMode('find')}
              className={`flex-1 px-4 py-2 text-sm font-medium ${
                mode === 'find'
                  ? 'text-mongo-green border-b-2 border-mongo-green'
                  : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              <FileJson className="w-4 h-4 inline mr-2" />
              Find
            </button>
            <button
              onClick={() => setMode('aggregate')}
              className={`flex-1 px-4 py-2 text-sm font-medium ${
                mode === 'aggregate'
                  ? 'text-mongo-green border-b-2 border-mongo-green'
                  : 'text-gray-500 hover:text-gray-700'
              }`}
            >
              <GitBranch className="w-4 h-4 inline mr-2" />
              Aggregate
            </button>
          </div>

          {/* Editor */}
          <div className="flex-1">
            <Editor
              height="100%"
              defaultLanguage="json"
              value={mode === 'find' ? findQuery : aggregateQuery}
              onChange={(value) => {
                if (mode === 'find') {
                  setFindQuery(value || '');
                } else {
                  setAggregateQuery(value || '');
                }
              }}
              options={{
                minimap: { enabled: false },
                fontSize: 14,
                lineNumbers: 'on',
                scrollBeyondLastLine: false,
                automaticLayout: true,
              }}
            />
          </div>

          {/* Actions */}
          <div className="p-3 border-t border-gray-200 flex justify-between">
            <div>
              {mode === 'find' && (
                <button
                  onClick={handleExplain}
                  disabled={isLoading}
                  className="px-3 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50 disabled:opacity-50"
                >
                  Explain
                </button>
              )}
            </div>
            <button
              onClick={handleRun}
              disabled={isLoading}
              className="flex items-center gap-2 px-4 py-2 bg-mongo-green text-gray-900 font-medium rounded-lg hover:bg-mongo-green/90 disabled:opacity-50"
            >
              {isLoading ? (
                <Loader2 className="w-4 h-4 animate-spin" />
              ) : (
                <Play className="w-4 h-4" />
              )}
              Run
            </button>
          </div>
        </div>

        {/* Results */}
        <div className="w-1/2 flex flex-col bg-white rounded-xl border border-gray-200 overflow-hidden">
          <div className="p-3 border-b border-gray-200 flex items-center justify-between">
            <span className="text-sm font-medium text-gray-700">
              {explainResult ? 'Explain Plan' : `Results (${results.length})`}
            </span>
          </div>
          <div className="flex-1 overflow-auto p-4">
            {explainResult ? (
              <pre className="text-sm text-gray-700 font-mono whitespace-pre-wrap">
                {JSON.stringify(explainResult, null, 2)}
              </pre>
            ) : results.length > 0 ? (
              <div className="space-y-3">
                {results.map((doc, i) => (
                  <div key={i} className="p-3 bg-gray-50 rounded-lg">
                    <pre className="text-sm text-gray-700 font-mono whitespace-pre-wrap overflow-x-auto">
                      {JSON.stringify(doc, null, 2)}
                    </pre>
                  </div>
                ))}
              </div>
            ) : (
              <div className="flex items-center justify-center h-full text-gray-400">
                Run a query to see results
              </div>
            )}
          </div>
        </div>

        {/* History Panel */}
        {showHistory && (
          <div className="absolute right-4 top-32 w-80 max-h-[60vh] bg-white rounded-xl border border-gray-200 shadow-lg overflow-hidden z-10">
            <div className="p-3 border-b border-gray-200 font-medium text-gray-700">
              Query History
            </div>
            <div className="overflow-y-auto max-h-[calc(60vh-48px)]">
              {history.length > 0 ? (
                history.map((item) => (
                  <button
                    key={item.id}
                    onClick={() => handleHistorySelect(item.query)}
                    className="w-full p-3 border-b border-gray-100 hover:bg-gray-50 text-left"
                  >
                    <div className="text-xs text-gray-500 mb-1">
                      {item.database}.{item.collection}
                    </div>
                    <pre className="text-xs text-gray-700 font-mono truncate">
                      {JSON.stringify(item.query)}
                    </pre>
                    <div className="text-xs text-gray-400 mt-1">
                      {new Date(item.createdAt).toLocaleString()}
                    </div>
                  </button>
                ))
              ) : (
                <div className="p-4 text-center text-gray-400">
                  No query history
                </div>
              )}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
