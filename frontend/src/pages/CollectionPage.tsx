import { useState, useMemo } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import {
  createColumnHelper,
  flexRender,
  getCoreRowModel,
  useReactTable,
} from '@tanstack/react-table';
import {
  Plus,
  Trash2,
  Edit,
  RefreshCw,
  Search,
  Download,
  LayoutGrid,
  List,
  ChevronLeft,
  ChevronRight,
  Key,
  Code,
} from 'lucide-react';
import Editor from '@monaco-editor/react';
import { useAppStore } from '../stores/appStore';
import {
  getDocuments,
  createDocument,
  updateDocument,
  deleteDocument,
  bulkDeleteDocuments,
  exportDocuments,
} from '../api/documents';
import type { Document } from '../types';
import toast from 'react-hot-toast';

export default function CollectionPage() {
  const { db, coll } = useParams<{ db: string; coll: string }>();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const { currentConnection, viewMode, setViewMode } = useAppStore();

  const [page, setPage] = useState(1);
  const [pageSize] = useState(20);
  const [filter, setFilter] = useState('');
  const [filterInput, setFilterInput] = useState('');
  const [selectedRows, setSelectedRows] = useState<Set<string>>(new Set());
  const [editingDoc, setEditingDoc] = useState<Document | null>(null);
  const [isCreating, setIsCreating] = useState(false);
  const [editorContent, setEditorContent] = useState('{}');

  const connId = currentConnection?.id || '';

  const { data, isLoading, refetch } = useQuery({
    queryKey: ['documents', connId, db, coll, page, pageSize, filter],
    queryFn: () =>
      getDocuments(connId, db!, coll!, {
        page,
        pageSize,
        filter: filter || undefined,
      }),
    enabled: !!connId && !!db && !!coll,
  });

  const documents = data?.data || [];
  const meta = data?.meta;

  const createMutation = useMutation({
    mutationFn: (doc: Record<string, unknown>) =>
      createDocument(connId, db!, coll!, doc),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents', connId, db, coll] });
      toast.success('Document created');
      setIsCreating(false);
      setEditorContent('{}');
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to create document');
    },
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, doc }: { id: string; doc: Record<string, unknown> }) =>
      updateDocument(connId, db!, coll!, id, doc),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents', connId, db, coll] });
      toast.success('Document updated');
      setEditingDoc(null);
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to update document');
    },
  });

  const deleteMutation = useMutation({
    mutationFn: (id: string) => deleteDocument(connId, db!, coll!, id),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['documents', connId, db, coll] });
      toast.success('Document deleted');
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to delete document');
    },
  });

  const bulkDeleteMutation = useMutation({
    mutationFn: (ids: string[]) => bulkDeleteDocuments(connId, db!, coll!, ids),
    onSuccess: (result) => {
      queryClient.invalidateQueries({ queryKey: ['documents', connId, db, coll] });
      toast.success(`Deleted ${result.data?.deletedCount || 0} documents`);
      setSelectedRows(new Set());
    },
    onError: (error: Error) => {
      toast.error(error.message || 'Failed to delete documents');
    },
  });

  const getDocId = (doc: Document): string => {
    if (typeof doc._id === 'string') return doc._id;
    if (doc._id && typeof doc._id === 'object' && '$oid' in doc._id) {
      return doc._id.$oid;
    }
    return String(doc._id);
  };

  const handleFilter = () => {
    setFilter(filterInput);
    setPage(1);
  };

  const handleCreate = () => {
    try {
      const doc = JSON.parse(editorContent);
      createMutation.mutate(doc);
    } catch {
      toast.error('Invalid JSON');
    }
  };

  const handleUpdate = () => {
    if (!editingDoc) return;
    try {
      const doc = JSON.parse(editorContent);
      updateMutation.mutate({ id: getDocId(editingDoc), doc });
    } catch {
      toast.error('Invalid JSON');
    }
  };

  const handleDelete = (doc: Document) => {
    if (window.confirm('Are you sure you want to delete this document?')) {
      deleteMutation.mutate(getDocId(doc));
    }
  };

  const handleBulkDelete = () => {
    if (selectedRows.size === 0) return;
    if (
      window.confirm(
        `Are you sure you want to delete ${selectedRows.size} documents?`
      )
    ) {
      bulkDeleteMutation.mutate(Array.from(selectedRows));
    }
  };

  const handleExport = (format: 'json' | 'csv') => {
    const url = exportDocuments(connId, db!, coll!, format, filter || undefined);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${db}_${coll}.${format}`;
    a.click();
  };

  const toggleRowSelection = (id: string) => {
    const newSelected = new Set(selectedRows);
    if (newSelected.has(id)) {
      newSelected.delete(id);
    } else {
      newSelected.add(id);
    }
    setSelectedRows(newSelected);
  };

  const toggleAllSelection = () => {
    if (selectedRows.size === documents.length) {
      setSelectedRows(new Set());
    } else {
      setSelectedRows(new Set(documents.map(getDocId)));
    }
  };

  // Table columns
  const columnHelper = createColumnHelper<Document>();
  const columns = useMemo(() => {
    const cols = [
      columnHelper.display({
        id: 'select',
        header: () => (
          <input
            type="checkbox"
            checked={documents.length > 0 && selectedRows.size === documents.length}
            onChange={toggleAllSelection}
            className="rounded"
          />
        ),
        cell: ({ row }) => (
          <input
            type="checkbox"
            checked={selectedRows.has(getDocId(row.original))}
            onChange={() => toggleRowSelection(getDocId(row.original))}
            className="rounded"
          />
        ),
        size: 40,
      }),
      columnHelper.accessor('_id', {
        header: '_id',
        cell: (info) => {
          const id = info.getValue();
          const display = typeof id === 'object' && '$oid' in id ? id.$oid : String(id);
          return (
            <span className="font-mono text-xs text-gray-600 truncate max-w-[200px] block">
              {display}
            </span>
          );
        },
        size: 220,
      }),
    ];

    // Dynamic columns from first document
    if (documents.length > 0) {
      const firstDoc = documents[0];
      Object.keys(firstDoc)
        .filter((key) => key !== '_id')
        .slice(0, 5)
        .forEach((key) => {
          cols.push(
            columnHelper.accessor((row) => row[key], {
              id: key,
              header: key,
              cell: (info) => {
                const value = info.getValue();
                if (value === null || value === undefined) {
                  return <span className="text-gray-400">null</span>;
                }
                if (typeof value === 'object') {
                  return (
                    <span className="font-mono text-xs text-gray-600 truncate max-w-[200px] block">
                      {JSON.stringify(value)}
                    </span>
                  );
                }
                return (
                  <span className="truncate max-w-[200px] block">
                    {String(value)}
                  </span>
                );
              },
            })
          );
        });
    }

    // Actions column
    cols.push(
      columnHelper.display({
        id: 'actions',
        header: '',
        cell: ({ row }) => (
          <div className="flex gap-1">
            <button
              onClick={() => {
                setEditingDoc(row.original);
                setEditorContent(JSON.stringify(row.original, null, 2));
              }}
              className="p-1 hover:bg-gray-100 rounded"
              title="Edit"
            >
              <Edit className="w-4 h-4 text-gray-500" />
            </button>
            <button
              onClick={() => handleDelete(row.original)}
              className="p-1 hover:bg-red-50 rounded"
              title="Delete"
            >
              <Trash2 className="w-4 h-4 text-red-500" />
            </button>
          </div>
        ),
        size: 80,
      })
    );

    return cols;
  }, [documents, selectedRows]);

  const table = useReactTable({
    data: documents,
    columns,
    getCoreRowModel: getCoreRowModel(),
  });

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
        <div>
          <h1 className="text-xl font-bold text-gray-900">
            {db}.{coll}
          </h1>
          <p className="text-sm text-gray-500">
            {meta?.total?.toLocaleString() || 0} documents
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() => navigate(`/${db}/${coll}/indexes`)}
            className="flex items-center gap-2 px-3 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50"
          >
            <Key className="w-4 h-4" />
            Indexes
          </button>
          <button
            onClick={() => navigate(`/${db}/${coll}/query`)}
            className="flex items-center gap-2 px-3 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50"
          >
            <Code className="w-4 h-4" />
            Query
          </button>
          <button
            onClick={() => {
              setIsCreating(true);
              setEditorContent('{\n  \n}');
            }}
            className="flex items-center gap-2 px-3 py-2 bg-mongo-green text-gray-900 font-medium rounded-lg hover:bg-mongo-green/90"
          >
            <Plus className="w-4 h-4" />
            Insert
          </button>
        </div>
      </div>

      {/* Toolbar */}
      <div className="flex items-center justify-between bg-white rounded-lg border border-gray-200 p-3">
        <div className="flex items-center gap-2">
          <div className="relative flex-1 min-w-[300px]">
            <input
              type="text"
              value={filterInput}
              onChange={(e) => setFilterInput(e.target.value)}
              onKeyDown={(e) => e.key === 'Enter' && handleFilter()}
              placeholder='Filter: { "status": "active" }'
              className="w-full pl-9 pr-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-mongo-green focus:border-transparent font-mono text-sm"
            />
            <Search className="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-gray-400" />
          </div>
          <button
            onClick={handleFilter}
            className="px-3 py-2 bg-gray-100 text-gray-700 rounded-lg hover:bg-gray-200"
          >
            Filter
          </button>
        </div>

        <div className="flex items-center gap-2">
          {selectedRows.size > 0 && (
            <button
              onClick={handleBulkDelete}
              className="flex items-center gap-2 px-3 py-2 text-red-600 border border-red-200 rounded-lg hover:bg-red-50"
            >
              <Trash2 className="w-4 h-4" />
              Delete ({selectedRows.size})
            </button>
          )}

          <div className="flex border border-gray-300 rounded-lg overflow-hidden">
            <button
              onClick={() => handleExport('json')}
              className="px-3 py-2 text-gray-700 hover:bg-gray-100 flex items-center gap-1"
            >
              <Download className="w-4 h-4" />
              JSON
            </button>
            <button
              onClick={() => handleExport('csv')}
              className="px-3 py-2 text-gray-700 hover:bg-gray-100 border-l border-gray-300"
            >
              CSV
            </button>
          </div>

          <div className="flex border border-gray-300 rounded-lg overflow-hidden">
            <button
              onClick={() => setViewMode('table')}
              className={`p-2 ${viewMode === 'table' ? 'bg-gray-100' : 'hover:bg-gray-50'}`}
            >
              <List className="w-4 h-4" />
            </button>
            <button
              onClick={() => setViewMode('json')}
              className={`p-2 border-l border-gray-300 ${viewMode === 'json' ? 'bg-gray-100' : 'hover:bg-gray-50'}`}
            >
              <LayoutGrid className="w-4 h-4" />
            </button>
          </div>

          <button
            onClick={() => refetch()}
            className="p-2 hover:bg-gray-100 rounded-lg"
          >
            <RefreshCw className="w-4 h-4" />
          </button>
        </div>
      </div>

      {/* Content */}
      {isLoading ? (
        <div className="flex items-center justify-center h-64 text-gray-500">
          Loading...
        </div>
      ) : viewMode === 'table' ? (
        <div className="bg-white rounded-lg border border-gray-200 overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full">
              <thead className="bg-gray-50 border-b border-gray-200">
                {table.getHeaderGroups().map((headerGroup) => (
                  <tr key={headerGroup.id}>
                    {headerGroup.headers.map((header) => (
                      <th
                        key={header.id}
                        className="px-4 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wider"
                        style={{ width: header.getSize() }}
                      >
                        {header.isPlaceholder
                          ? null
                          : flexRender(
                              header.column.columnDef.header,
                              header.getContext()
                            )}
                      </th>
                    ))}
                  </tr>
                ))}
              </thead>
              <tbody className="divide-y divide-gray-100">
                {table.getRowModel().rows.map((row) => (
                  <tr key={row.id} className="hover:bg-gray-50">
                    {row.getVisibleCells().map((cell) => (
                      <td key={cell.id} className="px-4 py-3 text-sm text-gray-900">
                        {flexRender(
                          cell.column.columnDef.cell,
                          cell.getContext()
                        )}
                      </td>
                    ))}
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      ) : (
        <div className="space-y-3">
          {documents.map((doc) => (
            <div
              key={getDocId(doc)}
              className="bg-white rounded-lg border border-gray-200 p-4"
            >
              <div className="flex items-start justify-between mb-2">
                <span className="font-mono text-xs text-gray-500">
                  _id: {getDocId(doc)}
                </span>
                <div className="flex gap-1">
                  <button
                    onClick={() => {
                      setEditingDoc(doc);
                      setEditorContent(JSON.stringify(doc, null, 2));
                    }}
                    className="p-1 hover:bg-gray-100 rounded"
                  >
                    <Edit className="w-4 h-4 text-gray-500" />
                  </button>
                  <button
                    onClick={() => handleDelete(doc)}
                    className="p-1 hover:bg-red-50 rounded"
                  >
                    <Trash2 className="w-4 h-4 text-red-500" />
                  </button>
                </div>
              </div>
              <pre className="text-sm text-gray-700 overflow-x-auto">
                {JSON.stringify(doc, null, 2)}
              </pre>
            </div>
          ))}
        </div>
      )}

      {/* Pagination */}
      {meta && meta.totalPages > 1 && (
        <div className="flex items-center justify-between bg-white rounded-lg border border-gray-200 p-3">
          <span className="text-sm text-gray-500">
            Showing {(page - 1) * pageSize + 1} -{' '}
            {Math.min(page * pageSize, meta.total)} of {meta.total}
          </span>
          <div className="flex items-center gap-2">
            <button
              onClick={() => setPage(page - 1)}
              disabled={page <= 1}
              className="p-2 hover:bg-gray-100 rounded disabled:opacity-50"
            >
              <ChevronLeft className="w-4 h-4" />
            </button>
            <span className="text-sm">
              Page {page} of {meta.totalPages}
            </span>
            <button
              onClick={() => setPage(page + 1)}
              disabled={page >= meta.totalPages}
              className="p-2 hover:bg-gray-100 rounded disabled:opacity-50"
            >
              <ChevronRight className="w-4 h-4" />
            </button>
          </div>
        </div>
      )}

      {/* Document Editor Modal */}
      {(isCreating || editingDoc) && (
        <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
          <div className="bg-white rounded-xl w-full max-w-3xl max-h-[80vh] flex flex-col">
            <div className="p-4 border-b border-gray-200 flex items-center justify-between">
              <h2 className="text-lg font-semibold">
                {isCreating ? 'Insert Document' : 'Edit Document'}
              </h2>
              <button
                onClick={() => {
                  setIsCreating(false);
                  setEditingDoc(null);
                }}
                className="text-gray-500 hover:text-gray-700"
              >
                &times;
              </button>
            </div>
            <div className="flex-1 min-h-0 p-4">
              <Editor
                height="400px"
                defaultLanguage="json"
                value={editorContent}
                onChange={(value) => setEditorContent(value || '')}
                options={{
                  minimap: { enabled: false },
                  fontSize: 14,
                  lineNumbers: 'on',
                  scrollBeyondLastLine: false,
                  automaticLayout: true,
                }}
              />
            </div>
            <div className="p-4 border-t border-gray-200 flex justify-end gap-2">
              <button
                onClick={() => {
                  setIsCreating(false);
                  setEditingDoc(null);
                }}
                className="px-4 py-2 text-gray-700 border border-gray-300 rounded-lg hover:bg-gray-50"
              >
                Cancel
              </button>
              <button
                onClick={isCreating ? handleCreate : handleUpdate}
                className="px-4 py-2 bg-mongo-green text-gray-900 font-medium rounded-lg hover:bg-mongo-green/90"
              >
                {isCreating ? 'Insert' : 'Update'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
