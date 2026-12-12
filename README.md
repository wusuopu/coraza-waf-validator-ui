# Coraza Lab

在浏览器中编辑 Coraza SecLang directives、构造 HTTP 请求，并查看真实 WAF 引擎的判定。适合内部调试配置、排查误报和复现规则命中。工具只执行模拟事务，不会访问目标服务器。

## 运行

需要 Go 1.25 或更新版本。不需要安装 Node.js，也没有前端构建步骤。

```bash
go run ./cmd/coraza-lab
```

打开 <http://127.0.0.1:8080>。也可构建为单个二进制：

```bash
go build -o coraza-lab ./cmd/coraza-lab
./coraza-lab -addr 127.0.0.1:8080
```

HTML、JS、自定义样式和规则均嵌入二进制。Tailwind CSS v4 通过浏览器 CDN 加载，因此外部网络会影响 Tailwind 样式，不影响后端编译或请求模拟。

## 使用

1. 在 **CRS 辅助模式**选择是否启用内建 OWASP CRS v4、引擎模式、Paranoia Level 和入站阈值，可补充 CRS 前置或后置规则。加载顺序是 Coraza 推荐配置、CRS setup、页面参数、前置配置、规则文件、后置配置。
2. 在 **自定义模式**直接编辑完整 SecLang 配置。若需要使用内建规则，可引用下列文件：

   ```apache
   Include @coraza.conf-recommended
   SecRuleEngine On
   SecAuditEngine Off
   Include @crs-setup.conf.example
   Include @owasp_crs/*.conf
   ```

3. 输入请求行、连接信息、Headers 和可选正文。工具原样传入 URI，保留重复 Header；第一个 `Host` 同时填充 Coraza 的 `SERVER_NAME`。正文编码只决定如何传入字节，不替代 `Content-Type` 或引擎的正文处理器设置。JSON 内容不会进入浏览器或 API 的 JSON 格式预验证，可以测试 Coraza 如何处理无效 JSON 正文。
4. **验证配置**仅编译 directives；**运行请求**重新编译并模拟请求。可从示例菜单快速试用默认 GET、CRS HTTP 方法策略、自定义头规则和 JSON 正文检查，也可将配置与请求一起作为 JSON 导出、导入。

**解读结果：**「通过」只表示本次事务未被中断；`DetectionOnly` 会记录事件但不执行阻断。分数是 Coraza 事务中可获取的 CRS 入站阻断分数及阈值，不可用时省略。规则事件不是逐条规则跟踪，静默初始化规则不会全部显示。日志包含规则日志及引擎诊断；可以用 `SecDebugLogLevel` 查看更详细的引擎日志。模拟不生成上游响应，所以 Phase 3、4 跳过；原始 TCP 和 HTTP 报文解析不在范围内。

## API

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| GET | `/healthz` | 健康检查 |
| GET | `/api/meta` | 依赖版本及默认场景 |
| GET | `/api/examples` | 示例场景列表 |
| POST | `/api/validate` | 提交 `{ "config": {...} }`，验证配置 |
| POST | `/api/evaluate` | 提交 `{ "config": {...}, "request": {...} }`，运行模拟 |

请求字段可参考 `/api/meta` 的 `defaults` 或页面导出的场景文件。API 返回 `200` 表示工具正常处理请求，即便 WAF 判定为阻断；输入无效返回 `400`，SecLang 编译失败返回 `422`，运行错误返回 `500`。`interruption.status` 是 Coraza 的模拟状态码，不是 API 的 HTTP 状态码。

## 开发

- `cmd/coraza-lab/`：服务入口。
- `internal/api/`：Gin API 和静态资源路由。
- `internal/waf/`：配置装配、规则内嵌、事务适配及结果收集。
- `web/`：原生 HTML、CSS 和 JavaScript。

```bash
go test ./...
```

每次验证或运行均在 Gin 进程内创建独立的 WAF，不需要 worker、数据库或后台任务。默认绑定回环地址，面向可信的内部使用者，不作为生产反向代理。
