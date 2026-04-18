import React, { useState, useEffect } from 'react';
import { Layout, Menu, Card, Row, Col, Statistic, message } from 'antd';
import {
  HomeOutlined,
  FileTextOutlined,
  ToolOutlined,
  MessageOutlined,
  UserOutlined,
  CarOutlined,
  NotificationOutlined,
  LogoutOutlined,
  DollarOutlined,
  TeamOutlined
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { getCurrentUser, clearAuth, getProfile, User } from '../services/auth';

const { Header, Sider, Content } = Layout;

const Dashboard: React.FC = () => {
  const navigate = useNavigate();
  const [user, setUser] = useState<User | null>(null);
  const [collapsed, setCollapsed] = useState(false);

  useEffect(() => {
    const currentUser = getCurrentUser();
    if (!currentUser) {
      navigate('/login');
      return;
    }
    setUser(currentUser);
    loadProfile();
  }, [navigate]);

  const loadProfile = async () => {
    try {
      const profile = await getProfile();
      setUser(profile);
    } catch (error) {
      console.error('加载用户信息失败:', error);
    }
  };

  const handleLogout = () => {
    clearAuth();
    message.success('已退出登录');
    navigate('/login');
  };

  const menuItems = [
    {
      key: '1',
      icon: <HomeOutlined />,
      label: '首页',
    },
    {
      key: '2',
      icon: <TeamOutlined />,
      label: '业主信息',
    },
    {
      key: '3',
      icon: <DollarOutlined />,
      label: '物业费',
    },
    {
      key: '4',
      icon: <ToolOutlined />,
      label: '报修管理',
    },
    {
      key: '5',
      icon: <MessageOutlined />,
      label: '投诉建议',
    },
    {
      key: '6',
      icon: <UserOutlined />,
      label: '访客登记',
    },
    {
      key: '7',
      icon: <CarOutlined />,
      label: '车位管理',
    },
    {
      key: '8',
      icon: <NotificationOutlined />,
      label: '公告通知',
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
      onClick: handleLogout,
    },
  ];

  const stats = [
    { title: '总户数', value: '520', icon: <HomeOutlined />, color: '#1890ff' },
    { title: '待处理报修', value: '12', icon: <ToolOutlined />, color: '#faad14' },
    { title: '待处理投诉', value: '5', icon: <MessageOutlined />, color: '#ff4d4f' },
    { title: '本月物业费', value: '¥85,600', icon: <DollarOutlined />, color: '#52c41a' },
  ];

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed}>
        <div style={{ 
          height: 64, 
          margin: 16, 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'center',
          color: 'white',
          fontSize: collapsed ? 14 : 18,
          fontWeight: 'bold'
        }}>
          {collapsed ? '🏘️' : '🏘️ CommunityNexus'}
        </div>
        <Menu
          theme="dark"
          mode="inline"
          defaultSelectedKeys={['1']}
          items={menuItems}
        />
      </Sider>
      <Layout>
        <Header style={{ padding: 0, background: '#fff', display: 'flex', justifyContent: 'space-between', alignItems: 'center', paddingRight: 24 }}>
          <span style={{ marginLeft: 24, fontSize: 18, fontWeight: 500 }}>首页</span>
          <span style={{ color: '#666' }}>
            欢迎, {user?.name} ({user?.roles?.join(', ')})
          </span>
        </Header>
        <Content style={{ margin: '24px 16px', padding: 24, background: '#f5f5f5', minHeight: 280 }}>
          <Row gutter={[16, 16]}>
            {stats.map((stat, index) => (
              <Col span={6} key={index}>
                <Card>
                  <Statistic
                    title={stat.title}
                    value={stat.value}
                    valueStyle={{ color: stat.color }}
                    prefix={stat.icon}
                  />
                </Card>
              </Col>
            ))}
          </Row>

          <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
            <Col span={12}>
              <Card title="最近公告">
                <ul style={{ listStyle: 'none', padding: 0 }}>
                  <li style={{ padding: '12px 0', borderBottom: '1px solid #f0f0f0' }}>
                    <div style={{ fontWeight: 500 }}>关于小区春节期间停车安排的通知</div>
                    <div style={{ color: '#666', fontSize: 12 }}>2026-01-15</div>
                  </li>
                  <li style={{ padding: '12px 0', borderBottom: '1px solid #f0f0f0' }}>
                    <div style={{ fontWeight: 500 }}>电梯年度维护计划公告</div>
                    <div style={{ color: '#666', fontSize: 12 }}>2026-01-10</div>
                  </li>
                  <li style={{ padding: '12px 0' }}>
                    <div style={{ fontWeight: 500 }}>物业费缴费提醒</div>
                    <div style={{ color: '#666', fontSize: 12 }}>2026-01-05</div>
                  </li>
                </ul>
              </Card>
            </Col>
            <Col span={12}>
              <Card title="待处理事项">
                <ul style={{ listStyle: 'none', padding: 0 }}>
                  <li style={{ padding: '12px 0', borderBottom: '1px solid #f0f0f0' }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <span style={{ fontWeight: 500 }}>[报修] 3栋1205室水管漏水</span>
                      <span style={{ color: '#faad14' }}>处理中</span>
                    </div>
                    <div style={{ color: '#666', fontSize: 12 }}>2026-01-17 10:30</div>
                  </li>
                  <li style={{ padding: '12px 0', borderBottom: '1px solid #f0f0f0' }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <span style={{ fontWeight: 500 }}>[投诉] 夜间施工噪音扰民</span>
                      <span style={{ color: '#ff4d4f' }}>待处理</span>
                    </div>
                    <div style={{ color: '#666', fontSize: 12 }}>2026-01-17 09:15</div>
                  </li>
                  <li style={{ padding: '12px 0' }}>
                    <div style={{ display: 'flex', justifyContent: 'space-between' }}>
                      <span style={{ fontWeight: 500 }}>[访客] 2栋803室访客申请</span>
                      <span style={{ color: '#1890ff' }}>待审批</span>
                    </div>
                    <div style={{ color: '#666', fontSize: 12 }}>2026-01-17 08:45</div>
                  </li>
                </ul>
              </Card>
            </Col>
          </Row>
        </Content>
      </Layout>
    </Layout>
  );
};

export default Dashboard;
