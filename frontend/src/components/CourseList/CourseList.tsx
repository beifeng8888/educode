// src/CourseList.tsx

import { Button, Typography, Dropdown, Menu, Space } from 'antd';
import { DownOutlined } from '@ant-design/icons';
import './CourseList.css';  

const { Title } = Typography;

interface CourseListProps {
  courses: Course[];
  onSelectCourseAction: (action: 'create' | 'docs', course: Course) => void;
}

export interface Course {
  key: string;
  name: string;
}

const handleAddCourseClick = () => {
    //暂无实现
  };

const CourseList = ({ courses, onSelectCourseAction }: CourseListProps) => {
  //每个课程的下拉菜单
  const generateMenu = (course: Course) => (
    <Menu
      onClick={({ key }) => onSelectCourseAction(key as 'create' | 'docs', course)}
      items={[
        {
          key: 'create',
          label: '创建开发环境',
        },
        {
          key: 'docs',
          label: '查看文档',
        },
      ]}
    />
  );

  return (
    <div className="course-selection-container">
      <Title level={4}>课程列表</Title>
      <div className="course-dropdowns-wrapper">
        {courses.map((course) => (
          <Dropdown key={course.key} overlay={generateMenu(course)} trigger={['hover']}>
            <Button className="course-dropdown-button">
              <Space>
                {course.name}
                <DownOutlined />
              </Space>
            </Button>
          </Dropdown>
          
        ))}
        <Button
          className="course-dropdown-button add-course-button"
          onClick={handleAddCourseClick}
        >
          添加课程
        </Button>
      </div>
    </div>
  );
};

export default CourseList;