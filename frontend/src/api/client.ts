const base = import.meta.env.VITE_API_URL ?? "http://localhost:8080";

export class ApiValidationError extends Error {
  fields: Record<string, string>;

  constructor(message: string, fields: Record<string, string>) {
    super(message);
    this.name = "ApiValidationError";
    this.fields = fields;
  }
}

export async function apiFetch<T>(
  path: string,
  init?: RequestInit,
): Promise<T> {
  const res = await fetch(`${base}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers,
    },
  });
  if (!res.ok) {
    const text = await res.text();
    try {
      const body = JSON.parse(text) as {
        error?: string;
        fields?: Record<string, string>;
      };
      if (body.error === "validation failed" && body.fields) {
        throw new ApiValidationError(body.error, body.fields);
      }
      if (body.error) {
        throw new Error(body.error);
      }
    } catch (err) {
      if (err instanceof ApiValidationError) {
        throw err;
      }
    }
    throw new Error(text || res.statusText);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

export const apiBase = base;
