export type Health = "ready" | "not-ready";

/** Asks the API if it and the database are ready. */
export async function getHealth(request: typeof fetch = fetch): Promise<Health> {
  const response = await request("/readyz");
  return response.ok ? "ready" : "not-ready";
}
