import { Layout, Menu, Button, theme } from "antd";
import {
  DashboardOutlined,
  DatabaseOutlined,
  FileTextOutlined,
  ThunderboltOutlined,
  AlertOutlined,
  MenuFoldOutlined,
  MenuUnfoldOutlined,
} from "@ant-design/icons";
import { Link, Outlet, useLocation } from "react-router-dom";
import { useUIStore } from "../store/ui";

const { Header, Sider, Content } = Layout;

const items = [
  { key: "/", icon: <DashboardOutlined />, label: <Link to="/">Dashboard</Link> },
  { key: "/items", icon: <DatabaseOutlined />, label: <Link to="/items">Items</Link> },
  { key: "/records", icon: <FileTextOutlined />, label: <Link to="/records">Records</Link> },
  { key: "/live", icon: <ThunderboltOutlined />, label: <Link to="/live">Live</Link> },
  { key: "/incidents", icon: <AlertOutlined />, label: <Link to="/incidents">Incidents</Link> },
];

export function AppShell() {
  const collapsed = useUIStore((s) => s.sidebarCollapsed);
  const toggle = useUIStore((s) => s.toggleSidebar);
  const location = useLocation();
  const { token } = theme.useToken();

  return (
    <Layout className="min-h-screen">
      <Sider collapsible collapsed={collapsed} trigger={null} theme="light">
        <div className="p-4 font-semibold text-center">Live Coding</div>
        <Menu
          mode="inline"
          selectedKeys={[location.pathname.startsWith("/incidents") ? "/incidents" : location.pathname]}
          items={items}
        />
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
          <span className="ml-2 text-lg">Fullstack Template</span>
        </Header>
        <Content className="m-4 p-4" style={{ background: token.colorBgContainer }}>
          <Outlet />
        </Content>
      </Layout>
    </Layout>
  );
}
