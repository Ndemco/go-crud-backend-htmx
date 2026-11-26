import { expect } from "@playwright/test";

const ISO8601_REGEX = /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?(Z|[+-]\d{2}:\d{2})$/;
const UUID_REGEX = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export function expectISO8601() {
    return expect.stringMatching(ISO8601_REGEX);
}

export function expectUUID() {
    return expect.stringMatching(UUID_REGEX);
}

// Generates a UUID to use in test data (e.g. embedded in an email or name)
// so that parallel test runs never collide on a unique field.
export function uniqueSuffix(): string {
    return crypto.randomUUID();
}
