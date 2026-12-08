# ADR-0001：typun 插件机制路线（WASM + 统一 SDK + Hook）

> 背景：评估目标为"Go 生态的 Typecho"。本文档针对用户提供的 WASM/wazero 方案做核实与落地设计。
> 状态：提案（Proposed）

---

## 0. 一句话结论

**方向对，可以采纳为"第三方插件"的主路线；但不能当作"唯一路线"，且原方案省略了 4 个必须处理的关键成本。** 最终架构应是：**核心 Go 内核 + Hook 系统 + 统一 Plugin SDK + 三档实现（Native 编译期内置 / WASM 第三方隔离 / 可选 RPC 独立进程）**。

---

## 1. 原方案哪些是对的（采纳）

1. **wazero 纯 Go、进程内加载**：正确。不需要外部 runtime，`GOOS` 无关，Windows/Linux 都能跑，对 typun（现在是 Windows 开发）非常友好。
2. **Host Function 暴露 CMS 能力，而非直接传 Go 对象**：正确且是强制项。WASM 只能通过导入（import）的函数与宿主交互，数据走 JSON / 自定义二进制 ABI 是社区标准做法。
3. **WASM 提供内存与能力隔离**：基本正确。线性内存独立，未暴露的 host function 就不可达。
4. **统一 SDK 抽象、不让插件作者感知底层是 Go 还是 WASM**：**这是全篇最有价值的一条**，应作为核心设计原则。
5. **表里"原生 Go 插件不支持 Windows/需要匹配版本"**：正确。`plugin` 标准库在 Windows 上不可用、且要求宿主与插件完全同版本同依赖，这就是为什么 native 插件应走"编译期内置"而不是 `.so` 动态加载。

---

## 2. 原方案漏掉的 4 个坑（必须提前决策）

### 坑 1：Go 编译出的 WASM 模块实例**很重**
多个来源提到：**用 Go 编译的 wasm 模块，单实例化可能 >1 秒，且每个实例占内存很大**（Go runtime + GC + 调度器都被编进 wasm）。
- 影响：如果每个请求、每个钩子都 new 一个实例，性能直接崩。
- 对策：
  - **模块编译（`CompileModule`）只做一次并缓存**，`InstantiateModule` 按需复用/池化——注意 WASM 实例**有状态、不可并发重入**，只能"每 goroutine 一个实例"或"加锁单实例"，实例池是常见解法。
  - 对高频钩子（`the_content` 每篇文章都跑）优先用 **Rust/TinyGo 编的 wasm**（体积小、实例化快），而不是标准 Go 编的。
  - 长期钩子尽量"编译期/启动时执行一次"，避免热路径频繁进 wasm。

### 坑 2：Go → WASM 的导出 ABI 是**新东西**，不是随便 `//export` 就行
- 老办法（`//export` + `func main(){}`）在 wasip1 下有严格约束；**Go 1.24+ 才引入官方 `//go:wasmexport`**，且模块要编成 **Reactor 模式**（`-buildmode=c-shared`），而不是 command 模式。
- 影响：原方案里 `GOOS=wasip1 GOARCH=wasm go build -o hello.wasm .` + `//export hello` 的写法**在多数情况下跑不通**（原方案自己也注了"需根据目标运行时验证"）。
- 对策：**明确锁定"自定义 Host ABI"**——用 `//go:wasmexport`（Go 1.24+）或 Rust `wasm32-wasip1` 导出固定签名的函数（如 `hook_dispatch(ptr,len)->ptr,len`），数据一律走"线性内存里的 JSON 字符串 + alloc/free"，不要依赖语言默认 ABI。这一点必须写进 SDK 文档定死。

### 坑 3：WASM **不是自动安全沙箱**
- 原方案第 5 点自己也说了，但容易被忽略：**host function 暴露多少权限，插件就有多少权限**。若图省事暴露了 `fs.read`、`http.request`，沙箱等于没有。
- 对策：
  - 默认**不挂载 WASI 文件系统/网络**（`wazero.NewModuleConfig()` 不给 stdio/fs/env）。
  - 能力按"插件在 manifest 里声明 + 后台授权"授予，做成能力白名单（capability-based）。
  - 资源限制（CPU 时间/内存）需主动配置，否则恶意/失控插件能拖垮进程。

### 坑 4：性能与调试体验不如 PHP 插件
- Typecho 插件是 PHP include，零编译、改完即生效、断点就是 `var_dump`。WASM 插件需 **编译成 .wasm + 上传 + 实例化**，出错只能看日志/返回码，调试体验差一个量级。
- 影响：第三方插件作者的入门门槛其实**比 PHP 高**，别指望"下载即用"那么简单就形成生态。
- 对策：把 SDK 做得极薄、提供脚手架（`typun-plugin new`）一键生成 Go/Rust 模板 + 本地 `typun-plugin dev` 热重载调试；核心钩子点提供"直接返回模拟数据"的 dry-run。

---

## 3. typun 的落地架构（三档 Adapter 统一 SDK）

