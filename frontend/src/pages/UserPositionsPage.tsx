import React, { useEffect, useState } from 'react';
import { Plus, Pencil, Trash2 } from 'lucide-react';
import { apiRequest } from '../api/client';
import { Position, User, UserPosition } from '../types';
import { Modal } from '../components/Modal';

export const UserPositionsPage: React.FC = () => {
  const [items, setItems] = useState<UserPosition[]>([]);
  const [users, setUsers] = useState<User[]>([]);
  const [positions, setPositions] = useState<Position[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<UserPosition | null>(null);
  const [form, setForm] = useState({ user_id: '', position_id: '' });

  const loadData = async () => {
    setLoading(true);
    try {
      const [upRes, uRes, pRes] = await Promise.all([
        apiRequest<{ data: UserPosition[] }>('/user-positions'),
        apiRequest<{ data: User[] }>('/users'),
        apiRequest<{ data: Position[] }>('/positions'),
      ]);
      setItems(upRes.data);
      setUsers(uRes.data);
      setPositions(pRes.data);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load user positions');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const openCreate = () => {
    setEditing(null);
    setForm({ user_id: users[0]?.uuid || '', position_id: positions[0]?.uuid || '' });
    setModalOpen(true);
  };

  const openEdit = (item: UserPosition) => {
    setEditing(item);
    setForm({ user_id: item.user_id, position_id: item.position_id });
    setModalOpen(true);
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setError('');
    try {
      if (editing) {
        await apiRequest(`/user-positions/${editing.uuid}`, { method: 'PUT', body: JSON.stringify(form) });
      } else {
        await apiRequest('/user-positions', { method: 'POST', body: JSON.stringify(form) });
      }
      setModalOpen(false);
      loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to save assignment');
    }
  };

  const handleDelete = async (uuid: string) => {
    if (!confirm('Remove this user position assignment?')) return;
    try {
      await apiRequest(`/user-positions/${uuid}`, { method: 'DELETE' });
      loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete assignment');
    }
  };

  return (
    <div className="space-y-4">
      <div className="flex justify-end">
        <button
          onClick={openCreate}
          className="inline-flex items-center justify-center gap-2 rounded-xl bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700 transition"
        >
          <Plus className="h-4 w-4" />
          <span>Assign Position</span>
        </button>
      </div>

      {error && <div className="rounded-xl bg-rose-50 p-3 text-sm text-rose-700">{error}</div>}

      <div className="rounded-2xl bg-white border border-slate-200 shadow-xs overflow-x-auto">
        <table className="w-full text-left text-sm">
          <thead className="bg-slate-50 border-b border-slate-200 text-slate-600">
            <tr>
              <th className="px-5 py-3.5 font-medium">User</th>
              <th className="px-5 py-3.5 font-medium">Position</th>
              <th className="px-5 py-3.5 font-medium text-right">Actions</th>
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {loading ? (
              <tr><td colSpan={3} className="px-5 py-6 text-center text-slate-500">Loading...</td></tr>
            ) : items.length === 0 ? (
              <tr><td colSpan={3} className="px-5 py-6 text-center text-slate-500">No assignments found.</td></tr>
            ) : (
              items.map((item) => (
                <tr key={item.uuid} className="hover:bg-slate-50/70">
                  <td className="px-5 py-3.5">
                    <span className="font-medium text-slate-900">{item.user_name}</span>
                    <span className="ml-2 text-xs text-slate-400">@{item.username}</span>
                  </td>
                  <td className="px-5 py-3.5">
                    <span className="inline-flex rounded-lg bg-indigo-50 px-2.5 py-1 text-xs font-medium text-indigo-700">
                      {item.position_name}
                    </span>
                  </td>
                  <td className="px-5 py-3.5 text-right space-x-2 whitespace-nowrap">
                    <button onClick={() => openEdit(item)} className="rounded-lg p-1.5 text-slate-500 hover:bg-indigo-50 hover:text-indigo-600">
                      <Pencil className="h-4 w-4" />
                    </button>
                    <button onClick={() => handleDelete(item.uuid)} className="rounded-lg p-1.5 text-slate-500 hover:bg-rose-50 hover:text-rose-600">
                      <Trash2 className="h-4 w-4" />
                    </button>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      <Modal open={modalOpen} title={editing ? 'Edit User Position' : 'Assign Position to User'} onClose={() => setModalOpen(false)}>
        <form onSubmit={handleSave} className="space-y-4">
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">User</label>
            <select
              required
              value={form.user_id}
              onChange={(e) => setForm({ ...form, user_id: e.target.value })}
              className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
            >
              <option value="" disabled>Select user</option>
              {users.map((u) => (
                <option key={u.uuid} value={u.uuid}>{u.name} (@{u.username})</option>
              ))}
            </select>
          </div>
          <div>
            <label className="block text-sm font-medium text-slate-700 mb-1">Position</label>
            <select
              required
              value={form.position_id}
              onChange={(e) => setForm({ ...form, position_id: e.target.value })}
              className="w-full rounded-xl border border-slate-300 px-3 py-2 text-sm"
            >
              <option value="" disabled>Select position</option>
              {positions.map((p) => (
                <option key={p.uuid} value={p.uuid}>{p.name}</option>
              ))}
            </select>
          </div>
          <div className="flex justify-end gap-2 pt-2">
            <button type="button" onClick={() => setModalOpen(false)} className="rounded-xl px-4 py-2 text-sm text-slate-600 hover:bg-slate-100">
              Cancel
            </button>
            <button type="submit" className="rounded-xl bg-indigo-600 px-4 py-2 text-sm font-medium text-white hover:bg-indigo-700">
              Save
            </button>
          </div>
        </form>
      </Modal>
    </div>
  );
};
