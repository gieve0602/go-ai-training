## 阶段1
+ W1	Go 语言核心	类型系统、指针、Slice、Map、Struct、Interface	基础工具库
+ W2	Go 高级特性	泛型、反射、Embedding、Method Set、类型断言	通用组件库
+ W3	错误处理	Error Chain、errors.Is、errors.As、panic/recover	错误处理框架
+ W4	Go 工程结构	Module、Package、依赖管理、分层架构、依赖注入	标准 Go 项目
+ W5	CLI 工具开发	命令解析、配置管理、日志、插件化、优雅退出	完整 CLI
+ W6	Web 服务	HTTP、Middleware、路由、参数校验、认证授权	REST API 服务
+ W7	数据层工程	SQL、事务、连接池、缓存、Repository、幂等	数据访问层
+ W8	工程化交付	单元测试、集成测试、Mock、CI/CD、Docker 化	完整服务交付



### 核心实验
至少完成：

+ 一个具有多级子命令的 CLI 工具。
+ 一个具有认证、日志、配置和数据库访问的 Web 服务。
+ 一套可复用的错误处理和响应规范。
+ 一套自动化测试和构建流水线。

### 里程碑 M1：Go 企业级 CLI + Web 服务
独立开发一个轻量级基础设施管理系统。

#### 功能要求：
1. CLI 创建、查询、修改、删除资源。
2. HTTP API 提供相同的业务能力。
3. Handler、Service、Repository 分层。
4. 支持配置文件、环境变量和命令行参数。
5. 支持日志和统一错误处理。
6. 支持数据库事务。
7. 具备完整单元测试和集成测试。
8. 提供 Docker 镜像和部署说明。  


### 验收重点： 
不允许通过照抄教程完成，必须能够解释项目中的架构决策、接口设计和错误处理机制。



---

## 阶段2
+ W9			Go并发模型			已提前学习部分内容
+ W10			同步原语				已提前学习部分内容
+ W11			Context				已提前学习部分内容
+ W12			Runtime调度			未系统学习
+ W13			内存管理与GC			未系统学习
+ W14			性能诊断				未系统学习
+ W15			网络与高并发			已提前学习部分内容
+ W16			生产级并发系统		部分接触，未完成系统验收



### 生产故障训练
每周至少分析一种故障：

+ Goroutine 泄漏。
+ Mutex 竞争。
+ 死锁。
+ 内存持续增长。
+ GC 导致请求延迟上升。
+ CPU 利用率异常。
+ HTTP 连接耗尽。
+ Context 取消未正确传递。  
里程碑 M2：高并发任务执行平台  
使用 Go 独立开发一个任务执行系统。

必须具备：

+ 并发 Worker Pool。
+ 任务提交和状态查询。
+ 任务超时与取消。
+ 重试和退避。
+ 限流与背压。
+ 优雅关闭。
+ 并发安全。
+ Metrics、Tracing、Logging。
+ 压力测试。
+ pprof 性能分析。  
考核时会人为制造 Goroutine 泄漏、死锁和任务阻塞，要求独立诊断并修复。



---

## 阶段3
+ W17		计算机体系结构		CPU、Cache、内存层次、NUMA、I/O
+ W18		操作系统原理			进程、线程、调度、上下文切换、系统调用
+ W19		Linux 进程与内存		/proc、虚拟内存、OOM、Page Cache
+ W20		Linux 存储			文件系统、inode、磁盘、I/O、LVM
+ W21		Linux 资源管理		FD、ulimit、systemd、cgroups、sysctl
+ W22		TCP/IP				IP、TCP、UDP、ARP、ICMP、路由
+ W23		网络高级原理			DNS、TLS、HTTP/2、HTTP/3、拥塞控制
+ W24		Linux 网络			Namespace、Veth、Bridge、NAT、nftables
+ W25		网络诊断				tcpdump、ss、ip、ethtool、conntrack
+ W26		系统综合调优			perf、strace、eBPF 入门、性能分析

### 必须完成的实验
1. 从零配置一台 Linux 服务器。
2. 配置用户、权限、SSH、安全策略。
3. 配置静态网络、DNS、路由。
4. 配置防火墙。
5. 使用 Namespace 创建隔离网络。
6. 使用 Veth 和 Bridge 建立网络拓扑。
7. 分析 TCP 连接状态。
8. 使用 tcpdump 定位网络故障。
9. 使用 strace 分析进程系统调用。
10. 使用 perf 定位 CPU 热点。
11. 分析 OOM 和磁盘 I/O 问题。

### 里程碑 M3：Linux 系统诊断与网络管理平台
开发一个 Go 语言系统诊断 CLI 工具。

