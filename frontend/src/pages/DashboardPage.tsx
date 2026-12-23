import React, { useEffect, useState } from 'react';
import { Users, Briefcase, CheckSquare, ShieldCheck, Calendar } from 'lucide-react';
import { apiRequest } from '../api/client';
import { DashboardSummary } from '../types';

export const DashboardPage: React.FC = () => {
  const [summary, setSummary] = useState<DashboardSummary | null>(null);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  useEffect(() => {
    apiRequest<{ data: DashboardSummary }>('/dashboard')
      .then((res) => setSummary(res.data))
      .catch((err) => setError(err.message))
      .finally(() => setLoading(false));
  }, []);

  if (loading) return <div className="text-sm text-slate-500">Loading dashboard...</div>;
  if (error) return <div className="rounded-xl bg-rose-50 p-4 text-sm text-rose-700">{error}</div>;
  if (!summary) return null;

  const cards = [
    { label: 'Total Tasks', value: summary.total_tasks, icon: CheckSquare, color: 'bg-indigo-50 text-indigo-600' },
    { label: 'Total Users', value: summary.total_users, icon: Users, color: 'bg-emerald-50 text-emerald-600' },
    { label: 'Positions', value: summary.total_positions, icon: Briefcase, color: 'bg-amber-50 text-amber-600' },
    { label: 'Audit Events (MongoDB)', value: summary.total_audit_logs, icon: ShieldCheck, color: 'bg-purple-50 text-purple-600' },
  ];

  return (
    <div className="space-y-6">
      <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
        {cards.map((c) => {
          const Icon = c.icon;
          return (
            <div key={c.label} className="rounded-2xl bg-white p-5 border border-slate-200 shadow-xs flex items-center justify-between">
              <div>
                <p className="text-sm text-slate-500">{c.label}</p>
                <p className="text-2xl font-bold text-slate-900 mt-1">{c.value}</p>
              </div>
              <div className={`h-11 w-11 rounded-xl flex items-center justify-center ${c.color}`}>
                <Icon className="h-5 w-5" />
              </div>
            </div>
          );
        })}
      </div>

      <div className="rounded-2xl bg-white border border-slate-200 shadow-xs overflow-hidden">
        <div className="px-6 py-4 border-b border-slate-100 flex items-center justify-between">
          <h2 className="font-semibold text-slate-900">Recent Tasks</h2>
          <span className="text-xs text-slate-400">PostgreSQL</span>
        </div>
        <div className="divide-y divide-slate-100">
          {summary.recent_tasks.length === 0 ? (
            <p className="p-6 text-sm text-slate-500 text-center">No tasks found.</p>
          ) : (
            summary.recent_tasks.map((task) => (
              <div key={task.uuid} className="px-6 py-4 flex flex-col sm:flex-row sm:items-center justify-between gap-2">
                <div>
                  <p className="font-medium text-slate-900">{task.todo}</p>
                  <p className="text-xs text-slate-500 mt-0.5">Assigned to: {task.user_name || task.user_id}</p>
                </div>
                <div className="flex items-center gap-1.5 text-xs text-slate-600 bg-slate-100 px-3 py-1.5 rounded-lg self-start sm:self-auto">
                  <Calendar className="h-3.5 w-3.5" />
                  <span>{task.start_date} → {task.end_date}</span>
                </div>
              </div>
            ))
          )}
        </div>
      </div>
    </div>
  );
};
