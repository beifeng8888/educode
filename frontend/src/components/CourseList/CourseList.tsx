import { Card, Button, Typography, Tag, Space } from 'antd';
import { RocketOutlined, ReadOutlined } from '@ant-design/icons';
import { useMemo } from 'react'; 
import './CourseList.css';

const { Title, Paragraph } = Typography;

export interface Course {
  key: string;
  name: string;
  description: string;
  tags: string[];
}
export interface RichCourse extends Course {
  icon: React.ReactNode;
  color: string;
}
interface CourseListProps {
  courses: RichCourse[];
  onSelectCourseAction: (action: 'create' | 'docs', course: RichCourse) => void;
}

const colorPalette = [
  'magenta', 'red', 'volcano', 'orange', 'gold', 'lime', 'green', 'cyan',
  'blue', 'geekblue', 'purple', '#2db7f5', '#87d068', '#108ee9', '#f50',
  '#fa541c', '#eb2f96', '#722ed1', '#2f54eb', '#faad14'
];

const CourseList = ({ courses, onSelectCourseAction }: CourseListProps) => {

  const getTagColor = useMemo(() => {
    const tagColorMap = new Map<string, string>();
    let colorIndex = 0;

    return (tag: string) => {
      if (tagColorMap.has(tag)) {
        return tagColorMap.get(tag);
      }
      const color = colorPalette[colorIndex % colorPalette.length];
      tagColorMap.set(tag, color);
      colorIndex++;
      return color;
    };
  }, [courses]);

  return (
    <div className="course-list-container">
      <div className="course-grid">
        {courses.map((course) => (
          <Card key={course.key} hoverable className="course-card-new">
            <Title level={5} className="course-title">{course.name}</Title>
            <Paragraph type="secondary" className="course-description" ellipsis={{ rows: 2 }}>
              {course.description || '暂无描述'}
            </Paragraph>
            <div className="course-tags">
              <span className="tag-label">标签:</span>
              <Space size={[0, 8]} wrap>
                {course.tags.map((tag) => (
                  <Tag color={getTagColor(tag)} key={tag}>{tag}</Tag>
                ))}
              </Space>
            </div>
            <div className="course-actions">
              <Button 
                type="primary" 
                icon={<RocketOutlined />} 
                onClick={() => onSelectCourseAction('create', course)}
              >
                启动实训
              </Button>
              <Button icon={<ReadOutlined />} onClick={() => onSelectCourseAction('docs', course)}>
                查看教程
              </Button>
            </div>
          </Card>
        ))}
      </div>
    </div>
  );
};

export default CourseList;