export type CategoryType = 'income' | 'expense';

export interface User {
  id: string;
  email: string;
  name: string;
  createdAt: string;
}

export interface AuthResponse {
  accessToken: string;
  refreshToken: string;
  user: User;
}

export interface Category {
  id: string;
  userId: string;
  name: string;
  type: CategoryType;
  color: string;
  createdAt: string;
}

export interface Transaction {
  id: string;
  userId: string;
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  type: CategoryType;
  amountPaise: number;
  occurredOn: string;
  note: string;
  createdAt: string;
}

export interface PagedResponse<T> {
  items: T[];
  page: number;
  size: number;
  totalItems: number;
  totalPages: number;
}

export type BudgetStatus = 'ok' | 'warning' | 'over';

export interface Budget {
  id: string;
  userId: string;
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  month: string;
  limitPaise: number;
  spentPaise: number;
  remainingPaise: number;
  percentUsed: number;
  status: BudgetStatus;
  createdAt: string;
}

export interface SummaryReport {
  from: string;
  to: string;
  totalIncomePaise: number;
  totalExpensePaise: number;
  netSavingsPaise: number;
  savingsRate: number;
}

export interface CategorySpendingItem {
  categoryId: string;
  categoryName: string;
  categoryColor: string;
  amountPaise: number;
  percent: number;
}

export interface SpendingByCategoryReport {
  from: string;
  to: string;
  totalExpensePaise: number;
  items: CategorySpendingItem[];
}

export interface MonthlyTrendItem {
  month: string;
  incomePaise: number;
  expensePaise: number;
}

export interface DailySpendingItem {
  date: string;
  amountPaise: number;
}

export interface ApiErrorPayload {
  status: number;
  code: string;
  message: string;
  fieldErrors: Array<{ field: string; message: string }>;
  requestId: string;
}
