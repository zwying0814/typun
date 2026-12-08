# Typun → "Golang 生态下的 Typecho" 可行性评估

> 评估对象：当前仓库 `typun`（Go 1.27 / Gin 1.12 / GORM 1.31 / SQLite，约 650 行）
> 目标：把它打造成 Go 生态的 Typecho——可换主题、可装插件、支持热更新。

---

## 一、现状盘点

| 维度 | 现状 | Typecho 对应物 |
|---|---|---|
| 规模 | `main.go` 444 行 + `db.go` 201 行，单体 | Typecho 约 3 万行 PHP，MVC 分层 |
| 路由 | Gin 在手写 `main()` 里逐条注册 | `Router` + 路由表 |
| 模板 | `html/template`，8 个页面 + `layout.html`，启动时 `template.ParseFiles` 全量解析并缓存到 `pages` map | 主题 = 一组 PHP 模板，运行时 include |
| 数据层 | GORM + SQLite，`Article/Comment/Meta/Relationship` 四表，已仿 Typecho 的 contents/metas/relationships | 同构，方向正确 |
| 后台 | **完全没有**（无登录、无编辑、无上传） | 完整 admin（文章/分类/评论/设置/用户） |
| 主题机制 | **无**，模板路径硬编码在 `loadPage` | `usr/themes/<name>/`，`themeConfig` 表单 |
| 插件机制 | **无** | 钩子（`Typecho_Plugin`）+ 插件类，靠 `activate/deactivate` 生命周期 |
| 热更新 | 仅 `.air.toml`（Air 编译器热重载**进程**，非生产级热更新） | 无（PHP 天然每请求重新执行） |
| 内容渲染 | goldmark markdown + html 双模式 | Markdown 插件 |

**结论：现在是"一个好看的静态博客后端"，距离 Typecho 的形态还有三个大件（后台、主题、插件）和一个小件（热更新）。**

---

## 二、总体难度评估

| 模块 | 难度 | 工作量（1 人） | 风险点 |
|---|---|---|---|
| 后台管理 CRUD | ★★☆☆☆ | 3–5 天 | 鉴权、CSRF、上传安全 |
| 主题机制 | ★★★☆☆ | 1–2 周 | Go 模板能力弱于 PHP；配置表单需要设计 DSL |
| 插件机制 | ★★★★★ | 3–6 周+ | **Go 无运行时加载、无动态代码求值**，这是与 PHP 最本质的鸿沟 |
| 热更新（生产） | ★★★★☆ | 1–2 周 | 进程平滑重启、连接排空、状态迁移 |
| 内容/媒体/用户体系补全 | ★★★☆☆ | 1 周 | 迁移兼容（Typecho 数据导入） |

> 一句话：**前 80% 的体验可 1 个月内做出雏形，但"插件生态"这一项会决定它能否真的叫 Typecho。**

---

## 三、主题机制（建议方案）

### 目标形态
```
themes/
  soak/
    theme.json        # 元信息：name/version/author/parent(screenshot)
    config.json       # 声明可配置项 → 自动生成后台设置表单
    layout.html       # 主布局
    index.html
    article.html
    assets/style.css
```

### 技术选型（Go 现实约束）
1. **模板引擎**：继续用 `html/template`。
   - 优点：标准库、安全转义、支持 `{{template}}`/`{{define}}` 组合，已能覆盖 Typecho 主题 90% 场景。
   - 缺点：不能像 PHP 那样在模板里任意写逻辑；需要把大部分数据在 Go 侧准备好（本仓库 `ArticleView` / `MetaView` 就是这个思路，方向正确）。
   - 增强：可引入 `sprig` 函数库补齐 `date`/`default`/`truncate` 等辅助函数。
2. **加载方式**：启动时按 `themes/<active>` 目录 `ParseFS` 解析成 `*template.Template`；切换主题 = 重新解析 + 原子替换 `atomic.Pointer[template.Template]`，无需重启。
3. **主题配置**：`config.json` 描述字段（类型：text/textarea/select/color/switch），后台据此渲染表单，值存 settings 表；模板里通过 `{{.Site.ThemeOptions.xxx}}` 读取。
4. **母主题继承**：实现 `parent` 字段做模板 fallback（查找链：子主题 → 母主题 → 内置 default），这是 Typecho 子主题能力的关键。
5. **静态资源**：主题自带 `assets/`，路由 `/theme/<name>/assets/*filepath` 映射到磁盘。

### 难点
- 让"非程序员也能换主题"需要一套**稳定的模板数据契约**（哪些 `.Post` `.Site` `.Archive` 字段永远存在）。这本质是 API 设计，比写代码更花心思。
- Go `html/template` 无法在模板里查数据库，必须把所有数据预加载进 View 结构体——性能更好但主题作者自由度低。可考虑对高级主题提供 `template.FuncMap` 暴露受限的数据访问函数。

### 难度小结：★★★☆☆，可控，是三个大件里最值得先做的。

---

## 四、插件机制（最难，决定成败）

PHP 的 Typecho 插件之所以能做，是因为：**解释执行 + 反射 + 运行时 include + 全局钩子**。Go 是**编译型 + 静态链接**，四道墙：

| PHP 能做 | Go 的现实 |
|---|---|
| `include` 一个 .php 文件即加载插件 | 不能运行期编译执行任意 Go 代码 |
| 插件随意调用核心 API | 只能调暴露出来的接口（编译期确定的 interface） |
| 全局 `Typecho_Plugin::factory()->hook()` | 可以，但需要核心预埋所有钩子点 |
| 插件带自己的模板/静态资源 | 可以（文件层面没问题） |

