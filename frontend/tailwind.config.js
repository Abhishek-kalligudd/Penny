/** @type {import('tailwindcss').Config} */
export default {
  darkMode: 'class',
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['"DM Sans"', 'sans-serif'],
      },
      borderRadius: {
        DEFAULT: '8px',
        lg: '8px',
      },
      colors: {
        bg: 'var(--bg)',
        surface: 'var(--surface)',
        'surface-muted': 'var(--surface-muted)',
        ink: 'var(--text)',
        'ink-muted': 'var(--text-muted)',
        line: 'var(--border)',
        accent: 'var(--accent)',
        'accent-hover': 'var(--accent-hover)',
        'accent-fg': 'var(--accent-fg)',
        'accent-soft': 'var(--accent-soft)',
        income: 'var(--income)',
        expense: 'var(--expense)',
        warning: 'var(--warning)',
        'warning-bar': 'var(--warning-bar)',
        danger: 'var(--danger)',
        'danger-bar': 'var(--danger-bar)',
      },
    },
  },
  plugins: [],
};
