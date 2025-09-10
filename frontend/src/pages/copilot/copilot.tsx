import {
  AppstoreAddOutlined,
  CloseOutlined,
  CloudUploadOutlined,
  CommentOutlined,
  CopyOutlined,
  DislikeOutlined,
  LikeOutlined,
  OpenAIFilled,
  PaperClipOutlined,
  PlusOutlined,
  ProductOutlined,
  ReloadOutlined,
  ScheduleOutlined,
} from '@ant-design/icons';
import {
  Attachments,
  type AttachmentsProps,
  Bubble,
  Conversations,
  Prompts,
  Sender,
  Suggestion,
} from '@ant-design/x';
import type { Conversation } from '@ant-design/x/es/conversations';
import { Button, Popover, Space, Spin, message } from 'antd';
import type { GetProp, GetRef } from 'antd/lib';
import dayjs from 'dayjs';
import { useEffect, useRef, useState } from 'react';
import { useParams } from 'react-router-dom';
import './copilot.css';

const MOCK_SESSION_LIST = [
  {
    key: '5',
    label: '新会话',
    group: '今天',
  },
  {
    key: '4',
    label: 'TypeScript 5.0有哪些新特性？',
    group: '今天',
  },
  {
    key: '3',
    label: 'TypeScript泛型的使用场景',
    group: '今天',
  },
  {
    key: '2',
    label: '如何配置TypeScript项目？',
    group: '昨天',
  },
  {
    key: '1',
    label: 'TypeScript和JavaScript的区别',
    group: '昨天',
  },
];

const MOCK_SUGGESTIONS = [
  { label: '写一个TypeScript函数', value: 'function' },
  { label: '解释TypeScript接口', value: 'interface' },
  {
    label: 'TypeScript高级特性',
    value: 'advanced',
    icon: <OpenAIFilled />,
    children: [
      { label: '装饰器', value: 'decorator' },
      { label: '命名空间', value: 'namespace' },
    ],
  },
];

const MOCK_QUESTIONS = [
  'TypeScript 5.0有哪些新特性？',
  '如何配置tsconfig.json？',
  'TypeScript泛型的最佳实践',
];

const AGENT_PLACEHOLDER = '正在生成相关内容，请稍候...';

interface CopilotProps {
  copilotOpen: boolean;
  setCopilotOpen: (open: boolean) => void;
}

