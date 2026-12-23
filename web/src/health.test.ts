import { expect, test } from "bun:test";
import { getHealth } from "./health.ts";

const answer = (status: number) =>
  (async () => new Response(null, { status })) as unknown as typeof fetch;

test("200 means ready", async () => {
  expect(await getHealth(answer(200))).toBe("ready");
});

test("503 means not ready", async () => {
  expect(await getHealth(answer(503))).toBe("not-ready");
});