### 可选的三条路线

**路线 A：编译期插件（推荐起步）**
- 插件 = 一个 Go 包，实现 `Plugin` 接口（`Name()`/`Activate()`/`Deactivate()`/`Filter()`）。
- 用 `plugin` 标准库（`.so`）运行时加载 —— **但 Linux 限定、Windows 不支持、Go 版本必须完全一致**，对"用户下载插件装上就能用"极不友好。
- 更现实：`internal/plugins/` 目录 + `import _` 注册表，**重新编译**打包进二进制。等于"预装插件"，不能热装。

**路线 B：解释型插件（真 Typecho 体验，推荐）**
- 内嵌一个轻量脚本引擎：`goja`（JS，成熟，适合做钩子/过滤器）、`gopher-lua`（Lua，轻量）或 `expr`（仅表达式）。
- 插件 = `plugins/<name>/plugin.js` + `plugin.json`，暴露 `Hook('filter', 'the_content', fn)` 与受限 API（读写 settings、查少量数据）。
- 优点：**热加载、沙箱、跨平台、用户可写**，最接近"PHP 插件"的体验。
- 缺点：多一层运行时；要给插件作者一套 JS/Lua 版的"核心 API 文档"；性能弱于原生（但对博客无所谓）。

**路线 C：WASM 插件（前沿，成本高）**
- `hashicorp/go-plugin`（RPC 子进程）或 `wazero`（WASM）。隔离性最好，工程复杂度最高。适合插件生态成熟后再上。

### 核心必须先做的是"钩子体系"
无论哪条路线，都得先在核心预埋钩子，仿 Typecho 的 `Typecho_Plugin::factory()`：

```
filter:  the_content / the_title / the_excerpt     （内容加工，可链式）
action:  article_render / comment_post / user_login （副作用）
```
核心在关键位置调用 `Hook.Apply("the_content", html)` / `Hook.Fire("comment_post", c)`。建议做 `internal/hook` 包，线程安全、有序执行、可插件间传递。

### 难度小结：★★★★★
- 若接受"编译期插件 / WASM 子进程"，难度降到 ★★★☆，但生态门槛高；
- 若要做"下载即用、热装热卸"的 JS 插件，难度仍在 ★★★★☆，需要 3–6 周打磨 + 长期 API 维护承诺。
- **这是 Go 重写 Typecho 最需要提前想清楚的决策点，建议单独写一份 ADR 定路线。**

---

## 五、热更新

要把三件事分开看：

1. **开发热重载**：`.air.toml` 已就绪，够用，无需改。
2. **主题热切换**：切主题重解析模板 + 原子替换（见三），**免重启**，一天可做。
3. **插件热加载**：路线 B 天然支持（重新加载脚本）；路线 A（`.so`）几乎做不了；需引入"启用/禁用插件"状态表。
4. **生产二进制热更新**（可选、非必需）：用 `graceful restart`——继承 listener fd（`SO_REUSEPORT` 或 fd 传递），新进程起来再让旧进程排空连接；或用 systemd socket activation。工作量约 1 周，博客场景**优先级低**，建议用"新二进制 + `graceful` 重启脚本"即可。

### 难度小结：★★★☆☆（主题/插件热切已足够，全量进程热更非刚需）。

---

## 六、建议的落地路线图

| 阶段 | 内容 | 周期 |
|---|---|---|
| P0 | 抽 `internal/` 分层（router/service/repo/view/template），解耦当前 main.go | 2–3 天 |
| P1 | 后台管理系统（登录 + 文章/分类/标签/评论/设置 CRUD） | 1 周 |
| P2 | 主题机制（themes/ 目录、theme.json、config 表单、母主题继承、静态资源路由） | 1–2 周 |
| P3 | 钩子系统 `internal/hook`（先 filter/action 两类，核心预埋点） | 3–5 天 |
| P4 | 插件机制（**先定 ADR 选路线**：建议 goja JS 插件 for 热装体验，或编译期注册 for 稳） | 3–6 周 |
| P5 | 数据迁移工具（Typecho SQLite/MySQL 导入 poems） + 媒体上传 | 1 周 |
| P6 | 生产热更新脚本 / 文档 / 插件与主题开发者文档 | 1 周 |

**总计：MVP（P0–P2）约 1 个月；带插件生态的完整版 2–3 个月（1 人全职）。**

---

## 七、结论

- **可行，且方向正确**：数据模型已经仿 Typecho 的 contents/metas/relationships，这是最大的加分项。
- **主题机制**是性价比最高、风险最低的一块，Go 用 `html/template` + 原子重载即可实现接近 PHP 主题的体验，建议优先做。
- **插件机制**是真正的分水岭：Go 的静态编译与 PHP 的解释执行有本质差别，**不要试图照搬 Typecho 的 `.php` 插件**，应用"钩子内核 + 脚本/WASM 插件"重新设计，并把它当作一个需要长期维护的公开 API。
- **热更新**需求要拆开看：主题热切和插件热装可以做到免重启；进程级二进制热更不是博客刚需，用优雅重启即可。
- **最大隐性成本不是代码，是"契约"**：稳定的模板数据契约 + 稳定的插件 API，才是能不能形成生态的关键。
