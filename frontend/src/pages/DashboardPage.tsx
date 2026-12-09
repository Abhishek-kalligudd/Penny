import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { reportApi, transactionApi } from '../api/endpoints';
import { MonthSwitcher } from '../components/MonthSwitcher';
import { Skeleton } from '../components/Skeleton';
import {
  formatDateShort,
  formatINR,
  formatINRCompact,
  formatMonthLabel,
  getCurrentMonth,
} from '../lib/format';
import { useTheme } from '../lib/useTheme';

const LIGHT_DONUT_COLORS = [
  '#14532D',
  '#166534',
  '#27272A',
  '#52525B',
  '#71717A',
  '#A1A1AA',
  '#D4D4D8',
];

const DARK_DONUT_COLORS = [
  '#4ADE80',
  '#22C55E',
  '#E4E4E7',
  '#A1A1AA',
  '#71717A',
  '#52525B',
  '#3F3F46',
];

function getMonthBounds(month: string): { from: string; to: string } {
  const [y, m] = month.split('-').map(Number);
  const lastDay = new Date(y, m, 0).getDate();
  const mm = String(m).padStart(2, '0');
  const dd = String(lastDay).padStart(2, '0');
  return { from: `${y}-${mm}-01`, to: `${y}-${mm}-${dd}` };
}

