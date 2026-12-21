/// <reference types="vitest/config" />
import { readFileSync } from "node:fs";
import { fileURLToPath, URL } from "node:url";
import react from "@vitejs/plugin-react";
import { defineConfig, type Connect, type Plugin } from "vite";

const outDir = fileURLToPath(new URL("./dist", import.meta.url));
const mockOutDir = fileURLToPath(new URL("./dist-mock", import.meta.url));
// Second entry: the Scalar API Reference page served by the backend at /api/v1/docs.
// Third: the public share page served by the backend at /s/<token>.
const pages = {
  main: fileURLToPath(new URL("./index.html", import.meta.url)),
  "api-docs": fileURLToPath(new URL("./api-docs.html", import.meta.url)),
  share: fileURLToPath(new URL("./share.html", import.meta.url)),
};
const workerSrc = fileURLToPath(new URL("./node_modules/msw/lib/mockServiceWorker.js", import.meta.url));

// web/dist is embedded by the Go binary (web/embed.go). Vite empties outDir on
// build, so re-create the tracked placeholder that keeps go:embed compiling.
function keepGitkeep(): Plugin {
  return {
    name: "rdpanel-keep-gitkeep",
    apply: "build",
    generateBundle() {
      this.emitFile({ type: "asset", fileName: ".gitkeep", source: "" });
    },
  };
}

// Check emitted static imports, including dependencies pulled in by shared
// chunks. Dynamic imports are intentionally excluded from the initial load.
function checkEntryBundles(): Plugin {
  return {
    name: "rdpanel-check-entry-bundles",
    apply: "build",
    generateBundle(_, bundle) {
      for (const entry of Object.values(bundle)) {
        if (entry.type !== "chunk" || !entry.isEntry) continue;
        const files = new Set([entry.fileName]);
        for (const file of files) {
          const chunk = bundle[file];
          if (chunk?.type !== "chunk") continue;
          for (const dep of chunk.imports) files.add(dep);
          for (const id of chunk.moduleIds) {
            if (id.includes("/node_modules/rdweb/") ||
                (entry.name !== "api-docs" && id.includes("/node_modules/@scalar/api-reference/"))) {
              this.error(`${entry.name} loads ${id} on startup via ${file}`);
            }
          }
        }
      }
    },
  };
}

// Dev and preview servers: /s/<token> is the public share page (the backend
// serves it in production); its data (/s/<token>/info) comes from MSW or the
// proxied backend.
function sharePage(): Plugin {
  const rewrite: Connect.NextHandleFunction = (req, _res, next) => {
    if (req.method === "GET" && /^\/s\/[A-Za-z0-9_-]+\/?(\?.*)?$/.test(req.url ?? "")) req.url = "/share.html";
    next();
  };
  return {
    name: "rdpanel-share-page",
    configureServer(server) {
      server.middlewares.use(rewrite);
    },
    configurePreviewServer(server) {
      server.middlewares.use(rewrite);
    },
  };
}

// Mock mode only: serve/emit MSW's service worker (never part of production builds,
// so it is not copied from public/).
function mockServiceWorker(): Plugin {
  return {
    name: "rdpanel-msw-worker",
    configureServer(server) {
      server.middlewares.use("/mockServiceWorker.js", (_req, res) => {
        res.setHeader("Content-Type", "application/javascript");
        res.end(readFileSync(workerSrc));
      });
    },
    generateBundle() {
      this.emitFile({ type: "asset", fileName: "mockServiceWorker.js", source: readFileSync(workerSrc, "utf8") });
    },
  };
}

export default defineConfig(({ mode }) => {
  // `--mode mock` (npm run dev:mock / build:mock) or VITE_MOCK=1 enables the MSW mock API.
  const mock = mode === "mock" || process.env.VITE_MOCK === "1";
  return {
    plugins: [react(), sharePage(), checkEntryBundles(), ...(mock ? [mockServiceWorker()] : [keepGitkeep()])],
    define: mock ? { "import.meta.env.VITE_MOCK": JSON.stringify("1") } : {},
    resolve: {
      alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) },
    },
    build: {
      // Mock builds never land in web/dist (which is embedded into the binary).
      outDir: mock ? mockOutDir : outDir,
      emptyOutDir: true,
      assetsDir: "assets",
      sourcemap: false,
      // The standalone Scalar reference and the on-demand terminal font are large.
      chunkSizeWarningLimit: 1600,
      // Let Rollup split by actual importers. A shared vendor chunk makes even
      // the public share page fetch the web client, editor and docs dependencies.
      rollupOptions: { input: pages },
    },
    server: {
      port: 5173,
      // `npm run dev` proxies the API to a locally running `rdpanel serve`.
      proxy: mock
        ? undefined
        : {
            "/api": "http://127.0.0.1:21114",
            "/healthz": "http://127.0.0.1:21114",
            "^/install([.](ps1|sh)|/windows/.*)$": "http://127.0.0.1:21114",
            "^/s/[^/]+/(info|install[.](ps1|sh)|windows/.*)$": "http://127.0.0.1:21114",
          },
    },
    test: {
      environment: "jsdom",
      globals: true,
      setupFiles: ["./src/test/setup.ts"],
      css: false,
      exclude: ["node_modules", "dist", "dist-mock", "e2e"],
    },
  };
});