#### 至少包含：
+ CPU、内存、磁盘、网络指标采集。
+ 进程和文件描述符分析。
+ TCP 连接状态统计。
+ 系统资源异常识别。
+ 诊断报告输出。
+ 基础性能趋势记录。  
此外，必须独立完成一套 Linux 网络环境配置，并通过故障注入验证诊断能力。

#### 故障考核示例
给出以下生产现象：

+ CPU 利用率持续 100%。
+ 机器 Load Average 很高。
+ 服务无法建立 TCP 连接。
+ DNS 解析偶发失败。
+ 磁盘空间充足但写入阻塞。
+ 进程出现 Too Many Open Files。
+ 网络吞吐量下降。  
不能直接通过猜测解决，必须给出证据链、根因和修复方案。

---

## 阶段 4：容器与 Kubernetes 高级工程（12 周）
+ W27		容器原理						CI、Namespace、Cgroups
+ W28		容器存储						OverlayFS、镜像分层、容器文件系统
+ W29		容器网络						Bridge、Veth、NAT、容器网络诊断
+ W30		容器运行时					containerd、runc、CRIW31		
+ Kubernetes 架构				API Server、etcd、Controller、Scheduler
+ W32		控制器机制					Informer、Reflector、WorkQueue、Reconcile
+ W33		调度与资源管理				Requests、Limits、QoS、Affinity、Taints
+ W34		Kubernetes 网络				CNI、Service、kube-proxy、CoreDNS、NetworkPolicy
+ W35		Kubernetes 存储				CSI、PV、PVC、StorageClass
+ W36		Kubernetes 集群管理			Kubeadm、HA、证书、升级、备份恢复
+ W37		Kubernetes 安全与可观测性		RBAC、Admission、Prometheus、Tracing
+ W38		Operator 工程					CRD、Controller、Webhook、Finalizer、幂等性

### 里程碑 M4：生产级 Kubernetes Operator
使用 Go 和 Kubebuilder 或 controller-runtime 开发一个完整 Operator。

### 建议项目：Application Lifecycle Operator。
#### 功能要求：
1. 自定义 CRD。
2. 声明式资源管理。
3. Reconcile 循环。
4. 状态管理和 Conditions。
5. Finalizer。
6. 幂等操作。
7. 限速重试。
8. Webhook 校验。
9. RBAC。
10. 单元测试和 EnvTest。
11. Helm 部署。
12. Prometheus Metrics。

#### 故障考核：
+ Reconcile 无限重试。
+ Informer 缓存与实际资源不一致。
+ API Server 请求超时。
+ CRD 升级兼容性问题。
+ Operator 崩溃恢复。
+ RBAC 权限不足。
+ 资源删除卡在 Finalizer。  
必须能独立解释和修复。

---

## 阶段 5：分布式系统与生产级工程（8 周）
### 目标：从组件开发升级到系统架构设计
为什么在 Agent 之前安排这个阶段？  
因为 Agent 本质上也是一个运行在分布式系统中的复杂任务执行系统，涉及状态、并发、超时、重试、一致性、持久化和故障恢复。  
知识体系

周次	主题	主要内容  
W39	分布式基础	CAP、故障模型、时间、部分失败  
W40	一致性机制	Raft、Leader Election、Quorum  
W41	数据与事务	MVCC、事务、隔离级别、幂等  
W42	消息与异步系统	Kafka、消息投递、重试、死信队列  
W43	微服务治理	Service Discovery、负载均衡、熔断、限流  
W44	可观测性	Metrics、Logs、Tracing、OpenTelemetry  
W45	可靠性工程	SLO、SLI、错误预算、灾难恢复  
W46	架构与容量规划	压力模型、容量估算、架构决策 ADR

### 里程碑 M5：分布式任务调度平台
构建一个支持多节点执行的分布式任务平台。

#### 要求：
+ 任务提交与调度。
+ 多节点 Worker。
+ 持久化状态。
+ 幂等执行。
+ 重试与死信。
+ 任务租约。
+ Worker 心跳。
+ 故障恢复。
+ Metrics 和 Tracing。
+ 水平扩展。

#### 必须完成：
1. 节点宕机实验。
2. 消息重复投递实验。
3. 网络分区实验。
4. 数据库不可用实验。
5. 服务恢复实验。  
通过实验解释系统的一致性保证及其边界。

---

## 阶段 6：AI Agent 高级开发（10 周）
### 目标：
产级 Go Agent 系统开发能力  
这是整个计划从传统软件工程迈向 AI 工程的关键阶段。

