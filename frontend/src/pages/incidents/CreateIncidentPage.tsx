import { Button, Form, Input, Select } from "antd";
import { useNavigate } from "react-router-dom";
import type { components } from "../../api/schema";
import { useCreateIncident, useUsers } from "../../api/hooks";

type Severity = components["schemas"]["Severity"];
type IncidentStatus = components["schemas"]["IncidentStatus"];

const severities: Severity[] = ["critical", "high", "medium", "low"];
const statuses: IncidentStatus[] = ["open", "in-progress", "resolved", "cancelled"];

export function CreateIncidentPage() {
  const navigate = useNavigate();
  const create = useCreateIncident();
  const { data: users } = useUsers();
  const [form] = Form.useForm();

  return (
    <div className="max-w-xl space-y-4">
      <h1 className="text-xl font-semibold">New incident</h1>
      <Form
        form={form}
        layout="vertical"
        initialValues={{ severity: "medium", status: "open" }}
        onFinish={(values) =>
          create.mutate(values, {
            onSuccess: (inc) => navigate(`/incidents/${inc.id}`),
          })
        }
      >
        <Form.Item name="title" label="Title" rules={[{ required: true, max: 255 }]}>
          <Input />
        </Form.Item>
        <Form.Item name="description" label="Description" rules={[{ required: true }]}>
          <Input.TextArea rows={4} />
        </Form.Item>
        <Form.Item name="severity" label="Severity" rules={[{ required: true }]}>
          <Select options={severities.map((s) => ({ value: s, label: s }))} />
        </Form.Item>
        <Form.Item name="status" label="Status" rules={[{ required: true }]}>
          <Select options={statuses.map((s) => ({ value: s, label: s }))} />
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
        <Button type="primary" htmlType="submit" loading={create.isPending}>
          Create
        </Button>
      </Form>
    </div>
  );
}
