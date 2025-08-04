import { useState, useEffect } from 'react';
import { Layout, Button, Avatar, Menu, Dropdown, Input, message } from 'antd';
import { 
  PlusOutlined, SettingOutlined, SearchOutlined, ExperimentFilled, ContainerFilled, BookFilled,
} from '@ant-design/icons';
import './codelab.css';
import { useNavigate } from 'react-router-dom';
import ContainerList from './list.tsx';
const { Header, Content } = Layout;

const CodeLab = () => {
  const [activeButton, setActiveButton] = useState('containers');
  const navigate = useNavigate();
  const [currentUser, setCurrentUser] = useState({ username: 'User' });
  const [containers, setContainers] = useState([]);
  const [selectedContainerId, setSelectedContainerId] = useState<string | null>(null);

  //获取当前用户名
  const fetchCurrentUser = async () => {
    try {
      const response = await fetch('http://localhost:8000/users/whoami', {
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
    }
  };

  useEffect(() => {
    fetchCurrentUser();
  }, [navigate]);

  //获取容器列表
  const fetchContainers = async () => {
    try {
      const response = await fetch('http://localhost:8000/workspaces', {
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
    }
  };

  // 页面加载时获取容器列表
  useEffect(() => {
    if (currentUser.username !== 'User') {
      fetchContainers();
    }
  }, [currentUser]);
  
  //导航处理
  const handleViewAssignment = () => {
    navigate('/code/:id');
  };
  
  //搜索功能
  const handleSearch = (value) => {
    alert(value);
  };

  //顶部导航栏
  const AppHeader = () => (
    <Header className="codelab-header">
      <div className="header-left">
        <div className="logo">
          <div className="logo-blue-box"></div>
          <span className="logo-text">EduCode</span>
        </div>
      </div>
      
      <div className="header-right">
        <Dropdown overlay={settingsMenu} trigger={['click']}>
          <Button className="icon-button" icon={<SettingOutlined />} />
        </Dropdown>
        <Avatar className="user-avatar" size="default">
          {currentUser.username.charAt(0).toUpperCase()}
        </Avatar>
      </div>
    </Header>
  );

  //设置菜单
  const settingsMenu = (
    <Menu>
      <Menu.Item key="1">Profile Settings</Menu.Item>
      <Menu.Item key="2">Account Preferences</Menu.Item>
      <Menu.Item key="3">Notification Settings</Menu.Item>
    </Menu>
  );
  

  //功能区和搜索区
  const FunctionAndSearchArea = () => (
    <div className="function-and-search-area">
      <div className="function-buttons">
        
        <Button
          type={activeButton === 'assignments' ? 'primary' : 'default'}
          onClick={() => setActiveButton('assignments')}
          icon={<BookFilled />}
        >
          Assignments
        </Button>
        <Button
          type={activeButton === 'experiments' ? 'primary' : 'default'}
          onClick={() => setActiveButton('experiments')}
          icon={<ExperimentFilled />}
        >
          My Experiments
        </Button>
        <Button
          type={activeButton === 'containers' ? 'primary' : 'default'}
          onClick={() => setActiveButton('containers')}
          icon={<ContainerFilled />}
        >
          Containers
        </Button>
      </div>
      
      <div className="search-filter-container">
        <Input.Search
          placeholder="Search..."
          prefix={<SearchOutlined />}
          className="search-input"
          onSearch={handleSearch}
        />
        <Button className="filter-button">
          Filter
        </Button>
      </div>
    </div>
  );
  
  //主体内容
  return (
    <Layout className="codelab-layout">
      <AppHeader />
      
      <Content className="codelab-content">
        <div className="welcome-section">
          <h1>Welcome back, {currentUser.username}!</h1>
          <p>Manage your assignments, experiments, and development environments.</p>
        </div>
        
        <FunctionAndSearchArea />
        
        <ContainerList 
          containers={containers} 
          setContainers={setContainers} 
        />
      </Content>
    </Layout>
  );
};

export default CodeLab;