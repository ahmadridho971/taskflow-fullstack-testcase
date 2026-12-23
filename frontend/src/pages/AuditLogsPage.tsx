import React, { useEffect, useState } from 'react';
import { Eye } from 'lucide-react';
import { apiRequest } from '../api/client';
import { AuditLog } from '../types';
import { Modal } from '../components/Modal';

export const AuditLogsPage: React.FC = () => {
  const [logs, setLogs] = useState<AuditLog[]>([]);
  const [entity, setEntity] = useState('');
  const [action, setAction] = useState('');
  const [page, setPage] = useState(1);
  const [total, setTotal] = useState(0);
  const [loading, setLoading] = useState(true);
  const [selected, setSelected] = useState<AuditLog | null>(null);

  const limit = 15;

  const loadData = async () => {
    setLoading(true);
    try {
      const params = new URLSearchParams({ page: String(page), limit: String(limit) });
      if (entity) params.set('entity', entity);
      if (action) params.set('action', action);
      const res = await apiRequest<{ data: AuditLog[]; meta: { total: number } }>(`/audit-logs?${params.toString()}`);
      setLogs(res.data);
      setTotal(res.meta.total);
    } catch {
      setLogs([]);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, [entity, action, page]);

  const badgeColor = (act: string) => {
    if (act.includes('CREATE') || act.includes('SUCCESS')) return 'bg-emerald-50 text-emerald-700';
    if (act.includes('DELETE') || act.includes('FAILED')) return 'bg-rose-50 text-rose-700';
    if (act.includes('UPDATE')) return 'bg-amber-50 text-amber-700';
    return 'bg-slate-100 text-slate-700';
  };

  return (
    <div className="space-y-4">
      <div className="flex flex-wrap gap-3 items-center justify-between">
        <div className="flex flex-wrap gap-2">
          <select
            value={entity}
            onChange={(e) => { setEntity(e.target.value); setPage(1); }}
            className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
          >
            <option value="">All Entities</option>
            <option value="auth">auth</option>
            <option value="tasks">tasks</option>
            <option value="users">users</option>
            <option value="positions">positions</option>
            <option value="user_positions">user_positions</option>
          </select>

          <select
            value={action}
            onChange={(e) => { setAction(e.target.value); setPage(1); }}
            className="rounded-xl border border-slate-300 bg-white px-3 py-2 text-sm"
          >
            <option value="">All Actions</option>
            <option value="LOGIN_SUCCESS">LOGIN_SUCCESS</option>
            <option value="LOGIN_FAILED">LOGIN_FAILED</option>
            <option value="LOGOUT">LOGOUT</option>
            <option value="CREATE">CREATE</option>
            <option value="UPDATE">UPDATE</option>
            <option value="DELETE">DELETE</option>
          </select>
        </div>

        <span className="text-xs text-slate-500">Stored in MongoDB • Total: {total} events</span>
      </div>

      <div className="rounded-2xl bg-white border border-slate-200 shadow-xs overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-50 border-b border-slate-200 text-slate-600">
            <tr>
              <th className="px-5 py-3.5 font-medium">Timestamp</th>
              <th className="px-5 py-3.5 font-medium">Actor</th>
              <th className="px-5 py-3.5 font-medium">Action</th>
              <th className="px-5 py-3.5 font-medium">Entity</th>
              <th className="px-5 py-3.5 font-medium">IP</th>
              <th className="px-5 py-3.5 font-medium text-right">Diff</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {loading ? (
              <tr><td colSpan={6} className="px-5 py-6 text-center text-slate-500">Loading...</td></tr>
            ) : logs.length === 0 ? (
              <tr><td colSpan={6} className="px-5 py-6 text-center text-slate-500">No audit logs found.</td></tr>
            ) : (
              logs.map((log) => (
                <tr key={log.event_id} className="hover:bg-slate-50/70">
                  <td className="px-5 py-3.5 text-xs text-slate-500 whitespace-nowrap">
                    {new Date(log.created_at).toLocaleString()}
                  </td>
                  <td className="px-5 py-3.5 font-medium text-slate-900">
                    {log.actor_username || 'anonymous'}
                  </td>
                  <td className="px-5 py-3.5">
                    <span className={`inline-flex rounded-lg px-2.5 py-1 text-xs font-medium ${badgeColor(log.action)}`}>
                      {log.action}
                    </span>
                  </td>
                  <td className="px-5 py-3.5 text-slate-700">{log.entity}</td>
                  <td className="px-5 py-3.5 text-xs font-mono text-slate-500">{log.ip_address}</td>
                  <td className="px-5 py-3.5 text-right">
                    <button
                      onClick={() => setSelected(log)}
                      className="inline-flex items-center gap-1 rounded-lg px-2.5 py-1 text-xs font-medium text-indigo-600 hover:bg-indigo-50"
                    >
                      <Eye className="h-3.5 w-3.5" />
                      <span>Inspect</span>
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      <div className="flex justify-between items-center text-sm">
        <button
          disabled={page <= 1}
          onClick={() => setPage((p) => p - 1)}
          className="rounded-xl border border-slate-300 bg-white px-3.5 py-1.5 disabled:opacity-40"
        >
          Previous
        </button>
        <span className="text-slate-600">Page {page}</span>
        <button
          disabled={page * limit >= total}
          onClick={() => setPage((p) => p + 1)}
          className="rounded-xl border border-slate-300 bg-white px-3.5 py-1.5 disabled:opacity-40"
        >
          Next
        </button>
      </div>

      <Modal open={!!selected} title="Audit Event Payload" onClose={() => setSelected(null)} maxWidth="max-w-2xl">
        {selected && (
          <div className="space-y-4 text-xs">
            <div className="grid grid-cols-2 gap-2 bg-slate-50 p-3 rounded-xl">
              <div><span className="text-slate-500">Event ID:</span> <span className="font-mono">{selected.event_id}</span></div>
              <div><span className="text-slate-500">Entity ID:</span> <span className="font-mono">{selected.entity_id || '-'}</span></div>
            </div>
            <div>
              <p className="font-semibold text-slate-700 mb-1">Before Data</p>
              <pre className="rounded-xl bg-slate-900 text-slate-100 p-3 overflow-x-auto">
                {JSON.stringify(selected.before_data ?? null, null, 2)}
              </pre>
            </div>
            <div>
              <p className="font-semibold text-slate-700 mb-1">After Data</p>
              <pre className="rounded-xl bg-slate-900 text-slate-100 p-3 overflow-x-auto">
                {JSON.stringify(selected.after_data ?? null, null, 2)}
              </pre>
            </div>
          </div>
        )}
      </Modal>
    </div>
  );
};
