import React, { useState } from 'react';
import { Form, Input, Button, Card, message } from 'antd';
import { UserOutlined, LockOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { login, saveAuth, LoginRequest } from '../services/auth';

const Login: React.FC = () => {
  const navigate = useNavigate();
  const [loading, setLoading] = useState(false);

  const onLoginFinish = async (values: LoginRequest) => {
    setLoading(true);
    try {
      const response = await login(values);
      saveAuth(response.token, response.user);
      message.success('登录成功！');
      navigate('/dashboard');
    } catch (error: any) {
      message.error(error.response?.data?.message || '登录失败');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div style={{ 
      display: 'flex', 
      justifyContent: 'center', 
      alignItems: 'center', 
      minHeight: '100vh',
      background: 'linear-gradient(180deg, #f5f5f7 0%, #ffffff 100%)'
    }}>
      <Card 
        style={{ 
          width: 400, 
          boxShadow: '0 4px 20px rgba(0,0,0,0.08)',
          borderRadius: 16,
          border: 'none'
        }}
      >
        <div style={{ textAlign: 'center', marginBottom: 32 }}>
          <div style={{ 
            width: 80, 
            height: 80, 
            background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
            borderRadius: 20,
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            margin: '0 auto 16px',
            fontSize: 40
          }}>
            🏘️
          </div>
          <h1 style={{ 
            marginBottom: 8, 
            fontWeight: 600, 
            fontSize: 24,
            color: '#1d1d1f'
          }}>
            CommunityNexus
          </h1>
          <p style={{ color: '#86868b', fontSize: 14 }}>小区物业管理系统</p>
        </div>
        
        <Form
          name="login"
          onFinish={onLoginFinish}
          autoComplete="off"
          layout="vertical"
        >
          <Form.Item
            name="username"
            label="用户名"
            rules={[{ required: true, message: '请输入用户名' }]}
          >
            <Input 
              prefix={<UserOutlined style={{ color: '#86868b' }} />} 
              placeholder="请输入用户名" 
              size="large"
              style={{ 
                borderRadius: 12, 
                border: '1px solid #d2d2d7',
                padding: '8px 12px'
              }}
            />
          </Form.Item>

          <Form.Item
            name="password"
            label="密码"
            rules={[{ required: true, message: '请输入密码' }]}
          >
            <Input.Password 
              prefix={<LockOutlined style={{ color: '#86868b' }} />} 
              placeholder="请输入密码" 
              size="large"
              style={{ 
                borderRadius: 12, 
                border: '1px solid #d2d2d7'
              }}
            />
          </Form.Item>

          <Form.Item style={{ marginTop: 24 }}>
            <Button 
              type="primary" 
              htmlType="submit" 
              loading={loading} 
              block 
              size="large"
              style={{ 
                height: 48,
                borderRadius: 12,
                background: 'linear-gradient(135deg, #007AFF 0%, #5856D6 100%)',
                border: 'none',
                fontWeight: 500,
                fontSize: 16
              }}
            >
              登录
            </Button>
          </Form.Item>
        </Form>

        <div style={{ textAlign: 'center', marginTop: 24, color: '#86868b', fontSize: 12 }}>
          默认超级管理员: admin / admin123
        </div>
      </Card>
    </div>
  );
};

export default Login;
