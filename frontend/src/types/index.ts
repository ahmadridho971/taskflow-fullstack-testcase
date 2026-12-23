export interface User {
  uuid: string;
  name: string;
  username: string;
}

export interface Position {
  uuid: string;
  name: string;
}

export interface UserPosition {
  uuid: string;
  user_id: string;
  position_id: string;
  user_name?: string;
  username?: string;
  position_name?: string;
}

export interface Task {
  uuid: string;
  user_id: string;
  user_name?: string;
  todo: string;
  start_date: string;
  end_date: string;
}

export interface AuditLog {
  id: string;
  event_id: string;
  actor_id: string;
  actor_username: string;
  action: string;
  entity: string;
  entity_id: string;
  before_data?: unknown;
  after_data?: unknown;
  ip_address: string;
  user_agent: string;
  status: string;
  created_at: string;
}

export interface DashboardSummary {
  total_users: number;
  total_positions: number;
  total_tasks: number;
  total_audit_logs: number;
  recent_tasks: Task[];
}
