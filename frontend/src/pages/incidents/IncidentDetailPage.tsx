import { Button, Descriptions, Form, Select, Spin, Tag } from "antd";
import { useEffect } from "react";
import { useNavigate, useParams } from "react-router-dom";
import type { components } from "../../api/schema";
import { useIncident, usePatchIncident, useUsers } from "../../api/hooks";

type PatchStatus = components["schemas"]["PatchIncidentStatus"];

const patchStatuses: PatchStatus[] = ["in-progress", "resolved", "cancelled"];

export function IncidentDetailPage() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const { data: incident, isLoading, isFetching, error } = useIncident(id);
  const { data: users } = useUsers();
  const patch = usePatchIncident(id ?? "");
  const [form] = Form.useForm();

  useEffect(() => {
    if (incident) {
      form.setFieldsValue({
        responsible_user_id: incident.responsible_user_id ?? undefined,
      });
    }
  }, [incident, form]);

  if ((isLoading || isFetching) && !incident) return <Spin />;
  if (error || !incident) {
    return <p>Incident not found.</p>;
  }

  return (
    <div className="max-w-2xl space-y-6">
      <Button type="link" className="p-0" onClick={() => navigate("/incidents")}>
        ← Back to list
      </Button>
      <h1 className="text-xl font-semibold">{incident.title}</h1>
      <Descriptions bordered column={1} size="small">
        <Descriptions.Item label="Description">{incident.description}</Descriptions.Item>
        <Descriptions.Item label="Severity">
          <Tag>{incident.severity}</Tag>
        </Descriptions.Item>
        <Descriptions.Item label="Status">
          <Tag>{incident.status}</Tag>
        </Descriptions.Item>
        <Descriptions.Item label="Created">
          {new Date(incident.created_at).toLocaleString()}
        </Descriptions.Item>
        <Descriptions.Item label="Updated">
          {new Date(incident.updated_at).toLocaleString()}
        </Descriptions.Item>
      </Descriptions>
      <Form
        form={form}
        layout="vertical"
        onFinish={(values) => patch.mutate(values)}
      >
        <Form.Item name="status" label="Update status">
          <Select
            allowClear
            placeholder="Select new status"
            options={patchStatuses.map((s) => ({ value: s, label: s }))}
          />
        </Form.Item>
        <Form.Item name="responsible_user_id" label="Assignee">
          <Select
            allowClear
            placeholder="Unassigned"
            options={(users ?? []).map((u) => ({
              value: u.id,
              label: `${u.name} (${u.email})`,
            }))}
          />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={patch.isPending}>
          Save
        </Button>
      </Form>
    </div>
  );
}
