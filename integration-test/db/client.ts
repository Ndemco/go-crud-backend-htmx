import { Client, QueryResult } from "pg";

// Direct DB access is for assertions only (e.g. verifying a side effect that
// isn't exposed via the API). Resources used by tests must still be created
// through real API endpoints, never inserted directly here.
const clientConfig = {
    host: process.env.DB_HOST,
    port: 5432,
    user: process.env.DB_USER,
    password: process.env.DB_PASSWORD,
    database: process.env.DB_NAME,
};

export async function dbQuery(query: string, params: unknown[] = []): Promise<QueryResult> {
    const client = new Client(clientConfig);
    await client.connect();
    try {
        return await client.query(query, params);
    } finally {
        await client.end();
    }
}
