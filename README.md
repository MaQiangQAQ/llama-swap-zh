<div align="center">

# llama-swap-zh

**`llama-swap` 中文增强版 — 面向多节点推理与全模态场景的开源模型编排网关与中文控制台**

[![Go](https://img.shields.io/badge/Go-1.24+-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev/)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE.md)
[![Upstream](https://img.shields.io/badge/Based%20on-mostlygeek%2Fllama--swap-blue)](https://github.com/mostlygeek/llama-swap)

[核心亮点](#核心亮点) · [与上游对比](#与上游对比) · [系统架构](#系统架构) · [快速开始](#快速开始) · [启动参数](#启动参数速查) · [部署模板](#配套部署模板) · [安全与隐私](#数据与安全说明)

</div>

---

## 简介

**`llama-swap-zh`** 基于开源项目 [mostlygeek/llama-swap](https://github.com/mostlygeek/llama-swap) 构建，保留其轻量化单二进制架构、OpenAI 兼容代理和声明式 Matrix 并发编排引擎，并针对**中文团队的多节点、多模态私有算力运维**场景做了深度增强：

- **统一入口**：将分散在多台主机上的对话、视觉、生图、生视频、OCR、重排、语音识别（ASR）、语音合成（TTS）与实时语音模型统一收敛为标准 OpenAI 兼容接口。
- **开箱即用的中文控制台**：全站原生中文化、10 项全模态演练场按用途严格隔离、硬件监控直接显示在跑模型与训练任务、内置桌面级网页多节点终端。
- **生产级稳定性与零停机运维**：支持配置热重载、零停机重启接管、后台周期自愈巡检，以及远端包装进程异常退出时的自动健康复核与无感重接。

---

## 与上游对比

| 能力维度 | 上游 `llama-swap` | `llama-swap-zh` |
| :--- | :--- | :--- |
| **核心代理与路由** | OpenAI 兼容代理、按需启停、Matrix 编排 | 完整兼容上游配置与路由引擎 |
| **控制台语言与体验** | 英文界面 | **全站深度中文化**、侧边栏 GPU 粒度的节点标签（如 `[gpu-worker:G0-1]`）、模型详情页展示发布时间/简介与 Hugging Face/魔搭外链、一键生成接入代码 |
| **多模态演练场** | 通用下拉列表 | **10 项演练场按输入/输出模态严格隔离**，自动过滤不匹配模型 |
| **硬件与任务监控** | 本机基础硬件快照 | **多节点 + 多卡 GPU 实时监控与 1 小时性能曲线**，自动反查进程链并标识具体模型、`TP` 角色、`LoRA` 与训练任务 |
| **重启接管与自愈** | 启动时手动管理 | **`-detach-on-shutdown` + `-adopt-running` + 周期巡检 `-adopt-reconcile-interval`**，叠加**异常退出自动复核重接**，防止隧道抖动误判掉线 |
| **对话前端防误触** | `/v1/models` 暴露全部配置模型 | 新增 **`/v1-ready`** 端点：仅返回已就绪对话模型，防止外部聊天客户端误触发重型模型切换 |
| **网页终端与 MCP** | 无 | 内置 **xterm.js 桌面级多节点终端**（Tailscale WhoIs + 密码锁）与 **RBAC 受控集群 MCP** |

---

## 核心亮点

### 1. 10 项全模态演练场 · 按用途严格过滤

前端选择器（`ui/src/lib/modelUtils.ts`）依据模型 `capabilities` 的输入/输出模态自动分流，避免将生图、语音、重排模型混杂在对话下拉框中：

| 演练场 | 接口协议 | 模型过滤规则 |
| :--- | :--- | :--- |
| **对话（Chat）** | `POST /v1/chat/completions` | 文本/图像输入 → 纯文本输出（自动排除实时语音模型） |
| **工具/文档对话（Docs）** | `POST /v1/chat/completions` | 支持 `tools` 且纯文本输出 |
| **图像生成与编辑（Image）** | `POST /v1/images/generations` & `/edits` | 图像输出模态 |
| **视频生成（Video）** | `POST /v1/videos` | 视频输出模态 |
| **文档解析（OCR）** | `POST /v1/documents/parse` | 文档解析输出模态 |
| **语义重排（Rerank）** | `POST /v1/rerank` | `reranker` 能力标签 |
| **语音识别（ASR）** | `POST /v1/audio/transcriptions` | 音频输入 → 纯文本输出 |
| **语音合成（TTS）** | `POST /v1/audio/speech` + `/v1/audio/voices` | 纯文本输入 → 音频输出 |
| **实时语音对话（Realtime）** | `WS /v1/realtime` | 音频输入 + 音频输出（双向流式 PCM） |
| **并发压测（Concurrency）** | 并发流式 `/v1/chat/completions` | 仅限对话模型与自动路由选择器 |

### 2. 多节点硬件监控 · 动态识别在跑模型与训练任务

在多卡推理节点或容器化节点上，`nvidia-smi` 与 `ps` 通常只显示 `VLLM::Worker_TP0` 或 `/usr/bin/python`，难以判断显存究竟被哪个模型或任务占用。`llama-swap-zh` 在采集阶段自动完成三层解析：

1. **进程父子链回溯**：对每个 GPU 计算进程沿 `/proc/<pid>/stat` 自动上溯 3 跳父进程命令行，还原完整的启动参数（`--port`、`--served-model-name`、`--model`、`--enable-lora` 等）。
2. **动态关联 `config.yaml`**：自动建立端口与模型名索引，将受管推理进程直接映射为可读模型名称及张量并行角色（如 `Multimodal Vision LLM · TP0`）。
3. **外部任务智能识别**：对未托管在网关内的外部 vLLM / LoRA 服务、Ray Serve 副本、HuggingFace 缓存路径与 PyTorch / Accelerate / FSDP / DeepSpeed 训练作业，自动标注蓝色 **`模型`** 或橙色 **`训练`** 标签；鼠标悬停仍可查看原始 PID 与完整命令。

### 3. 零停机运维与三层防误掉线保护

面向通过 SSH 隧道或远端包装脚本接入异构 GPU 节点的场景，提供三层协同保护：

- **周期自愈纳管（`-adopt-running` + `-adopt-reconcile-interval`）**：网关重启或远端隧道短暂中断恢复后，后台按配置周期（默认 `20s`）自动重新探测已就绪但未纳管的后端，在严格遵守 Matrix 并发互斥约束（绝不驱逐当前在线模型）的前提下自动恢复 `ready` 状态。
- **异常退出自动复核重接**：当某模型的本地包装进程意外退出时，网关先以短超时复核上游健康端点；若上游推理服务仍健康在线，自动限频重接包装进程而不丢失 `ready` 状态。
- **远端包装脚本分层确认**：[`deploy/scripts/run-gpu-remote.sh`](deploy/scripts/run-gpu-remote.sh) 在本地隧道连续探测失败后，自动通过 SSH 直连远端本机端口二次确认，区分「隧道抖动」与「进程真死」。

### 4. `/v1-ready` 就绪态网关与 Open WebUI 全功能联动

- 对接 Open WebUI 等外部聊天客户端时，可将对话接口指向 `http://<gateway>/v1-ready`：仅暴露当前已 `ready` 的对话/视觉模型，请求未加载模型直接返回友好中文提示（`503 model_not_ready`），彻底避免用户随手点击下拉项引发昂贵的模型卸载与切换。
- 配套提供完整的 [Open WebUI Compose 模板](deploy/open-webui/docker-compose.example.yml)，一站式打通对话、ASR 语音输入、TTS 朗读、文生图与 RAG 混合检索重排。

### 5. 桌面级网页终端 & 多用户受控 Cluster MCP

- **Web Terminal**：基于 `xterm.js` 补齐桌面终端交互——智能 `Ctrl+C`（选中即复制、未选中发中断）、无重复粘贴与 bracketed paste、自定义右键菜单、10,000 行缓冲区 `Ctrl/Cmd+F` 搜索、字号持久化与 `tmux` 后台保活；默认启用 Tailscale WhoIs + 独立 `scrypt` 密码双重鉴权。
- **Cluster MCP**：内置支持 RBAC（`viewer` / `operator` / `admin`）、主机/目录白名单、受保护 GPU 代码级隔离及审计日志的集群 MCP 服务端，便于安全对接各类 AI 运维客户端。

### 6. 模型详情档案与 GPU 粒度节点标签

- **GPU 粒度侧边栏标签**：模型显示名称末尾支持 `[node]` 与 `[node:G0-1]` / `[node:G2]` 两种标记格式（`ui/src/lib/nodeBadge.ts`），侧边栏与模型详情页自动剥离并按算力池着色展示具体所在主机与 GPU 编号。
- **模型详情信息卡**：详情页内置常见开源权重模型目录（`ui/src/lib/modelCatalog.ts`），支持自动归一化常见部署前缀与量化/引擎后缀，展示研发机构、发布时间、架构规模、中文简介及 **Hugging Face / 魔搭 ModelScope** 一键跳转链接。
- **详情页标签栏防裁切布局**：修复长内容页（如 API 接入示例代码页）在 Flex 滚动容器中挤压标签栏的问题，确保切换流畅无遮挡。

---

## 系统架构

```mermaid
flowchart LR
    subgraph Clients["接入层"]
        UI["中文 Web 控制台<br/>10 项演练场 · 监控 · 终端 · MCP"]
        OWUI["Open WebUI<br/>对话 /v1-ready · 语音 · 生图 · 重排"]
        SDK["OpenAI SDK / 第三方应用 / MCP 客户端"]
    end

    subgraph GW["llama-swap-zh 核心网关 (Go + Svelte 5 · :8080)"]
        R1["/v1/* 全模态代理 & Matrix 编排"]
        R2["/v1-ready/* 仅就绪对话防误触代理"]
        R3["周期自愈纳管 & 异常退出自动重接"]
        R4["/api/cluster/* 多节点监控与任务识别"]
        R5["/api/terminal/* & /api/cluster-mcp"]
    end

    subgraph Workers["异构算力节点"]
        N1["本地 / 常规推理节点<br/>LLM · VLM · 视频 · OCR"]
        N2["远端多卡 GPU 节点<br/>vLLM / SGLang · 图像 · 语音 · 重排"]
    end

    UI & OWUI & SDK --> GW
    R1 & R2 --> N1 & N2
    R3 -.->|健康巡检| N1 & N2
    R4 & R5 -.->|SSH / 隧道| N1 & N2
```

---

## 快速开始

### 环境要求

- **Go** `1.24+`（编译网关二进制）
- **Node.js** `20+` 与 `npm`（首次编译前需构建前端静态资源至 `internal/server/ui_dist/`）

### 1. 克隆并构建前端

```bash
git clone https://github.com/MaQiangQAQ/llama-swap-zh.git
cd llama-swap-zh

cd ui
npm ci
npm run build
cd ..
```

> 构建产物自动输出至 `internal/server/ui_dist/`，既会通过 `go:embed` 打包进单个二进制，也可在运行时通过 `-ui-dir` 挂载外部目录实现前端零停机热更新。

### 2. 编译与配置校验

```bash
go build -o bin/llama-swap-zh .

# 基于示例创建配置文件并按实际节点修改
cp deploy/config.example.yaml config.yaml

# 校验配置语法与 Matrix 编排规则
./bin/llama-swap-zh -config config.yaml -validate
```

### 3. 启动网关

```bash
./bin/llama-swap-zh \
  -config config.yaml \
  -listen 127.0.0.1:8080 \
  -ui-dir internal/server/ui_dist \
  -watch-config \
  -detach-on-shutdown \
  -adopt-running \
  -adopt-reconcile-interval 20s
```

启动后访问 `http://127.0.0.1:8080/ui/` 即可打开中文控制台；OpenAI 兼容接口地址为 `http://127.0.0.1:8080/v1`，仅就绪对话接口为 `http://127.0.0.1:8080/v1-ready`。

### 最小配置示例

```yaml
healthCheckTimeout: 300
logLevel: info

models:
  demo-chat:
    name: "通用对话模型"
    proxy: http://127.0.0.1:9001
    checkEndpoint: /health
    cmd: /opt/llama-swap-zh/scripts/model-service start chat
    cmdStop: /opt/llama-swap-zh/scripts/model-service stop chat ${PID}
    capabilities:
      in: [text]
      out: [text]
      tools: true
      disableAuto: true
```

完整的 10 模态 Matrix 编排示例请参考 [`deploy/config.example.yaml`](deploy/config.example.yaml)。

---

## 启动参数速查

| 参数 | 默认值 | 说明 |
| :--- | :--- | :--- |
| `-config` | `config.yaml` | 配置文件路径，支持逗号分隔多文件合并 |
| `-listen` | `:8080` | 监听地址与端口（如 `127.0.0.1:8080`） |
| `-ui-dir` | *(空，使用内嵌 UI)* | 外部静态前端目录，支持不重启网关直接更新前端 |
| `-watch-config` | `false` | 监听配置文件变更并自动热重载 |
| `-validate` | `false` | 仅校验配置文件合法性并退出 |
| `-detach-on-shutdown` | `false` | 网关优雅退出或热重载时仅分离包装进程，不中断已加载的推理服务 |
| `-adopt-running` | `false` | 启动与重载时自动探测并接管外部已健康运行的模型 |
| `-adopt-reconcile-interval` | `20s` | 开启 `-adopt-running` 后的后台周期自愈巡检间隔（设 `0` 关闭） |
| `-nas-url` | *(空)* | 可选，同源反向代理局域网存储/管理面板地址 |
| `-terminal-auth-file` | *(空)* | 可选，启用网页多节点终端的密码哈希文件路径 |

---

## 配套部署模板

```text
llama-swap-zh/
├── llama-swap.go                       # 网关主入口与热重载控制器
├── internal/
│   ├── process/process_command.go      # 进程生命周期、健康探活与异常退出自动重接
│   └── server/
│       ├── adopt.go                    # 启动接管、周期自愈巡检与 Matrix 冲突保护
│       ├── cluster.go                  # 多节点遥测、1h 性能曲线与动态任务/模型识别
│       ├── ready_v1.go                 # /v1-ready 仅就绪对话代理中间件
│       ├── terminal.go                 # Tailscale WhoIs + scrypt 多节点网页终端
│       ├── cluster_mcp.go              # RBAC 受控集群 MCP 服务端与审计日志
│       └── nas.go                      # 同源 NAS 反向代理
├── ui/                                 # 全中文 Svelte 5 + Tailwind v4 + xterm.js 控制台
└── deploy/                             # 开箱即用的参考部署模板（全部为虚拟占位示例）
    ├── config.example.yaml             # 多资源池全模态 Matrix 配置模板
    ├── scripts/run-gpu-remote.sh       # 带隧道抖动容错与远端二次确认的包装脚本
    ├── services/                       # OpenAI 兼容图像 / TTS / 实时语音 FastAPI 服务模板
    ├── systemd/                        # systemd --user 服务托管与 SSH 隧道模板
    └── open-webui/                     # Open WebUI 全功能联动 Compose 模板
```

---

## 数据与安全说明

| 使用场景 | 数据与安全边界 |
| :--- | :--- |
| **对话演练场** | 历史会话保存在当前浏览器的 IndexedDB（可包含对话文本与图片）；公共终端使用后请及时清理。 |
| **模型推理请求** | 网关将请求转发至你在 `config.yaml` 中配置的推理后端；接入远程节点时数据将发往对应节点。 |
| **Open WebUI 模板** | 运行 [`deploy/open-webui/docker-compose.example.yml`](deploy/open-webui/docker-compose.example.yml) 前，请在同目录 `.env` 中配置 `WEBUI_SECRET_KEY`（可用 `openssl rand -hex 32` 生成）；仅在后端处于可信反代保护下时启用身份透传请求头。 |
| **示例占位数据** | 仓库内所有节点名（`node-alpha`、`gpu-worker`）、地址（RFC 5737 `198.51.100.x`）、域名（`gateway.example-tailnet.ts.net`）及密钥（`sk-llama-swap-zh-demo`）均为**虚拟演示占位值**，部署前请按实际环境替换。 |

---

## 开发与测试

```bash
# 后端单元测试（含自愈纳管、自动重接、动态模型识别、终端与 MCP 安全测试）
go test -race ./internal/process/... ./internal/server/...

# 前端类型检查、单元测试与生产构建
cd ui && npm run check && npm run test && npm run build
```

---

## 致谢与许可

本项目基于 [mostlygeek/llama-swap](https://github.com/mostlygeek/llama-swap)（MIT License）二次开发与深度中文化增强，继续以 [MIT License](LICENSE.md) 开源发布。感谢上游作者及社区的卓越工作。
