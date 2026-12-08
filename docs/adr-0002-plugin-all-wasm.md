# ADR-0002：typun 插件机制「全 WASM」决议与改进计划

> 取代 ADR-0001 中「三档 Adapter / Native 内置插件」的部分。
> 状态：已决定（Accepted）—— 用户决议：**所有插件（含内置增强）一律走 WASM 通道，只有核心内核是原生 Go。**

---

## 0. 决议与一句话结论

**所有插件（含"内置"插件）都以 `.wasm` 形式存在并通过 wazero 加载；核心内核（路由/Hook/数据访问/模板）保持原生 Go。** Native Adapter 与 `.so` 路线彻底取消。

- 好处：插件只有一种形态 → 生命周期/安全/热更新只有一条代码路径，SDK 只需维护一个 ABI，内置与第三方插件用同一套测试与调试工具。这是"全 WASM"最大的结构性收益。
- 代价：连内置插件也要经历"编译成 wasm + 实例化"。**必须解决 Go-wasm 实例化重的问题**（见 §2），否则核心增强（如 SEO、统计）反而变慢。

---

## 1. 全 WASM 下的架构（简化版）

```
          ┌───────────────────────────────────────────┐
          │   Core (原生 Go)                            │
          │   router / views / repo / template engine  │
          │              ↓                               │
          │   Hook Manager (filter / action)            │
          │              ↓  统一 Plugin ABI              │
          │   Plugin Host (internal/wasmhost)           │
          │   - Runtime(共享) + CompiledModule cache    │
          │   - 每插件实例池 (sync.Pool / 每goroutine)    │
          │   - Host Functions: log/get_post/get_config  │
          │                    /set_config/alloc/free    │
          │   - 能力白名单 + 资源限制 + 超时              │
          └───────────────┬─────────────────────────────┘
                          │  wazero（进程内，无外部 runtime）
        ┌─────────────────┼─────────────────┐
   seo.wasm          stats.wasm        3rd-party.wasm
  (内置，Rust/TinyGo) (内置)           (第三方，Go/Rust/C)
```

**核心变化 vs ADR-0001：** 去掉 Native Adapter；`internal/plugins/*` 不再是 Go 包，而是 `plugins/*/plugin.wasm`。内置插件只是"随二进制分发的 wasm 文件"，走完全相同的加载/授权/隔离/热更新路径。

---

## 2. 全 WASM 必须解决的 4 个地基问题（核实自社区实践）

