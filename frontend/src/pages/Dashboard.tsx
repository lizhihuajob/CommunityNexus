import React, { useState, useEffect } from 'react';
import { Layout, Menu, Card, Row, Col, Statistic, message, Table, Button, Modal, Form, Input, Select, Popconfirm, Tag, Dropdown, Space, Avatar, DatePicker, InputNumber } from 'antd';
import {
  HomeOutlined,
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
  DownOutlined,
  CheckOutlined,
  ClockCircleOutlined,
} from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { getCurrentUser, clearAuth, getProfile, User } from '../services/auth';
import api from '../services/api';
import dayjs from 'dayjs';

const { Header, Sider, Content } = Layout;
const { Option } = Select;
const { TextArea } = Input;

interface Role { id: string; name: string; description: string; }
interface UserWithRoles extends User { key: string; }
interface OwnerRecord { id: string; name: string; phone: string; id_card?: string; house_id?: string; move_in_date?: string; status: string; key: string; }
interface FeeRecord { id: string; owner_id: string; house_id: string; fee_year: number; fee_month: number; amount: number; paid_amount: number; status: string; due_date?: string; paid_date?: string; payment_method?: string; remark?: string; key: string; }
interface RepairRecord { id: string; owner_id: string; house_id: string; title: string; description: string; repair_type: string; priority: string; status: string; assignee_id?: string; contact_phone: string; key: string; }
interface ComplaintRecord { id: string; owner_id: string; title: string; content: string; type: string; priority: string; status: string; response?: string; key: string; }
interface VisitorRecord { id: string; owner_id: string; house_id: string; visitor_name: string; visitor_phone: string; visitor_id_card?: string; visit_date: string; purpose: string; visitor_count: number; vehicle_no?: string; status: string; key: string; }
interface ParkingRecord { id: string; space_no: string; area: string; type: string; status: string; owner_id?: string; vehicle_no?: string; monthly_fee: number; remark?: string; key: string; }
interface NoticeRecord { id: string; title: string; content: string; type: string; priority: string; status: string; key: string; }

