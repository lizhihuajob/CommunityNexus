import React, { useState, useEffect } from 'react';
import { Layout, Menu, Card, Row, Col, Statistic, message, Table, Button, Modal, Form, Input, Select, Switch, Popconfirm, Tag, Dropdown, Space, Avatar } from 'antd';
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
  TeamOutlined,
  SettingOutlined,
  PlusOutlined,
  EditOutlined,
  DeleteOutlined,
  KeyOutlined,
  DownOutlined
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { getCurrentUser, clearAuth, getProfile, User } from '../services/auth';
import api from '../services/api';

const { Header, Sider, Content } = Layout;
const { Option } = Select;

interface Role {
  id: string;
  name: string;
  description: string;
}

interface UserWithRoles extends User {
  key: string;
}

const Dashboard: React.FC = () => {
  const navigate = useNavigate();
  const [user, setUser] = useState<User | null>(null);
  const [collapsed, setCollapsed] = useState(false);
  const [selectedKey, setSelectedKey] = useState('home');
  const [isSuperAdmin, setIsSuperAdmin] = useState(false);
  const [users, setUsers] = useState<UserWithRoles[]>([]);
  const [roles, setRoles] = useState<Role[]>([]);
  const [loading, setLoading] = useState(false);
  const [modalVisible, setModalVisible] = useState(false);
  const [passwordModalVisible, setPasswordModalVisible] = useState(false);
  const [editingUser, setEditingUser] = useState<UserWithRoles | null>(null);
  const [form] = Form.useForm();
  const [passwordForm] = Form.useForm();

  useEffect(() => {
    const currentUser = getCurrentUser();
    if (!currentUser) {
      navigate('/login');
      return;
    }
    setUser(currentUser);
    loadProfile();
    checkSuperAdmin();
  }, [navigate]);

  const loadProfile = async () => {
    try {
      const profile = await getProfile();
      setUser(profile);
    } catch (error) {
      console.error('加载用户信息失败:', error);
    }
  };

  const checkSuperAdmin = async () => {
    try {
      const response = await api.get('/users/check-super-admin');
      setIsSuperAdmin((response as any).is_super_admin);
    } catch (error) {
      console.error('检查超级管理员失败:', error);
    }
  };

  const loadUsers = async () => {
    try {
      setLoading(true);
      const response = await api.get('/users');
      const usersData = (response as any).data.map((u: User) => ({
        ...u,
        key: u.id
      }));
      setUsers(usersData);
    } catch (error) {
      console.error('加载用户列表失败:', error);
    } finally {
      setLoading(false);
    }
  };

  const loadRoles = async () => {
    try {
      const response = await api.get('/users/roles');
      setRoles((response as any).data);
    } catch (error) {
      console.error('加载角色列表失败:', error);
    }
  };

  const handleMenuClick = ({ key }: { key: string }) => {
    if (key === 'logout') {
      handleLogout();
      return;
    }
    setSelectedKey(key);
    if (key === 'employees') {
      loadUsers();
      loadRoles();
    }
  };

  const handleLogout = () => {
    clearAuth();
    message.success('已退出登录');
    navigate('/login');
  };

  const handleCreateUser = () => {
    setEditingUser(null);
    form.resetFields();
    form.setFieldsValue({ status: 'active', roles: [] });
    setModalVisible(true);
  };

  const handleEditUser = (record: UserWithRoles) => {
    setEditingUser(record);
    form.setFieldsValue({
      username: record.username,
      name: record.name,
      phone: record.phone,
      email: record.email,
      status: record.status,
      roles: record.roles || []
    });
    setModalVisible(true);
  };

  const handleDeleteUser = async (id: string) => {
    try {
      await api.delete(`/users/${id}`);
      message.success('删除成功');
      loadUsers();
    } catch (error: any) {
      message.error(error.response?.data?.message || '删除失败');
    }
  };

  const handleResetPassword = (record: UserWithRoles) => {
    setEditingUser(record);
    passwordForm.resetFields();
    setPasswordModalVisible(true);
  };

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      
      if (editingUser) {
        await api.put(`/users/${editingUser.id}`, values);
        message.success('更新成功');
      } else {
        await api.post('/users', values);
        message.success('创建成功');
      }
      
      setModalVisible(false);
      loadUsers();
    } catch (error: any) {
      message.error(error.response?.data?.message || '操作失败');
    }
  };

  const handlePasswordSubmit = async () => {
    try {
      const values = await passwordForm.validateFields();
      
      if (editingUser) {
        await api.put(`/users/${editingUser.id}/reset-password`, {
          new_password: values.new_password
        });
        message.success('密码重置成功');
      }
      
      setPasswordModalVisible(false);
    } catch (error: any) {
      message.error(error.response?.data?.message || '操作失败');
    }
  };

  const userMenuItems = [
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
  ];

  const menuItems = [
    {
      key: 'home',
      icon: <HomeOutlined />,
      label: '首页',
    },
    ...(isSuperAdmin ? [{
      key: 'employees',
      icon: <TeamOutlined />,
      label: '员工管理',
    }] : []),
    {
      key: 'divider1',
      type: 'divider' as const,
    },
    {
      key: 'owners',
      icon: <UserOutlined />,
      label: '业主信息',
    },
    {
      key: 'fees',
      icon: <DollarOutlined />,
      label: '物业费',
    },
    {
      key: 'repairs',
      icon: <ToolOutlined />,
      label: '报修管理',
    },
    {
      key: 'complaints',
      icon: <MessageOutlined />,
      label: '投诉建议',
    },
    {
      key: 'visitors',
      icon: <UserOutlined />,
      label: '访客登记',
    },
    {
      key: 'parking',
      icon: <CarOutlined />,
      label: '车位管理',
    },
    {
      key: 'notices',
      icon: <NotificationOutlined />,
      label: '公告通知',
    },
    {
      key: 'divider2',
      type: 'divider' as const,
    },
    {
      key: 'settings',
      icon: <SettingOutlined />,
      label: '设置',
    },
    {
      key: 'logout',
      icon: <LogoutOutlined />,
      label: '退出登录',
    },
  ];

  const getRoleTag = (roleName: string) => {
    const colors: Record<string, string> = {
      admin: 'red',
      property: 'blue',
      security: 'green',
      cleaning: 'orange',
      repair: 'purple',
      owner: 'default'
    };
    const labels: Record<string, string> = {
      admin: '管理员',
      property: '物业',
      security: '保安',
      cleaning: '保洁',
      repair: '维修',
      owner: '业主'
    };
    return <Tag color={colors[roleName] || 'default'}>{labels[roleName] || roleName}</Tag>;
  };

  const columns = [
    {
      title: '用户名',
      dataIndex: 'username',
      key: 'username',
    },
    {
      title: '姓名',
      dataIndex: 'name',
      key: 'name',
    },
    {
      title: '手机号',
      dataIndex: 'phone',
      key: 'phone',
    },
    {
      title: '邮箱',
      dataIndex: 'email',
      key: 'email',
    },
    {
      title: '角色',
      dataIndex: 'roles',
      key: 'roles',
      render: (roles: string[]) => (
        <Space>
          {roles?.map(role => getRoleTag(role))}
        </Space>
      ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      key: 'status',
      render: (status: string, record: UserWithRoles) => (
        <Tag color={status === 'active' ? 'green' : 'red'}>
          {status === 'active' ? '启用' : '禁用'}
        </Tag>
      ),
    },
    {
      title: '超级管理员',
      dataIndex: 'is_super_admin',
      key: 'is_super_admin',
      render: (isSuper: boolean) => (
        isSuper ? <Tag color="gold">超级管理员</Tag> : null
      ),
    },
    {
      title: '操作',
      key: 'action',
      render: (_: any, record: UserWithRoles) => (
        <Space size="middle">
          <Button 
            type="link" 
            icon={<EditOutlined />} 
            onClick={() => handleEditUser(record)}
            disabled={record.is_super_admin && !isSuperAdmin}
          >
            编辑
          </Button>
          <Button 
            type="link" 
            icon={<KeyOutlined />} 
            onClick={() => handleResetPassword(record)}
          >
            重置密码
          </Button>
          {!record.is_super_admin && (
            <Popconfirm
              title="确定要删除该用户吗？"
              onConfirm={() => handleDeleteUser(record.id)}
              okText="确定"
              cancelText="取消"
            >
              <Button type="link" danger icon={<DeleteOutlined />}>
                删除
              </Button>
            </Popconfirm>
          )}
        </Space>
      ),
    },
  ];

  const stats = [
    { title: '总户数', value: '520', icon: <HomeOutlined />, color: '#007AFF' },
    { title: '待处理报修', value: '12', icon: <ToolOutlined />, color: '#FF9500' },
    { title: '待处理投诉', value: '5', icon: <MessageOutlined />, color: '#FF3B30' },
    { title: '本月物业费', value: '¥85,600', icon: <DollarOutlined />, color: '#34C759' },
  ];

  const appleStyle = {
    card: {
      borderRadius: 16,
      border: 'none',
      boxShadow: '0 2px 12px rgba(0,0,0,0.04)',
      background: '#ffffff'
    },
    sidebar: {
      background: 'linear-gradient(180deg, #f5f5f7 0%, #ffffff 100%)',
      borderRight: '1px solid #d2d2d7'
    },
    header: {
      background: '#ffffff',
      borderBottom: '1px solid #d2d2d7',
      boxShadow: 'none'
    },
    content: {
      background: '#f5f5f7'
    }
  };

  const renderContent = () => {
    switch (selectedKey) {
      case 'home':
        return (
          <div>
            <Row gutter={[16, 16]}>
              {stats.map((stat, index) => (
                <Col xs={24} sm={12} lg={6} key={index}>
                  <Card style={appleStyle.card}>
                    <Statistic
                      title={<span style={{ color: '#86868b', fontSize: 14 }}>{stat.title}</span>}
                      value={stat.value}
                      valueStyle={{ color: stat.color, fontWeight: 600 }}
                      prefix={<span style={{ marginRight: 8 }}>{stat.icon}</span>}
                    />
                  </Card>
                </Col>
              ))}
            </Row>

            <Row gutter={[16, 16]} style={{ marginTop: 16 }}>
              <Col xs={24} lg={12}>
                <Card 
                  title={<span style={{ fontWeight: 600, color: '#1d1d1f' }}>最近公告</span>} 
                  style={appleStyle.card}
                >
                  <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
                    <li style={{ padding: '16px 0', borderBottom: '1px solid #f5f5f7' }}>
                      <div style={{ fontWeight: 500, color: '#1d1d1f' }}>关于小区春节期间停车安排的通知</div>
                      <div style={{ color: '#86868b', fontSize: 12, marginTop: 4 }}>2026-01-15</div>
                    </li>
                    <li style={{ padding: '16px 0', borderBottom: '1px solid #f5f5f7' }}>
                      <div style={{ fontWeight: 500, color: '#1d1d1f' }}>电梯年度维护计划公告</div>
                      <div style={{ color: '#86868b', fontSize: 12, marginTop: 4 }}>2026-01-10</div>
                    </li>
                    <li style={{ padding: '16px 0' }}>
                      <div style={{ fontWeight: 500, color: '#1d1d1f' }}>物业费缴费提醒</div>
                      <div style={{ color: '#86868b', fontSize: 12, marginTop: 4 }}>2026-01-05</div>
                    </li>
                  </ul>
                </Card>
              </Col>
              <Col xs={24} lg={12}>
                <Card 
                  title={<span style={{ fontWeight: 600, color: '#1d1d1f' }}>待处理事项</span>} 
                  style={appleStyle.card}
                >
                  <ul style={{ listStyle: 'none', padding: 0, margin: 0 }}>
                    <li style={{ padding: '16px 0', borderBottom: '1px solid #f5f5f7' }}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                        <span style={{ fontWeight: 500, color: '#1d1d1f' }}>[报修] 3栋1205室水管漏水</span>
                        <Tag color="#FF9500">处理中</Tag>
                      </div>
                      <div style={{ color: '#86868b', fontSize: 12, marginTop: 4 }}>2026-01-17 10:30</div>
                    </li>
                    <li style={{ padding: '16px 0', borderBottom: '1px solid #f5f5f7' }}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                        <span style={{ fontWeight: 500, color: '#1d1d1f' }}>[投诉] 夜间施工噪音扰民</span>
                        <Tag color="#FF3B30">待处理</Tag>
                      </div>
                      <div style={{ color: '#86868b', fontSize: 12, marginTop: 4 }}>2026-01-17 09:15</div>
                    </li>
                    <li style={{ padding: '16px 0' }}>
                      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                        <span style={{ fontWeight: 500, color: '#1d1d1f' }}>[访客] 2栋803室访客申请</span>
                        <Tag color="#007AFF">待审批</Tag>
                      </div>
                      <div style={{ color: '#86868b', fontSize: 12, marginTop: 4 }}>2026-01-17 08:45</div>
                    </li>
                  </ul>
                </Card>
              </Col>
            </Row>
          </div>
        );
      case 'employees':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>员工管理</h2>
              <Button 
                type="primary" 
                icon={<PlusOutlined />} 
                onClick={handleCreateUser}
                style={{
                  background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                  border: 'none',
                  borderRadius: 8
                }}
              >
                添加员工
              </Button>
            </div>
            <Card style={appleStyle.card}>
              <Table 
                columns={columns} 
                dataSource={users} 
                loading={loading}
                pagination={{
                  showSizeChanger: true,
                  showQuickJumper: true,
                  showTotal: (total) => `共 ${total} 条记录`
                }}
              />
            </Card>
          </div>
        );
      case 'owners':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>业主信息管理</h2>
              <Button 
                type="primary" 
                icon={<PlusOutlined />}
                style={{
                  background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                  border: 'none',
                  borderRadius: 8
                }}
              >
                添加业主
              </Button>
            </div>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>🏠</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>业主信息管理功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于管理小区业主的基本信息、房屋信息、联系方式等</div>
              </div>
            </Card>
          </div>
        );
      case 'fees':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>物业费管理</h2>
              <Button 
                type="primary" 
                icon={<PlusOutlined />}
                style={{
                  background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                  border: 'none',
                  borderRadius: 8
                }}
              >
                生成账单
              </Button>
            </div>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>💰</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>物业费管理功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于生成物业费账单、记录缴费情况、查询欠费信息等</div>
              </div>
            </Card>
          </div>
        );
      case 'repairs':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>报修管理</h2>
            </div>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>🔧</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>报修管理功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于处理业主的报修申请、派单给维修人员、跟踪维修进度等</div>
              </div>
            </Card>
          </div>
        );
      case 'complaints':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>投诉建议管理</h2>
            </div>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>💬</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>投诉建议管理功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于处理业主的投诉和建议，记录处理过程和结果</div>
              </div>
            </Card>
          </div>
        );
      case 'visitors':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>访客登记管理</h2>
              <Button 
                type="primary" 
                icon={<PlusOutlined />}
                style={{
                  background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                  border: 'none',
                  borderRadius: 8
                }}
              >
                登记访客
              </Button>
            </div>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>👥</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>访客登记管理功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于登记访客信息、管理访问权限、记录出入时间等</div>
              </div>
            </Card>
          </div>
        );
      case 'parking':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>车位管理</h2>
              <Button 
                type="primary" 
                icon={<PlusOutlined />}
                style={{
                  background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                  border: 'none',
                  borderRadius: 8
                }}
              >
                添加车位
              </Button>
            </div>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>🚗</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>车位管理功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于管理小区车位信息、车位分配、停车记录等</div>
              </div>
            </Card>
          </div>
        );
      case 'notices':
        return (
          <div>
            <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
              <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' }}>公告通知管理</h2>
              <Button 
                type="primary" 
                icon={<PlusOutlined />}
                style={{
                  background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                  border: 'none',
                  borderRadius: 8
                }}
              >
                发布公告
              </Button>
            </div>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>📢</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>公告通知管理功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于发布和管理小区公告、通知、重要事项提醒等</div>
              </div>
            </Card>
          </div>
        );
      case 'settings':
        return (
          <div>
            <h2 style={{ margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f', marginBottom: 16 }}>系统设置</h2>
            <Card style={appleStyle.card}>
              <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
                <div style={{ fontSize: 48, marginBottom: 16 }}>⚙️</div>
                <div style={{ fontSize: 16, fontWeight: 500 }}>系统设置功能</div>
                <div style={{ fontSize: 14, marginTop: 8 }}>用于管理系统参数、角色权限、个人偏好设置等</div>
              </div>
            </Card>
          </div>
        );
      default:
        return (
          <div style={{ textAlign: 'center', padding: '60px 0', color: '#86868b' }}>
            <div style={{ fontSize: 48, marginBottom: 16 }}>📄</div>
            <div style={{ fontSize: 16, fontWeight: 500 }}>页面不存在</div>
          </div>
        );
    }
  };

  const userDropdownItems = [
    {
      key: '1',
      label: '个人设置',
      icon: <SettingOutlined />,
    },
    {
      key: '2',
      label: '修改密码',
      icon: <KeyOutlined />,
    },
    {
      type: 'divider' as const,
    },
    {
      key: 'logout',
      label: '退出登录',
      icon: <LogoutOutlined />,
      danger: true,
    },
  ];

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider 
        collapsible 
        collapsed={collapsed} 
        onCollapse={setCollapsed}
        style={appleStyle.sidebar}
        theme="light"
        width={260}
        collapsedWidth={80}
      >
        <div style={{ 
          height: 64, 
          margin: '16px 12px', 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: collapsed ? 'center' : 'flex-start',
          padding: '0 12px'
        }}>
          <div style={{ 
            width: 40, 
            height: 40, 
            background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
            borderRadius: 10,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            fontSize: 20,
            marginRight: collapsed ? 0 : 12
          }}>
            🏘️
          </div>
          {!collapsed && (
            <span style={{ 
              fontWeight: 600, 
              fontSize: 18,
              color: '#1d1d1f'
            }}>
              CommunityNexus
            </span>
          )}
        </div>
        <Menu
          mode="inline"
          selectedKeys={[selectedKey]}
          items={menuItems}
          onClick={handleMenuClick}
          style={{ 
            border: 'none',
            background: 'transparent'
          }}
        />
      </Sider>
      <Layout>
        <Header style={{ 
          ...appleStyle.header, 
          padding: 0, 
          display: 'flex', 
          justifyContent: 'space-between', 
          alignItems: 'center', 
          paddingRight: 24,
          height: 64,
          lineHeight: '64px'
        }}>
          <span style={{ 
            marginLeft: 24, 
            fontSize: 18, 
            fontWeight: 600,
            color: '#1d1d1f'
          }}>
            {selectedKey === 'home' ? '首页' : 
             selectedKey === 'employees' ? '员工管理' :
             selectedKey === 'owners' ? '业主信息' :
             selectedKey === 'fees' ? '物业费' :
             selectedKey === 'repairs' ? '报修管理' :
             selectedKey === 'complaints' ? '投诉建议' :
             selectedKey === 'visitors' ? '访客登记' :
             selectedKey === 'parking' ? '车位管理' :
             selectedKey === 'notices' ? '公告通知' :
             selectedKey === 'settings' ? '设置' : '首页'}
          </span>
          <Dropdown 
            menu={{ items: userDropdownItems }}
            placement="bottomRight"
          >
            <Space style={{ cursor: 'pointer', padding: '0 12px', borderRadius: 8 }}>
              <Avatar 
                style={{ 
                  background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                  fontWeight: 600
                }}
              >
                {user?.name?.charAt(0) || 'U'}
              </Avatar>
              <span style={{ color: '#1d1d1f', fontWeight: 500 }}>{user?.name}</span>
              {isSuperAdmin && <Tag color="gold">超级管理员</Tag>}
              <DownOutlined style={{ color: '#86868b', fontSize: 12 }} />
            </Space>
          </Dropdown>
        </Header>
        <Content style={{ 
          ...appleStyle.content, 
          margin: '24px', 
          padding: 0, 
          minHeight: 280 
        }}>
          {renderContent()}
        </Content>
      </Layout>

      <Modal
        title={editingUser ? '编辑员工' : '添加员工'}
        open={modalVisible}
        onOk={handleSubmit}
        onCancel={() => setModalVisible(false)}
        okText="确定"
        cancelText="取消"
        centered
      >
        <Form
          form={form}
          layout="vertical"
          style={{ marginTop: 24 }}
        >
          <Form.Item
            name="username"
            label="用户名"
            rules={[{ required: true, message: '请输入用户名' }]}
          >
            <Input placeholder="请输入用户名" />
          </Form.Item>
          {!editingUser && (
            <Form.Item
              name="password"
              label="密码"
              rules={[{ required: true, message: '请输入密码' }, { min: 6, message: '密码至少6个字符' }]}
            >
              <Input.Password placeholder="请输入密码" />
            </Form.Item>
          )}
          <Form.Item
            name="name"
            label="姓名"
            rules={[{ required: true, message: '请输入姓名' }]}
          >
            <Input placeholder="请输入姓名" />
          </Form.Item>
          <Form.Item
            name="phone"
            label="手机号"
          >
            <Input placeholder="请输入手机号" />
          </Form.Item>
          <Form.Item
            name="email"
            label="邮箱"
          >
            <Input placeholder="请输入邮箱" />
          </Form.Item>
          <Form.Item
            name="roles"
            label="角色"
          >
            <Select
              mode="multiple"
              placeholder="请选择角色"
              style={{ width: '100%' }}
            >
              {roles.filter(r => r.name !== 'owner').map(role => (
                <Option key={role.id} value={role.name}>
                  {role.description}
                </Option>
              ))}
            </Select>
          </Form.Item>
          <Form.Item
            name="status"
            label="状态"
          >
            <Select style={{ width: '100%' }}>
              <Option value="active">启用</Option>
              <Option value="inactive">禁用</Option>
            </Select>
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="重置密码"
        open={passwordModalVisible}
        onOk={handlePasswordSubmit}
        onCancel={() => setPasswordModalVisible(false)}
        okText="确定"
        cancelText="取消"
        centered
      >
        <Form
          form={passwordForm}
          layout="vertical"
          style={{ marginTop: 24 }}
        >
          <Form.Item
            name="new_password"
            label="新密码"
            rules={[
              { required: true, message: '请输入新密码' },
              { min: 6, message: '密码至少6个字符' }
            ]}
          >
            <Input.Password placeholder="请输入新密码" />
          </Form.Item>
          <Form.Item
            name="confirm_password"
            label="确认密码"
            dependencies={['new_password']}
            rules={[
              { required: true, message: '请确认密码' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('new_password') === value) {
                    return Promise.resolve();
                  }
                  return Promise.reject(new Error('两次输入的密码不一致'));
                },
              }),
            ]}
          >
            <Input.Password placeholder="请确认密码" />
          </Form.Item>
        </Form>
      </Modal>
    </Layout>
  );
};

export default Dashboard;
