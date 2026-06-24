import { Card, Spin, Tag } from "antd";
import { useHealth } from "../../api/hooks";

export function Dashboard() {
  const { data, isLoading, isError } = useHealth();

  if (isLoading) return <Spin />;
  if (isError) return <Tag color="error">API unreachable</Tag>;

  return (
    <Card title="Platform Health">
      <p>Status: <Tag color="success">{data?.status}</Tag></p>
      <p className="text-gray-500 text-sm">Demo layer pages exercise Postgres, Mongo, WS, SSE, and async jobs.</p>
    </Card>
  );
}
