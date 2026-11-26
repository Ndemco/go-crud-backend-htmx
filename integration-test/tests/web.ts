import { test } from "playwright/test";
import { expect } from "@playwright/test";

test.describe("server-rendered pages", function() {
    test("/ serves the signup page", async ({ request }) => {
        const response = await request.get("/");

        expect.soft(response.status()).toEqual(200);
        expect(response.headers()["content-type"]).toContain("text/html");
        expect(await response.text()).toContain(`hx-post="/v1/signup"`);
    });

    test("/home redirects a browser with no session to /", async ({ request }) => {
        const response = await request.get("/home", { maxRedirects: 0 });

        expect.soft(response.status()).toEqual(302);
        expect(response.headers()["location"]).toEqual("/");
    });

    // htmx would follow a 302 and swap the target page's body into the
    // current one, so the guard answers it with HX-Redirect instead.
    test("/home answers an htmx request with no session via HX-Redirect", async ({ request }) => {
        const response = await request.get("/home", {
            headers: { "HX-Request": "true" },
            maxRedirects: 0,
        });

        expect.soft(response.status()).toEqual(204);
        expect(response.headers()["hx-redirect"]).toEqual("/");
    });
});
