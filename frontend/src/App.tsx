import React, { useState } from 'react';
import { apiRequest, clearAuth, getToken } from './api/client';
import { Layout, NavTab } from './components/Layout';
import { LoginPage } from './pages/LoginPage';
import { DashboardPage } from './pages/DashboardPage';
import { TasksPage } from './pages/TasksPage';
import { UsersPage } from './pages/UsersPage';
import { PositionsPage } from './pages/PositionsPage';
import { UserPositionsPage } from './pages/UserPositionsPage';
import { AuditLogsPage } from './pages/AuditLogsPage';
import { User } from './types';

function loadStoredUser(): User | null {
  if (!getToken()) return null;
  try {
    const raw = localStorage.getItem('auth_user');
    return raw ? (JSON.parse(raw) as User) : null;
  } catch {
    return null;
  }
}

export const App: React.FC = () => {
  const [user, setUser] = useState<User | null>(loadStoredUser);
  const [activeTab, setActiveTab] = useState<NavTab>('dashboard');

  const handleLogout = async () => {
    try {
      await apiRequest('/auth/logout', { method: 'POST' });
    } catch {
      // Ignore network errors on logout
    }
    clearAuth();
    setUser(null);
  };

  if (!user) {
    return <LoginPage onSuccess={(loggedInUser) => setUser(loggedInUser)} />;
  }

  return (
    <Layout activeTab={activeTab} onSelectTab={setActiveTab} currentUser={user} onLogout={handleLogout}>
      {activeTab === 'dashboard' && <DashboardPage />}
      {activeTab === 'tasks' && <TasksPage />}
      {activeTab === 'users' && <UsersPage />}
      {activeTab === 'positions' && <PositionsPage />}
      {activeTab === 'user-positions' && <UserPositionsPage />}
      {activeTab === 'audit-logs' && <AuditLogsPage />}
    </Layout>
  );
};

export default App;
