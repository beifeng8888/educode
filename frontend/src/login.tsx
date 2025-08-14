import {
  LockOutlined,
  UserOutlined,
} from '@ant-design/icons';
import {
  LoginForm,
  ProConfigProvider,
  ProFormCheckbox,
  ProFormText,
} from '@ant-design/pro-components';
import { Tabs, message, theme, Alert } from 'antd';
import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import Logo from './logo';
import { invalidateAuthCache } from './router'; 

type ActionType = 'login' | 'register';

type AlertInfo = {
  type: 'success' | 'error';
  message: string;
} | null;

const LoginPage = () => {
  const { token } = theme.useToken();
  const [actionType, setActionType] = useState<ActionType>('login');
  const [alertInfo, setAlertInfo] = useState<AlertInfo>(null);
  const navigate = useNavigate();

  useEffect(() => {
    if (alertInfo && alertInfo.type === 'success') {
      const timer = setTimeout(() => {
        setActionType('login');
        setAlertInfo(null);
      }, 3000);
      return () => clearTimeout(timer);
    }
  }, [alertInfo, navigate]);

  const handleLogin = async (values) => {
    try {
      const params = new URLSearchParams();
      params.append('username', values.username);
      params.append('password', values.password);

      const response = await fetch(`/api/v1/users?${params.toString()}`, {
        method: 'GET',
        headers: {
          'Content-Type': 'application/x-www-form-urlencoded',
        },
        credentials: 'include',
      });

      const data = await response.json();
      
      if (response.ok) {
        localStorage.setItem('isLoggedIn', 'true');
        invalidateAuthCache();
        setTimeout(() => {
          navigate('/workspace');
        }, 0);
        message.success('登录成功');
      } else {
        message.error(data.message || '用户名或密码错误');
      }
    } catch (error) {
      message.error('登录请求失败，请稍后重试');
      console.error('登录错误:', error);
    }
  };

  const handleRegister = async (values) => {
    setAlertInfo(null); 
    
    try {
      const response = await fetch('http://172.16.18.2:31518/api/v1/users', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          username: values.username,
          password: values.password
        })
      });

      const data = await response.json().catch(() => ({}));
      
      if (response.ok) {
        setAlertInfo({ 
          type: 'success', 
          message: '注册成功！3秒后将自动跳转至登录界面...' 
        });
        setTimeout(() => {
          setActionType('login');
        }, 3000);
      } else {
        setAlertInfo({ 
          type: 'error', 
          message: data.message || '注册失败，该用户名可能已被使用或格式不正确。' 
        });
      }
    } catch (error) {
      setAlertInfo({
        type: 'error',
        message: '注册请求失败，请检查您的网络连接或稍后重试。'
      });
      console.error('注册错误:', error);
    }
  };

  return (
    <ProConfigProvider hashed={false}>
      <div style={{ 
        backgroundColor: 'white',
        height: '100vh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center'
      }}>
        <LoginForm
          contentStyle={{
            height: '100%',
            backgroundColor: 'white'
          }}
          logo={<Logo />}
          title={<span style={{ fontFamily: 'sans-serif' }}>Educode</span>}
          subTitle="一站式编程学习平台"
          onFinish={actionType === 'login' ? handleLogin : handleRegister}
          submitter={{
            searchConfig: {
              submitText: actionType === 'login' ? '登录' : '注册',
            },
          }}
        >
          <Tabs
            centered
            activeKey={actionType}
            onChange={(activeKey) => {
              setActionType(activeKey as ActionType);
              setAlertInfo(null);
            }}
          >
            <Tabs.TabPane key={'login'} tab={'账号登录'} />
            <Tabs.TabPane key={'register'} tab={'注册'} />
          </Tabs>
          
          {actionType === 'login' && (
            <>
              <ProFormText
                name="username"
                fieldProps={{
                  size: 'large',
                  prefix: <UserOutlined className={'prefixIcon'} />,
                }}
                placeholder={'请输入用户名'}
                rules={[
                  {
                    required: true,
                    message: '请输入用户名!',
                  },
                ]}
              />
              <ProFormText.Password
                name="password"
                fieldProps={{
                  size: 'large',
                  prefix: <LockOutlined className={'prefixIcon'} />,
                }}
                placeholder={'请输入密码'}
                rules={[
                  {
                    required: true,
                    message: '请输入密码！',
                  },
                ]}
              />
            </>
          )}
          
          {actionType === 'register' && (
            <>
              <ProFormText
                name="username"
                fieldProps={{
                  size: 'large',
                  prefix: <UserOutlined className={'prefixIcon'} />,
                }}
                placeholder={'请设置用户名'}
                rules={[
                  {
                    required: true,
                    message: '请设置用户名!',
                  },
                  {
                    min: 3,
                    message: '用户名长度不能少于3位！',
                  }
                ]}
              />
              <ProFormText.Password
                name="password"
                fieldProps={{
                  size: 'large',
                  prefix: <LockOutlined className={'prefixIcon'} />,
                }}
                placeholder={'请设置密码'}
                rules={[
                  {
                    required: true,
                    message: '请设置密码！',
                  },
                  {
                    min: 6,
                    message: '密码长度不能少于6位！',
                  }
                ]}
              />
            </>
          )}
          
          {actionType === 'register' && alertInfo && (
            <Alert
              message={alertInfo.message}
              type={alertInfo.type}
              showIcon
              style={{ marginBottom: 24 }}
            />
          )}
          
          <div
            style={{
              marginBlockEnd: 24,
            }}
          >
            {actionType === 'login' && (
              <ProFormCheckbox noStyle name="autoLogin">
                自动登录
              </ProFormCheckbox>
            )}
            <a
              style={{
                float: 'right',
                cursor: 'pointer'
              }}
              onClick={(e) => {
                e.preventDefault();
                setActionType(actionType === 'login' ? 'register' : 'login');
                setAlertInfo(null);
              }}
            >
              {actionType === 'login' ? '没有账号？注册' : '已有账号？登录'}
            </a>
          </div>
        </LoginForm>
      </div>
    </ProConfigProvider>
  );
};

export default LoginPage;