const btnStyle: React.CSSProperties = { background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)', border: 'none', borderRadius: 8 };
const cardStyle: React.CSSProperties = { borderRadius: 16, border: 'none', boxShadow: '0 2px 12px rgba(0,0,0,0.04)', background: '#ffffff' };
const sidebarStyle: React.CSSProperties = { background: 'linear-gradient(180deg, #f5f5f7 0%, #ffffff 100%)', borderRight: '1px solid #d2d2d7' };
const headerStyle: React.CSSProperties = { background: '#ffffff', borderBottom: '1px solid #d2d2d7', boxShadow: 'none' };
const contentStyle: React.CSSProperties = { background: '#f5f5f7' };
const titleStyle: React.CSSProperties = { margin: 0, fontSize: 20, fontWeight: 600, color: '#1d1d1f' };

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

  const [owners, setOwners] = useState<OwnerRecord[]>([]);
  const [fees, setFees] = useState<FeeRecord[]>([]);
  const [repairs, setRepairs] = useState<RepairRecord[]>([]);
  const [complaints, setComplaints] = useState<ComplaintRecord[]>([]);
  const [visitors, setVisitors] = useState<VisitorRecord[]>([]);
  const [parkingSpaces, setParkingSpaces] = useState<ParkingRecord[]>([]);
  const [notices, setNotices] = useState<NoticeRecord[]>([]);
  const [itemModalVisible, setItemModalVisible] = useState(false);
  const [editingItem, setEditingItem] = useState<any>(null);
  const [itemForm] = Form.useForm();

  useEffect(() => {
    const currentUser = getCurrentUser();
    if (!currentUser) { navigate('/login'); return; }
    setUser(currentUser);
    loadProfile();
    checkSuperAdmin();
  }, [navigate]);

  const loadProfile = async () => { try { setUser(await getProfile()); } catch (e) { console.error(e); } };
  const checkSuperAdmin = async () => { try { const r = await api.get('/users/check-super-admin'); setIsSuperAdmin((r as any).is_super_admin); } catch (e) { console.error(e); } };
  const loadUsers = async () => { try { setLoading(true); const r = await api.get('/users'); setUsers((r as any).data.map((u: User) => ({ ...u, key: u.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };
  const loadRoles = async () => { try { const r = await api.get('/users/roles'); setRoles((r as any).data); } catch (e) { console.error(e); } };
  const loadOwners = async () => { try { setLoading(true); const r = await api.get('/owners'); setOwners((r as any).data.map((o: any) => ({ ...o, key: o.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };
  const loadFees = async () => { try { setLoading(true); const r = await api.get('/property-fees'); setFees((r as any).data.map((f: any) => ({ ...f, key: f.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };
  const loadRepairs = async () => { try { setLoading(true); const r = await api.get('/repairs'); setRepairs((r as any).data.map((r: any) => ({ ...r, key: r.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };
  const loadComplaints = async () => { try { setLoading(true); const r = await api.get('/complaints'); setComplaints((r as any).data.map((c: any) => ({ ...c, key: c.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };
  const loadVisitors = async () => { try { setLoading(true); const r = await api.get('/visitors'); setVisitors((r as any).data.map((v: any) => ({ ...v, key: v.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };
  const loadParking = async () => { try { setLoading(true); const r = await api.get('/parking-spaces'); setParkingSpaces((r as any).data.map((p: any) => ({ ...p, key: p.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };
  const loadNotices = async () => { try { setLoading(true); const r = await api.get('/notices'); setNotices((r as any).data.map((n: any) => ({ ...n, key: n.id }))); } catch (e) { console.error(e); } finally { setLoading(false); } };

  const handleMenuClick = ({ key }: { key: string }) => {
    if (key === 'logout') { clearAuth(); message.success('已退出登录'); navigate('/login'); return; }
    setSelectedKey(key);
    const loaders: Record<string, () => void> = { employees: () => { loadUsers(); loadRoles(); }, owners: loadOwners, fees: loadFees, repairs: loadRepairs, complaints: loadComplaints, visitors: loadVisitors, parking: loadParking, notices: loadNotices };
    if (loaders[key]) loaders[key]();
  };

  const handleCreateUser = () => { setEditingUser(null); form.resetFields(); form.setFieldsValue({ status: 'active', roles: [] }); setModalVisible(true); };
  const handleEditUser = (record: UserWithRoles) => { setEditingUser(record); form.setFieldsValue({ username: record.username, name: record.name, phone: record.phone, email: record.email, status: record.status, roles: record.roles || [] }); setModalVisible(true); };
  const handleDeleteUser = async (id: string) => { try { await api.delete(`/users/${id}`); message.success('删除成功'); loadUsers(); } catch (e: any) { message.error(e.response?.data?.message || '删除失败'); } };
  const handleResetPassword = (record: UserWithRoles) => { setEditingUser(record); passwordForm.resetFields(); setPasswordModalVisible(true); };
  const handleSubmit = async () => { try { const v = await form.validateFields(); if (editingUser) { await api.put(`/users/${editingUser.id}`, v); message.success('更新成功'); } else { await api.post('/users', v); message.success('创建成功'); } setModalVisible(false); loadUsers(); } catch (e: any) { message.error(e.response?.data?.message || '操作失败'); } };
  const handlePasswordSubmit = async () => { try { const v = await passwordForm.validateFields(); if (editingUser) { await api.put(`/users/${editingUser.id}/reset-password`, { new_password: v.new_password }); message.success('密码重置成功'); } setPasswordModalVisible(false); } catch (e: any) { message.error(e.response?.data?.message || '操作失败'); } };

  const getRoleTag = (name: string) => { const c: Record<string, string> = { admin: 'red', property: 'blue', security: 'green', cleaning: 'orange', repair: 'purple', owner: 'default' }; const l: Record<string, string> = { admin: '管理员', property: '物业', security: '保安', cleaning: '保洁', repair: '维修', owner: '业主' }; return <Tag color={c[name] || 'default'}>{l[name] || name}</Tag>; };
  const statusTag = (status: string, map?: Record<string, string>) => { const m = map || { active: '启用', inactive: '禁用', pending: '待处理', processing: '处理中', completed: '已完成', resolved: '已解决', unpaid: '未缴费', paid: '已缴费', overdue: '逾期', checked_in: '已签到', checked_out: '已签退', available: '可用', occupied: '已占用', draft: '草稿', published: '已发布' }; const colors: Record<string, string> = { active: 'green', inactive: 'red', pending: 'orange', processing: 'blue', completed: 'green', resolved: 'green', unpaid: 'red', paid: 'green', overdue: 'red', checked_in: 'green', checked_out: 'default', available: 'green', occupied: 'orange', draft: 'default', published: 'blue' }; return <Tag color={colors[status] || 'default'}>{m[status] || status}</Tag>; };

  const openItemModal = (item: any = null) => { setEditingItem(item); itemForm.resetFields(); if (item) { const fields = { ...item }; if (item.move_in_date) fields.move_in_date = dayjs(item.move_in_date); if (item.due_date) fields.due_date = dayjs(item.due_date); if (item.visit_date) fields.visit_date = dayjs(item.visit_date); if (item.publish_date) fields.publish_date = dayjs(item.publish_date); if (item.expire_date) fields.expire_date = dayjs(item.expire_date); itemForm.setFieldsValue(fields); } setItemModalVisible(true); };

  const handleItemSubmit = async (endpoint: string) => { try { const v = await itemForm.validateFields(); const dateFields = ['move_in_date', 'due_date', 'visit_date', 'publish_date', 'expire_date']; dateFields.forEach(f => { if (v[f]) v[f] = v[f].format('YYYY-MM-DD'); }); if (editingItem) { await api.put(`${endpoint}/${editingItem.id}`, v); message.success('更新成功'); } else { await api.post(endpoint, v); message.success('创建成功'); } setItemModalVisible(false); const loaders: Record<string, () => void> = { '/owners': loadOwners, '/property-fees': loadFees, '/repairs': loadRepairs, '/complaints': loadComplaints, '/visitors': loadVisitors, '/parking-spaces': loadParking, '/notices': loadNotices }; if (loaders[endpoint]) loaders[endpoint](); } catch (e: any) { message.error(e.response?.data?.message || '操作失败'); } };

  const handleDeleteItem = async (endpoint: string, id: string, reload: () => void) => { try { await api.delete(`${endpoint}/${id}`); message.success('删除成功'); reload(); } catch (e: any) { message.error(e.response?.data?.message || '删除失败'); } };

  const menuItems = [
    { key: 'home', icon: <HomeOutlined />, label: '首页' },
    ...(isSuperAdmin ? [{ key: 'employees', icon: <TeamOutlined />, label: '员工管理' }] : []),
    { key: 'divider1', type: 'divider' as const },
    { key: 'owners', icon: <UserOutlined />, label: '业主信息' },
    { key: 'fees', icon: <DollarOutlined />, label: '物业费' },
    { key: 'repairs', icon: <ToolOutlined />, label: '报修管理' },
    { key: 'complaints', icon: <MessageOutlined />, label: '投诉建议' },
    { key: 'visitors', icon: <UserOutlined />, label: '访客登记' },
    { key: 'parking', icon: <CarOutlined />, label: '车位管理' },
    { key: 'notices', icon: <NotificationOutlined />, label: '公告通知' },
    { key: 'divider2', type: 'divider' as const },
    { key: 'settings', icon: <SettingOutlined />, label: '设置' },
    { key: 'logout', icon: <LogoutOutlined />, label: '退出登录' },
  ];

  const userColumns = [
    { title: '用户名', dataIndex: 'username', key: 'username' },
    { title: '姓名', dataIndex: 'name', key: 'name' },
    { title: '手机号', dataIndex: 'phone', key: 'phone' },
    { title: '邮箱', dataIndex: 'email', key: 'email' },
    { title: '角色', dataIndex: 'roles', key: 'roles', render: (roles: string[]) => <Space>{roles?.map(r => getRoleTag(r))}</Space> },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s) },
    { title: '超级管理员', dataIndex: 'is_super_admin', key: 'is_super_admin', render: (b: boolean) => b ? <Tag color="gold">超级管理员</Tag> : null },
    { title: '操作', key: 'action', render: (_: any, r: UserWithRoles) => <Space size="middle"><Button type="link" icon={<EditOutlined />} onClick={() => handleEditUser(r)} disabled={r.is_super_admin && !isSuperAdmin}>编辑</Button><Button type="link" icon={<KeyOutlined />} onClick={() => handleResetPassword(r)}>重置密码</Button>{!r.is_super_admin && <Popconfirm title="确定删除?" onConfirm={() => handleDeleteUser(r.id)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm>}</Space> },
  ];

  const ownerColumns = [
    { title: '姓名', dataIndex: 'name', key: 'name' },
    { title: '手机号', dataIndex: 'phone', key: 'phone' },
    { title: '身份证', dataIndex: 'id_card', key: 'id_card' },
    { title: '入住日期', dataIndex: 'move_in_date', key: 'move_in_date', render: (d: string) => d ? dayjs(d).format('YYYY-MM-DD') : '-' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s, { active: '在住', inactive: '搬离' }) },
    { title: '操作', key: 'action', render: (_: any, r: OwnerRecord) => <Space><Button type="link" icon={<EditOutlined />} onClick={() => openItemModal(r)}>编辑</Button><Popconfirm title="确定删除?" onConfirm={() => handleDeleteItem('/owners', r.id, loadOwners)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ];

  const feeColumns = [
    { title: '年度', key: 'period', render: (_: any, r: FeeRecord) => `${r.fee_year}年${r.fee_month}月` },
    { title: '金额', dataIndex: 'amount', key: 'amount', render: (a: number) => `¥${a.toFixed(2)}` },
    { title: '已缴', dataIndex: 'paid_amount', key: 'paid_amount', render: (a: number) => `¥${a.toFixed(2)}` },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s) },
    { title: '缴费方式', dataIndex: 'payment_method', key: 'payment_method' },
    { title: '操作', key: 'action', render: (_: any, r: FeeRecord) => <Space>{r.status !== 'paid' && <Button type="link" icon={<DollarOutlined />} onClick={() => openItemModal(r)}>缴费</Button>}<Popconfirm title="确定删除?" onConfirm={() => handleDeleteItem('/property-fees', r.id, loadFees)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ];

  const repairColumns = [
    { title: '标题', dataIndex: 'title', key: 'title' },
    { title: '类型', dataIndex: 'repair_type', key: 'repair_type', render: (t: string) => { const m: Record<string, string> = { plumbing: '水管', electrical: '电路', door: '门窗', other: '其他' }; return m[t] || t; } },
    { title: '优先级', dataIndex: 'priority', key: 'priority', render: (p: string) => { const c: Record<string, string> = { low: 'blue', normal: 'default', high: 'orange', urgent: 'red' }; const l: Record<string, string> = { low: '低', normal: '普通', high: '高', urgent: '紧急' }; return <Tag color={c[p] || 'default'}>{l[p] || p}</Tag>; } },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s) },
    { title: '联系电话', dataIndex: 'contact_phone', key: 'contact_phone' },
    { title: '操作', key: 'action', render: (_: any, r: RepairRecord) => <Space>{r.status === 'pending' && <Button type="link" onClick={() => openItemModal(r)}>处理</Button>}{r.status === 'processing' && <Button type="link" onClick={() => openItemModal(r)}>完成</Button>}<Popconfirm title="确定删除?" onConfirm={() => handleDeleteItem('/repairs', r.id, loadRepairs)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ];

  const complaintColumns = [
    { title: '标题', dataIndex: 'title', key: 'title' },
    { title: '类型', dataIndex: 'type', key: 'type', render: (t: string) => { const m: Record<string, string> = { complaint: '投诉', suggestion: '建议', consultation: '咨询' }; return m[t] || t; } },
    { title: '优先级', dataIndex: 'priority', key: 'priority', render: (p: string) => { const c: Record<string, string> = { low: 'blue', normal: 'default', high: 'orange', urgent: 'red' }; const l: Record<string, string> = { low: '低', normal: '普通', high: '高', urgent: '紧急' }; return <Tag color={c[p] || 'default'}>{l[p] || p}</Tag>; } },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s) },
    { title: '操作', key: 'action', render: (_: any, r: ComplaintRecord) => <Space>{r.status === 'pending' && <Button type="link" onClick={() => openItemModal(r)}>回复</Button>}<Popconfirm title="确定删除?" onConfirm={() => handleDeleteItem('/complaints', r.id, loadComplaints)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ];

  const visitorColumns = [
    { title: '访客姓名', dataIndex: 'visitor_name', key: 'visitor_name' },
    { title: '访客电话', dataIndex: 'visitor_phone', key: 'visitor_phone' },
    { title: '访问日期', dataIndex: 'visit_date', key: 'visit_date', render: (d: string) => d ? dayjs(d).format('YYYY-MM-DD') : '-' },
    { title: '来访目的', dataIndex: 'purpose', key: 'purpose' },
    { title: '人数', dataIndex: 'visitor_count', key: 'visitor_count' },
    { title: '车牌号', dataIndex: 'vehicle_no', key: 'vehicle_no' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s, { pending: '待签到', checked_in: '已签到', checked_out: '已签退' }) },
    { title: '操作', key: 'action', render: (_: any, r: VisitorRecord) => <Space>{r.status === 'pending' && <Button type="link" icon={<CheckOutlined />} onClick={() => openItemModal(r)}>签到</Button>}{r.status === 'checked_in' && <Button type="link" onClick={() => openItemModal(r)}>签退</Button>}<Popconfirm title="确定删除?" onConfirm={() => handleDeleteItem('/visitors', r.id, loadVisitors)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ];

  const parkingColumns = [
    { title: '车位号', dataIndex: 'space_no', key: 'space_no' },
    { title: '区域', dataIndex: 'area', key: 'area' },
    { title: '类型', dataIndex: 'type', key: 'type', render: (t: string) => { const m: Record<string, string> = { indoor: '室内', outdoor: '室外', underground: '地下' }; return m[t] || t; } },
    { title: '车牌号', dataIndex: 'vehicle_no', key: 'vehicle_no' },
    { title: '月租费', dataIndex: 'monthly_fee', key: 'monthly_fee', render: (f: number) => f ? `¥${f.toFixed(2)}` : '-' },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s, { available: '可用', occupied: '已占用', maintenance: '维护中' }) },
    { title: '操作', key: 'action', render: (_: any, r: ParkingRecord) => <Space><Button type="link" icon={<EditOutlined />} onClick={() => openItemModal(r)}>编辑</Button><Popconfirm title="确定删除?" onConfirm={() => handleDeleteItem('/parking-spaces', r.id, loadParking)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ];

  const noticeColumns = [
    { title: '标题', dataIndex: 'title', key: 'title' },
    { title: '类型', dataIndex: 'type', key: 'type', render: (t: string) => { const m: Record<string, string> = { notice: '通知', announcement: '公告', emergency: '紧急' }; return m[t] || t; } },
    { title: '优先级', dataIndex: 'priority', key: 'priority', render: (p: string) => { const c: Record<string, string> = { low: 'blue', normal: 'default', high: 'orange', urgent: 'red' }; const l: Record<string, string> = { low: '低', normal: '普通', high: '高', urgent: '紧急' }; return <Tag color={c[p] || 'default'}>{l[p] || p}</Tag>; } },
    { title: '状态', dataIndex: 'status', key: 'status', render: (s: string) => statusTag(s) },
    { title: '操作', key: 'action', render: (_: any, r: NoticeRecord) => <Space><Button type="link" icon={<EditOutlined />} onClick={() => openItemModal(r)}>编辑</Button><Popconfirm title="确定删除?" onConfirm={() => handleDeleteItem('/notices', r.id, loadNotices)} okText="确定" cancelText="取消"><Button type="link" danger icon={<DeleteOutlined />}>删除</Button></Popconfirm></Space> },
  ];

  const stats = [
    { title: '总户数', value: '520', icon: <HomeOutlined />, color: '#007AFF' },
    { title: '待处理报修', value: repairs.filter(r => r.status === 'pending').length || 0, icon: <ToolOutlined />, color: '#FF9500' },
    { title: '待处理投诉', value: complaints.filter(c => c.status === 'pending').length || 0, icon: <MessageOutlined />, color: '#FF3B30' },
    { title: '未缴物业费', value: fees.filter(f => f.status === 'unpaid').length || 0, icon: <DollarOutlined />, color: '#34C759' },
  ];

  const renderPageHeader = (title: string, btnText?: string, onBtnClick?: () => void) => (
    <div style={{ marginBottom: 16, display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
      <h2 style={titleStyle}>{title}</h2>
      {btnText && <Button type="primary" icon={<PlusOutlined />} onClick={onBtnClick} style={btnStyle}>{btnText}</Button>}
    </div>
  );

  const renderItemModal = () => {
    let title = ''; let fields: React.ReactNode = null; let onOk = () => {};
    switch (selectedKey) {
      case 'owners':
        title = editingItem ? '编辑业主' : '添加业主';
        fields = (<><Form.Item name="name" label="姓名" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="phone" label="手机号" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="id_card" label="身份证"><Input /></Form.Item><Form.Item name="move_in_date" label="入住日期"><DatePicker style={{ width: '100%' }} /></Form.Item><Form.Item name="status" label="状态"><Select><Option value="active">在住</Option><Option value="inactive">搬离</Option></Select></Form.Item></>);
        onOk = () => handleItemSubmit('/owners'); break;
      case 'fees':
        title = editingItem ? '缴费' : '生成账单';
        fields = (<>{!editingItem && <><Form.Item name="owner_id" label="业主ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="house_id" label="房屋ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="fee_year" label="年份" rules={[{ required: true }]}><InputNumber style={{ width: '100%' }} /></Form.Item><Form.Item name="fee_month" label="月份" rules={[{ required: true }]}><InputNumber min={1} max={12} style={{ width: '100%' }} /></Form.Item><Form.Item name="amount" label="金额" rules={[{ required: true }]}><InputNumber style={{ width: '100%' }} /></Form.Item><Form.Item name="due_date" label="截止日期"><DatePicker style={{ width: '100%' }} /></Form.Item></>}{editingItem && <><Form.Item name="paid_amount" label="缴费金额" rules={[{ required: true }]}><InputNumber style={{ width: '100%' }} /></Form.Item><Form.Item name="payment_method" label="缴费方式"><Select><Option value="cash">现金</Option><Option value="wechat">微信</Option><Option value="alipay">支付宝</Option><Option value="bank">银行转账</Option></Select></Form.Item><Form.Item name="status" label="状态"><Select><Option value="unpaid">未缴费</Option><Option value="paid">已缴费</Option></Select></Form.Item></>}</>);
        onOk = () => handleItemSubmit('/property-fees'); break;
      case 'repairs':
        title = editingItem ? '处理报修' : '新建报修';
        fields = (<>{!editingItem && <><Form.Item name="owner_id" label="业主ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="house_id" label="房屋ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="title" label="标题" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="description" label="描述" rules={[{ required: true }]}><TextArea rows={3} /></Form.Item><Form.Item name="repair_type" label="类型"><Select><Option value="plumbing">水管</Option><Option value="electrical">电路</Option><Option value="door">门窗</Option><Option value="other">其他</Option></Select></Form.Item><Form.Item name="priority" label="优先级"><Select><Option value="low">低</Option><Option value="normal">普通</Option><Option value="high">高</Option><Option value="urgent">紧急</Option></Select></Form.Item><Form.Item name="contact_phone" label="联系电话"><Input /></Form.Item></>}{editingItem && <Form.Item name="status" label="状态"><Select><Option value="pending">待处理</Option><Option value="processing">处理中</Option><Option value="completed">已完成</Option></Select></Form.Item>}</>);
        onOk = () => handleItemSubmit('/repairs'); break;
      case 'complaints':
        title = editingItem ? '回复投诉' : '新建投诉';
        fields = (<>{!editingItem && <><Form.Item name="owner_id" label="业主ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="title" label="标题" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="content" label="内容" rules={[{ required: true }]}><TextArea rows={3} /></Form.Item><Form.Item name="type" label="类型" rules={[{ required: true }]}><Select><Option value="complaint">投诉</Option><Option value="suggestion">建议</Option><Option value="consultation">咨询</Option></Select></Form.Item><Form.Item name="priority" label="优先级"><Select><Option value="low">低</Option><Option value="normal">普通</Option><Option value="high">高</Option><Option value="urgent">紧急</Option></Select></Form.Item></>}{editingItem && <><Form.Item name="response" label="回复"><TextArea rows={3} /></Form.Item><Form.Item name="status" label="状态"><Select><Option value="pending">待处理</Option><Option value="resolved">已解决</Option></Select></Form.Item></>}</>);
        onOk = () => handleItemSubmit('/complaints'); break;
      case 'visitors':
        title = editingItem ? '访客操作' : '登记访客';
        fields = (<>{!editingItem && <><Form.Item name="owner_id" label="业主ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="house_id" label="房屋ID" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="visitor_name" label="访客姓名" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="visitor_phone" label="访客电话"><Input /></Form.Item><Form.Item name="visitor_id_card" label="身份证"><Input /></Form.Item><Form.Item name="visit_date" label="访问日期" rules={[{ required: true }]}><DatePicker style={{ width: '100%' }} /></Form.Item><Form.Item name="purpose" label="来访目的"><Input /></Form.Item><Form.Item name="visitor_count" label="人数"><InputNumber min={1} style={{ width: '100%' }} /></Form.Item><Form.Item name="vehicle_no" label="车牌号"><Input /></Form.Item><Form.Item name="remark" label="备注"><TextArea rows={2} /></Form.Item></>}{editingItem && <Form.Item name="status" label="状态"><Select><Option value="pending">待签到</Option><Option value="checked_in">已签到</Option><Option value="checked_out">已签退</Option></Select></Form.Item>}</>);
        onOk = () => handleItemSubmit('/visitors'); break;
      case 'parking':
        title = editingItem ? '编辑车位' : '添加车位';
        fields = (<>{!editingItem && <><Form.Item name="space_no" label="车位号" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="area" label="区域"><Input /></Form.Item><Form.Item name="type" label="类型"><Select><Option value="indoor">室内</Option><Option value="outdoor">室外</Option><Option value="underground">地下</Option></Select></Form.Item><Form.Item name="monthly_fee" label="月租费"><InputNumber style={{ width: '100%' }} /></Form.Item><Form.Item name="remark" label="备注"><TextArea rows={2} /></Form.Item></>}{editingItem && <><Form.Item name="status" label="状态"><Select><Option value="available">可用</Option><Option value="occupied">已占用</Option><Option value="maintenance">维护中</Option></Select></Form.Item><Form.Item name="vehicle_no" label="车牌号"><Input /></Form.Item></>}</>);
        onOk = () => handleItemSubmit('/parking-spaces'); break;
      case 'notices':
        title = editingItem ? '编辑公告' : '发布公告';
        fields = (<><Form.Item name="title" label="标题" rules={[{ required: true }]}><Input /></Form.Item><Form.Item name="content" label="内容" rules={[{ required: true }]}><TextArea rows={4} /></Form.Item><Form.Item name="type" label="类型"><Select><Option value="notice">通知</Option><Option value="announcement">公告</Option><Option value="emergency">紧急</Option></Select></Form.Item><Form.Item name="priority" label="优先级"><Select><Option value="low">低</Option><Option value="normal">普通</Option><Option value="high">高</Option><Option value="urgent">紧急</Option></Select></Form.Item><Form.Item name="status" label="状态"><Select><Option value="draft">草稿</Option><Option value="published">发布</Option></Select></Form.Item></>);
        onOk = () => handleItemSubmit('/notices'); break;
    }
    return <Modal title={title} open={itemModalVisible} onOk={onOk} onCancel={() => setItemModalVisible(false)} okText="确定" cancelText="取消" centered width={560}><Form form={itemForm} layout="vertical" style={{ marginTop: 16 }}>{fields}</Form></Modal>;
  };

  const renderContent = () => {
    switch (selectedKey) {
      case 'home':
        return (<div><Row gutter={[16, 16]}>{stats.map((s, i) => <Col xs={24} sm={12} lg={6} key={i}><Card style={cardStyle}><Statistic title={<span style={{ color: '#86868b', fontSize: 14 }}>{s.title}</span>} value={s.value} valueStyle={{ color: s.color, fontWeight: 600 }} prefix={<span style={{ marginRight: 8 }}>{s.icon}</span>} /></Card></Col>)}</Row><Row gutter={[16, 16]} style={{ marginTop: 16 }}><Col xs={24} lg={12}><Card title={<span style={{ fontWeight: 600, color: '#1d1d1f' }}>最新公告</span>} style={cardStyle}>{notices.filter(n => n.status === 'published').slice(0, 5).map((n, i) => <div key={i} style={{ padding: '12px 0', borderBottom: i < 4 ? '1px solid #f5f5f7' : 'none' }}><div style={{ fontWeight: 500, color: '#1d1d1f' }}>{n.title}</div><Tag color={n.type === 'emergency' ? 'red' : 'blue'} style={{ marginTop: 4 }}>{n.type === 'emergency' ? '紧急' : n.type === 'announcement' ? '公告' : '通知'}</Tag></div>)}</Card></Col><Col xs={24} lg={12}><Card title={<span style={{ fontWeight: 600, color: '#1d1d1f' }}>待处理事项</span>} style={cardStyle}>{repairs.filter(r => r.status !== 'completed').slice(0, 3).map((r, i) => <div key={i} style={{ padding: '12px 0', borderBottom: '1px solid #f5f5f7' }}><div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}><span style={{ fontWeight: 500, color: '#1d1d1f' }}>[报修] {r.title}</span>{statusTag(r.status)}</div></div>)}{complaints.filter(c => c.status === 'pending').slice(0, 2).map((c, i) => <div key={i} style={{ padding: '12px 0', borderBottom: '1px solid #f5f5f7' }}><div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}><span style={{ fontWeight: 500, color: '#1d1d1f' }}>[投诉] {c.title}</span>{statusTag(c.status)}</div></div>)}</Card></Col></Row></div>);
      case 'employees':
        return <div>{renderPageHeader('员工管理', '添加员工', handleCreateUser)}<Card style={cardStyle}><Table columns={userColumns} dataSource={users} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'owners':
        return <div>{renderPageHeader('业主信息管理', '添加业主', () => openItemModal())}<Card style={cardStyle}><Table columns={ownerColumns} dataSource={owners} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'fees':
        return <div>{renderPageHeader('物业费管理', '生成账单', () => openItemModal())}<Card style={cardStyle}><Table columns={feeColumns} dataSource={fees} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'repairs':
        return <div>{renderPageHeader('报修管理', '新建报修', () => openItemModal())}<Card style={cardStyle}><Table columns={repairColumns} dataSource={repairs} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'complaints':
        return <div>{renderPageHeader('投诉建议管理', '新建投诉', () => openItemModal())}<Card style={cardStyle}><Table columns={complaintColumns} dataSource={complaints} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'visitors':
        return <div>{renderPageHeader('访客登记管理', '登记访客', () => openItemModal())}<Card style={cardStyle}><Table columns={visitorColumns} dataSource={visitors} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'parking':
        return <div>{renderPageHeader('车位管理', '添加车位', () => openItemModal())}<Card style={cardStyle}><Table columns={parkingColumns} dataSource={parkingSpaces} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'notices':
        return <div>{renderPageHeader('公告通知管理', '发布公告', () => openItemModal())}<Card style={cardStyle}><Table columns={noticeColumns} dataSource={notices} loading={loading} pagination={{ showSizeChanger: true, showTotal: (t) => `共 ${t} 条记录` }} /></Card></div>;
      case 'settings':
        return <div><h2 style={titleStyle}>系统设置</h2><Card style={cardStyle}><Row gutter={[24, 24]} style={{ padding: 24 }}><Col span={12}><Card style={cardStyle}><Statistic title="系统用户" value={users.length} valueStyle={{ color: '#007AFF' }} /></Card></Col><Col span={12}><Card style={cardStyle}><Statistic title="业主总数" value={owners.length} valueStyle={{ color: '#34C759' }} /></Card></Col><Col span={12}><Card style={cardStyle}><Statistic title="车位总数" value={parkingSpaces.length} valueStyle={{ color: '#5856D6' }} /></Card></Col><Col span={12}><Card style={cardStyle}><Statistic title="公告总数" value={notices.length} valueStyle={{ color: '#FF9500' }} /></Card></Col></Row></Card></div>;
      default: return <div style={{ textAlign: 'center', padding: 60, color: '#86868b' }}>页面不存在</div>;
    }
  };

  const userDropdownItems = [{ key: '1', label: '个人设置', icon: <SettingOutlined /> }, { key: '2', label: '修改密码', icon: <KeyOutlined /> }, { type: 'divider' as const }, { key: 'logout', label: '退出登录', icon: <LogoutOutlined />, danger: true }];

  const pageTitle: Record<string, string> = { home: '首页', employees: '员工管理', owners: '业主信息', fees: '物业费', repairs: '报修管理', complaints: '投诉建议', visitors: '访客登记', parking: '车位管理', notices: '公告通知', settings: '设置' };

  return (
    <Layout style={{ minHeight: '100vh' }}>
      <Sider collapsible collapsed={collapsed} onCollapse={setCollapsed} style={sidebarStyle} theme="light" width={260} collapsedWidth={80}>
        <div style={{ height: 64, margin: '16px 12px', display: 'flex', alignItems: 'center', justifyContent: collapsed ? 'center' : 'flex-start', padding: '0 12px' }}>
          <div style={{ width: 40, height: 40, background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)', borderRadius: 10, display: 'flex', alignItems: 'center', justifyContent: 'center', fontSize: 20, marginRight: collapsed ? 0 : 12 }}>🏘️</div>
          {!collapsed && <span style={{ fontWeight: 600, fontSize: 18, color: '#1d1d1f' }}>CommunityNexus</span>}
        </div>
        <Menu mode="inline" selectedKeys={[selectedKey]} items={menuItems} onClick={handleMenuClick} style={{ border: 'none', background: 'transparent' }} />
      </Sider>
      <Layout>
        <Header style={{ ...headerStyle, padding: 0, display: 'flex', justifyContent: 'space-between', alignItems: 'center', paddingRight: 24, height: 64, lineHeight: '64px' }}>
          <span style={{ marginLeft: 24, fontSize: 18, fontWeight: 600, color: '#1d1d1f' }}>{pageTitle[selectedKey] || '首页'}</span>
          <Dropdown menu={{ items: userDropdownItems }} placement="bottomRight">
            <Space style={{ cursor: 'pointer', padding: '0 12px', borderRadius: 8 }}>
              <Avatar style={{ background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)', fontWeight: 600 }}>{user?.name?.charAt(0) || 'U'}</Avatar>
              <span style={{ color: '#1d1d1f', fontWeight: 500 }}>{user?.name}</span>
              {isSuperAdmin && <Tag color="gold">超级管理员</Tag>}
              <DownOutlined style={{ color: '#86868b', fontSize: 12 }} />
            </Space>
          </Dropdown>
        </Header>
        <Content style={{ ...contentStyle, margin: '24px', padding: 0, minHeight: 280 }}>{renderContent()}</Content>
      </Layout>

      <Modal title={editingUser ? '编辑员工' : '添加员工'} open={modalVisible} onOk={handleSubmit} onCancel={() => setModalVisible(false)} okText="确定" cancelText="取消" centered>
        <Form form={form} layout="vertical" style={{ marginTop: 24 }}>
          <Form.Item name="username" label="用户名" rules={[{ required: true, message: '请输入用户名' }]}><Input placeholder="请输入用户名" /></Form.Item>
          {!editingUser && <Form.Item name="password" label="密码" rules={[{ required: true, message: '请输入密码' }, { min: 6, message: '密码至少6个字符' }]}><Input.Password placeholder="请输入密码" /></Form.Item>}
          <Form.Item name="name" label="姓名" rules={[{ required: true, message: '请输入姓名' }]}><Input placeholder="请输入姓名" /></Form.Item>
          <Form.Item name="phone" label="手机号"><Input placeholder="请输入手机号" /></Form.Item>
          <Form.Item name="email" label="邮箱"><Input placeholder="请输入邮箱" /></Form.Item>
          <Form.Item name="roles" label="角色"><Select mode="multiple" placeholder="请选择角色" style={{ width: '100%' }}>{roles.filter(r => r.name !== 'owner').map(role => <Option key={role.id} value={role.name}>{role.description}</Option>)}</Select></Form.Item>
          <Form.Item name="status" label="状态"><Select style={{ width: '100%' }}><Option value="active">启用</Option><Option value="inactive">禁用</Option></Select></Form.Item>
        </Form>
      </Modal>

      <Modal title="重置密码" open={passwordModalVisible} onOk={handlePasswordSubmit} onCancel={() => setPasswordModalVisible(false)} okText="确定" cancelText="取消" centered>
        <Form form={passwordForm} layout="vertical" style={{ marginTop: 24 }}>
          <Form.Item name="new_password" label="新密码" rules={[{ required: true, message: '请输入新密码' }, { min: 6, message: '密码至少6个字符' }]}><Input.Password placeholder="请输入新密码" /></Form.Item>
          <Form.Item name="confirm_password" label="确认密码" dependencies={['new_password']} rules={[{ required: true, message: '请确认密码' }, ({ getFieldValue }) => ({ validator(_, value) { if (!value || getFieldValue('new_password') === value) return Promise.resolve(); return Promise.reject(new Error('两次输入的密码不一致')); } })]}><Input.Password placeholder="请确认密码" /></Form.Item>
        </Form>
      </Modal>

      {renderItemModal()}
    </Layout>
  );
};

export default Dashboard;
