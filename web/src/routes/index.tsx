import { createFileRoute } from "@tanstack/react-router";
import { useEffect, useState } from "react";

const apiUrl = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

type HealthDocument = {
  data: {
    attributes: {
      status: string;
    };
  };
};

export const Route = createFileRoute("/")({ component: Home });

function Home() {
  const [status, setStatus] = useState("checking…");

  useEffect(() => {
    fetch(`${apiUrl}/api/health`)
      .then((res) => res.json())
      .then((body: HealthDocument) => setStatus(body.data.attributes.status))
      .catch(() => setStatus("unreachable"));
  }, []);

  return (
    <main>
      <h1>Sports</h1>
      <p>
        API at <code>{apiUrl}</code>: {status}
      </p>
    </main>
  );
}
