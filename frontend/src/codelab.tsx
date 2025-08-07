import { useState, useEffect } from 'react';
import { 
  Layout, 
  Button, 
  Avatar, 
  Menu, 
  Dropdown, 
  Input, 
  message, 
  Typography, 
  Space,
  Badge
} from 'antd';
import { 
  PlusOutlined, 
  SettingOutlined, 
  SearchOutlined,
  UserOutlined
} from '@ant-design/icons';
import './codelab.css';
import { useNavigate } from 'react-router-dom';
import ContainerList from './list.tsx';

const { Header, Content } = Layout;
const { Text } = Typography;

const CodeLab = () => {
  const navigate = useNavigate();
  const [currentUser, setCurrentUser] = useState({ username: 'User' });
  const [containers, setContainers] = useState([]);
  const [loading, setLoading] = useState(false);

  //获取当前用户名
  const fetchCurrentUser = async () => {
    try {
      const response = await fetch('/apis/api/v1/users/whoami', {
        method: 'GET',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
        },
      });

      if (!response.ok) {
        if (response.status === 401) {
          navigate('/login');
        }
        throw new Error('获取用户信息失败');
      }

      const data = await response.json();
      setCurrentUser({ username: data.data?.username || 'User' });
    } catch (error) {
      console.error('获取用户信息错误:', error);
      message.error('获取用户信息失败');
    }
  };

  useEffect(() => {
    fetchCurrentUser();
  }, [navigate]);

  //获取容器列表
  const fetchContainers = async () => {
    setLoading(true);
    try {
      const response = await fetch('/apis/api/v1/workspaces', {
        method: 'GET',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
        },
      });

      if (!response.ok) {
        throw new Error('获取容器列表失败！');
      }

      const data = await response.json();
      const backendContainers = data.data || [];

      const mappedContainers = backendContainers.map(container => ({
        id: container.id.toString(),
        name: container.workspaceName,
        status: container.status === 1 ? 'running' : 'stopped',
        createdAt: new Date(container.createdAt).toISOString(),
        lastRunAt: container.lastRunAt 
          ? new Date(container.lastRunAt).toISOString() 
          : null,
        description: container.description || '无描述',
        tags: ['python'],
      }));

      setContainers(mappedContainers);
    } catch (error) {
      console.error('获取容器列表错误：', error);
      message.error('加载容器列表错误');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (currentUser.username !== 'User') {
      fetchContainers();
    }
  }, [currentUser]);
  
  //导航处理
  const handleViewAssignment = (containerId:string) => {
    navigate(`/code/${containerId}`);
  };
  
  //搜索功能
  const handleSearch = (value) => {
    console.log('搜索:', value);
  };

  //设置菜单
  const settingsMenu = (
    <Menu>
      <Menu.Item key="1">个人设置</Menu.Item>
      <Menu.Item key="2">账户偏好</Menu.Item>
      <Menu.Item key="3">通知设置</Menu.Item>
    </Menu>
  );

  //顶部导航栏
  const AppHeader = () => (
    <Header className="codelab-header" style={{
      padding: '0 24px',
      background: '#fff',
      boxShadow: '0 1px 4px rgba(0, 21, 41, 0.08)',
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'center'
    }}>
      <div className="header-left" style={{ display: 'flex', alignItems: 'center' }}>
        <div className="logo" style={{ display: 'flex', alignItems: 'center' }}>
          <div className="logo-blue-box" style={{
            width: 32,
            height: 32,
            background: '#1890ff',
            marginRight: 12,
            borderRadius: 4
          }}></div>
          <span className="logo-text" style={{
            fontSize: 18,
            fontWeight: 600,
            color: 'rgba(0, 0, 0, 0.85)'
          }}>EduCode</span>
        </div>
      </div>
      
      <div className="header-right" style={{ display: 'flex', alignItems: 'center' }}>
        <Dropdown overlay={settingsMenu} trigger={['click']}>
          <Button 
            type="text" 
            icon={<SettingOutlined style={{ fontSize: 16, color: 'rgba(0, 0, 0, 0.65)' }} />} 
            style={{ marginRight: 16 }}
          />
        </Dropdown>
        <Badge dot status="success">
          <Avatar 
            className="user-avatar" 
            size="default"
            style={{ 
              backgroundColor: '#1890ff',
              cursor: 'pointer'
            }}
          >
            {currentUser.username.charAt(0).toUpperCase()}
          </Avatar>
        </Badge>
      </div>
    </Header>
  );
  
  //主体内容
  return (
    <Layout className="codelab-layout" style={{ minHeight: '100vh' }}>
      <AppHeader />
      
      <Content className="codelab-content" style={{ 
        padding: 24,
        background: '#f0f2f5'
      }}>
        <div style={{
          background: '#fff',
          padding: 24,
          borderRadius: 4,
          boxShadow: '0 1px 2px 0 rgba(0, 0, 0, 0.03)'
        }}>
          <ContainerList 
            containers={containers} 
            setContainers={setContainers}
            loading={loading}
            onSearch={handleSearch}
            onRefresh={fetchContainers}
          />
        </div>
      </Content>
    </Layout>
  );
};

export default CodeLab;