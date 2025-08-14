import { useState, useEffect } from 'react';
import { 
  Layout, 
  Button, 
  Avatar, 
  Menu, 
  Dropdown, 
  message, 
  Typography, 
  Space,
  Badge
} from 'antd';
import { 
  PlusOutlined, 
  SettingOutlined,
  CaretDownOutlined,
} from '@ant-design/icons';
import './codelab.css';
import { useNavigate } from 'react-router-dom';
import ContainerList from './list';

const { Header, Content } = Layout;

interface Course {
  key: string;
  name: string;
}

const CodeLab = () => {
  const navigate = useNavigate();
  const [currentUser, setCurrentUser] = useState({ username: 'User' });
  const [containers, setContainers] = useState([]);
  const [loading, setLoading] = useState(false);

  const fetchCurrentUser = async () => {
    try {
      const response = await fetch('/api/v1/users/whoami', {
        method: 'GET',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });
      if (!response.ok) {
        if (response.status === 401) navigate('/login');
        throw new Error('获取用户信息失败');
      }
      const data = await response.json();
      setCurrentUser({ username: data.data?.username || 'User' });
    } catch (error) {
      console.error('获取用户信息错误:', error);
      message.error('获取用户信息失败');
    }
  };

  const fetchContainers = async () => {
    setLoading(true);
    try {
      const response = await fetch('/api/v1/workspaces', {
        method: 'GET',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });
      if (!response.ok) throw new Error('获取容器列表失败！');
      const data = await response.json();
      const backendContainers = data.data || [];
      const mappedContainers = backendContainers.map(container => ({
        id: container.id.toString(),
        name: container.workspaceName,
        status: container.status === 1 ? 'running' : 'stopped',
        createdAt: new Date(container.createdAt).toISOString(),
        lastRunAt: container.lastRunAt ? new Date(container.lastRunAt).toISOString() : null,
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
    fetchCurrentUser();
  }, [navigate]);
  
  useEffect(() => {
    if (currentUser.username !== 'User') {
      fetchContainers();
    }
  }, [currentUser]);
  
  const addNewContainer = async (course: Course) => {
    message.loading({ content: '正在创建开发环境...', key: 'creating' });
    try {
      const pvcName = `pvc-${course.key}-${Date.now()}`;
      const newContainerData = {
        workspaceName: `${course.name} `,
        image: "harbor.internal.115lab.club/workshop/codeserver:v2.0",
        resourceCpuMilli: 1000,
        resourceMemoryMb: 1024,
        resourceStorageGb: 8,
        envs: { "CODE_WORKDIR": "/home/ubuntu/project" },
        description: `基于《${course.name}》课程创建的开发环境`,
        pvcs: [{
          create: true,
          pvcName: pvcName,
          limitGb: 1,
          storageClassName: "openebs-hostpath",
          accessMode: "ReadWriteOnce",
          mountPath: "/home/ubuntu/project"
        }]
      };

      const response = await fetch('/api/v1/workspaces', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newContainerData),
      });

      if (!response.ok) throw new Error('创建请求失败');
      const data = await response.json();
      if (data.code === 0 && data.data) {
        message.success({ content: '新开发环境已添加！', key: 'creating' });
        fetchContainers();
      } else {
        message.error({ content: data.message || '创建开发环境失败', key: 'creating' });
      }
    } catch (error) {
      console.error('添加容器错误:', error);
      message.error({ content: '添加新开发环境失败', key: 'creating' });
    }
  };

  const AppHeader = () => {
      const courses: Course[] = [
        { key: 'mnist', name: 'MNIST手写体识别' },
        { key: 'cats_dogs_classification', name: '猫狗分类' },
        { key: 'unet-medical-segmentation', name: 'UNet医学影像分割' },
        { key: 'qwen_vl_coco', name: 'Qwen3大模型微调' },
        { key: 'bert', name:"BERT文本分类"}
      ];

      const onMenuClick = (e) => {
        const [action, courseKey] = e.keyPath;
        if (action === 'view_docs') {
          const docUrl = `https://docs.swanlab.cn/examples/${courseKey}.html`;
          window.open(docUrl, '_blank');
        } else if (action === 'create_container') {
          const course = courses.find(c => c.key === courseKey);
          if (course) {
            addNewContainer(course);
          } else {
            message.error("未找到对应课程，无法创建环境。");
          }
        } else if (e.key === 'new_course') {
          message.success('即将创建新课程');
        }
      };
      
      const settingsMenu = (
        <Menu>
          <Menu.Item key="1">个人设置</Menu.Item>
          <Menu.Item key="2">账户偏好</Menu.Item>
          <Menu.Item key="3">通知设置</Menu.Item>
        </Menu>
      );

      return (
        <Header className="codelab-header">
          <div className="header-main-nav">
            {/* === 已恢复 Logo 和项目名 === */}
            <div className="header-left">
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
            <div className="header-center" style={{flex:1,minWidth:0}}>
              <Menu mode="horizontal" onClick={onMenuClick} className="header-menu">
                {courses.map(course => (
                  <Menu.SubMenu 
                    key={course.key} 
                    title={
                      <span className="submenu-title-wrapper">
                        {course.name}
                        <CaretDownOutlined style={{ marginLeft: 4, fontSize: '10px' }} />
                      </span>
                    }
                  >
                    <Menu.Item key="view_docs">查看文档</Menu.Item>
                    <Menu.Item key="create_container">创建开发环境</Menu.Item>
                  </Menu.SubMenu>
                ))}
                <Menu.Item key="new_course" icon={<PlusOutlined />}>
                  新建课程
                </Menu.Item>
              </Menu>
            </div>
          </div>
          <div className="header-right">
            <Space size="middle">
              <Dropdown overlay={settingsMenu} trigger={['click']}>
                <Button 
                  type="text" 
                  icon={<SettingOutlined style={{ fontSize: 16 }} />} 
                />
              </Dropdown>
              <Badge>
                <Avatar 
                  style={{ backgroundColor: '#1890ff', cursor: 'pointer' }}
                >
                  {currentUser.username.charAt(0).toUpperCase()}
                </Avatar>
              </Badge>
            </Space>
          </div>
        </Header>
      );
  };
  
  return (
    <Layout className="codelab-layout" style={{ height: '100vh' }}>
      <AppHeader />
      <Content 
      className="codelab-content" 
      style={{
        padding: 24,
        background: '#f0f2f5'
      }}
      >
        <div style={{ background: '#fff', padding: 24, borderRadius: 4, boxShadow: '0 1px 2px 0 rgba(0, 0, 0, 0.03)' }}>
          <ContainerList 
            containers={containers} 
            setContainers={setContainers}
          />
        </div>
      </Content>
    </Layout>
  );
};

export default CodeLab;