const Copilot = (props: CopilotProps) => {
  const { copilotOpen, setCopilotOpen } = props;
  const attachmentsRef = useRef<GetRef<typeof Attachments>>(null);

  const [messageHistory, setMessageHistory] = useState<Record<string, any>>({});
  const [sessionList, setSessionList] = useState<Conversation[]>(MOCK_SESSION_LIST);
  const [curSession, setCurSession] = useState(sessionList[0].key);
  const [attachmentsOpen, setAttachmentsOpen] = useState(false);
  const [files, setFiles] = useState<GetProp<AttachmentsProps, 'items'>>([]);
  const [inputValue, setInputValue] = useState('');

  // --- 核心改动：手动管理 messages 和 loading 状态 ---
  const [messages, setMessages] = useState<any[]>([]); 
  const [loading, setLoading] = useState(false);

  // --- 核心改动：新的 handleUserSubmit 函数，使用 fetch 调用本地 API ---
  const handleUserSubmit = async (val: string) => {
    if (!val.trim() || loading) return;

    const userMessage = { message: { content: val, role: 'user' }, status: 'done' };
    setMessages(prev => [...prev, userMessage]);
    setLoading(true);
    setInputValue('');

    const assistantPlaceholder = { 
      message: { content: '', role: 'assistant' }, 
      status: 'loading' 
    };
    setMessages(prev => [...prev, assistantPlaceholder]);

    try {
      const response = await fetch('http://127.0.0.1:5001/chat', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ question: val }),
      });

      if (!response.ok) {
        throw new Error(`HTTP 错误! 状态: ${response.status}`);
      }

      const data = await response.json();
      
      const assistantMessage = { 
        message: { content: data.answer || "未能获取到回答。", role: 'assistant' }, 
        status: 'done' 
      };

      setMessages(prev => [...prev.slice(0, -1), assistantMessage]);

    } catch (error) {
      console.error("调用API失败:", error);
      const errorMessage = { 
        message: { content: '请求失败，请检查智能体服务是否正常运行。', role: 'assistant' }, 
        status: 'error' 
      };
      setMessages(prev => [...prev.slice(0, -1), errorMessage]);
    } finally {
      setLoading(false);
      // 更新会话标题
      if (sessionList.find((i) => i.key === curSession)?.label === '新会话') {
        setSessionList(
          sessionList.map((i) => (i.key !== curSession ? i : { ...i, label: val?.slice(0, 20) })),
        );
      }
    }
  };

  const onPasteFile = (_: File, files: FileList) => {
    for (const file of files) {
      attachmentsRef.current?.upload(file);
    }
    setAttachmentsOpen(true);
  };

  const chatHeader = (
    <div className="chat-header">
      <div className="header-title">✨ Copilot</div>
      <Space size={0}>
        <Button
          type="text"
          icon={<PlusOutlined />}
          onClick={() => {
            if (loading) {
              message.error('请求正在进行中，请稍候...');
              return;
            }
            if (messages?.length) {
              const timeNow = dayjs().valueOf().toString();
              setSessionList([{ key: timeNow, label: '新会话', group: '今天' }, ...sessionList]);
              setCurSession(timeNow);
              setMessages([]); // 清空消息
            } else {
              message.error('这已经是一个新会话了。');
            }
          }}
          className="header-button"
        />
        <Popover
          placement="bottom"
          styles={{ body: { padding: 0, maxHeight: 600 } }}
          content={
            <Conversations
              items={sessionList?.map((i) =>
                i.key === curSession ? { ...i, label: `[当前] ${i.label}` } : i,
              )}
              activeKey={curSession}
              groupable
              onActiveChange={(val) => {
                setCurSession(val);
                setMessages(messageHistory?.[val] || []);
              }}
              styles={{ item: { padding: '0 8px' } }}
              className="conversations"
            />
          }
        >
          <Button type="text" icon={<CommentOutlined />} className="header-button" />
        </Popover>
        <Button
          type="text"
          icon={<CloseOutlined />}
          onClick={() => setCopilotOpen(false)}
          className="header-button"
        />
      </Space>
    </div>
  );

  const chatList = (
    <div className="chat-list">
      {messages?.length ? (
        <Bubble.List
          style={{ height: '100%', paddingInline: 16 }}
          items={messages?.map((i) => ({
            ...i.message,
            classNames: {
              content: i.status === 'loading' ? 'loading-message' : '',
            },
            typing: i.status === 'loading' ? { step: 5, interval: 20, suffix: <>💗</> } : false,
          }))}
          roles={{
            assistant: {
              placement: 'start',
              footer: (
                <div style={{ display: 'flex' }}>
                  <Button type="text" size="small" icon={<ReloadOutlined />} />
                  <Button type="text" size="small" icon={<CopyOutlined />} />
                  <Button type="text" size="small" icon={<LikeOutlined />} />
                  <Button type="text" size="small" icon={<DislikeOutlined />} />
                </div>
              ),
              loadingRender: () => (
                <Space>
                  <Spin size="small" />
                  {AGENT_PLACEHOLDER}
                </Space>
              ),
            },
            user: { placement: 'end' },
          }}
        />
      ) : (
        <>
          <Prompts
            vertical
            title="我可以帮助您解决以下问题："
            items={MOCK_QUESTIONS.map((i) => ({ key: i, description: i }))}
            onItemClick={(info) => handleUserSubmit(info?.data?.description as string)}
            style={{ marginInline: 16 }}
            styles={{ title: { fontSize: 14 } }}
          />
        </>
      )}
    </div>
  );

  const sendHeader = (
    <Sender.Header
      title="上传文件"
      styles={{ content: { padding: 0 } }}
      open={attachmentsOpen}
      onOpenChange={setAttachmentsOpen}
      forceRender
    >
      <Attachments
        ref={attachmentsRef}
        beforeUpload={() => false}
        items={files}
        onChange={({ fileList }) => setFiles(fileList)}
        placeholder={(type) =>
          type === 'drop'
            ? { title: '拖放.ts文件到这里' }
            : {
                icon: <CloudUploadOutlined />,
                title: '上传TypeScript文件',
                description: '点击或拖拽.ts文件到此处上传',
              }
        }
      />
    </Sender.Header>
  );

  const chatSender = (
    <div className="chat-send">
      <div className="send-action">
        <Button
          icon={<ScheduleOutlined />}
          onClick={() => handleUserSubmit('TypeScript 5.0有哪些新特性？')}
        >
          新特性
        </Button>
        <Button
          icon={<ProductOutlined />}
          onClick={() => handleUserSubmit('如何配置tsconfig.json？')}
        >
          配置指南
        </Button>
        <Button icon={<AppstoreAddOutlined />}>更多问题</Button>
      </div>

      <Suggestion items={MOCK_SUGGESTIONS} onSelect={(itemVal) => setInputValue(`[${itemVal}]:`)}>
        {({ onTrigger, onKeyDown }) => (
          <Sender
            loading={loading}
            value={inputValue}
            onChange={(v) => {
              onTrigger(v === '/');
              setInputValue(v);
            }}
            onSubmit={() => handleUserSubmit(inputValue)}
            onCancel={() => {
              // 你可以在这里添加中止请求的逻辑
              console.log('Cancel requested');
            }}
            allowSpeech
            placeholder="输入问题"
            onKeyDown={onKeyDown}
            header={sendHeader}
            prefix={
              <Button
                type="text"
                icon={<PaperClipOutlined style={{ fontSize: 18 }} />}
                onClick={() => setAttachmentsOpen(!attachmentsOpen)}
              />
            }
            onPasteFile={onPasteFile}
            actions={(_, info) => {
              const { SendButton, LoadingButton, SpeechButton } = info.components;
              return (
                <div style={{ display: 'flex', alignItems: 'center', gap: 4 }}>
                  <SpeechButton className="speech-button" />
                  {loading ? <LoadingButton type="default" /> : <SendButton type="primary" />}
                </div>
              );
            }}
          />
        )}
      </Suggestion>
    </div>
  );

  useEffect(() => {
    if (messages?.length) {
      setMessageHistory((prev) => ({
        ...prev,
        [curSession]: messages,
      }));
    }
  }, [messages, curSession]);

  return (
    <div className="copilot-chat" style={{ width: copilotOpen ? 400 : 0 }}>
      {chatHeader}
      {chatList}
      {chatSender}
    </div>
  );
};

