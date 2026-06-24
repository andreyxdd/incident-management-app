import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { components } from "./schema";
import { apiFetch } from "./client";

type HealthResponse = components["schemas"]["HealthResponse"];
type User = components["schemas"]["User"];
type Incident = components["schemas"]["Incident"];
type IncidentListResponse = components["schemas"]["IncidentListResponse"];
type CreateIncidentRequest = components["schemas"]["CreateIncidentRequest"];
type PatchIncidentRequest = components["schemas"]["PatchIncidentRequest"];

export function useHealth() {
  return useQuery({
    queryKey: ["health"],
    queryFn: () => apiFetch<HealthResponse>("/health"),
  });
}

export function useUsers() {
  return useQuery({
    queryKey: ["users"],
    queryFn: () => apiFetch<User[]>("/api/v1/users"),
  });
}

export function useIncidents(offset: number, limit: number) {
  return useQuery({
    queryKey: ["incidents", offset, limit],
    queryFn: () =>
      apiFetch<IncidentListResponse>(
        `/api/v1/incidents?offset=${offset}&limit=${limit}`,
      ),
  });
}

export function useIncident(id: string | undefined) {
  return useQuery({
    queryKey: ["incidents", id],
    queryFn: () => apiFetch<Incident>(`/api/v1/incidents/${id}`),
    enabled: !!id,
  });
}

export function useCreateIncident() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateIncidentRequest) =>
      apiFetch<Incident>("/api/v1/incidents", {
        method: "POST",
        body: JSON.stringify(body),
      }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["incidents"] }),
  });
}

export function usePatchIncident(id: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: PatchIncidentRequest) =>
      apiFetch<Incident>(`/api/v1/incidents/${id}`, {
        method: "PATCH",
        body: JSON.stringify(body),
      }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["incidents"] });
      qc.invalidateQueries({ queryKey: ["incidents", id] });
    },
  });
}
