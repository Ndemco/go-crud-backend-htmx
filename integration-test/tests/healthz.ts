import { test } from "playwright/test";
import { expect } from "@playwright/test";

test.describe("/healthz", function() {
    test("healthcheck", async ({ request }) => {
        const response = await request.get("/healthz");

        expect.soft(response.status()).toEqual(200);
        expect(await response.json()).toEqual({ status: "ok" });
    });
});
