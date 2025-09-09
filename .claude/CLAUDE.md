# 项目开发规范

##  语言规范
- 所有对话和文档都使用中文
- 注释使用中文
- 错误提示使用中文
- 文档使用中文Markdown格式

## 代码规范
- 使用ESLint + Prettier + Stylelint（CSS/SCSS规范）
- ✨ Prettier统一配置（.prettierrc）：
    {
    "printWidth": 100,
    "tabWidth": 2,
    "useTabs": false,
    "singleQuote": true,
    "semi": false,
    "trailingComma": "none"
    }
- 函数采用小驼峰命名
- 组件采用大驼峰命名
- 常量使用全大写下划线分隔
- ✨ 禁止使用拼音命名（除通用缩写如GDP）
- ✨ TS类型定义使用 PascalCase + Type 后缀，如 UserInfoType

## Git规范
- 使用conventional commits
- ✨ 提交类型扩展：
    feat:    新功能
    fix:     修复bug
    docs:    文档更新
    style:   代码格式调整（非功能修改）
    refactor:代码重构
    perf:    性能优化
    test:    测试相关
    chore:   构建/工具变更
    revert:  回滚提交
- ✨ 使用husky + commitlint强制校验提交信息12
- ✨ 分支命名规范：
- feature/功能名：新功能开发分支
- hotfix/问题描述：紧急修复分支
- release/版本号：预发布分支

## 开发原则
- 单一职责原则
- 每个PR只解决一个问题
- 代码必须有单元测试
- 注释用中文,代码用英文
- ✨ 提交前必须执行 npm run lint:fix 自动修复格式问题
- ✨ 禁止直接提交调试日志（console.log需通过ESLint规则拦截）

## 测试规范
- 单元测试：Jest+React Testing Library
- E2E测试：Cypress覆盖核心流程
- 覆盖率要求：核心模块>=90%

## 当前开发环境配置
- 系统：MacOS + Docker
- 数据库：Docker容器中运行PostgreSQL + Redis
- Node版本 v22+  LTS版
- 

## 个人偏好