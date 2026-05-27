# HuiYu Dev Tools

一个功能丰富的开发者工具桌面应用，基于 [Wails v2](https://wails.io/) 框架，提供开发中常用的各种实用工具。

## 📋 功能概览

该应用提供多个功能模块，通过直观的工作区界面进行操作：

### 🛠️ 开发工具（Devtools）
- **JWT 解析** — 校验和解析 JWT token，查看 Header 和 Payload
- **Cron 表达式** — 解析 Cron 表达式，查看下次执行时间
- **文本差异比较** — 对比两段文本的差异，并高亮显示
- **文本统计** — 统计字符数、单词数等文本信息
- **URL 编码/解码** — URL 编码和解码工具
- **JSON 格式化** — JSON 的压缩和美化
- **Base64 编码/解码** — Base64 编码和解码

### 🔐 加密工具（Encryption）
- **哈希算法** — MD5、SHA1、SHA256 等哈希计算
- **对称加密** — AES、DES 加密/解密
- **非对称加密** — RSA 加密/解密、密钥生成和管理
- **密钥工具** — 生成随机密钥、导入/导出密钥

### 🖼️ 图片工具（Picture）
- **图片转换** — 支持将图片转换为 JPEG 格式
- **图片优化** — 调整 JPEG 质量参数
- **格式支持** — 支持常见的图片格式转换

### 📦 其他工具
- **Container 处理** — 容器相关的数据处理工具
- **JSON 工作区** — 增强的 JSON 编辑和验证

## 🏗️ 项目结构

```
wails/
├── main.go                    # 应用入口，配置窗口参数、绑定 Go 结构体
├── app.go                     # 核心应用程序结构
├── wails.json                 # Wails 项目配置（构建命令、窗口参数等）
├── go.mod                      # Go 模块依赖
├── go.sum
├── README.md                  # 本文档
│
├── handler/                   # Go 后端处理器（业务逻辑）
│   ├── devtools.go           # 开发工具处理器（JWT、Cron、文本比对等）
│   ├── encryption.go         # 加密工具处理器（哈希、RSA、AES 等）
│   └── picture.go            # 图片处理器（格式转换等）
│
├── logic/                      # 业务逻辑
│   └── convert.go            # 图片转换逻辑
│
├── frontend/                   # Vue 3 前端项目
│   ├── index.html             # HTML 入口
│   ├── vite.config.js         # Vite 构建配置
│   ├── package.json           # NPM 依赖
│   ├── src/
│   │   ├── main.js            # Vue 应用入口
│   │   ├── App.vue            # 根组件
│   │   ├── style.css          # 全局样式
│   │   ├── assets/            # 资源文件（字体、图片等）
│   │   └── components/        # Vue 组件
│   │       ├── PrimaryNav.vue         # 主导航栏
│   │       ├── SecondaryNav.vue       # 子导航栏
│   │       ├── DevtoolsWorkspace.vue  # 开发工具工作区
│   │       ├── EncryptionWorkspace.vue # 加密工具工作区
│   │       ├── PictureWorkspace.vue   # 图片工具工作区
│   │       ├── JsonWorkspace.vue      # JSON 工作区
│   │       ├── ContainerWorkspace.vue # Container 工作区
│   │       └── LineEditor.vue         # 单行编辑器组件
│   │
│   ├── dist/                  # 前端构建产物（被嵌入到二进制中）
│   └── wailsjs/              # 自动生成的 JS 绑定
│       ├── go/               # Go 方法的 JS 模块
│       └── runtime/          # Wails 运行时 API
│
└── build/                      # 构建配置和资源
    ├── darwin/               # macOS 配置
    │   ├── Info.plist        # macOS 应用信息
    │   └── Info.dev.plist    # 开发环境配置
    ├── windows/              # Windows 配置
    │   ├── info.json         # Windows 应用信息
    │   └── installer/        # 安装程序配置
    └── bin/                  # 编译输出的应用包
        ├── HuiYuDev Tools.app/      # macOS 应用包
        └── wails.app/               # 测试应用包
```

## 📦 技术栈

### 后端
- **Go 1.x** — 后端编程语言
- **Wails v2** — 桌面应用框架，负责 Go 与前端通信

### 前端
- **Vue 3** — 前端框架（Composition API 风格）
- **Vite** — 现代前端构建工具，提供快速的开发体验
- **原生 CSS** — 无 CSS 框架依赖，样式直接写在组件或 style.css 中

### 平台支持
- **macOS** — 原生应用
- **Windows** — 原生应用

## 🚀 快速开始

### 环境要求

- **Go 1.16+**
- **Node.js 14+** 和 **npm**
- **Wails CLI** — 用于开发和构建

### 安装 Wails CLI

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

### 开发模式

在项目根目录运行：

```bash
wails dev
```

该命令将：
1. 启动 Go 后端开发服务器
2. 启动 Vite 前端开发服务器（热重载支持）
3. 打开应用窗口，可实时刷新看到代码变化

**调试 Web 端：** 开发时可访问 http://localhost:34115 在浏览器中调试（具有完整的 Go 方法访问权限）

### 构建生产包

```bash
wails build
```

输出的应用包会保存在 `build/bin/` 目录中。

### 仅构建前端

```bash
cd frontend && npm run build
```

### 前端独立开发服务器

如果需要单独运行前端调试：

```bash
cd frontend && npm run dev
```

## 🔌 前后端通信

### Go 方法暴露

1. 在 `handler/` 中定义公开方法（如 `MD5`、`ConvertToJPG` 等）
2. 在 `main.go` 的 `Bind` 字段注册结构体实例
3. Wails 会自动生成 JavaScript 绑定到 `frontend/wailsjs/go/`

### 前端调用 Go 方法

```javascript
import { MD5 } from '../wailsjs/go/handler/Encryption'
const result = await MD5('hello')
```

### 运行时事件

Go 端可通过 `github.com/wailsapp/wails/v2/pkg/runtime` 发送事件，前端用 `window.runtime` 监听：

```javascript
window.runtime.EventsOn('messageName', (data) => {
  console.log('接收到来自 Go 的事件:', data)
})
```

## ⚙️ 配置

### Wails 配置（wails.json）

- `productName` — 应用名称
- `outputfilename` — 输出二进制名称
- `frontend.dir` — 前端源目录
- `frontend.dist` — 前端构建目录
- `frontend.build` — 前端构建命令

### Vite 配置（frontend/vite.config.js）

配置前端构建参数，如入口文件、输出目录等。

## 📝 开发建议

1. **后端开发** — 在 `handler/` 中添加新的 Go 结构体和方法，然后在 `main.go` 注册
2. **前端开发** — 在 `frontend/src/components/` 中创建工作区组件，使用 Vue 3 的 `<script setup>` 语法
3. **样式管理** — 全局样式写在 `frontend/src/style.css`，组件样式写在组件 `<style>` 块中
4. **调试** — 使用 `wails dev` 进行实时开发，在浏览器 devtools 中调试前端代码

## 📄 许可

本项目采用 **MIT License** 许可证。详见 [LICENSE](LICENSE) 文件。

## 🤝 贡献

欢迎提交 PR 和 Issue！


