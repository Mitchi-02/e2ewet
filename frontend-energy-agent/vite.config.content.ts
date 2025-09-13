import { defineConfig } from "vite";
import { resolve } from "path";

export default defineConfig({
    build: {
        outDir: "dist",
        emptyOutDir: false,
        rollupOptions: {
            input: {
                content: resolve(__dirname, "src/scripts/content.ts"),
            },
            output: {
                entryFileNames: "scripts/[name].js",
                format: "iife",
                inlineDynamicImports: true,
            },
        },
    },
});
