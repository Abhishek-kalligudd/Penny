import { api } from './client';
import type {
  AuthResponse,
  Budget,
  Category,
  CategoryType,
  DailySpendingItem,
  MonthlyTrendItem,
  PagedResponse,
  SpendingByCategoryReport,
  SummaryReport,
  Transaction,
} from '../types/api';

export interface TransactionFilters {
  type?: '' | CategoryType;
  categoryId?: string;
  from?: string;
  to?: string;
  q?: string;
  sortBy?: 'date' | 'amount';
  sortDir?: 'asc' | 'desc';
  page?: number;
  size?: number;
}

export const authApi = {
  login: async (payload: { email: string; password: string }) => {
    const { data } = await api.post<AuthResponse>('/auth/login', payload);
    return data;
  },
  register: async (payload: { name: string; email: string; password: string }) => {
    const { data } = await api.post<AuthResponse>('/auth/register', payload);
    return data;
  },
  logout: async (refreshToken: string | null) => {
    if (!refreshToken) return;
    await api.post('/auth/logout', { refreshToken });
  },
};

export const categoryApi = {
  list: async (type?: CategoryType) => {
    const { data } = await api.get<{ items: Category[] }>('/categories', {
      params: type ? { type } : undefined,
    });
    return data.items;
  },
  create: async (payload: { name: string; type: CategoryType; color?: string }) => {
    const { data } = await api.post<Category>('/categories', payload);
    return data;
  },
  rename: async (id: string, name: string) => {
    const { data } = await api.patch<Category>(`/categories/${id}`, { name });
    return data;
  },
  remove: async (id: string) => {
    await api.delete(`/categories/${id}`);
  },
};

export const transactionApi = {
  list: async (filters: TransactionFilters) => {
    const params = Object.fromEntries(
      Object.entries(filters).filter(([, v]) => v !== '' && v !== undefined && v !== null),
    );
    const { data } = await api.get<PagedResponse<Transaction>>('/transactions', { params });
    return data;
  },
  create: async (payload: {
    categoryId: string;
    type: CategoryType;
    amountPaise: number;
    occurredOn: string;
    note: string;
  }) => {
    const { data } = await api.post<Transaction>('/transactions', payload);
    return data;
  },
  update: async (
    id: string,
    payload: {
      categoryId: string;
      type: CategoryType;
      amountPaise: number;
      occurredOn: string;
      note: string;
    },
  ) => {
    const { data } = await api.put<Transaction>(`/transactions/${id}`, payload);
    return data;
  },
  remove: async (id: string) => {
    await api.delete(`/transactions/${id}`);
  },
  exportCsv: async (filters: TransactionFilters) => {
    const params = Object.fromEntries(
      Object.entries(filters).filter(([k, v]) => k !== 'page' && k !== 'size' && v !== '' && v !== undefined && v !== null),
    );
    const response = await api.get<Blob>('/export/transactions.csv', {
      params,
      responseType: 'blob',
    });
    return response.data;
  },
};

export const budgetApi = {
  list: async (month: string) => {
    const { data } = await api.get<{ items: Budget[] }>('/budgets', { params: { month } });
    return data.items;
  },
  upsert: async (payload: { categoryId: string; month: string; limitPaise: number }) => {
    const { data } = await api.put<Budget>('/budgets', payload);
    return data;
  },
  remove: async (id: string) => {
    await api.delete(`/budgets/${id}`);
  },
};

export const reportApi = {
  summary: async (month: string) => {
    const { data } = await api.get<SummaryReport>('/reports/summary', { params: { month } });
    return data;
  },
  spendingByCategory: async (month: string) => {
    const { data } = await api.get<SpendingByCategoryReport>('/reports/spending-by-category', {
      params: { month },
    });
    return data;
  },
  monthlyTrend: async (month: string, months: 6 | 12 = 6) => {
    const { data } = await api.get<{ items: MonthlyTrendItem[] }>('/reports/monthly-trend', {
      params: { month, months },
    });
    return data.items;
  },
  dailySpending: async (month: string) => {
    const { data } = await api.get<{ items: DailySpendingItem[] }>('/reports/daily-spending', {
      params: { month },
    });
    return data.items;
  },
  topExpenses: async (month: string) => {
    const { data } = await api.get<{ items: Transaction[] }>('/reports/top-expenses', {
      params: { month },
    });
    return data.items;
  },
};
