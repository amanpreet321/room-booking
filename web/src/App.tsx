import { useQuery } from "@tanstack/react-query";
import { getHealth } from "./health.ts";

export function App() {
  const health = useQuery({ queryKey: ["health"], queryFn: () => getHealth(), retry: false });

  return (
    <main className="mx-auto flex min-h-dvh max-w-md flex-col justify-center gap-4 p-6">
      <h1 className="text-3xl font-bold">Room booking</h1>
      <p>Find a room, book it, and leave it free for the next team.</p>
      {health.isPending && (
        <p role="status">
          <span className="loading loading-spinner loading-sm" aria-hidden="true" /> Connecting
        </p>
      )}
      {health.data === "ready" && (
        <p role="status" className="alert alert-success">
          The service is ready.
        </p>
      )}
      {(health.isError || health.data === "not-ready") && (
        <div role="alert" className="alert alert-error">
          <span>The service does not answer.</span>
          <button type="button" className="btn btn-sm" onClick={() => health.refetch()}>
            Try again
          </button>
        </div>
      )}
    </main>
  );
}
