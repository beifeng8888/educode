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
  //Welcome,
  useXAgent,
  useXChat,
} from '@ant-design/x';
import type { Conversation } from '@ant-design/x/es/conversations';
import { Button, Popover, Space, Spin, message } from 'antd';
import type { GetProp, GetRef } from 'antd/lib'; 
import { createStyles } from 'antd-style';
import dayjs from 'dayjs';
import { useEffect, useRef, useState } from 'react';
//import { useLocation } from 'react-router-dom';
import { useParams } from 'react-router-dom';

type BubbleDataType = {
  role: string;
  content: string;
};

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

const useCopilotStyle = createStyles(({ token, css }) => {
  return {
    copilotChat: css`
      display: flex;
      flex-direction: column;
      background: ${token.colorBgContainer};
      color: ${token.colorText};
    `,
    chatHeader: css`
      height: 52px;
      box-sizing: border-box;
      border-bottom: 1px solid ${token.colorBorder};
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 0 10px 0 16px;
    `,
    headerTitle: css`
      font-weight: 600;
      font-size: 15px;
    `,
    headerButton: css`
      font-size: 18px;
    `,
    conversations: css`
      width: 300px;
      .ant-conversations-list {
        padding-inline-start: 0;
      }
    `,
    chatList: css`
      overflow: auto;
      padding-block: 16px;
      flex: 1;
    `,
    chatWelcome: css`
      margin-inline: 16px;
      padding: 12px 16px;
      border-radius: 2px 12px 12px 12px;
      background: ${token.colorBgTextHover};
      margin-bottom: 16px;
    `,
    loadingMessage: css`
      background-image: linear-gradient(90deg, #ff6b23 0%, #af3cb8 31%, #53b6ff 89%);
      background-size: 100% 2px;
      background-repeat: no-repeat;
      background-position: bottom;
    `,
    chatSend: css`
      padding: 12px;
    `,
    sendAction: css`
      display: flex;
      align-items: center;
      margin-bottom: 12px;
      gap: 8px;
    `,
    speechButton: css`
      font-size: 18px;
      color: ${token.colorText} !important;
    `,
  };
});

interface CopilotProps {
  copilotOpen: boolean;
  setCopilotOpen: (open: boolean) => void;
}

