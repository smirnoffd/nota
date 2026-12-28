export default {
  content: ['./index.html', './src/**/*.{js,ts,jsx,tsx}'],
  theme: {
    extend: {
      colors: {
        ink: '#242424',
        muted: '#737373',
        line: '#e8e8e8',
        canvas: '#fafafa',
      },
      boxShadow: {
        modal: '0 20px 60px rgba(0, 0, 0, 0.16)',
      },
    },
  },
  plugins: [],
}
