# typun 对标 Typecho：差距清单与任务路线

> 依据：Typecho 1.3 官方文档（[目录结构](https://docs.typecho.org/develop/core/architecture/)、[插件生命周期](https://docs.typecho.org/develop/plugin/structure/)）+ typun 当前代码（`main.go` 444 行 + `db.go` 201 行）。
> 结论前置：**typun 现在是一个"只读的展示站"——数据全部来自 seed，没有后台、没有用户、没有主题机制、没有插件机制、没有安装程序。距离 Typecho 缺的是"一整个 CMS 的骨架"。**

---

## 0. Typecho 的完整能力面（对标基准）

| 层 | Typecho 有 | typun 现状 |
|---|---|---|
| 入口 | `index.php` 唯一入口 + install 程序 | `main.go` 单入口，**无安装程序** |
| 框架层 | `var/Typecho/`：Widget 基类、Router、Plugin、Db、Request/Response、Cookie、I18n、Form、Http | 散在 `main.go`/`db.go`，**无分层** |
| 应用层 | `var/Widget/`：Archive、Contents、Comments、Metas、Users、Options、Plugins、Themes、Upload、Login... | 几个 Gin 闭包，**无 Widget/服务层** |
| 后台 | `admin/`：文章/分类/标签/评论/用户/设置/插件/主题/备份/升级 | **完全没有** |
| 主题 | `usr/themes/<name>/` + themeConfig 表单 + 母主题 | 硬编码 `templates/`，**无主题机制** |
| 插件 | `usr/plugins/<name>/Plugin.php` + PluginInterface 四方法 + Hook | **无插件机制** |
| 用户/权限 | Users 表 + 角色（admin/editor/contributor/visitor） | **无** |
| 选项/设置 | Options 表（键值 + 序列化） | **无**（全是 Go 变量硬编码） |
| 附件/媒体 | `/usr/uploads/` + Upload Widget + 缩略图 | **无** |
| Feed/RSS | Feed Widget（RSS/Atom） | **无** |
| 搜索 | 内置搜索 Widget | 前端字符串过滤（`HasQuery`），**无服务端搜索** |
| 归档/分页 | 日期归档、分类标签、分页 | 分类/标签有，**无日期归档、无分页** |
| 安装/升级 | install.php + 升级脚本 | **无** |
| 国际化 | `usr/langs/*.mo` + `_t()` | **无** |
| XML-RPC / Pingback | IXR 库 | **无**（可选） |
| REST/Action | `/action/<name>` 分发器 | 无统一 action 体系 |

---

## 1. 差距分成 4 类（按性质，不按 Typecho 目录）

### A. 结构性缺失（不补，后面全是歪的）
1. **没有分层**：路由、业务、数据、视图全挤在 `main.go`。
2. **没有"选项/设置"层**：站点名、分页数、主题选项、插件配置现在都没地方存。
3. **没有"用户/权限"概念**：没有它，后台、插件授权、评论审核都无从谈起。

### B. 功能缺失（Typecho 有、typun 无）
后台 CRUD、用户系统、媒体上传、RSS、分页、日期归档、服务端搜索、安装程序。

### C. 扩展性缺失（你已决定做的）
主题机制、插件机制（全 WASM，见 ADR-0002）、Hook 系统（见 hook-list.md）。

### D. 工程质量
测试、错误处理、日志、配置管理、迁移/升级、文档。

---

## 2. 推荐起点：不要从"插件"开始

**最合适的起点是【A 结构性重构 + B 最小后台】，不是插件。** 理由：

- 插件要在 Hook 上注册、要读 Options、要能授权给用户、要能挂后台面板——**这些地基现在一个都没有**。
- 没有后台，连"发一篇文章"都得改 `db.go` seed，Hook 的 `article.before_save` 这些点根本不存在（见 hook-list.md §2 已指出）。
- 所以正确顺序是：**先有"能写"的 CMS → 再有 Hook → 最后上 WASM 插件**。

---

## 3. 任务清单（分批次，含依赖与验收）

> 每项标注：预估人日 / 依赖 / 验收标准。**按批次顺序做，不要跳。**

### 批次 P0：地基重构（必须先做）— 约 8 人日
| # | 任务 | 人日 | 依赖 | 验收 |
|---|---|---|---|---|
| P0-1 | 抽目录：`internal/{router,handler,service,repo,view,model,config}`；`main.go` 只留装配 | 3 | — | 行为不变，`go build` 通过，现有页面全正常 |
| P0-2 | `Options` 层：options 表（key/value/type），封装 `Get/Set/GetAll`；站点名/分页/主题等迁进去 | 2 | P0-1 | 站点标题从 DB 读，改 DB 即生效 |
| P0-3 | `config` 加载：把硬编码的 `:8080`、db 路径等做成配置（env + 文件） | 1 | P0-1 | 改端口不重编译 |
| P0-4 | 统一错误处理 + 日志中间件（区分 404/500、记录 panic） | 1 | P0-1 | 一个 handler panic 不拖垮进程 |
| P0-5 | 基础测试骨架（handler 级 httptest + repo 级内存 sqlite） | 1 | P0-1 | `go test ./...` 跑通 |

### 批次 P1：用户与鉴权（后台前提）— 约 6 人日
| # | 任务 | 人日 | 依赖 | 验收 |
|---|---|---|---|---|
| P1-1 | `User` 模型 + 角色（admin/editor/contributor/visitor）+ 密码哈希（bcrypt） | 2 | P0 | 建首个管理员 |
| P1-2 | 登录/登出/会话（Cookie session 或 JWT）+ CSRF 保护 | 2 | P1-1 | 登录后才可进后台 |
| P1-3 | 权限中间件（按角色拦截） | 1 | P1-2 | 非 admin 不能改设置 |
| P1-4 | 用户管理 CRUD（后台） | 1 | P1-3 | 增删改查用户 |

### 批次 P2：后台内容管理（让 typun 能"写"）— 约 10 人日
| # | 任务 | 人日 | 依赖 | 验收 |
|---|---|---|---|---|
| P2-1 | 后台布局（dashboard + 菜单 + 登录态） | 2 | P1 | 能进后台首页 |
| P2-2 | 文章 CRUD（Markdown 编辑器/预览、草稿/发布、slug 自动生成） | 3 | P2-1 | 后台发文 → 前台可见 |
| P2-3 | 分类/标签管理（metas + relationships 维护） | 2 | P2-2 | 新建分类并挂文章 |
| P2-4 | 评论管理（列表/审核/通过/垃圾/删除/回复） | 2 | P2-1 | 评论审核流转 |
| P2-5 | 站点设置页（Options 可视化） | 1 | P2-1 | 后台改站点名/描述 |

### 批次 P3：Hook 内核（原生 Go，无 wasm）— 约 8 人日
| # | 任务 | 人日 | 依赖 | 验收 |
|---|---|---|---|---|
| P3-1 | `internal/hook`：filter 链 / action / trigger 三类 + priority + panic 隔离 | 3 | P0 | 单测覆盖三类语义 |
| P3-2 | 埋第 1 批 emit 点：`page.head`/`page.foot`/`content.filter`/`comment.before_save`/`comment.after_save`（见 hook-list.md） | 2 | P3-1 | 用 Go 内置假插件验证生效 |
| P3-3 | 埋第 2 批 emit 点：`article.before_save`/`after_save`/`published`/`comment.render` | 2 | P2 | 后台发文时触发 |
| P3-4 | 无插件零开销基准 | 1 | P3-1 | 关闭时与现状无差异 |

### 批次 P4：主题机制 — 约 10 人日
| # | 任务 | 人日 | 依赖 | 验收 |
|---|---|---|---|---|
| P4-1 | `themes/<name>/` 目录 + `theme.json`；启动 `ParseFS` + `atomic.Pointer` 热切换 | 3 | P0 | 切主题免重启 |
| P4-2 | `config.json` 主题选项 → 后台表单（写 Options `theme:<name>`） | 2 | P2-5 | 后台改主题配色生效 |
| P4-3 | 母主题继承（parent 查找链：子→母→default） | 2 | P4-1 | 子主题只覆盖部分模板 |
| P4-4 | 主题静态资源路由 `/theme/<name>/assets/*` | 1 | P4-1 | 资源可访问 |
| P4-5 | 把现有 `templates/` 改造成 `themes/default/` 作为示例主题 | 2 | P4-1 | 默认主题跑通全站 |

### 批次 P5：插件机制（全 WASM，见 ADR-0002）— 约 30 人日
> 前置硬条件：**P3 Hook 内核 + P4？不依赖主题，但依赖 P2 后台（插件管理页）与 P1 用户（授权）。**
| # | 任务 | 人日 | 依赖 |
|---|---|---|---|
| P5-1 | `internal/wasmhost`：wazero Runtime + CompiledModule 缓存 + 实例池 + 超时/panic 隔离 | 6 | P3 |
| P5-2 | Host Functions（log/get_post/get_config/set_config/alloc/free）+ 能力白名单 + 默认无 WASI | 3 | P5-1 |
| P5-3 | ABI：`dispatch(hookId,reqPtr,reqLen)->u64` + JSON + alloc/dealloc 约定 | 2 | P5-1 |
| P5-4 | Go/Rust 插件 SDK + `//go:wasmexport` 验证 | 5 | P5-3 |
| P5-5 | 内置 wasm 插件 #1 SEO（page.head/content.filter）、#2 阅读统计（验证闭环） | 4 | P5-4 |
| P5-6 | `plugin.json` manifest + 后台插件管理（上传/启用/禁用/配置/日志） | 4 | P2, P5-2 |
| P5-7 | 热替换（编译新 module → 换实例池 → CloseModule）+ 能力授权流 | 4 | P5-6 |
| P5-8 | `typun-plugin` CLI（new/build/dev 热重载）+ 开发文档 | 4 | P5-5 |

### 批次 P6：Typecho 功能补全（可与 P4/P5 并行）— 约 12 人日
| # | 任务 | 人日 | 依赖 | 验收 |
|---|---|---|---|---|
| P6-1 | 分页（列表/归档） | 1 | P0 | 每页 N 篇 |
| P6-2 | 日期归档（年/月） | 1 | P0 | `/date/2026/11` |
| P6-3 | 服务端搜索（标题/摘要/正文，SQL LIKE 或 FTS5） | 2 | P0 | 搜索结果准确 |
| P6-4 | RSS/Atom Feed | 1 | P0 | 订阅可用 |
| P6-5 | 媒体上传（本地存储 + 限制类型/大小） | 3 | P2 | 后台上传图片插文章 |
| P6-6 | 安装程序（生成 config + 建表 + 首个管理员） | 2 | P1 | 空库可一键安装 |
| P6-7 | 数据迁移（Typecho SQLite/MySQL → typun） | 2 | P2 | 导入文章/分类/评论 |

### 批次 P7：工程质量与发布 — 约 6 人日
| # | 任务 | 人日 | 依赖 |
|---|---|---|---|
| P7-1 | 测试补齐（handler/repo/hook/wasmhost 关键路径） | 3 | 全部 |
| P7-2 | 日志/配置/文档（部署、开发、插件与主题作者文档） | 2 | 全部 |
| P7-3 | 优雅重启 + 打包（单二进制 / Docker） | 1 | 全部 |

---

## 4. 总览与建议

| 批次 | 内容 | 人日 | 里程碑 |
|---|---|---|---|
| P0 | 地基重构 | 8 | **能分层、能配置** |
| P1 | 用户鉴权 | 6 | **能登录后台** |
| P2 | 后台内容管理 | 10 | **能写文章 ← 第一个可用版** |
| P3 | Hook 内核 | 8 | **有扩展点** |
| P4 | 主题机制 | 10 | **能换皮** |
| P5 | 插件机制（WASM） | 30 | **能装插件 ← 对标 Typecho 核心** |
| P6 | Typecho 功能补全 | 12 | **功能完整度对齐** |
| P7 | 工程质量 | 6 | **可发布** |
| **合计** | | **~90 人日（1 人 4–5 个月）** | |

**最小可用（MVP）= P0+P1+P2 ≈ 24 人日（约 5 周）**，做到这里 typun 就已经是一个"能发文章、有后台"的完整博客。

**核心建议（回到"从哪里开始"）：**
1. **今天就从 P0-1 开始**（拆 `internal/` 分层），这是所有后续工作的前提，不拆没法加主题/插件。
2. **绝不要先做插件**：P5 需要 P1/P2/P3 全部就位。先做插件会反复推倒。
3. **P0→P1→P2 是最短可用路径**，先让 typun "能写文章"，再谈主题和插件。
4. **P5 开工前必须先把 ADR-0002 的 ABI 和 SDK 定死**，否则插件生态会返工。

---

## 5. 一句话回答

> typun 现在缺的是**整个 CMS 骨架**：分层、用户、后台、选项、主题、插件、上传、Feed、分页、安装。**起点应从 P0 地基重构 + P2 最小后台开始，插件机制（P5）放到地基和后台稳定后再做——因为 Hook 和插件都需要"后台发文章"提供真实触发点。**