const Copilot = (props: CopilotProps) => {
  const { copilotOpen, setCopilotOpen } = props;
  const { styles } = useCopilotStyle();
  const attachmentsRef = useRef<GetRef<typeof Attachments>>(null);
  const abortController = useRef<AbortController>(null);

  const [messageHistory, setMessageHistory] = useState<Record<string, any>>({});
  const [sessionList, setSessionList] = useState<Conversation[]>(MOCK_SESSION_LIST);
  const [curSession, setCurSession] = useState(sessionList[0].key);
  const [attachmentsOpen, setAttachmentsOpen] = useState(false);
  const [files, setFiles] = useState<GetProp<AttachmentsProps, 'items'>>([]);
  const [inputValue, setInputValue] = useState('');

  const [agent] = useXAgent<BubbleDataType>({
    baseURL: 'https://api.x.ant.design/api/llm_siliconflow_deepSeek-r1-distill-1wen-7b',
    model: 'DeepSeek-R1-Distill-Qwen-7B',
    dangerouslyApiKey: 'Bearer sk-xxxxxxxxxxxxxxxxxxxx',
  });

  const loading = agent.isRequesting();

  const { messages, onRequest, setMessages } = useXChat({
    agent,
    requestFallback: (_, { error }) => {
      if (error.name === 'AbortError') {
        return {
          content: '请求已中止',
          role: 'assistant',
        };
      }
      return {
        content: '请求失败，请重试！',
        role: 'assistant',
      };
    },
    transformMessage: (info) => {
      const { originMessage, chunk } = info || {};
      let currentContent = '';
      let currentThink = '';
      try {
        if (chunk?.data && !chunk?.data.includes('DONE')) {
          const message = JSON.parse(chunk?.data);
          currentThink = message?.choices?.[0]?.delta?.reasoning_content || '';
          currentContent = message?.choices?.[0]?.delta?.content || '';
        }
      } catch (error) {
        console.error(error);
      }

      let content = '';

      if (!originMessage?.content && currentThink) {
        content = `<think>${currentThink}`;
      } else if (
        originMessage?.content?.includes('<think>') &&
        !originMessage?.content.includes('</think>') &&
        currentContent
      ) {
        content = `${originMessage?.content}</think>${currentContent}`;
      } else {
        content = `${originMessage?.content || ''}${currentThink}${currentContent}`;
      }

      return {
        content: content,
        role: 'assistant',
      };
    },
    resolveAbortController: (controller) => {
      abortController.current = controller;
    },
  });

  const handleUserSubmit = (val: string) => {
    onRequest({
      stream: true,
      message: { content: val, role: 'user' },
    });

    if (sessionList.find((i) => i.key === curSession)?.label === '新会话') {
      setSessionList(
        sessionList.map((i) => (i.key !== curSession ? i : { ...i, label: val?.slice(0, 20) })),
      );
    }
  };

  const onPasteFile = (_: File, files: FileList) => {
    for (const file of files) {
      attachmentsRef.current?.upload(file);
    }
    setAttachmentsOpen(true);
  };

  const chatHeader = (
    <div className={styles.chatHeader}>
      <div className={styles.headerTitle}>✨ Copilot</div>
      <Space size={0}>
        <Button
          type="text"
          icon={<PlusOutlined />}
          onClick={() => {
            if (agent.isRequesting()) {
              message.error(
                '请求正在进行中，您可以在请求完成后创建新会话或立即中止...',
              );
              return;
            }

            if (messages?.length) {
              const timeNow = dayjs().valueOf().toString();
              abortController.current?.abort();
              setTimeout(() => {
                setSessionList([
                  { key: timeNow, label: '新会话', group: '今天' },
                  ...sessionList,
                ]);
                setCurSession(timeNow);
                setMessages([]);
              }, 100);
            } else {
              message.error('这已经是一个新会话了。');
            }
          }}
          className={styles.headerButton}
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
              onActiveChange={async (val) => {
                abortController.current?.abort();
                setTimeout(() => {
                  setCurSession(val);
                  setMessages(messageHistory?.[val] || []);
                }, 100);
              }}
              styles={{ item: { padding: '0 8px' } }}
              className={styles.conversations}
            />
          }
        >
          <Button type="text" icon={<CommentOutlined />} className={styles.headerButton} />
        </Popover>
        <Button
          type="text"
          icon={<CloseOutlined />}
          onClick={() => setCopilotOpen(false)}
          className={styles.headerButton}
        />
      </Space>
    </div>
  );

  const chatList = (
    <div className={styles.chatList}>
      {messages?.length ? (
        <Bubble.List
          style={{ height: '100%', paddingInline: 16 }}
          items={messages?.map((i) => ({
            ...i.message,
            classNames: {
              content: i.status === 'loading' ? styles.loadingMessage : '',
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
            style={{
              marginInline: 16,
            }}
            styles={{
              title: { fontSize: 14 },
            }}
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
    <div className={styles.chatSend}>
      <div className={styles.sendAction}>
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
            onSubmit={() => {
              handleUserSubmit(inputValue);
              setInputValue('');
            }}
            onCancel={() => {
              abortController.current?.abort();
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
                  <SpeechButton className={styles.speechButton} />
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
  }, [messages]);

  return (
    <div className={styles.copilotChat} style={{ width: copilotOpen ? 400 : 0 }}>
      {chatHeader}
      {chatList}
      {chatSender}
    </div>
  );
};

const useWorkareaStyle = createStyles(({ token, css }) => {
  return {
    copilotWrapper: css`
      min-width: 1000px;
      height: 100vh;
      display: flex;
      background: ${token.colorBgLayout};
      overflow: hidden;  // 新增：防止外层滚动
    `,
    workarea: css`
      flex: 1;
      display: flex;
      flex-direction: column;
      overflow: hidden;  // 新增：防止内容溢出
    `,
    workareaHeader: css`
      height: 52px;
      min-height: 52px;  // 新增：固定高度
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 0 24px;
      border-bottom: 1px solid ${token.colorBorderSecondary};
      background: ${token.colorBgContainer};
    `,
    headerTitle: css`
      font-weight: 600;
      font-size: 16px;
      color: ${token.colorTextHeading};
      display: flex;
      align-items: center;
      gap: 8px;
    `,
    headerButton: css`
      background: ${token.colorPrimary};
      border-radius: 8px;
      height: 32px;
      width: 100px;
      display: flex;
      align-items: center;
      justify-content: center;
      color: #fff;
      cursor: pointer;
      font-size: 13px;
      font-weight: 500;
      transition: all 0.3s;
      border: none;
      &:hover {
        background: ${token.colorPrimaryHover};
        color: #fff;
      }
    `,
    workareaBody: css`
      flex: 1;
      padding: 4px;
      background: ${token.colorBgLayout};
      min-height: 0;
      overflow: hidden;  // 新增：防止内容区滚动
    `,
    bodyContent: css`
      height: 100%;
      background: ${token.colorBgContainer};
      border-radius: 12px;
      box-shadow: 0 1px 4px rgba(0, 0, 0, 0.05);
      border: 1px solid ${token.colorBorderSecondary};
      overflow: hidden;  // 修改：隐藏内部滚动条
    `,
    bodyText: css`
      color: ${token.colorText};
      padding: 8px;
    `,
  };
});

const CopilotDemo = () => {
  const { styles: workareaStyles } = useWorkareaStyle();
  const { id: containerId } = useParams();
  const [copilotOpen, setCopilotOpen] = useState(true);
  const codeServerUrl = `/apis/proxy/${containerId}/8080/`;

  return (
    <div className={workareaStyles.copilotWrapper}>
      <div className={workareaStyles.workarea}>
        <div className={workareaStyles.workareaHeader}>
          <div className={workareaStyles.headerTitle}>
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
            <div 
              onClick={() => setCopilotOpen(true)} 
              className={workareaStyles.headerButton}
            >
              <span>AI Copilot</span>
            </div>
          )}
        </div>
        
        <div className={workareaStyles.workareaBody}>
          <div className={workareaStyles.bodyContent}>
            <iframe
              src={codeServerUrl}
              height="100%"
              width="100%"
              style={{ 
                border: 'none',
                overflow: 'hidden'  // 新增：隐藏 iframe 内部滚动条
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