### 2.1 实例化开销 → 编译缓存 + 实例池
- wazero 的 `CompileModule` 只做一次并缓存 `CompiledModule`；**实例有状态、不能并发调同一实例**，因此按「每 goroutine 一实例」或 `sync.Pool` 复用实例。([并发限制与方案](https://blog.gitcode.com/16337222595be9f3c2e1f5492e71ccdb.html)、[wazero-pool](http://git-hub.com/pantopic/wazero-pool))
- Go 编的 wasm 实例化 >1s / 实例，内存大 → **内置高性能插件优先用 Rust 或 TinyGo 编**（体积小、实例化快），Go 编 wasm 仅用于"低频/复杂逻辑"插件。

### 2.2 字符串/JSON 过内存边界 → 固定 alloc/free 约定
- 宿主与 wasm 之间传字符串：插件导出 `alloc(len)->ptr` / `free(ptr,len)`（Rust 用 `allocate/deallocate`，TinyGo/Zig 用 `malloc/free`），宿主 allocate 后写入、读取返回内存、再 free。([三种方案](https://blog.gitcode.com/cd5b131be4b355dd01f1074ac1747551.html))
- **统一 ABI 定死**：所有钩子调用签名 `dispatch(hookId u32, reqPtr u32, reqLen u32) -> u64`（高 32 位=outPtr，低 32 位=outLen），数据为 JSON UTF-8。

### 2.3 Go → sem → wasm 导出函数（ABI 回归点）
- 继续用 ADR-0001 的结论：Go 1.24+ `//go:wasmexport` + Reactor（`-buildmode=c-shared`）或 Rust `wasm32-wasip1`；**不要裸 `//export`**。

### 2.4 热更新/热卸载 → atomic.Pointer + CloseModule
- 三态热更新（参考 [三层热重载架构](https://zread.ai/stevenwang288/Lyapunov-api/25-hot-reload-mechanism)）：配置热更、**插件热替换**（编译新 CompiledModule → 切换实例池 → 旧实例排空后 `CloseModule`）、进程级不重启。用 `atomic.Pointer[PluginInstance]` 无锁读，请求不丢。

---

## 3. 改进后的实施计划（全 WASM 版）

> 目标：先让**一个内置 wasm 插件**在真实请求链路上跑通 filter/action + 热更新，再铺开。

### 阶段 A：内核与 Hook（原生 Go，无 wasm）
| # | 任务 | 产出 | 人日 |
|---|---|---|---|
| A1 | `internal/hook`：filter 链（有序、可中断）、action 通知；核心预埋 `the_content`/`the_title`/`the_excerpt`/`comment_post`/`article_save` 5 点 | hook 包 + 单测 | 3 |
| A2 | 重构成 `internal/{router,repo,view,service}` 分层（当前 main.go 解耦） | 可插拔结构 | 3 |
| A3 | Hook 的"空实现"直连：无插件时零开销 | 基准测试 | 1 |

### 阶段 B：WASM Host 基础设施
| # | 任务 | 产出 | 人日 |
|---|---|---|---|
| B1 | `internal/wasmhost`：wazero Runtime（共享）+ `CompiledModule` 缓存（按文件 hash） | 加载器 | 2 |
| B2 | 实例池（sync.Pool/每 goroutine）+ 实例化超时 + 调用超时 + panic 隔离 | 池 + 保护 | 3 |
| B3 | Host Functions：`log/get_post/get_config/set_config/alloc/free` + 能力白名单 + 无 WASI fs/net | 受限 API | 3 |
| B4 | ABI 层：`dispatch(hookId,reqPtr,reqLen)->u64`，JSON 编解码 + alloc/dealloc 约定 | ABI 包 | 2 |

### 阶段 C：SDK 与首个内置 WASM 插件（验证闭环）
| # | 任务 | 产出 | 人日 |
|---|---|---|---|
| C1 | `sdk/`：Go 版插件 SDK（`//go:wasmexport dispatch`、`RegisterFilter` 包装、alloc/free 生成） | Go SDK | 3 |
| C2 | Rust 版 SDK（TinyGo 简版一并给） | Rust SDK | 2 |
| C3 | **内置插件 #1：SEO**（`the_content` 过滤器，加 canonical/meta） | seo.wasm | 2 |
| C4 | **内置插件 #2：阅读统计**（`article_save`/`the_content` action，调 `set_config`） | stats.wasm | 2 |
| C5 | 验证：两插件在真实请求链路生效 + 基准对比（有/无插件 P99） | 测试报告 | 2 |

### 阶段 D：插件管理与热更新
| # | 任务 | 产出 | 人日 |
|---|---|---|---|
| D1 | `plugin.json` manifest（name/version/hooks/capabilities/entry） | 规范 | 1 |
| D2 | 后台"插件"页：上传/启用/禁用/配置/日志 | 管理 UI | 4 |
| D3 | 热替换：编译新 wasm → 换实例池 → `CloseModule` 旧实例；`atomic.Pointer` 无锁读 | 热更新 | 3 |
| D4 | 能力授权流（manifest 声明 → 后台确认 → host function 按插件授予） | 安全 | 3 |

### 阶段 E：开发者体验与加固
| # | 任务 | 产出 | 人日 |
|---|---|---|---|
| E1 | `typun-plugin` CLI：`new`（Go/Rust 模板）、`build`、`dev`（本地热重载调试宿主） | CLI | 4 |
| E2 | 插件开发文档 + ABI 规范 + 示例仓库 | 文档 | 3 |
| E3 | 资源/内存上限、超时、日志采集、错误上报 | 加固 | 3 |

**合计约 51 人日（≈ 10–11 周 / 1 人）；若只做到阶段 C 闭环验证，约 28 人日（5–6 周）。**

---

## 4. 为什么全 WASM 反而让计划更可控

1. **一条代码路径**：不用维护 Native/WASM 两套加载器、两套测试、两种文档 → 长期维护成本下降。
2. **安全模型统一**：所有插件同处"能力白名单 + 无 WASI"约束下，不会出现"内置插件偷偷全权限"的双标。
3. **热更新天然一致**：内置与第三方插件都支持热替换/卸载。
4. **可验证**：阶段 C 用两个内置 wasm 插件跑通，等于把"第三方插件"的路径提前演练了。

## 5. 风险与缓解

| 风险 | 缓解 |
|---|---|
| 内置插件做 wasm 后性能下降 | 内置高性能插件用 Rust/TinyGo；编译缓存 + 实例池；A3 基准守门 |
| Go wasm 实例化 >1s | 启动期预热实例池 + 懒加载；热路径插件避免用 Go-wasm |
| ABI 一旦发布难改 | ABI 版本号写进 manifest；`dispatch` 预留 version 字段 |
| 调试体验差 | E1 的 `dev` 宿主 + dry-run 返回模拟数据 |
| Go wasmexport 兼容性 | 锁定 Go 版本（≥1.24）+ CI 里跑 ABI 冒烟测试 |

## 6. 与 ADR-0001 的差异清单

- ❌ 删除 Native Adapter / `import _` 内置插件 / `.so` 路线。
- ✅ 所有插件 = wasm，走同一 Host。
- ✅ 新增：实例池、alloc/free ABI、热替换 + CloseModule 明确写入计划。
- ✅ 新增阶段 C 的"两个内置 wasm 插件"作为强制验收关卡（跑不通不上阶段 D）。