### 知识体系
+ W47		LLM 基础			Transformer、Token、Embedding、Context Window
+ W48		LLM 工程			API、Streaming、Structured Output、Function Calling
+ W49		Agent 核心		Agent Loop、ReAct、Planning、Observation
+ W50		Tool Calling		Tool Registry、Schema、执行器、权限控制
+ W51		Agent 状态		Session、State、Checkpoint、Memory
+ W52		RAG			Embedding、Vector DB、Retrieval、Reranking
+ W53		MCP			MCP 协议、Tools、Resources、Prompts
+ W54		多 Agent				协作、任务分解、消息通信、协调机制
+ W55		Agent 安全与可靠性	Prompt Injection、沙箱、超时、取消、恢复
+ W56		Agent 生产工程		Evaluation、Tracing、Token Cost、SLO



### 要求深入掌握：
+ Agent Loop 的状态转换。
+ LLM 决策与工具执行的边界。
+ 工具调用的安全性。
+ Agent 状态持久化。
+ 多轮对话的上下文管理。
+ 失败恢复和断点续跑。
+ Agent Evaluation。
+ 多 Agent 的协作和成本控制。  
里程碑 M6：生产级 Go Agent 平台  
项目名称：Go Intelligent Operations Agent。

这个项目将成为最终毕业项目的基础。

### 功能要求：
1. 基于 Go 构建 Agent Runtime。
2. 支持多个 Tool。
3. 支持 MCP。
4. 支持 RAG。
5. 支持长期和短期 Memory。
6. 支持任务状态持久化。
7. 支持多 Agent 协作。
8. 支持工具权限和安全策略。
9. 支持超时、取消和故障恢复。
10. 支持 Token 统计和成本控制。
11. 支持完整可观测性。
12. 支持自动化 Evaluation。

### 建议设计实际场景：
用户提交 Kubernetes 故障，Agent 根据授权调用工具，收集集群状态、分析日志和指标，提出根因判断及修复方案。

初期只允许只读操作；涉及变更资源的操作必须经过授权和人工确认。

验收重点不是 Agent 能否生成一段看起来正确的答案，而是：

+ 工具是否调用正确。
+ 状态是否一致。
+ 失败是否可恢复。
+ 是否存在越权风险。
+ 诊断结论是否有证据。
+ 是否可以重复评估结果。

---

## 阶段 7：AI Infra 与综合毕业项目（14 周）
  
最后一个专业培养阶段  
这一阶段把此前的 Go、Linux、网络、Kubernetes 和 Agent 能力与 GPU、模型推理进行整合。

### 知识体系
+ W57		GPU 架构		GPU、SM、Tensor Core、显存、PCIe
+ W58		NVIDIA 驱动		Driver、CUDA、版本兼容、nvidia-smi
+ W59		GPU 环境管理		NVIDIA Container Toolkit、GPU 容器
+ W60		GPU 监控		功耗、温度、利用率、显存、Xid
+ W61		模型基础			模型格式、权重、量化、精度
+ W62		推理框架			vLLM、SGLang、Ollama
+ W63		推理性能			Prefill、Decode、KV Cache、TTFT、TPOT
+ W64		多 GPU			Tensor Parallelism、GPU 拓扑、通信
+ W65		模型服务			API、并发、Batching、限流
+ W66		Kubernetes GPU	Device Plugin、GPU Operator、MIG
+ W67		GPU 故障诊断		OOM、Xid、Driver、模型加载异常
+ W68		硬件规划			GPU、CPU、内存、PCIe、存储、网络
+ W69		AI 平台集成		Agent + Model Serving + Kubernetes
+ W70		毕业项目开发		完整系统集成、压力测试、故障演练

_W71～W72 作为毕业验收、答辩和必要的最终修复周。_

### GPU 裸机实验
#### 必须能够独立完成：
1. 识别 GPU 硬件型号。
2. 检查 PCIe 和 GPU 拓扑。
3. 安装 NVIDIA Driver。
4. 验证 CUDA 环境。
5. 配置 NVIDIA Container Toolkit。
6. 运行 GPU 容器。
7. 检查 GPU 利用率和显存。
8. 诊断驱动和 GPU 异常。
9. 部署本地大模型。
10. 分析推理性能瓶颈。  
本地大模型部署  
需要完成至少三种模型规模的部署实验。

#### 建议采用：
+ 小模型：验证完整部署链路。
+ 中等规模模型：验证显存规划和量化。
+ 较大模型：验证多 GPU 或更复杂的推理配置。  
具体模型规模根据云 GPU 可用型号和预算决定，不预先假设一定能够使用某种 GPU。

#### 其中：
+ 模型权重取决于参数规模和精度。
+ KV Cache 取决于模型结构、上下文长度和并发数。
+ Runtime 包括推理引擎工作空间。
+ Overhead 包括其他显存占用。  
不能只根据模型参数量判断显存是否够用。  
里程碑 M7：AI Infra 部署与诊断平台  
必须独立完成：
+ 裸机 GPU 环境配置。
+ NVIDIA 驱动和容器运行环境。
+ 本地大模型部署。
+ 推理服务 API。
+ GPU 指标监控。
+ 性能基准测试。
+ 显存规划。
+ 故障注入和恢复。
+ 硬件选型报告。  


