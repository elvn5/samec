export interface User {
  id: string;
  email: string;
  name: string;
  role: 'user' | 'admin';
  emailVerifiedAt: string | null;
  telegramChatId: number | null;
  telegramUsername: string | null;
  createdAt: string;
  updatedAt: string;
}

export interface AuthResponse {
  token: string;
  expiresAt: string;
  user: User;
}

export interface Note {
  id: string;
  title: string;
  body: string;
  createdAt: string;
  updatedAt: string;
}

export interface TelegramLink {
  code: string;
  expiresIn: number;
  url?: string;
}

export interface Stats {
  users: number;
  verifiedUsers: number;
  telegramLinked: number;
  notes: number;
  usersLast7Days: number;
  databaseSizeMiB: number;
}

export interface AdminColumn {
  name: string;
  type: string;
  nullable: boolean;
  hasDefault: boolean;
  primaryKey: boolean;
  hidden: boolean;
  readOnly: boolean;
  enumValues?: string[];
}

export interface AdminTable {
  name: string;
  primaryKey: string;
  rowEstimate: number;
  columns: AdminColumn[];
}

export type Row = Record<string, unknown>;

export interface RowsPage {
  rows: Row[];
  total: number;
  page: number;
}
