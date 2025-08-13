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
  Typography
} from 'antd';
import { useNavigate } from 'react-router-dom';
import { 
  PlusOutlined,
  PlayCircleOutlined,    // 启动
  StopOutlined,         // 停止
  RedoOutlined,       // 重启
  CodeOutlined,       // 进入
  DeleteOutlined,      // 删除
  ExclamationCircleOutlined
} from '@ant-design/icons';
import { useRef, useEffect, useState } from 'react';

const { Text } = Typography;

type ContainerStatus = 'running' | 'stopped' | 'restarting' | 'exited';

interface ContainerInfo {
  id: string;
  name: string;
  status: ContainerStatus;
  createdAt: string;
  lastRunAt?: string;
  description?: string;
  tags?: string[];
}

interface ContainerListProps {
  containers: ContainerInfo[];
  setContainers: (containers: ContainerInfo[]) => void;
}

const ContainerList = ({ containers, setContainers }: ContainerListProps) => {
  const navigate = useNavigate();
  const actionRef = useRef<any>();
  const pollTimer = useRef<NodeJS.Timeout | null>(null);

  const fetchContainers = async () => {
    try {
      const response = await fetch('/api/v1/workspaces', {
        method: 'GET',
        credentials: 'include',
      });
      const data = await response.json();
      if (data.code === 0 && data.data) {
        const formattedData = data.data.map((item: any) => ({
          id: item.id.toString(),
          name: item.workspaceName,
          status: item.status === 1 ? 'running' : 'stopped',
          createdAt: item.createdAt ? new Date(item.createdAt).toISOString() : new Date().toISOString(),
          description: item.description || "新创建的容器",
          tags: ["new"]
        }));
        setContainers(formattedData);
      } else {
        message.error(data.message || '获取容器列表失败');
      }
    } catch (error) {
      console.error('获取列表错误:', error);
      message.error('刷新列表失败');
    }
  };

  const startContainer = async (id: string) => {
    try {
      const response = await fetch(`/api/v1/workspaces/${id}/start`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });

      if (!response.ok) throw new Error('启动失败');
      const data = await response.json();
      if (data.code === 0) {
        setContainers(containers.map(container =>
          container.id === id ? { ...container, status: "running" } : container
        ));
        message.success('容器已启动');
      } else {
        message.error(data.message || '启动失败');
      }
    } catch (error) {
      console.error('启动容器错误:', error);
      message.error('启动容器失败');
    }
  };

  const stopContainer = async (id: string) => {
    try {
      const response = await fetch(`/api/v1/workspaces/${id}/stop`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });

      if (!response.ok) throw new Error('停止失败');
      const data = await response.json();
      if (data.code === 0) {
        setContainers(containers.map(container =>
          container.id === id ? { ...container, status: "stopped" } : container
        ));
        message.success('容器已停止');
      } else {
        message.error(data.message || '停止失败');
      }
    } catch (error) {
      console.error('停止容器错误:', error);
      message.error('停止容器失败');
    }
  };

  const restartContainer = async (id: string) => {
    try {
      setContainers(containers.map(container =>
        container.id === id ? { ...container, status: "restarting" } : container
      ));

      const response = await fetch(`/api/v1/workspaces/${id}/restart`, {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });

      if (!response.ok) throw new Error('重启失败');
      const data = await response.json();
      if (data.code === 0) {
        setContainers(containers.map(container =>
          container.id === id ? { ...container, status: "running" } : container
        ));
        message.success('容器已重启');
      } else {
        setContainers(containers.map(container =>
          container.id === id ? { ...container, status: "running" } : container
        ));
        message.error(data.message || '重启失败');
      }
    } catch (error) {
      console.error('重启容器错误:', error);
      message.error('重启容器失败');
    }
  };

  const deleteContainer = async (id: string) => {
    try {
      const response = await fetch(`/api/v1/workspaces/${id}`, {
        method: 'DELETE',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });

      if (!response.ok) throw new Error('删除失败');
      const data = await response.json();
      if (data.code === 0) {
        setContainers(containers.filter(container => container.id !== id));
        message.success('容器已删除');
      } else {
        message.error(data.message || '删除失败');
      }
    } catch (error) {
      console.error('删除容器错误:', error);
      message.error('删除容器失败');
    }
  };

