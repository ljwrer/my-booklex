# My BookLex

My BookLex 是一个本地优先的个人桌面应用，用于分析英文书籍中的词汇，并按 CEFR 等级（A1–C2）统计词频，帮助梳理生词。

## 功能

- 导入 EPUB / TXT 书籍并分析英文词汇（临时处理，不永久保存原文件或提取文本）。
- 按词元（lemma）汇总出现次数，并标注 CEFR 等级（无法判定时为空）。
- 查看每本书的词汇列表：按 CEFR 等级、最低出现次数、标记状态筛选，支持单词搜索、分页与排序。
- 点击单词查看离线词典释义（音标、中英文释义）以及原文中的例句（每词最多 3 句，导入时抽取）。
- 离线朗读单词和例句（Go + sherpa-onnx + Kokoro-82M INT8，无需联网）。
- macOS 划词查词：在任意应用中选中英文单词后按快捷键（默认 `⌥A`，可在 Settings 中自定义），在光标附近弹出释义浮窗，还原 lemma 并显示音标、中英文释义、CEFR、在已导入书籍中的出现次数与原书例句，可朗读和标记认识/不认识。
- 单词状态分为"认识 / 不认识 / 未标记"，跨书籍全局生效。
- 批量标记、全选、反选，以及全局"已标记单词"管理页。
- 将当前筛选结果导出为 CSV。
- 管理已分析的书，支持删除书籍及其词汇统计。

## 下载与使用

