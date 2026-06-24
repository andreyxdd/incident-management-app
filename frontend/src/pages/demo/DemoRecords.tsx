import { Button, Form, Input, List, Spin } from "antd";
import { useCreateRecord, useRecords } from "../../api/hooks";

export function DemoRecords() {
  const { data, isLoading } = useRecords();
  const create = useCreateRecord();
  const [form] = Form.useForm();

  return (
    <div className="space-y-4">
      <Form
        form={form}
        layout="inline"
        onFinish={(v) =>
          create.mutate(
            { payload: { note: v.note } },
            { onSuccess: () => form.resetFields() },
          )
        }
      >
        <Form.Item name="note" rules={[{ required: true }]}>
          <Input placeholder="Record note" />
        </Form.Item>
        <Button type="primary" htmlType="submit" loading={create.isPending}>
          Add
        </Button>
      </Form>
      {isLoading ? (
        <Spin />
      ) : (
        <List
          bordered
          dataSource={data ?? []}
          renderItem={(rec) => (
            <List.Item>
              {rec.id} — {JSON.stringify(rec.payload)}
            </List.Item>
          )}
        />
      )}
    </div>
  );
}
