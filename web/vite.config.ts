import react from '@vitejs/plugin-react';
import { defineConfig } from 'vitest/config';

export default defineConfig({
  plugins: [react()],
  server: {
    host: '127.0.0.1',
    port: 5173,
    strictPort: true,
    // The Go server started by "podtalk ui --dev".
    proxy: { '/api': 'http://127.0.0.1:4100' },
  },
  test: { environment: 'jsdom' },
});
