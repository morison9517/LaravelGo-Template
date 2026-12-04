import inertia from '@inertiajs/vite';
import tailwindcss from '@tailwindcss/vite';
import { wgslVitePlugin } from '@vgpu/wgsl/loader-vite';
import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

// ★Docker コンテナの中で動かすとき(compose.yml の vite)だけ、設定を3つ切り替える。
//   host: 外(自分のPC)から繋げるよう全ての窓口で待ち受ける
//   hmr.host: ブラウザには「localhost から取りに来て」と伝える
//   usePolling: Windowsのフォルダはファイル変更の通知がコンテナに届かないので、ポーリングにする
const inDocker = process.env.VITE_IN_DOCKER === 'true';
const port = Number(process.env.VITE_PORT ?? 5173);

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: [
            '**/*.md',
            '**/*.yml',
            '**/*.yaml',
            '**/*.toml',
            'resources/views/**',
            '.vscode/**',
            'docker/**',
        ],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/js/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        react(),
        tailwindcss(),
        wgslVitePlugin(),
    ]),
    server: {
        host: inDocker ? '0.0.0.0' : 'localhost',
        port,
        strictPort: true,
        hmr: inDocker ? { host: 'localhost', port } : undefined,
        watch: { ignored: ['**/storage/**'], usePolling: inDocker, interval: 300 },
    },
});
