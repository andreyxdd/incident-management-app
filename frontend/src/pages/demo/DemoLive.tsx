import { Button, Card, List, Tag } from "antd";
import { useEffect, useRef, useState } from "react";
import { useEnqueueJob } from "../../api/hooks";
import { apiBase } from "../../api/client";

type LogEntry = { source: string; text: string };

export function DemoLive() {
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const enqueue = useEnqueueJob();
  const wsRef = useRef<WebSocket | null>(null);

  const push = (source: string, text: string) =>
    setLogs((prev) => [{ source, text }, ...prev].slice(0, 50));

  useEffect(() => {
    const wsUrl = apiBase.replace(/^http/, "ws") + "/ws";
    const ws = new WebSocket(wsUrl);
    wsRef.current = ws;
    ws.onopen = () => {
      push("ws", "connected");
      ws.send(JSON.stringify({ type: "ping", payload: {}, timestamp: new Date().toISOString() }));
    };
    ws.onmessage = (e) => push("ws", e.data);
    ws.onerror = () => push("ws", "error");
    return () => ws.close();
  }, []);

  useEffect(() => {
    const es = new EventSource(`${apiBase}/sse/stream`);
    es.onmessage = (e) => push("sse", e.data);
    es.addEventListener("tick", (e) => push("sse", `tick: ${(e as MessageEvent).data}`));
    es.addEventListener("job_done", (e) => push("sse", `job_done: ${(e as MessageEvent).data}`));
    es.onerror = () => push("sse", "error");
    return () => es.close();
  }, []);

  return (
    <div className="space-y-4">
      <Card title="Enqueue job">
        <Button
          loading={enqueue.isPending}
          onClick={() => enqueue.mutate({ type: "demo", payload: { ts: Date.now() } })}
        >
          Enqueue demo job
        </Button>
      </Card>
      <Card title="Live feed (WS + SSE)">
        <List
          size="small"
          dataSource={logs}
          renderItem={(l) => (
            <List.Item>
              <Tag>{l.source}</Tag> {l.text}
            </List.Item>
          )}
        />
      </Card>
    </div>
  );
}