const CopilotDemo = () => {
  const { id: containerId } = useParams();
  const [copilotOpen, setCopilotOpen] = useState(true);
  const codeServerUrl = `/proxy/${containerId}/8080/`;

  return (
    <div className="copilot-wrapper">
      <div className="workarea">
        <div className="workarea-header">
          <div className="workarea-header-title">
            <img
              src="https://mdn.alipayobjects.com/huamei_iwk9zp/afts/img/A*eco6RrQhxbMAAAAAAAAAAAAADgCCAQ/original"
              draggable={false}
              alt="logo"
              width={24}
              height={24}
            />
            <span>Educode</span>
          </div>
          {!copilotOpen && (
            <div onClick={() => setCopilotOpen(true)} className="workarea-header-button">
              <span>AI Copilot</span>
            </div>
          )}
        </div>

        <div className="workarea-body">
          <div className="body-content">
            <iframe
              src={codeServerUrl}
              height="100%"
              width="100%"
              style={{
                border: 'none',
                overflow: 'hidden',
              }}
              allow="clipboard-read;clipboard-write"
              data-communication="postmessage"
              referrerPolicy="strict-origin-when-cross-origin"
              loading="eager"
            />
          </div>
        </div>
      </div>

      <Copilot copilotOpen={copilotOpen} setCopilotOpen={setCopilotOpen} />
    </div>
  );
};

export default CopilotDemo;