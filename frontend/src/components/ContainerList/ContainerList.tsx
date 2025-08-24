import { ProDescriptions } from '@ant-design/pro-components';
import { 
  Input, 
  Tooltip, 
  Tag, 
  message, 
  Button,
  Empty,
  Space,
  Popconfirm,
  Typography,
  Spin
} from 'antd';
import { useNavigate } from 'react-router-dom';
import { 
  PlayCircleOutlined,
  StopOutlined,
  CodeOutlined,
  DeleteOutlined,
  ExclamationCircleOutlined,
  EditOutlined
} from '@ant-design/icons';
import { useRef, useState } from 'react';
import { fetchWithAuth } from '../../utils/api';

const { Text, Title } = Typography;

type ContainerStatus = 'running' | 'stopped' | 'restarting' | 'exited' | 'creating' | 'stopping';

interface ContainerInfo {
  id: string;
  name: string;
  status: ContainerStatus;
  createdAt: string;
  lastRunAt?: string | null;
  description?: string;
  tags?: string[];
}

interface ContainerListProps {
  containers: ContainerInfo[];
  setContainers: (updater: (prevContainers: ContainerInfo[]) => ContainerInfo[]) => void;
}

const ContainerList = ({ containers, setContainers }: ContainerListProps) => {
  const navigate = useNavigate();
  const actionRef = useRef<any>();
  const [loadingStates, setLoadingStates] = useState<Record<string, boolean>>({});

  const startContainer = async (id: string) => {
    setContainers(prevContainers =>
      prevContainers.map(container =>
        container.id === id ? { ...container, status: 'restarting' } : container
      )
    );
    
    console.log(`Simulating start for container ${id}, waiting 2 seconds...`);
    await new Promise(resolve => setTimeout(resolve, 2000));
    console.log('Simulated delay finished.');

    message.success(`容器 ${id} 已成功启动`);
    setContainers(prevContainers =>
      prevContainers.map(container =>
        container.id === id ? { ...container, status: 'running' } : container
      )
    );
  };

  const stopContainer = async (id: string) => {
    setContainers(prevContainers =>
      prevContainers.map(container =>
        container.id === id ? { ...container, status: 'stopping' } : container
      )
    );

    console.log(`Simulating stop for container ${id}, waiting 2 seconds...`);
    await new Promise(resolve => setTimeout(resolve, 2000));
    console.log('Simulated delay finished.');

    message.success(`容器 ${id} 已停止运行`);
    setContainers(prevContainers =>
      prevContainers.map(container =>
        container.id === id ? { ...container, status: 'stopped' } : container
      )
    );
  };

  const deleteContainer = async (id: string) => {
    try {
      const response = await fetchWithAuth(`/api/v1/workspaces/${id}`, {
        method: 'DELETE',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });
      const data = await response.json();
      if (data.code === 0) {
        message.success('容器已删除');
        setContainers(prev => prev.filter(c => c.id !== id));
      } else {
        message.error(data.message || '删除失败');
      }
    } catch (error) {
      console.error('删除容器错误:', error);
      message.error('删除容器失败');
    }
  };

  const updateContainer = async (id: string, key: 'name' | 'description', value: string) => {
    try {
      const endpoint = `/api/v1/workspaces/${id}`;
      const body = key === 'name' 
        ? { workspaceName: value } 
        : { description: value };

      const response = await fetchWithAuth(endpoint, {
        method: 'PATCH',
        credentials: 'include',
        headers: {
          'Content-Type': 'application/json',
          'Accept': 'application/json',
        },
        body: JSON.stringify(body),
      });

      if (!response.ok) {
        const error = await response.json().catch(() => ({}));
        throw new Error(error.message || `HTTP error! status: ${response.status}`);
      }
      return true;
    } catch (error) {
      console.error(`Failed to update ${key}:`, error);
      throw error;
    }
  };
  
  const calculateTimeAgo = (timestamp?: string | null) => {
    if (!timestamp) return '从未运行';
    const now = new Date();
    const lastRun = new Date(timestamp);
    const diffMs = now.getTime() - lastRun.getTime();
    const diffMins = Math.floor(diffMs / (1000 * 60));
    if (diffMins < 1) return '刚刚';
    if (diffMins < 60) return `${diffMins}分钟前`;
    const diffHours = Math.floor(diffMins / 60);
    if (diffHours < 24) return `${diffHours}小时前`;
    const diffDays = Math.floor(diffHours / 24);
    return `${diffDays}天前`;
  };

  const statusEnum: Record<ContainerStatus, { text: string; color: string }> = {
    running: { text: '运行中', color: 'green' },
    stopped: { text: '已停止', color: 'red' },
    restarting: { text: '重启中', color: 'blue' },
    exited: { text: '已退出', color: 'gray' },
    creating: { text: '创建中', color: 'gold' },
    stopping: { text: '停止中', color: 'blue' }
  };

  const handleTitleSave = async (id: string, newName: string) => {
    if (!newName.trim()) {
      message.error('名称不能为空');
      return;
    }
    setLoadingStates(prev => ({ ...prev, [id]: true }));
    try {
      await updateContainer(id, 'name', newName);
      setContainers(prev =>
        prev.map(c => (c.id === id ? { ...c, name: newName } : c))
      );
      message.success('名称更新成功');
    } catch (error) {
      message.error('名称更新失败');
    } finally {
      setLoadingStates(prev => ({ ...prev, [id]: false }));
    }
  };

  const handleEnterDevEnv = (containerId: string) => {
    const devEnvUrl = `${window.location.origin}/code/${containerId}`;
    window.open(devEnvUrl, '_blank', 'noopener noreferrer');
    message.success(`正在打开「${containers.find(c => c.id === containerId)?.name || '未知容器'}」的开发环境`);
  };

  return (
    <div className="container-list" style={{ padding: 16 }}>
      
      {containers.length === 0 ? (
        <Empty image={Empty.PRESENTED_IMAGE_SIMPLE} description="暂无工作空间，请通过左侧课程列表添加" />
      ) : (
        <div className="containers-grid" style={{ 
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fill, minmax(320px, 1fr))',
          gap: 30
        }}>
          {containers.map(container => (
              <div key={container.id} className="container-card" style={{ 
                background: '#fff',
                borderRadius: 8,
                boxShadow: '0 1px 2px 0 rgba(0, 0, 0, 0.03)',
                overflow: 'hidden',
                padding: '24px 24px 10px'
              }}>
                <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
                  <Title
                    level={5}
                    editable={ loadingStates[container.id] || container.status === 'creating' ? false : {
                      icon: <EditOutlined style={{ color: 'black' }}/>,
                      tooltip: '编辑名称',
                      onChange: (value) => handleTitleSave(container.id, value),
                    }}
                    style={{ margin: 0, flexGrow: 1 }}
                  >
                    {container.name}
                  </Title>
                  <Space size="small" style={{ marginLeft: 8 }}>
                    {container.status === 'creating' ? (
                      <Tooltip title="容器正在创建中，请等待...">
                        <Spin />
                      </Tooltip>
                    ) : (container.status === 'running' || container.status === 'stopping') ? (
                      <Tooltip title="停止容器">
                        <Button 
                          danger 
                          size="small" 
                          icon={<StopOutlined />} 
                          loading={container.status === 'stopping'}
                          onClick={(e) => { e.stopPropagation(); stopContainer(container.id); }} 
                        />
                      </Tooltip>
                    ) : (
                      <Tooltip title="启动容器">
                        <Button 
                          type="primary" 
                          size="small" 
                          icon={<PlayCircleOutlined />} 
                          loading={container.status === 'restarting'}
                          onClick={(e) => { e.stopPropagation(); startContainer(container.id); }} 
                        />
                      </Tooltip>
                    )}
                    
                    <Tooltip title="进入开发环境">
                      <Button 
                        type="primary" 
                        size="small" 
                        icon={<CodeOutlined />} 
                        disabled={container.status !== 'running'} 
                        onClick={(e) => { 
                          e.stopPropagation(); 
                          handleEnterDevEnv(container.id);
                        }} 
                      />
                    </Tooltip>

                    <Popconfirm
                      title="确定要删除此容器吗？"
                      icon={<ExclamationCircleOutlined style={{ color: '#ff4d4f' }} />}
                      disabled={['creating', 'stopping', 'restarting'].includes(container.status)}
                      onConfirm={(e) => { e?.stopPropagation(); deleteContainer(container.id); }}
                      onCancel={(e) => e?.stopPropagation()}
                      okText="删除"
                      cancelText="取消"
                      okButtonProps={{ danger: true }}
                    >
                      <Tooltip title="删除容器">
                        <Button 
                          danger 
                          size="small" 
                          icon={<DeleteOutlined />} 
                          disabled={['creating', 'stopping', 'restarting'].includes(container.status)} 
                          onClick={(e) => e.stopPropagation()} 
                        />
                      </Tooltip>
                    </Popconfirm>
                  </Space>
                </div>
                <ProDescriptions
                  actionRef={actionRef}
                  column={1}
                  dataSource={container}
                  style={{ flex: 1, paddingTop: '10px', paddingBottom: '10px' }}
                  labelStyle={{ paddingBottom: '4px' }} 
                  contentStyle={{ paddingBottom: '4px' }} 
                  editable={ container.status !== 'creating' ? {
                    onSave: async (keypath, newInfo) => {
                      if (keypath === 'description') {
                        await updateContainer(container.id, 'description', newInfo.description || '');
                        setContainers(containers => containers.map(c => c.id === container.id ? { ...c, description: newInfo.description } : c));
                      }
                      return true;
                    }
                  } : false }
                >
                  <ProDescriptions.Item label="ID" dataIndex="id" copyable editable={false} />
                  <ProDescriptions.Item
                    label="状态"
                    dataIndex="status"
                    editable={false}
                    render={(text) => (<Tag color={statusEnum[text as ContainerStatus]?.color}>{statusEnum[text as ContainerStatus]?.text}</Tag>)}
                  />
                  <ProDescriptions.Item label="创建时间" dataIndex="createdAt" valueType="dateTime" editable={false} />
                  <ProDescriptions.Item
                    label="上次运行时间"
                    dataIndex="lastRunAt"
                    render={() => <Tag color={calculateTimeAgo(container.lastRunAt) === '从未运行' ? 'orange' : 'geekblue'}>{calculateTimeAgo(container.lastRunAt)}</Tag>}
                    editable={false}
                  />
                  <ProDescriptions.Item
                    label="描述"
                    dataIndex="description"
                    renderFormItem={() => <Input.TextArea placeholder="输入容器描述" rows={3} />}
                    render={(text, record, index, action) => (
                      <Tooltip title="点击编辑描述">
                        <div onClick={() => !['creating', 'stopping', 'restarting'].includes(container.status) && action?.startEditable('description')} style={{ cursor: !['creating', 'stopping', 'restarting'].includes(container.status) ? 'pointer' : 'default' }}>
                          {text || <span style={{ color: '#bfbfbf' }}>暂无描述</span>}
                        </div>
                      </Tooltip>
                    )}
                  />
                  <ProDescriptions.Item
                    label="绑定课程"
                    renderFormItem={() => <Input.TextArea placeholder="更换绑定课程" rows={3} />}
                    render={(text, record, index, action) => (
                      <Tooltip title="更换绑定课程">
                        暂无绑定
                      </Tooltip>
                    )}
                  />
                </ProDescriptions>
              </div>
            ))}
        </div>
      )}
    </div>
  );
};

export default ContainerList;