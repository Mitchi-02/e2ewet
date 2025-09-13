import { defineConfig } from "vite";
import { resolve } from "path";
import { readdirSync, copyFileSync, mkdirSync, existsSync } from "fs";

// Function to copy icons and other static assets
function copyStaticAssets() {
    return {
        name: "copy-static-assets",
        closeBundle() {
            // Create the necessary directories
            const directories = ["dist/icons", "dist/styles"];

            directories.forEach((dir) => {
                if (!existsSync(dir)) {
                    mkdirSync(dir, { recursive: true });
                }
            });

            // Copy icon files
            const iconFiles = readdirSync("src/icons");
            iconFiles.forEach((file) => {
                copyFileSync(`src/icons/${file}`, `dist/icons/${file}`);
            });

            // Copy manifest.json
            copyFileSync("src/manifest.json", "dist/manifest.json");

            // Copy popup.html
            copyFileSync("src/popup.html", "dist/popup.html");

            const cssFiles = readdirSync("src/styles");

            cssFiles.forEach((file) => {
                copyFileSync(`src/styles/${file}`, `dist/styles/${file}`);
            });
        },
    };
}

export default defineConfig({
    build: {
        outDir: "dist",
        emptyOutDir: true,
        rollupOptions: {
            input: {
                background: resolve(__dirname, "src/scripts/background.ts"),
                popup: resolve(__dirname, "src/scripts/popup.ts"),
            },
            output: {
                entryFileNames: "scripts/[name].js",
                chunkFileNames: "scripts/chunks/[name]-[hash].js",
            },
        },
    },
    plugins: [copyStaticAssets()],
});
