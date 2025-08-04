import { ProDescriptions } from '@ant-design/pro-components';
import { Input, Tooltip, Tag, message, Button } from 'antd';
import { useNavigate } from 'react-router-dom';
import { PlusOutlined } from '@ant-design/icons';
import { useRef, useEffect, useState } from 'react';

// 容器状态类型定义
type ContainerStatus = 'running'|'stopped'|'restarting'|'exited';

// 容器信息接口
interface ContainerInfo {
  id: string;
  name: string;
  status: ContainerStatus;
  createdAt: string;
  lastRunAt?: string;
  lastRunAgo?: string;
  description?: string;
}

interface ContainerListProps {
  containers: ContainerInfo[];
  setContainers: (containers: ContainerInfo[]) => void;
}

const ContainerList = ({ containers, setContainers }: ContainerListProps) => {
  const navigate = useNavigate();
  const actionRef = useRef<any>();
  const [lastListHash, setLastListHash] = useState('');
  const pollTimer = useRef<number | null>(null);

  //获取容器列表
  const fetchContainers = async () => {
    try {
      const response = await fetch('http://localhost:8000/workspaces', {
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

  // 新增：生成列表的唯一哈希值（用于对比变化）
  const getListHash = (list: ContainerInfo[]) => {
    //将列表转换为字符串并生成简单哈希，检测内容变化
    return JSON.stringify(list.map(item => item.id + item.status));
  };

  //新增：监控列表变化的副作用
  useEffect(() => {
    // 计算当前列表的哈希值
    const currentHash = getListHash(containers);
    //如果和上一次不同，说明列表有变化
    if (currentHash !== lastListHash) {
      console.log('容器列表发生变化，自动刷新最新状态');
      setLastListHash(currentHash);
      //立即拉取最新状态（确保和后端同步）
      fetchContainers();
    }
  }, [containers]); // 监听containers状态变化
  
  //轮询
  useEffect(() => {
    //自动拉取
    pollTimer.current = setInterval(() => {
      console.log('定时同步容器列表');
      fetchContainers();
    }, 30000);

    // 组件卸载时清除定时器
    return () => {
      if (pollTimer.current) {
        clearInterval(pollTimer.current);
      }
    };
  }, []);


  //进入容器 待修改
  const handleViewAssignment = () => {
    navigate('/code/${id}');
  };
  
  const statusEnum: Record<ContainerStatus, { text: string; color: string }> = {
    running: { text: '运行中', color: 'green' },
    stopped: { text: '已停止', color: 'red' },
    restarting: { text: '重启中', color: 'blue' },
    exited: { text: '已退出', color: 'gray' }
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
  
  const startContainer = async(id: string) => {
    try{
      const response = await fetch(`http://localhost:8000/workspaces/${id}/start`,{
        method:'POST',
        credentials:'include',
        headers:{'Content-Type':'application/json'},
      });

      if(!response.ok) throw new Error('启动失败');
      const data = await response.json();
      if(data.code === 0){
        setContainers(containers.map(container => 
          container.id === id ? {...container,status : "running" } : container
        ));
        message.success('容器已启动');
      }else{
        message.error(data.message || '启动失败');
      }
    }catch(error){
      console.error('启动容器错误:', error);
      message.error('启动容器失败');
    }
  };
  
  //待修
  const stopContainer = async (id: string) => {
    try {
      const response = await fetch(`http://localhost:8000/workspaces/${id}/stop`, {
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
  //待修
  const restartContainer = async (id: string) => {
    try {
      setContainers(containers.map(container => 
        container.id === id ? { ...container, status: "restarting" } : container
      ));

      const response = await fetch(`http://localhost:8000/workspaces/${id}/restart`, {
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
      const response = await fetch(`http://localhost:8000/workspaces/${id}`, {
        method: 'DELETE',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
      });

      if (!response.ok) throw new Error('删除失败');
      const data = await response.json();
      if (data.code === 0) {
        //删除后更新本地状态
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
  //待修
  const updateContainer = async (id: string, key: keyof ContainerInfo, value: any) => {
    try {
      const response = await fetch(`http://localhost:8000/workspaces/${id}`, {
        method: 'PUT',
        credentials: 'include',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ [key]: value }),
      });

      if (!response.ok) throw new Error('更新失败');
      const data = await response.json();
      if (data.code === 0) {
        setContainers(containers.map(container => 
          container.id === id ? { ...container, [key]: value } : container
        ));
        message.success('容器信息已更新');
      } else {
        message.error(data.message || '更新失败');
      }
    } catch (error) {
      console.error('更新容器错误:', error);
      message.error('更新容器信息失败');
    }
  };
  //创建新容器
  const addNewContainer = async () => {
    try {
      const pvcName = `pvc-${Date.now()}`;
      
      const newContainerData = {
        workspaceName: `新容器 ${containers.length + 1}`,
        image: "192.168.100.190:5000/educode:latest",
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
            storageClassName: "kadalu.gluster-pool",
            accessMode: "ReadWriteOnce",
            mountPath: "/home/ubuntu/meow"
          }
        ]
      };

      const response = await fetch('http://localhost:8000/workspaces', {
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

  useEffect(() => {
    fetchContainers(); 
  }, []); 

  return (
    <div className="container-list">
      <div className="list-header">
        <h2>容器列表</h2>
        <Button 
          type="primary" 
          icon={<PlusOutlined />}
          onClick={addNewContainer}
        >
          添加新容器
        </Button>
      </div>
      
      <div className="containers-grid">
        {containers.map(container => {
          const lastRunAgo = calculateTimeAgo(container.lastRunAt);
          
          return (
            <div key={container.id} className="container-card">
              <ProDescriptions
                actionRef={actionRef}
                column={1}
                title={container.name}
                dataSource={container}
                style={{ background: '#fff', borderRadius: 8, padding: 16 }}
                editable={{
                  onSave: async (keypath, newInfo, originRow) => {
                    updateContainer(container.id, keypath as keyof ContainerInfo, newInfo[keypath]);
                    return true;
                  }
                }}
                extra={
                  <div className="action-buttons">
                    {container.status === 'running' ? (
                      <Button 
                        type="link" 
                        danger
                        onClick={() => stopContainer(container.id)}
                      >
                        停止
                      </Button>
                    ) : (
                      <Button 
                        type="link" 
                        onClick={() => startContainer(container.id)}
                      >
                        启动
                      </Button>
                    )}
                    
                    <Button 
                      type="link" 
                      onClick={handleViewAssignment}
                    >
                      进入
                    </Button>

                    <Button 
                      type="link" 
                      danger
                      onClick={() => deleteContainer(container.id)}
                    >
                      删除
                    </Button>
                  </div>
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
                  dataIndex="lastRunAgo"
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
    </div>
  );
};

export default ContainerList;