
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'


export default defineConfig({
  plugins: [vue()],
  build: {
    outDir: '../build/frontend',
    emptyOutDir: true,
    // rollupOptions: {
    //   external: "cropperjs/dist/cropper.css"
    // }
  },
  server: {
    port: 5173
  }
})