const updateContainer = async (id: string, key: keyof ContainerInfo, value: any) => {
  try {
    // 根据字段类型选择API端点
    const endpoint = key === 'name' 
      ? `/api/v1/workspaces/${id}/name` 
      : `/api/v1/workspaces/${id}/description`;

    // 构造符合后端结构的请求体
    const body = key === 'name'
      ? { id, WorkspaceName: value }  // 对应UpdateNameReq
      : { id, Description: value };   // 对应UpdateDesReq

    const response = await fetch(endpoint, {
      method: 'PUT',
      credentials: 'include',
      headers: { 
        'Content-Type': 'application/json',
        'Accept': 'application/json'
      },
      body: JSON.stringify(body)
    });

    if (!response.ok) {
      const error = await response.json().catch(() => ({}));
      throw new Error(error.message || `HTTP ${response.status}`);
    }
    return await response.json();
  } catch (error) {
    console.error(`更新${key}失败:`, error);
    throw error;
  }
};

  const addNewContainer = async () => {
    try {
      const pvcName = `pvc-${Date.now()}`;
      
      const newContainerData = {
        workspaceName: `新容器 ${containers.length + 1}`,
        image: "harbor.internal.115lab.club/workshop/codeserver:v2.0",
        resourceCpuMilli: 1000,
        resourceMemoryMb: 1024,
        resourceStorageGb: 8,
        envs: { "CODE_WORKDIR": "/home/ubuntu/meow" },
        description: "新创建的容器",
        pvcs: [
          {
            create: true,
            pvcName: pvcName,
            limitGb: 1,
            storageClassName: "openebs-hostpath",
            accessMode: "ReadWriteOnce",
            mountPath: "/home/ubuntu/meow"
          }
        ]
      };

      const response = await fetch('/api/v1/workspaces', {
        method: 'POST',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(newContainerData),
      });

      if (!response.ok) throw new Error('创建失败');
      const data = await response.json();
      if (data.code === 0 && data.data) {
        fetchContainers();
        message.success('新容器已添加');
      } else {
        message.error(data.message || '创建容器失败');
      }
    } catch (error) {
      console.error('添加容器错误:', error);
      message.error('添加新容器失败');
    }
  };

  const calculateTimeAgo = (timestamp?: string) => {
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

  useEffect(() => {
    fetchContainers();
    pollTimer.current = setInterval(fetchContainers, 30000);
    return () => {
      if (pollTimer.current) {
        clearInterval(pollTimer.current);
      }
    };
  }, []);

  const statusEnum: Record<ContainerStatus, { text: string; color: string }> = {
    running: { text: '运行中', color: 'green' },
    stopped: { text: '已停止', color: 'red' },
    restarting: { text: '重启中', color: 'blue' },
    exited: { text: '已退出', color: 'gray' }
  };

  return (
    <div className="container-list" style={{ padding: 16 }}>
      <div className="list-header" style={{ 
        display: 'flex', 
        justifyContent: 'space-between', 
        alignItems: 'center',
        marginBottom: 16 
      }}>
        <Text strong style={{ fontSize: 20 }}>工作空间列表</Text>
        <Button 
          type="primary" 
          icon={<PlusOutlined />}
          onClick={addNewContainer}
        >
          新建工作空间
        </Button>
      </div>
      
      {containers.length === 0 ? (
        <Empty
          image={Empty.PRESENTED_IMAGE_SIMPLE}
          description="暂无工作空间"
        >
          <Button type="primary" icon={<PlusOutlined />} onClick={addNewContainer}>
            创建第一个工作空间
          </Button>
        </Empty>
      ) : (
        <div className="containers-grid" style={{ 
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fill, minmax(320px, 1fr))',
          gap: 16
        }}>
          {containers.map(container => {
            const lastRunAgo = calculateTimeAgo(container.lastRunAt);
            
            return (
              <div key={container.id} className="container-card" style={{ 
                background: '#fff',
                borderRadius: 8,
                boxShadow: '0 1px 2px 0 rgba(0, 0, 0, 0.03)',
                overflow: 'hidden'
              }}>
                <ProDescriptions
                  actionRef={actionRef}
                  column={1}
                  title={container.name}
                  dataSource={container}
                  style={{ padding: 16 }}
                  editable={{
                    onSave: async (keypath, newInfo, originRow) => {
                      await updateContainer(container.id, keypath as keyof ContainerInfo, newInfo[keypath]);
                      return true;
                    }
                  }}
                  extra={
                    <Space size="small" style={{ marginLeft: 8 }}>
                      {container.status === 'running' ? (
                        <>
                          <Tooltip title="停止容器">
                            <Button 
                              danger 
                              size="small" 
                              icon={<StopOutlined />}
                              onClick={(e) => {
                                e.stopPropagation();
                                stopContainer(container.id);
                              }}
                            />
                          </Tooltip>
                          <Tooltip title="重启容器">
                            <Button 
                              size="small" 
                              icon={<RedoOutlined />}
                              onClick={(e) => {
                                e.stopPropagation();
                                restartContainer(container.id);
                              }}
                            />
                          </Tooltip>
                        </>
                      ) : (
                        <Tooltip title="启动容器">
                          <Button 
                            type="primary" 
                            size="small" 
                            icon={<PlayCircleOutlined />}
                            onClick={(e) => {
                              e.stopPropagation();
                              startContainer(container.id);
                            }}
                          />
                        </Tooltip>
                      )}
                      
                      <Tooltip title="进入开发环境">
                        <Button 
                          type="primary" 
                          size="small" 
                          icon={<CodeOutlined />}
                          onClick={(e) => {
                            e.stopPropagation();
                            navigate(`/code/${container.id}`);
                          }}
                        />
                      </Tooltip>

                      <Popconfirm
                        title="确定要删除此容器吗？"
                        icon={<ExclamationCircleOutlined style={{ color: '#ff4d4f' }} />}
                        onConfirm={(e) => {
                          e?.stopPropagation();
                          deleteContainer(container.id);
                        }}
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
                            onClick={(e) => e.stopPropagation()}
                          />
                        </Tooltip>
                      </Popconfirm>
                    </Space>
                  }
                >
                  <ProDescriptions.Item
                    label="容器ID"
                    dataIndex="id"
                    copyable
                    editable={false}
                  />
                  
                  <ProDescriptions.Item
                    label="名称"
                    dataIndex="name"
                    renderFormItem={() => (
                      <Input 
                        placeholder="输入容器名称" 
                        maxLength={24}
                      />
                    )}
                    render={(text, record, index, action) => (
                      <Tooltip title="点击编辑名称">
                        <div
                          onClick={() => {
                            action?.startEditable('name');
                          }}
                          style={{ cursor: 'pointer' }}
                        >
                          {text}
                        </div>
                      </Tooltip>
                    )}
                  />
                  
                  <ProDescriptions.Item
                    label="状态"
                    dataIndex="status"
                    editable={false}
                    render={(text) => (
                      <Tag color={statusEnum[text as ContainerStatus]?.color}>
                        {statusEnum[text as ContainerStatus]?.text}
                      </Tag>
                    )}
                  />
                  
                  <ProDescriptions.Item
                    label="创建时间"
                    dataIndex="createdAt"
                    valueType="dateTime"
                    editable={false}
                  />
                  
                  <ProDescriptions.Item
                    label="上次运行时间"
                    dataIndex="lastRunAt"
                    render={() => <Tag color={lastRunAgo === '从未运行' ? 'orange' : 'geekblue'}>{lastRunAgo}</Tag>}
                    editable={false}
                  />
                  
                  <ProDescriptions.Item
                    label="描述"
                    dataIndex="description"
                    renderFormItem={() => (
                      <Input.TextArea 
                        placeholder="输入容器描述"
                        rows={3}
                      />
                    )}
                    render={(text, record, index, action) => (
                      <Tooltip title="点击编辑描述">
                        <div
                          onClick={() => {
                            action?.startEditable('description');
                          }}
                          style={{ cursor: 'pointer' }}
                        >
                          {text || <span style={{ color: '#bfbfbf' }}>暂无描述</span>}
                        </div>
                      </Tooltip>
                    )}
                  />
                </ProDescriptions>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
};

export default ContainerList;