```
                    ┌─────────────────────────────┐
                    │        Hook Manager          │  internal/hook
                    │  filter: the_content/title   │
                    │  action: comment_post/...    │
                    └──────────────┬──────────────┘
                                   │ 统一 Plugin 接口
                    ┌──────────────┴──────────────┐
                    │        Plugin SDK            │  internal/sdk
                    │  Plugin / Hook / Router /    │
                    │  Database / Storage / Admin  │
                    └──────┬───────┬───────┬───────┘
                  Native   │  WASM │  RPC  │
                 Adapter   │Adapter│Adapter│
                    │      │       │       │
             编译期内置   wazero   go-plugin(子进程)
             import _    .wasm    (可选，后续)
```

**关键设计点：**

1. **Hook 系统是地基，先于插件**。仿 Typecho：`filter`（可链式改值，如 `the_content`）与 `action`（副作用，如 `comment_post`）。接口大致：
   ```go
   type Hook struct{ Name string }
   func (h *Hook) Filter(dst *Value)          // 链式修改
   func (h *Hook) Action(payload any)         // 通知
   ```
   插件通过 `sdk.RegisterFilter("the_content", fn)` 挂载。**WASM 插件也走同一接口**，由 WASM Adapter 在内部把 `fn` 桥接成 host 调用。

2. **Native Adapter（内置插件）**：`internal/plugins/x` 包 + `import _ "typun/internal/plugins/x"` 注册，**编译进二进制**。高权限、高性能，用于 SEO/站点地图这类核心增强。不做 `.so` 动态加载。

3. **WASM Adapter（第三方插件）**：`plugins/<name>/plugin.wasm` + `plugin.json`（manifest：name/version/hooks/capabilities）。用 wazero：
   - 启动时 `CompileModule` 一次、缓存 `CompiledModule`；
   - 调用时从**实例池**取/建实例；实例化超时保护；
   - 所有数据经线性内存 JSON 交换，导出固定签名 `hook(namePtr,nameLen,dataPtr,dataLen)->(outPtr,outLen)`；host 侧提供 `alloc/free`、`log`、受限的 `get_post/get_config/set_config`。
   - **不挂载 WASI fs/net**。

4. **RPC Adapter（未来）**：`hashicorp/go-plugin` 子进程，用于需要独立语言栈/重依赖的插件。**先不做**，SDK 预留接口即可。

5. **数据/API 契约是真正的长期成本**：`get_post` 返回什么字段、`the_content` 的入参出参——这套 **Plugin API 一旦发布就要长期兼容**。建议先用 `internal/sdk` 里定义 Go 结构体，manifest 与文档从它生成，避免文档漂移。

---

## 4. 与 Typecho 的差异（如实告诉用户）

| 能力 | Typecho(PHP) | typun(WASM 路线) |
|---|---|---|
| 插件写什么 | PHP，改完即生效 | Go/Rust/C → 编译 .wasm 后上传 |
| 热装/热卸 | 启用/禁用即可 | 支持（加载/卸载实例） |
| 隔离 | 无（同一 PHP 进程，全权限） | 有（内存+能力隔离，但需主动限制） |
| 调试 | var_dump/断点 | 日志/返回码，需脚手架辅助 |
| 性能 | 解释执行慢 | 接近原生，但**Go 版 wasm 实例化重** |
| 生态门槛 | 低 | **中**（要会编译到 wasm） |

**结论：WASM 换来了隔离与跨平台，但牺牲了"PHP 式零门槛"。这是必然代价，不是实现问题。**

---

## 5. 对 typun 的建议实施顺序（更新路线图 P3–P4）

| 步骤 | 内容 | 周期 |
|---|---|---|
| 3.1 | `internal/hook`：filter/action 内核，核心预埋 `the_content`/`the_title`/`comment_post` 等 5–8 个点 | 3–5 天 |
| 3.2 | `internal/sdk`：Plugin 接口 + RegisterXxx + 数据契约（先 Go 结构体） | 3–5 天 |
| 3.3 | Native Adapter + 2 个内置示例插件（SEO、文章阅读数）验证 Hook 可用 | 3 天 |
| 4.1 | WASM Adapter：wazero 加载/编译缓存/实例池 + host functions + JSON ABI | 1–2 周 |
| 4.2 | 插件 manifest、能力授权、后台"插件管理"页 | 1 周 |
| 4.3 | `typun-plugin` 脚手架（Go/Rust 模板 + dev 热重载） | 3–5 天 |
| 4.4 | 安全加固：默认无 WASI、能力白名单、资源限制、超时 | 3–5 天 |

**P3+P4 合计约 4–6 周（1 人）。** 比原评估的"3–6 周"略增，因为补上了 ABI/实例池/安全三块真实工作。

---

## 6. 决策摘要

- ✅ **采纳**：wazero 进程内 WASM 作为第三方插件主路线。
- ✅ **采纳**：Host Function + JSON ABI 交互、统一 SDK 三档 Adapter。
- ⚠️ **修正**：不要用裸 `//export`；用 Go 1.24+ `//go:wasmexport` + Reactor 或 Rust `wasm32-wasip1`，数据走线性内存 JSON。
- ⚠️ **补充**：模块编译缓存 + 实例池（Go wasm 实例化 >1s/实例），否则性能不可接受。
- ⚠️ **补充**：默认关闭 WASI fs/net + 能力白名单 + 资源/超时限制。
- ⚠️ **补充**：先做 Hook + SDK + Native Adapter 跑通，再上 WASM；别一开始就啃 WASM。
- ❌ **不做**：`.so` 动态插件（Windows 不支持、版本强绑定）。
