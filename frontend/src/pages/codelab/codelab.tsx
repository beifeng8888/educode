 import { useState, useEffect } from 'react';
import { Layout, Button, Avatar, Menu, Dropdown, message, Space, Badge, Tabs } from 'antd';
import { 
  SettingOutlined, 
  PlusOutlined,
  AppstoreOutlined, 
  CameraOutlined,
  BugOutlined,
  RobotOutlined,
  ReadOutlined,
  DatabaseOutlined,
  CloudServerOutlined
} from '@ant-design/icons';
import './codelab.css';
import { useNavigate } from 'react-router-dom';
import ContainerList from '../../components/ContainerList/ContainerList';
import CourseList from '../../components/CourseList/CourseList';
import { fetchWithAuth } from '../../utils/api';

const { Header, Content } = Layout;
const { TabPane } = Tabs;

export interface Course {
  key: string;
  name: string;
  description: string;
  tags: string[];
}

export interface Container {
  id: string;
  name: string;
  status: 'running' | 'stopped' | 'restarting' | 'exited' | 'creating' | 'stopping';
  createdAt: string;
  lastRunAt?: string | null;
  description?: string;
}

const CodeLab = () => {
  const navigate = useNavigate();
  const [currentUser, setCurrentUser] = useState({ username: '用户' });
  const [containers, setContainers] = useState<Container[]>([]);
  const [activeTab, setActiveTab] = useState('courses');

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
    try {
      const response = await fetchWithAuth('/api/v1/workspaces', {
        method: 'GET',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });
      if (!response.ok) throw new Error('获取容器列表失败！');
      const data = await response.json();
      const backendContainers = data.data || [];
      const mappedContainers = backendContainers.map((container: any) => ({
        id: container.id.toString(),
        name: container.workspaceName,
        status: container.status === 1 ? 'running' : 'stopped',
        createdAt: new Date(container.createdAt).toISOString(),
        lastRunAt: container.lastRunAt ? new Date(container.lastRunAt).toISOString() : null,
        description: container.description || '无描述',
      }));
      const sortedContainers = mappedContainers.sort((a: Container, b: Container) => {
        const timeA = new Date(a.lastRunAt || a.createdAt).getTime();
        const timeB = new Date(b.lastRunAt || b.createdAt).getTime();
        return timeB - timeA;
      });
      setContainers(sortedContainers);
    } catch (error) {
      console.error('获取容器列表错误：', error);
      message.error('加载容器列表错误');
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
    const placeholder = { 
      id: `temp-${Date.now()}`, 
      name: course.name, 
      status: 'creating' as const, 
      createdAt: new Date().toISOString(), 
      lastRunAt: null, 
      description: '正在等待后端创建完成...' 
    };
    setContainers((prev: Container[]) => [placeholder, ...prev]);
    setActiveTab('workspaces');
    try {
      const pvcName = `pvc-${course.key}-${Date.now()}`;
      const newContainerData = { 
        workspaceName: course.name, 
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
      const response = await fetchWithAuth('/api/v1/workspaces', { 
        method: 'POST', 
        credentials: 'include', 
        headers: { 'Content-Type': 'application/json' }, 
        body: JSON.stringify(newContainerData) 
      });
      const data = await response.json();
      if (!response.ok || data.code !== 0) throw new Error(data.message || '创建请求失败');
      message.success(`已提交创建请求，请稍后...`);
    } catch (error: any) {
      console.error('添加容器错误:', error);
      message.error(`创建开发环境失败: ${error.message}`);
      setContainers(prev => prev.filter(c => c.id !== placeholder.id));
    }
  };

  const courses: Course[] = [
    { 
      key: 'mnist', 
      name: 'MNIST手写体识别', 
      description: '基于PyTorch的入门级手写数字识别项目，适合机器学习初学者掌握基本图像分类流程。', 
      tags: ['图像分类',  'PyTorch', '计算机视觉'] 
    },
    { 
      key: 'cats_dogs_classification', 
      name: '猫狗分类', 
      description: '使用卷积神经网络（CNN）对猫和狗的图片进行二分类，学习深度学习在图像识别中的应用。', 
      tags: ['图像分类',  'TensorFlow', '计算机视觉'] 
    },
    { 
      key: 'unet-medical-segmentation', 
      name: 'UNet医学影像分割', 
      description: '应用UNet模型对医学影像进行精确的像素级分割，掌握语义分割在生物医学领域的实践。', 
      tags: ['图像分割', '深度学习', 'PyTorch'] 
    },
    { 
      key: 'qwen3-medical', 
      name: 'Qwen3大模型微调', 
      description: '学习如何对通义千问大语言模型进行医疗领域特定任务的微调，掌握LLM领域适配技术。', 
      tags: ['NLP', '模型微调', 'Transformer'] 
    },
    { 
      key: 'bert', 
      name: 'BERT文本分类', 
      description: '使用BERT预训练模型进行情感分析或新闻主题分类，深入理解Transformer架构应用。', 
      tags: ['NLP', 'PyTorch', 'Transformer'] 
    },
    {
      key: 'qwen_grpo',
      name: 'GRPO大模型强化学习',
      description: '基于GRPO算法实现大模型的强化学习训练，提升模型在特定任务上的性能表现。',
      tags: ['强化学习', '大语言模型', '深度学习']
    },
    {
      key: 'stable_diffusion',
      name: 'Stable Diffusion文生图微调',
      description: '对Stable Diffusion模型进行微调，实现特定风格或主题的文本生成图像任务。',
      tags: ['生成式AI', '图像生成',  '模型微调']
    }
  ];

  const handleCourseAction = (action: 'create' | 'docs', course: Course) => {
    if (action === 'create') {
      addNewContainer(course);
    } else if (action === 'docs') {
      const docUrl = `https://docs.swanlab.cn/examples/${course.key}.html`;
      window.open(docUrl, '_blank', 'noopener noreferrer');
      message.success(`正在打开《${course.name}》教程文档`);
    }
  };

  const handleAddNewWorkspaceClick = () => {
    message.info('请从左侧的课程列表选择一个模板来新建工作空间');
  };

  const AppHeader = () => {
    const settingsMenu = (
      <Menu items={[
        { key: '1', label: '个人设置' }, 
        { key: '2', label: '账户偏好' }, 
        { key: '3', label: '通知设置' }
      ]} />
    );
    return (
      <Header className="codelab-header">
        <div className="header-left">
          <div className="logo">EduCode</div>
        </div>
        <div className="header-right">
          <Space size="middle">
            <Dropdown overlay={settingsMenu} trigger={['click']}>
              <Button type="text" icon={<SettingOutlined />} />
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
        <Tabs 
          className="main-tabs"
          activeKey={activeTab} 
          onChange={setActiveTab}
          tabBarExtraContent={
            activeTab === 'courses' ? (
              <Button 
                type="primary" 
                icon={<PlusOutlined />}
                onClick={handleAddNewWorkspaceClick}
              >
                新建课程
              </Button>
            ) : null
          }
        >
          <TabPane tab="课程列表" key="courses">
            <CourseList
              courses={courses} 
              onSelectCourseAction={handleCourseAction} 
            />
          </TabPane>
          <TabPane tab="我的容器" key="workspaces">
            <ContainerList 
              containers={containers} 
              setContainers={setContainers}
            />
          </TabPane>
        </Tabs>
      </Content>
    </Layout>
  );
};

export default CodeLab;
