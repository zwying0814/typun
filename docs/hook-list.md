# typun Hook 清单（支撑插件体系）

> 依据：Typecho 官方 hook 语义（[hooks 文档](https://docs.typecho.org/develop/plugin/hooks/)，call/filter/trigger 三类型 + `_N` 优先级）+
> typun 当前真实请求链路（`main.go` 逐行对应）。**每个 hook 都标注了它对应今天 `main.go` 的哪一行**，没有真实调用点的不列入。

---

## 0. 命名与类型约定（对齐 Typecho）

沿用 Typecho 的三类触发方式，语义直接抄，降低插件作者迁移成本：

| 类型 | 语义 | Go 侧签名 |
|---|---|---|
| **filter** | 链式改值，必须返回值，最后一个返回值生效 | `func(value T, args...) T` |
| **action**（=Typecho 的 call） | 通知/副作用，不关心返回值 | `func(args...)` |
| **trigger** | 有插件接管则跳过核心默认实现 | `func(args...) (handled bool)` |

- 命名：`<域>.<对象>.<时机>`，例如 `content.filter`、`comment.after_save`。
- 优先级：注册时带 `priority int`（默认 10，数字小先执行），对应 Typecho 的 `_N` 后缀。
- 句柄：对应 Typecho 的"句柄+钩子名"。我们收敛为扁平字符串 `content.filter`，不搞 Widget 类句柄那套（Go 无 `__get` 魔改，模板额外能力用模板函数实现，见 §5）。

---

## 1. 内容 / 正文（最重要的 filter 区）

代码锚点：`main.go` `articleToView()`（L105–123）里 markdown/html 转换、`renderPage` 之前的 View 构建。

| Hook | 类型 | 触发点（main.go） | 用途（Typecho 对应） |
|---|---|---|---|
| `content.filter` | filter | `articleToView` L116–120，markdown 转成 `ContentHTML` 之后 | **正文加工**（Typecho `contentEx`）。SEO 内链、代码高亮、懒加载图片、加版权尾注（当前"阅读时间"示例就挂这） |
| `content.excerpt_filter` | filter | `articleToView` 取 `Excerpt` 后 | 摘要加工、自动截字 |
| `title.filter` | filter | `articleToView` 设 `Title` 后 | 标题加后缀/替换（Typecho `title` 相关） |
| `content.before_render` | action | `articleToView` 开头 | 渲染前准备（统计、装饰 View） |

> 注意坑（Typecho 文档已强调）：`content.filter` 会同时影响 RSS/描述等"取出正文"的场景。typun 目前还没 RSS，但**设计上 filter 的入参要带 context（是否 single/en RSS）**，避免将来补 RSS 时把"阅读时间"注进 feed。

---

## 2. 文章生命周期

代码锚点：目前**没有后台写文章的逻辑**（文章来自 `db.go` seed）。这些 hook 是"预埋位"，等 P1 后台做出来才会有真实触发点——**必须先有 emit 调用，hook 才有意义**，所以它们和"后台开发"绑定。

| Hook | 类型 | 未来触发点 | 用途 |
|---|---|---|---|
| `article.before_save` | filter | 后台保存文章前 | 自动 slug、正文清洗、违规词拦截 |
| `article.after_save` | action | 保存后 | 缓存失效、建立全文索引、通知 |
| `article.before_delete` / `after_delete` | action | 删除前后 | 关联清理、回收站 |
| `article.published` | action | 状态变为 publish | 推送、站点地图更新 |

---

## 3. 评论（typum 现在唯一有完整写链路的内容）

代码锚点：`main.go` `POST /articles/:slug/comments` L382–415。

| Hook | 类型 | 触发点 | 用途 |
|---|---|---|---|
| `comment.before_save` | filter | L393 校验 content 之后、L400 `DB.Create` 之前 | **反垃圾/Akismet/敏感词**，可改 author/content 或返回拒绝 |
| `comment.after_save` | action | L404 更新计数之后 | 通知站长、Webhook、@提醒 |
| `comment.render` | filter | `buildCommentViews` L244–257，生成 `CommentView` 后 | 评论内容渲染（Markdown、表情、@链接） |
| `comment.status_changed` | action | 审核状态变化 | 通知评论者 |

> `comment.before_save` 用 filter 返回 error/拒绝语义，正好能做成"反垃圾插件"——这是 Typecho 生态最经典的插件类型。

---

## 4. 页面 / 请求级（对 SEO、统计类插件最关键）

代码锚点：`renderPage()` L98–103，是**所有页面渲染的唯一出口**——一个 hook 点覆盖全站。

| Hook | 类型 | 触发点 | 用途 |
|---|---|---|---|
| `page.head` | filter | `renderPage` 输出前，往 `<head>` 注入 | **SEO meta / canonical / OG / 统计脚本 / 站点验证**。最高频插件点 |
| `page.assets` | filter | `renderPage` 渲染 `<head>`/`</body>` 时 | 注入 CSS/JS（主题或插件） |
| `page.foot` | filter | `renderPage` 结束前 | 注入页脚脚本、分析代码 |
| `page.before_render` | action | `renderPage` 开头，data 组装后 | 全局统计、当前页面数据装饰 |
| `page.not_found` | action | L436–438 `NoRoute` / L312 404 分支 | 404 监控、跳转建议 |

> 这里用 **filter 注入 head 字符串**，就能覆盖"SEO 插件、统计插件"两大生态刚需，而且完全不碰主题模板。

---

## 5. 模板（主题侧能力，不是 hook 而是模板函数）

Typecho 有 `___readingTime` / `callWordCount` 这类"给 Widget 加属性/方法"的钩子。Go `html/template` 不能 `__get` 魔改，**改用 `template.FuncMap` 注册模板函数**（比 hook 更干净）：

| 模板函数 | 替代 Typecho 的 | 示例 |
|---|---|---|
| `readingTime` | `___readingTime` | `{{.Article | readingTime}}` |
| `wordCount` | `callWordCount` | `{{wordCount .Article.ContentHTML}}` |
| `gravatar`、`dateFmt`、`truncate` | — | SDK 内置常用函数 |

> 结论：**模板扩展用 FuncMap，不用 hook**。这是 Go 与 PHP 的本质差异，要写进 SDK 文档，避免插件作者照搬 PHP 写法。

---

## 6. 路由 / 后台 / 用户（需后台落地后才有触发点）

与 §2 同理，P1 后台和用户体系做出来后才有 emit 点，**先设计不先实现**：

| Hook | 类型 | 用途 |
|---|---|---|
| `router.register` | action | 插件注册自己的路由（Typecho 插件可注册路由/后台面板） |
| `admin.menu` | filter | 后台菜单注入（Typecho `admin/menu.php::navBar`） |
| `admin.dashboard_widget` | filter | 后台仪表盘卡片 |
| `user.login_before/after` | filter/action | 登录鉴权、双因素、登录日志 |
| `user.register_before` | filter | 注册风控、邀请码 |

---

## 7. 附件 / 上传（后台 P5 后）

| Hook | 类型 | 用途 |
|---|---|---|
| `upload.handle` | trigger | **接管上传**（Typecho `uploadHandle`，做对象存储插件） |
| `upload.after_save` | action | 生成缩略图、CDN 预热 |

---

## 8. 优先级与实现顺序建议

**不要一次全加。** 按"有真实调用点 + 覆盖生态刚需"排序：

| 批次 | Hook | 对应阶段 | 理由 |
|---|---|---|---|
| **第 1 批（立即）** | `page.head`、`page.foot`、`content.filter`、`comment.before_save`、`comment.after_save` | 与 ADR-0002 阶段 A 同步预埋 | 全部在**现有代码**有真实行：`renderPage`/`articleToView`/评论 POST。SEO、统计、反垃圾三大插件类型立刻可写 |
| **第 2 批（P1 后台）** | `article.before_save/after_save/published`、`comment.render` | 后台落地时 | 有后台才有 emit |
| **第 3 批（后台+用户）** | `router.register`、`admin.menu`、`user.*` | 后台完整后 | 扩展型插件需要 |
| **第 4 批（P5）** | `upload.handle`、`upload.after_save` | 上传功能时 | 对象存储插件 |

---

## 9. 硬性约束（写进 SDK，防止踩坑）

1. **每个 hook 必须先有 emit 调用点，才允许出现在 SDK 里**——否则插件作者挂了回调永不触发，是最伤生态的事。
2. **filter 必须容错**：插件返回 nil/error 时用原值 fallback（Typecho 的教训：忘了 return 正文会消失）。Go 侧用 `defer/recover` 包住每个插件回调，**一个插件 panic 不能拖垮整站**。
3. **WASM 隔离**：每个 hook 回调若来自 wasm 插件，经 Host 调用，受 B 阶段的超时/资源限制约束。
4. **context 透传**：`content.filter` 等要能拿到"当前是不是 single/rss/admin"，否则会污染 feed（见 §1 坑）。
5. **顺序稳定**：同优先级按"插件启用顺序"稳定排序，保证可复现。
