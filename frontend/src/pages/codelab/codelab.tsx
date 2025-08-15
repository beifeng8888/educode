import { useState, useEffect } from 'react';
import { Layout, Button, Avatar, Menu, Dropdown, message, Space, Badge } from 'antd';
import { 
  SettingOutlined, 
} from '@ant-design/icons';
import './codelab.css';
import { useNavigate } from 'react-router-dom';
import ContainerList from '../../components/ContainerList/ContainerList';
import CourseList, { type Course } from '../../components/CourseList/CourseList';
import { fetchWithAuth } from '../../utils/api';

const { Header, Content } = Layout;



const CodeLab = () => {
  const navigate = useNavigate();
  const [currentUser, setCurrentUser] = useState({ username: '用户' });
  const [containers, setContainers] = useState<any[]>([]);
  const [loading, setLoading] = useState(false);

  const fetchCurrentUser = async () => {
    try {
      const response = await fetchWithAuth('/api/v1/users/whoami', {
        method: 'GET',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });
      if (!response.ok) {
        if (response.status === 401) navigate('/login');
        throw new Error('获取用户信息失败');
      }
      const data = await response.json();
      setCurrentUser({ username: data.data?.username || '用户' });
    } catch (error) {
      console.error('获取用户信息错误:', error);
      message.error('获取用户信息失败');
    }
  };

  const fetchContainers = async () => {
    if (!loading && containers.length === 0) setLoading(true);
    try {
      const response = await fetchWithAuth('/api/v1/workspaces', {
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
      const sortedContainers = mappedContainers.sort((a, b) => {
        const timeA = new Date(a.lastRunAt || a.createdAt).getTime();
        const timeB = new Date(b.lastRunAt || b.createdAt).getTime();
        return timeB - timeA;
      });
      setContainers(prev => {
        const creating = prev.filter(c => c.status === 'creating');
        const fetchedNames = new Set(sortedContainers.map(c => c.name));
        const uniqueCreating = creating.filter(c => !fetchedNames.has(c.name));
        return [...uniqueCreating, ...sortedContainers];
      });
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
    if (currentUser.username !== '用户') {
      fetchContainers();
      const pollTimer = setInterval(fetchContainers, 30000);
      return () => clearInterval(pollTimer);
    }
  }, [currentUser]);
  
  const addNewContainer = async (course: Course) => {
    const placeholder = { id: `temp-${Date.now()}`, name: course.name, status: 'creating' as const, createdAt: new Date().toISOString(), lastRunAt: null, description: '正在等待后端创建完成...' };
    setContainers(prev => [placeholder, ...prev]);
    try {
      const pvcName = `pvc-${course.key}-${Date.now()}`;
      const newContainerData = { workspaceName: course.name, image: "harbor.internal.115lab.club/workshop/codeserver:v2.0", resourceCpuMilli: 1000, resourceMemoryMb: 1024, resourceStorageGb: 8, envs: { "CODE_WORKDIR": "/home/ubuntu/project" }, description: `基于《${course.name}》课程创建的开发环境`, pvcs: [{ create: true, pvcName: pvcName, limitGb: 1, storageClassName: "openebs-hostpath", accessMode: "ReadWriteOnce", mountPath: "/home/ubuntu/project" }] };
      const response = await fetchWithAuth('/api/v1/workspaces', { method: 'POST', credentials: 'include', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(newContainerData) });
      const data = await response.json();
      if (!response.ok || data.code !== 0) throw new Error(data.message || '创建请求失败');
      message.success(`已提交创建请求，请稍后...`);
    } catch (error) {
      console.error('添加容器错误:', error);
      message.error(`创建开发环境失败: ${error.message}`);
      setContainers(prev => prev.filter(c => c.id !== placeholder.id));
    }
  };

  const courses: Course[] = [
    { key: 'mnist', name: 'MNIST手写体识别'},
    { key: 'cats_dogs_classification', name: '猫狗分类'},
    { key: 'unet-medical-segmentation', name: 'UNet医学影像分割' },
    { key: 'qwen3-medical', name: 'Qwen3大模型微调' },
    { key: 'bert', name:"BERT文本分类"},
    { key: 'cifar10', name:"CIFAR10图像分类"},
    { key: 'ner', name:"NER命名实体识别"},
    { key: 'dqn_cartpole', name:"DQN推车倒立摆"},
    { key: 'lstm_stock', name:"LSTM股票预测"}
  ];

  const handleCourseAction = (action: 'create' | 'docs', course: Course) => {
    if (action === 'create') {
      addNewContainer(course);
    } else if (action === 'docs') {
      const docUrl = `https://docs.swanlab.cn/examples/${course.key}.html`;
      window.open(docUrl, '_blank');
    }
  };

  const AppHeader = () => {
    const settingsMenu = (
      <Menu>
        <Menu.Item key="1">个人设置</Menu.Item>
        <Menu.Item key="2">账户偏好</Menu.Item>
        <Menu.Item key="3">通知设置</Menu.Item>
      </Menu>
    );
    return (
      <Header className="codelab-header">
        <div className="header-left">
          <div className="logo" style={{ display: 'flex', alignItems: 'center' }}>
            <div className="logo-blue-box" style={{ width: 32, height: 32, background: '#1890ff', marginRight: 12, borderRadius: 4 }}></div>
            <span className="logo-text">EduCode</span>
          </div>
        </div>
        <div className="header-right">
          <Space size="middle">
            <Dropdown overlay={settingsMenu} trigger={['click']}>
              <Button type="text" icon={<SettingOutlined style={{ fontSize: 16 }} />} />
            </Dropdown>
            <Badge>
              <Avatar style={{ backgroundColor: '#1890ff', cursor: 'pointer' }}>
                {currentUser.username.charAt(0).toUpperCase()}
              </Avatar>
            </Badge>
          </Space>
        </div>
      </Header>
    );
  };
  
  return (
    <Layout className="codelab-layout">
      <AppHeader />
      <Content className="codelab-content">
        <div className="content-inner-wrapper">
          <CourseList
            courses={courses} 
            onSelectCourseAction={handleCourseAction} 
          />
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