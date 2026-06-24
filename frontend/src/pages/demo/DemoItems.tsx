import { Button, Form, Input, List, Spin } from "antd";
import { useCreateItem, useItems } from "../../api/hooks";

export function DemoItems() {
  const { data, isLoading } = useItems();
  const create = useCreateItem();
  const [form] = Form.useForm();

  return (
    <div className="space-y-4">
      <Form
        form={form}
        layout="inline"
        onFinish={(v) => create.mutate(v, { onSuccess: () => form.resetFields() })}
      >
        <Form.Item name="name" rules={[{ required: true }]}>
          <Input placeholder="Item name" />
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
          renderItem={(item) => (
            <List.Item>
              #{item.id} — {item.name}
            </List.Item>
          )}
        />
      )}
    </div>
  );
}