---

## 最终毕业项目设计
### 最终毕业标准：
综合工程独立交付

### 项目命名：
Cloud Native AI Operations Platform  
云原生智能运维与 AI 推理管理平台

这个项目不是简单地把 Agent 部署到 Kubernetes，而是要真正实现一个具有基础设施管理、Agent 自动诊断、GPU 模型推理能力的平台。



### 系统整体架构
建议拆分为四个核心模块。

#### 1.1 用户交互层  
   Web Console / CLI / REST API  
1.2 Go Agent Platform  
    Agent Runtime · Tool Calling · MCP · RAG · Memory
```plain
1.2.1 基础设施管理
Go API / Operator / Scheduler

1.2.2 模型服务管理
Model Registry / Inference API

1.2.3 可观测性
Metrics / Logs / Tracing

1.2.3 安全与权限
RBAC / Audit / Approval
```

#### 1.5 Cloud Native Infrastructure  
    Linux · Containerd · Kubernetes · etcd · CNI · CSI
#### 1.6 AI Infrastructure  
    NVIDIA GPU · CUDA · vLLM / SGLang · Local LLM
### 必须实现的核心功能
**模块					毕业要求**  
Go 后端				用户、资源、任务、模型等管理 API  
CLI					平台命令行管理工具  
Kubernetes Operator	自定义资源和声明式管理  
Agent				自主任务规划、工具调用、状态管理  
MCP				对外提供和调用标准化工具  
RAG				基础设施知识库检索  
GPU 管理			GPU 信息采集和资源监控  
Model Serving			本地大模型部署与推理服务  
Observability			全链路日志、指标和追踪  
Security				认证、授权、操作审计和人工审批

### 必须完成的综合业务场景
#### 场景 A：Kubernetes 故障自动诊断
##### 输入：
production namespace 中的 Pod 一直处于 Pending 状态。

##### 系统需要：
1. Agent 理解故障任务。
2. 选择 Kubernetes 诊断工具。
3. 调用 API 查询 Pod 状态。
4. 查询 Events。
5. 检查节点资源。
6. 分析调度约束。
7. 结合知识库生成根因分析。
8. 给出修复建议。
9. 需要变更时等待人工审批。
10. 执行后验证恢复结果。  
场景 B：GPU 推理服务故障诊断  
输入：

#### 场景 B：模型服务出现 CUDA Out of Memory，推理延迟持续上升。
##### 系统需要：
1. 查询 GPU 状态。
2. 查询显存占用。
3. 检查推理服务日志。
4. 分析并发数和 KV Cache。
5. 评估是否为显存不足或资源争用。
6. 给出参数调整建议。
7. 经过授权后执行配置变更。
8. 验证 TTFT、TPOT 和吞吐量是否恢复。  
场景 C：模型服务自动部署  
输入：

#### 场景 C：部署一个指定模型，要求支持一定的并发量和上下文长度。
##### 系统需要：
1. 分析模型参数和精度。
2. 计算显存需求。
3. 判断现有 GPU 资源是否足够。
4. 生成部署配置。
5. 创建 Kubernetes 资源。
6. 启动推理服务。
7. 执行健康检查。
8. 进行性能测试。
9. 输出资源使用和性能报告。

#### 毕业项目的强制交付物
**交付物					验收要求**  
需求文档					业务需求、非功能需求、SLO  
架构文档					总体架构、模块架构、数据流  
ADR					关键技术选型与取舍  
Go 源码					可构建、可测试、可部署  
Operator					CRD、Controller、Webhook  
Agent					Tool、Memory、MCP、RAG  
Infra						Linux、Kubernetes、GPU 部署  
自动化测试				单元、集成、端到端测试  
性能报告					压测、资源利用率、瓶颈分析  
安全报告					威胁模型、权限、审计  
故障报告					故障注入、根因、恢复、复盘  
运维手册					部署、升级、回滚、备份、恢复

#### 最终毕业考核
建议采用 100 分制。  
**考核项目					分数**  
Go 工程能力				15  
Linux、网络、容器			15  
Kubernetes 和 Operator		15  
Agent 工程能力			15  
AI Infra 和 GPU			15  
综合架构设计				10  
生产故障诊断				10  
文档与技术答辩			5  
总计						100

#### 毕业标准：
+ 总分至少 85 分。
+ 各专业方向必须分别达到合格线。
+ 必须通过实际部署和独立故障诊断。
+ 不允许通过只提交代码、文档或演示视频代替实操。
+ 安全越权、数据丢失、不可恢复故障等关键问题实行一票否决。
+ 最终必须能够独立解释架构和核心实现。  
最终项目通过后，才认定整个培养计划毕业。

