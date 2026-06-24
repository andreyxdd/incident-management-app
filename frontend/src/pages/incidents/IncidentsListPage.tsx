import { Button, Table, Tag } from "antd";
import type { ColumnsType } from "antd/es/table";
import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";
import type { components } from "../../api/schema";
import { useIncidents } from "../../api/hooks";

type Incident = components["schemas"]["Incident"];

const severityColor: Record<string, string> = {
  critical: "red",
  high: "orange",
  medium: "gold",
  low: "blue",
};

const statusColor: Record<string, string> = {
  open: "processing",
  "in-progress": "warning",
  resolved: "success",
  cancelled: "default",
};

export function IncidentsListPage() {
  const [page, setPage] = useState(1);
  const limit = 10;
  const offset = (page - 1) * limit;
  const { data, isLoading, isFetching } = useIncidents(offset, limit);
  const navigate = useNavigate();

  const columns: ColumnsType<Incident> = [
    { title: "Title", dataIndex: "title", ellipsis: true },
    {
      title: "Severity",
      dataIndex: "severity",
      render: (s: string) => <Tag color={severityColor[s]}>{s}</Tag>,
    },
    {
      title: "Status",
      dataIndex: "status",
      render: (s: string) => <Tag color={statusColor[s]}>{s}</Tag>,
    },
    {
      title: "Created",
      dataIndex: "created_at",
      render: (d: string) => new Date(d).toLocaleString(),
    },
  ];

  return (
    <div className="space-y-4">
      <div className="flex justify-between items-center">
        <h1 className="text-xl font-semibold m-0">Incidents</h1>
        <Link to="/incidents/new">
          <Button type="primary">Create incident</Button>
        </Link>
      </div>
      <Table
        rowKey="id"
        loading={isLoading || isFetching}
        columns={columns}
        dataSource={data?.items ?? []}
        pagination={{
          current: page,
          pageSize: limit,
          total: data?.total ?? 0,
          onChange: setPage,
          disabled: isFetching,
        }}
        onRow={(row) => ({
          onClick: () => navigate(`/incidents/${row.id}`),
          className: "cursor-pointer",
        })}
      />
    </div>
  );
}
