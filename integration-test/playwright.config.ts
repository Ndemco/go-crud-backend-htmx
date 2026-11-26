import { defineConfig } from '@playwright/test';

export default defineConfig({
    testDir: './tests',
    testMatch: /.*\.ts/,
    use: {
        // All requests we send go to the api container over the shared compose network.
        baseURL: 'http://api:8080',
        extraHTTPHeaders: {
            "Content-Type": "application/json",
        }
    },
    // No globalSetup/teardown here on purpose: tests are written to be fully
    // parallel-safe (see integration-test/README or CLAUDE.md), so there is
    // no shared database state to reset between runs.
    fullyParallel: true,
    reporter: [
        ['list'],
    ],
    // auth.ts must finish before anything else runs: other test files log
    // in as accounts auth.ts's flow test creates, so "rest" depends on "auth"
    // to guarantee ordering across projects.
    projects: [
        {
            name: 'auth',
            testMatch: 'auth.ts',
        },
        {
            name: 'rest',
            testMatch: /.*\.ts/,
            testIgnore: 'auth.ts',
            dependencies: ['auth'],
        },
    ],
});