预编译包发布在 [Releases](https://github.com/ljwrer/my-booklex/releases) 页面，无需安装 Python，运行环境已随程序打包。

- **Windows**：下载 `my-booklex-windows-amd64.zip`，完整解压后双击 `my-booklex.exe`。
- **macOS（Apple Silicon）**：下载 `my-booklex-macos-arm64.zip`，解压后将 `my-booklex.app` 拖入"应用程序"。
- **macOS（Intel）**：下载 `my-booklex-macos-amd64.zip`，操作方式同上。首次打开若被系统拦截，请右键点击应用选择"打开"，或执行：

  ```bash
  xattr -dr com.apple.quarantine /Applications/my-booklex.app
  ```

压缩包内均附带 `README.txt` 使用说明。

> 安装包未做商业代码签名，Windows SmartScreen / macOS Gatekeeper 首次运行可能出现安全提示，属于正常现象。

### 划词查词（macOS）

1. 启动 My BookLex（可保持在后台）。
2. 在应用内「Settings → 划词查词」中授予**辅助功能权限**（系统设置 → 隐私与安全性 → 辅助功能 → 允许 My BookLex）。
3. 在 Apple Books、Kindle、浏览器、PDF 等任意应用中选中英文单词，按 `⌥A`（默认快捷键，不与 Apple Books 默认快捷键冲突）即可弹出释义浮窗。
4. 如需更换快捷键，在「Settings → 划词查词」点击「修改」后按下新的组合键（支持字母、数字、F1–F12，至少包含 ⌘、⌥ 或 ⌃ 之一）。
5. 浮窗内按 `Esc`、点击关闭按钮或点击浮窗外其它位置即可关闭；浮窗聚焦时再按快捷键也可切换隐藏。

> 划词查词仅支持 macOS；Windows 版本保持可用但不提供该功能。应用重新构建后，macOS 可能要求重新授予辅助功能权限。在 Apple Books 中若通过辅助功能读不到选中文本，会自动回退为模拟 `Cmd+C` 并恢复原剪贴板。选中的文本只用于即时查询，不会写入数据库或磁盘。

应用数据保存在本机 SQLite 中：

- Windows：`%AppData%\my-booklex\my-booklex.db`
- macOS：`~/Library/Application Support/my-booklex/my-booklex.db`

## 技术栈

- 桌面框架：Wails v3
- 前端：React、TypeScript、Vite
- 后端：Go
- 数据库：SQLite（`modernc.org/sqlite`，纯 Go 实现）
- NLP：Python、spaCy（`en_core_web_sm`）、cefrpy
- 离线词典：基于 [ECDICT](https://github.com/skywind3000/ECDICT)（MIT License）裁剪、按首字母分桶压缩，随应用打包（`nlp/data/dictionary`）
- 离线语音：sherpa-onnx + Kokoro-82M INT8 英文模型（Apache-2.0），随应用打包；第三方许可见 `THIRD_PARTY_NOTICES.md`

## 架构

- **前端（React + TypeScript）**：书籍库、词汇列表、筛选、标记与导出界面，通过 Wails bindings 调用 Go。
- **后端（Go）**：应用逻辑、SQLite 访问、文件管理，以及以 JSON Lines 协议通过标准输入输出与本地 Python 子进程通信。
- **NLP（Python）**：EPUB/TXT 文本提取、分词、词形还原、CEFR 等级查询、词频聚合、例句抽取与离线词典查询。Python 不直接访问数据库。
- **语音（Go）**：通过 sherpa-onnx（CGO）调用 Kokoro-82M INT8 模型离线合成单词和例句读音，返回 WAV 由前端播放。
- **划词查词（macOS，Go CGO）**：注册全局快捷键（默认 `⌥A`，可在 Settings 自定义），按下后读取前台应用的选中文本（优先 Accessibility API，读不到时回退到模拟 Cmd+C 并恢复剪贴板），经 Python 还原 lemma 后推送至置顶浮窗。

```
.
├── main.go                 # 应用入口，解析内置 Python 与 NLP 脚本路径
├── internal/
│   ├── app/                # Wails 服务绑定层
│   ├── database/           # SQLite 初始化与 schema
│   ├── models/             # 数据模型
│   ├── nlp/                # Python 子进程管理
│   └── services/           # 书籍、词汇、标记与导出逻辑
├── nlp/                    # Python NLP 子进程（main.py、analyzer/、parsers/）
├── frontend/               # React + TypeScript 前端
├── build/                  # Wails 构建配置与资源（macOS / Windows）
├── packaging/              # 分发包内附带的用户说明
├── docs/                   # 架构、数据库、接口文档
└── .github/workflows/      # GitHub Actions 桌面端打包工作流
```

## 本地开发

前置工具：Go 1.26+、Node.js 22+、pnpm、Python 3.11、[Wails v3 CLI](https://v3.wails.io/)。

```bash
# 安装 wails3
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0

# 准备 Python NLP 环境
cd nlp
python3.11 -m venv .venv
.venv/bin/pip install -r requirements.txt
cd ..

# 下载离线发音模型资源到 nlp/data/tts（约 140MB，不提交进 git）
python3 nlp/tools/download_tts.py

# 开发模式（热重载）
wails3 dev

# 本机构建
wails3 task build
```

> 语音合成通过 CGO 链接 sherpa-onnx，本地构建需要 C 编译器（macOS 使用 Xcode Command Line Tools；Windows 需要 MinGW gcc 并设置 `CGO_ENABLED=1`）。

开发模式下 Go 会依次查找 `MY_BOOKLEX_PYTHON` 环境变量、可执行文件旁内置的 `nlp/python`、以及项目目录下的 `nlp/.venv`，可以通过 `MY_BOOKLEX_PYTHON=/path/to/python` 指定解释器。

## 打包发布

推送到 `v*` 标签（或在 GitHub Actions 页面手动触发 `Build desktop packages` 工作流）会自动完成：

1. 在 Windows runner 上编译 `my-booklex.exe` 并组装 `my-booklex-windows-amd64.zip`；
2. 在 macOS runner 上分别编译 Apple Silicon 与 Intel 版本的 `my-booklex.app`，组装为 `my-booklex-macos-arm64.zip` 与 `my-booklex-macos-amd64.zip`；
3. 两个包都会内置独立的 Python 3.11 运行时与 NLP 依赖，并在打包前跑一次真实 NLP 冒烟测试；
4. 上传为 workflow artifacts，并在标签构建时自动附加到对应的 GitHub Release。

```bash
git tag v0.0.5
git push origin v0.0.5
```

## 文档

- [docs/architecture.md](docs/architecture.md)：架构与组件职责
- [docs/database.md](docs/database.md)：SQLite schema 与数据关系
- [docs/api.md](docs/api.md)：前端到 Go 的绑定契约与 Python 子进程协议

## 许可

本项目基于 [MIT License](LICENSE) 开源；内置词典、语音模型及第三方依赖的许可见 [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md)。
