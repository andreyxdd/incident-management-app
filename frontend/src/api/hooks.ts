import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { components } from "./schema";
import { apiFetch } from "./client";

type Item = components["schemas"]["Item"];
type CreateItemRequest = components["schemas"]["CreateItemRequest"];
type Record = components["schemas"]["Record"];
type CreateRecordRequest = components["schemas"]["CreateRecordRequest"];
type JobRequest = components["schemas"]["JobRequest"];
type JobResponse = components["schemas"]["JobResponse"];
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

export function useItems() {
  return useQuery({
    queryKey: ["items"],
    queryFn: () => apiFetch<Item[]>("/api/v1/items"),
  });
}

export function useCreateItem() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateItemRequest) =>
      apiFetch<Item>("/api/v1/items", { method: "POST", body: JSON.stringify(body) }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["items"] }),
  });
}

export function useRecords() {
  return useQuery({
    queryKey: ["records"],
    queryFn: () => apiFetch<Record[]>("/api/v1/records"),
  });
}

export function useCreateRecord() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateRecordRequest) =>
      apiFetch<Record>("/api/v1/records", { method: "POST", body: JSON.stringify(body) }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ["records"] }),
  });
}

export function useEnqueueJob() {
  return useMutation({
    mutationFn: (body: JobRequest) =>
      apiFetch<JobResponse>("/api/v1/jobs/enqueue", {
        method: "POST",
        body: JSON.stringify(body),
      }),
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
