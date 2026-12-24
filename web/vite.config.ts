import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [vue()],
  build: {
    // go:embed can only read files inside its own package.
    outDir: "../server/webui/dist",
    emptyOutDir: true,
  },
});
