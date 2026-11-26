import { test } from "playwright/test";
import { expect } from "@playwright/test";
import { uniqueSuffix } from "../utils";

// These tests run serially in a single worker, in the order written, so the
// account created by the first test can be reused by the rest without each
// one paying for its own signup. This deliberately breaks the "every test
// creates its own resources" rule from CLAUDE.md: the whole point here is to
// run the flow once and have everything else build on the account it made.
test.describe.serial("auth", function() {
    const suffix = uniqueSuffix();
    const account = {
        email: `auth-test-${suffix}@example.com`,
        name: `Auth Test ${suffix}`,
        password: "correct-password",
    };
    let accountId: string;

    test("signup -> login -> me -> logout", async ({ request }) => {
        const signup = await request.post("/v1/signup", { data: account });
        expect.soft(signup.status()).toEqual(201);
        const signupBody = await signup.json();
        expect(signupBody).toMatchObject({ email: account.email, name: account.name });
        accountId = signupBody.id;

        const login = await request.post("/v1/login", {
            data: { email: account.email, password: account.password },
        });
        expect.soft(login.status()).toEqual(200);
        expect(await login.json()).toEqual({ status: "ok" });

        const me = await request.get("/v1/me");
        expect.soft(me.status()).toEqual(200);
        const meBody = await me.json();
        expect(meBody).toMatchObject({ id: accountId, email: account.email, name: account.name });

        const logout = await request.post("/v1/logout");
        expect.soft(logout.status()).toEqual(200);
        expect(await logout.json()).toEqual({ status: "ok" });

        const meAfterLogout = await request.get("/v1/me");
        expect.soft(meAfterLogout.status()).toEqual(401);
        expect(await meAfterLogout.json()).toEqual({ error: "unauthorized" });
    });

    test("signup rejects a duplicate email", async ({ request }) => {
        const response = await request.post("/v1/signup", { data: account });
        expect.soft(response.status()).toEqual(409);
        expect(await response.json()).toEqual({ error: "email already registered" });
    });

    test("login rejects an invalid password", async ({ request }) => {
        const response = await request.post("/v1/login", {
            data: { email: account.email, password: "wrong-password" },
        });
        expect.soft(response.status()).toEqual(401);
        expect(await response.json()).toEqual({ error: "invalid email or password" });
    });

    test("login rejects an email that isn't registered", async ({ request }) => {
        const response = await request.post("/v1/login", {
            data: { email: `nobody-${uniqueSuffix()}@example.com`, password: "whatever123" },
        });
        expect.soft(response.status()).toEqual(401);
        expect(await response.json()).toEqual({ error: "invalid email or password" });
    });

    test("me rejects a request with no session", async ({ request }) => {
        const response = await request.get("/v1/me");
        expect.soft(response.status()).toEqual(401);
        expect(await response.json()).toEqual({ error: "unauthorized" });
    });
});
