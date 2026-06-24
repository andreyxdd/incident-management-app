import { Layout, Menu, Button, theme } from "antd";
import { AlertOutlined, MenuFoldOutlined, MenuUnfoldOutlined } from "@ant-design/icons";
import { Link, Outlet, useLocation } from "react-router-dom";
import { useUIStore } from "../store/ui";

const { Header, Sider, Content } = Layout;

const navItems = [
  { key: "/", icon: <AlertOutlined />, label: <Link to="/">Incidents</Link> },
];

export function AppShell() {
  const collapsed = useUIStore((s) => s.sidebarCollapsed);
  const toggle = useUIStore((s) => s.toggleSidebar);
  const location = useLocation();
  const { token } = theme.useToken();
  const selectedKey =
    location.pathname === "/" || location.pathname.startsWith("/incidents") ? "/" : location.pathname;

  return (
    <Layout className="min-h-screen">
      <Sider collapsible collapsed={collapsed} trigger={null} theme="light">
        <div className="p-4 font-semibold text-center">Incident Management</div>
        <Menu mode="inline" selectedKeys={[selectedKey]} items={navItems} />
      </Sider>
      <Layout>
        <Header
          className="flex items-center px-4"
          style={{ background: token.colorBgContainer }}
        >
          <Button
            type="text"
            icon={collapsed ? <MenuUnfoldOutlined /> : <MenuFoldOutlined />}
            onClick={toggle}
          />
          <span className="ml-2 text-lg">Incident Management</span>
        </Header>
        <Content className="m-4 p-4" style={{ background: token.colorBgContainer }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}