export function DashboardPage() {
  const [month, setMonth] = useState(getCurrentMonth);
  const { theme } = useTheme();
  const sliceColors = theme === 'dark' ? DARK_DONUT_COLORS : LIGHT_DONUT_COLORS;
  const { from, to } = getMonthBounds(month);

  const summaryQuery = useQuery({
    queryKey: ['reports', 'summary', month],
    queryFn: () => reportApi.summary(month),
  });

  const categoryQuery = useQuery({
    queryKey: ['reports', 'spending-by-category', month],
    queryFn: () => reportApi.spendingByCategory(month),
  });

  const trendQuery = useQuery({
    queryKey: ['reports', 'monthly-trend', month],
    queryFn: () => reportApi.monthlyTrend(month, 6),
  });

  const recentQuery = useQuery({
    queryKey: ['transactions', 'recent', month],
    queryFn: () =>
      transactionApi.list({
        from,
        to,
        page: 1,
        size: 5,
        sortBy: 'date',
        sortDir: 'desc',
      }),
  });

  const trendData = (trendQuery.data ?? []).map((item) => ({
    label: formatMonthLabel(item.month, true),
    Income: Math.round(item.incomePaise / 100),
    Expense: Math.round(item.expensePaise / 100),
  }));

  const donutData = (categoryQuery.data?.items ?? []).map((item) => ({
    name: item.categoryName,
    value: Math.round(item.amountPaise / 100),
    amountPaise: item.amountPaise,
    percent: item.percent,
  }));

  return (
    <div className="space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-semibold tracking-tight">Dashboard</h1>
        <MonthSwitcher month={month} onChange={setMonth} />
      </div>

      {/* 3 stat figures */}
      <section aria-label="Monthly summary" className="grid grid-cols-1 sm:grid-cols-3 gap-4">
        {summaryQuery.isLoading ? (
          <>
            <Skeleton className="h-24" />
            <Skeleton className="h-24" />
            <Skeleton className="h-24" />
          </>
        ) : (
          <>
            <div className="rounded-lg border border-line bg-surface p-5">
              <p className="text-xs font-medium text-ink-muted">Income</p>
              <p className="mt-2 text-2xl font-semibold tabular-nums text-income">
                {formatINRCompact(summaryQuery.data?.totalIncomePaise ?? 0)}
              </p>
            </div>
            <div className="rounded-lg border border-line bg-surface p-5">
              <p className="text-xs font-medium text-ink-muted">Expenses</p>
              <p className="mt-2 text-2xl font-semibold tabular-nums text-expense">
                {formatINRCompact(summaryQuery.data?.totalExpensePaise ?? 0)}
              </p>
            </div>
            <div className="rounded-lg border border-line bg-surface p-5">
              <p className="text-xs font-medium text-ink-muted">Net savings</p>
              <p className="mt-2 text-2xl font-semibold tabular-nums text-ink">
                {formatINRCompact(summaryQuery.data?.netSavingsPaise ?? 0)}
              </p>
              <p className="mt-1 text-xs text-ink-muted tabular-nums">
                {summaryQuery.data?.savingsRate ?? 0}% savings rate
              </p>
            </div>
          </>
        )}
      </section>

      {/* Charts */}
      <section className="grid grid-cols-1 lg:grid-cols-2 gap-6">
        {/* Donut chart */}
        <div className="rounded-lg border border-line bg-surface p-5">
          <h2 className="text-sm font-semibold mb-4">Spending by category</h2>
          {categoryQuery.isLoading ? (
            <Skeleton className="h-64" />
          ) : donutData.length === 0 ? (
            <div className="h-64 flex items-center justify-center text-sm text-ink-muted">
              No expenses recorded this month.
            </div>
          ) : (
            <div className="grid grid-cols-1 sm:grid-cols-2 items-center gap-4">
              <div className="h-56">
                <ResponsiveContainer width="100%" height="100%">
                  <PieChart>
                    <Pie
                      data={donutData}
                      dataKey="value"
                      nameKey="name"
                      innerRadius={52}
                      outerRadius={80}
                      paddingAngle={2}
                      stroke="none"
                    >
                      {donutData.map((_, idx) => (
                        <Cell
                          key={donutData[idx].name}
                          fill={sliceColors[idx % sliceColors.length]}
                        />
                      ))}
                    </Pie>
                    <Tooltip
                      formatter={(val: number) => formatINR(val * 100)}
                      contentStyle={{
                        backgroundColor: 'var(--surface)',
                        borderColor: 'var(--border)',
                        borderRadius: '8px',
                        color: 'var(--text)',
                        fontSize: '12px',
                      }}
                    />
                  </PieChart>
                </ResponsiveContainer>
              </div>
              <ul className="space-y-2 text-xs">
                {donutData.slice(0, 6).map((slice, idx) => (
                  <li key={slice.name} className="flex items-center justify-between gap-2">
                    <span className="flex items-center gap-2 truncate text-ink">
                      <span
                        className="h-2.5 w-2.5 rounded-full shrink-0"
                        style={{ backgroundColor: sliceColors[idx % sliceColors.length] }}
                      />
                      <span className="truncate">{slice.name}</span>
                    </span>
                    <span className="tabular-nums text-ink-muted shrink-0">
                      {formatINRCompact(slice.amountPaise)} ({slice.percent}%)
                    </span>
                  </li>
                ))}
              </ul>
            </div>
          )}
        </div>

        {/* 6-month bar chart */}
        <div className="rounded-lg border border-line bg-surface p-5">
          <h2 className="text-sm font-semibold mb-4">Income vs expense (6 months)</h2>
          {trendQuery.isLoading ? (
            <Skeleton className="h-64" />
          ) : (
            <div className="h-56">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={trendData} margin={{ top: 8, right: 8, left: 0, bottom: 0 }}>
                  <CartesianGrid stroke="var(--chart-grid)" vertical={false} />
                  <XAxis
                    dataKey="label"
                    tick={{ fill: 'var(--text-muted)', fontSize: 11 }}
                    axisLine={false}
                    tickLine={false}
                  />
                  <YAxis
                    tick={{ fill: 'var(--text-muted)', fontSize: 11 }}
                    axisLine={false}
                    tickLine={false}
                    width={52}
                    tickFormatter={(v: number) => (v >= 1000 ? `₹${Math.round(v / 1000)}k` : `₹${v}`)}
                  />
                  <Tooltip
                    formatter={(val: number) => formatINR(val * 100)}
                    contentStyle={{
                      backgroundColor: 'var(--surface)',
                      borderColor: 'var(--border)',
                      borderRadius: '8px',
                      color: 'var(--text)',
                      fontSize: '12px',
                    }}
                  />
                  <Bar dataKey="Income" fill="var(--income)" radius={[4, 4, 0, 0]} />
                  <Bar dataKey="Expense" fill="var(--chart-bar-expense)" radius={[4, 4, 0, 0]} />
                </BarChart>
              </ResponsiveContainer>
            </div>
          )}
        </div>
      </section>

      {/* Recent transactions */}
      <section className="rounded-lg border border-line bg-surface p-5">
        <div className="flex items-center justify-between mb-4">
          <h2 className="text-sm font-semibold">Recent transactions</h2>
          <Link to="/transactions" className="text-xs font-medium text-income hover:underline">
            View all
          </Link>
        </div>

        {recentQuery.isLoading ? (
          <div className="space-y-3">
            <Skeleton className="h-10" />
            <Skeleton className="h-10" />
            <Skeleton className="h-10" />
          </div>
        ) : (recentQuery.data?.items.length ?? 0) === 0 ? (
          <p className="text-sm text-ink-muted py-4">
            No transactions this month.{' '}
            <Link to="/transactions" className="text-income font-medium hover:underline">
              Add your first one.
            </Link>
          </p>
        ) : (
          <div className="divide-y divide-line">
            {recentQuery.data?.items.map((tx) => (
              <div key={tx.id} className="py-3 flex items-center justify-between gap-4 text-sm">
                <div className="min-w-0">
                  <p className="font-medium text-ink truncate">
                    {tx.note || tx.categoryName}
                  </p>
                  <p className="text-xs text-ink-muted">
                    {tx.categoryName} · {formatDateShort(tx.occurredOn)}
                  </p>
                </div>
                <span
                  className={`tabular-nums font-medium shrink-0 ${
                    tx.type === 'income' ? 'text-income' : 'text-expense'
                  }`}
                >
                  {tx.type === 'income' ? '+' : '-'}
                  {formatINR(tx.amountPaise)}
                </span>
              </div>
            ))}
          </div>
        )}
      </section>
    </div>
  );
}
