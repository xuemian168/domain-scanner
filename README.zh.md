[English](./README.md) | 中文

# 域名扫描器 Domain Scanner —— 批量查询可注册域名

[![Release](https://img.shields.io/github/v/release/xuemian168/domain-scanner)](https://github.com/xuemian168/domain-scanner/releases/latest)
[![Downloads](https://img.shields.io/github/downloads/xuemian168/domain-scanner/total)](https://github.com/xuemian168/domain-scanner/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/xuemian168/domain-scanner.svg)](https://pkg.go.dev/github.com/xuemian168/domain-scanner)
[![Go Report Card](https://goreportcard.com/badge/github.com/xuemian168/domain-scanner)](https://goreportcard.com/report/github.com/xuemian168/domain-scanner)
[![codecov](https://codecov.io/gh/xuemian168/domain-scanner/branch/main/graph/badge.svg)](https://codecov.io/gh/xuemian168/domain-scanner)
[![Mentioned in Awesome Go](https://awesome.re/mentioned-badge.svg)](https://github.com/avelino/awesome-go)
[![License](https://img.shields.io/badge/license-AGPL--3.0-green.svg)](LICENSE)
[![GitHub Stars](https://img.shields.io/github/stars/xuemian168/domain-scanner.svg?style=social)](https://github.com/xuemian168/domain-scanner/stargazers)

**批量找出还能注册的域名。** 域名扫描器会生成候选域名（例如所有 3 位字母 `.li`、所有 4 位数字 `.com`、字典里的每个单词，或任意正则描述的名字），再逐个向注册局查询（优先 RDAP，DNS、WHOIS、SSL 作为后备），告诉你哪些还没被注册。支持**命令行**和**本地网页界面**，Windows、macOS、Linux 均可使用。

不想安装？可以直接使用网页版 **[zli.li](https://zli.li)**。

![域名扫描器网页界面](imgs/web-ui.png)

## 适用场景

- **找短域名**：某个后缀下所有可注册的 2、3、4 位域名（`-l 3 -p D -s .li`）
- **批量查单词**：品牌备选名、字典单词、关键词（`-dict words.txt -s .com`）
- **按规律筛选**：叠字域名如 `aaa.li`、以 `ab` 开头、字母数字组合（`-r "^(.)\\1{2}$"`）
- **数字域名**：所有可注册的 4 位数字 `.cz`、`.cx` 域名（`-l 4 -p d -s .cz`）
- **快到期域名**：N 天内到期或已进入删除流程的已注册域名（`-dict words.txt -s .com -expiring 30`）
- **减少误报**：只有注册局（通过 RDAP，或作为后备的 WHOIS）答复未注册时才报告为可注册；没有注册局应答时记为错误，不报告为可注册

## 快速开始

```bash
# 1. 从 Releases 页面下载对应系统的程序（见下方「安装」）
# 2. 打开图形界面，不用记命令
domain-scanner ui

# 或者用命令行：扫描所有 3 位字母 .li 域名
domain-scanner -l 3 -s .li -p D
```

## 功能特点

- **字典输入支持**：从单词列表生成域名，实现实用的域名检查
  - 读取字典文件（每行一个单词）进行基于单词的域名生成
  - 智能模式检测，自动切换字典模式和模式生成
  - 支持对字典单词进行正则表达式过滤
- **注册局优先验证**：先通过 RDAP 询问该域名的注册局，失败时再回退到：
  - DNS 记录（NS、A、MX）
  - WHOIS 信息
  - SSL 证书验证
- **高级过滤**：使用正则表达式过滤域名
- **性能警告系统**：智能警告大型域名扫描，提供详细影响分析
- **智能扫描预估**：自动计算扫描时间、网络负载和资源使用
- **用户安全保护**：防止意外执行多天扫描操作
- **并发处理**：可配置工作线程数的多线程域名检查
- **智能错误处理**：自动重试机制处理失败的查询
- **详细结果**：显示已注册域名的验证签名
- **进度跟踪**：实时显示当前/总数进度
- **文件输出**：将结果分别保存到可用和已注册域名的文件中
- **可配置延迟**：可调整查询间隔以防止速率限制

## 安装

### 下载可执行文件（推荐）

从 [最新 Release](https://github.com/xuemian168/domain-scanner/releases/latest) 下载对应平台的文件：

| 平台 | 文件 |
|---|---|
| Windows（64 位） | `domain-scanner_<版本>_windows_amd64.zip` |
| macOS（Apple 芯片） | `domain-scanner_<版本>_darwin_arm64.gz` |
| macOS（Intel） | `domain-scanner_<版本>_darwin_amd64.gz` |
| Linux（x86-64 / ARM64） | `domain-scanner_<版本>_linux_amd64.gz` / `_linux_arm64.gz` |

```bash
# macOS / Linux：解压并添加执行权限
gunzip domain-scanner_*_darwin_arm64.gz
chmod +x domain-scanner_*_darwin_arm64
mv domain-scanner_*_darwin_arm64 /usr/local/bin/domain-scanner
```

Windows 用户解压后双击 `domain-scanner.exe`，在菜单中选择打开网页界面即可。

### 使用 Go 安装

```bash
go install github.com/xuemian168/domain-scanner@latest
```

### 从源码编译

```bash
git clone https://github.com/xuemian168/domain-scanner.git
cd domain-scanner
go build -o domain-scanner .
```

## 使用方法

### 图形界面（不用记命令）

```bash
domain-scanner ui        # 或：go run . ui
```

浏览器会自动打开一个本地页面：选择后缀、字符集和长度（或上传字典文件），页面会实时预览正则匹配到哪些域名、预计要扫多久，然后点击 **开始扫描**。找到的可注册域名会实时出现，可一键复制或导出。页面同时显示**等价的命令行**，方便以后写进脚本直接运行。

- 在终端里不带参数运行 `domain-scanner`（例如在 Windows 上双击运行）会显示菜单：打开图形界面，或在终端中按提示一步步回答问题。
- 界面默认英文，点击右上角 **中文** 即可切换，选择会被记住。
- 服务只监听 `127.0.0.1`，且所有请求都需要链接中的随机令牌，其他电脑和其他网页都无法调用。
- 可选参数：`-port 8080` 指定固定端口，`-no-browser` 只打印链接不自动打开浏览器。

### 命令行

```bash
go run main.go [选项]
```

扫描过程中按 `Ctrl+C` 可停止并保存已找到的结果（再按一次立即退出）。

### 选项

- `-l int`: 域名长度（默认：3）
- `-s string`: 域名后缀（默认：.li）
- `-p string`: 域名模式：
  - `d`: 纯数字（例如：123.li）
  - `D`: 纯字母（例如：abc.li）
  - `a`: 字母数字组合（例如：a1b.li）
- `-delay int`: 查询间隔（毫秒）（默认：1000）
- `-workers int`: 并发工作线程数（默认：10）
- `-show-registered`: 在输出中显示已注册的域名（默认：false）
- `-expiring int`: 同时列出 N 天内到期、或已进入删除流程（过期宽限期、赎回期、待删除）的已注册域名。数据来自注册局的 RDAP，`.de`、`.ch`、`.li` 不公开到期日（默认：0，关闭）
- `-force`: 跳过大型域名集的性能警告（默认：false）
- `-h`: 显示帮助信息
- `-r string`: 域名前缀正则表达式过滤器
- `-dict string`: 字典文件路径（每行一个单词）

### 示例

1. 使用 20 个工作线程检查 3 字母 .li 域名：
```bash
go run main.go -l 3 -s .li -p D -workers 20
```

2. 使用自定义延迟和工作线程数检查域名：
```bash
go run main.go -l 3 -s .li -p D -delay 500 -workers 15
```

3. 显示可用和已注册的域名：
```bash
go run main.go -l 3 -s .li -p D -show-registered
```

4. 使用正则表达式过滤域名前缀：
```bash
go run main.go -l 3 -s .li -p D -r "^[a-z]{2}[0-9]$"
```

5. 列出字典里 30 天内到期或正在删除的 `.com` 域名：
```bash
go run main.go -dict words.txt -s .com -expiring 30
```
本工具只负责找出这些域名。`.com` 等热门后缀在释放瞬间通常被专业抢注商拿走，想要某个域名请在注册商处预订（backorder）。

5. 查找以特定字母开头的域名：
```bash
go run main.go -l 5 -s .li -p D -r "^abc"
```

6. 使用字典文件检查基于单词的域名：
```bash
go run main.go -dict words.txt -s .com
```

7. 使用字典结合正则表达式过滤：
```bash
go run main.go -dict words.txt -s .com -r "^[a-z]{4,8}$"
```

8. 跳过大型域名集的性能警告：
```bash
go run main.go -l 7 -s .li -p D -force
```

## 性能警告系统

该工具包含智能性能警告系统，防止用户意外运行极大规模的扫描：

### 警告触发条件
- 当候选域名超过 1,000,000 个时自动触发（例如 5 位及以上字母、5 位及以上字母数字、7 位及以上纯数字，或很大的字典）
- 在开始扫描前显示详细影响分析

### 提供的警告信息
- **域名数量**：将要扫描的确切域名数量
- **时间预估**：基于您的设置计算的扫描持续时间
- **网络负载**：将产生的网络请求总数
- **资源影响**：内存和 CPU 使用警告

### 示例警告输出
```
⚠️  性能警告 ⚠️
═══════════════════════════════════════════════════════
您即将扫描 308915776 个域名，设置如下：
• 模式：D（字符集大小：26）
• 长度：6 个字符
• 工作线程：10
• 延迟：1000 毫秒每次查询

📊 预估影响：
• 扫描时间：约 357.0 天（8580.0 小时）
• 网络请求：308915776 次
• 内存使用：高（处理 308915776 个域名）

💡 建议：
• 使用正则过滤器（-r）缩小搜索范围
• 考虑更短的域名长度（-l）
• 增加工作线程数（-workers）以加快处理速度
• 如果网络允许，减少延迟（-delay）
• 下次使用 -force 标志跳过此警告
═══════════════════════════════════════════════════════

是否继续？(y/N):
```

### 跳过警告
使用 `-force` 标志跳过性能警告：
```bash
go run main.go -l 6 -s .com -p D -force
```

## 输出格式

### 进度显示
```
[1/100] Domain abc.com AVAILABLE!
[2/100] Domain xyz.com REGISTERED [DNS_NS, WHOIS]
```

### 验证签名说明
- `RDAP`：注册局的 RDAP 服务器确认域名已注册
- `DNS_NS`：域名有名称服务器记录
- `DNS_A`：域名有 IP 地址记录
- `DNS_MX`：域名有邮件服务器记录
- `WHOIS`：根据 WHOIS 信息域名已注册
- `SSL`：域名有有效的 SSL 证书
- `RESERVED`：WHOIS 显示该域名被保留或限制注册
- `RESERVED_RULE`：命中内置保留规则（知名品牌词、技术前缀、TLD 规则），不发起网络查询

### 输出文件
- 可用域名：`available_domains_[模式]_[长度]_[后缀].txt`
- 已注册域名：`registered_domains_[模式]_[长度]_[后缀].txt`
- 快到期域名（使用 `-expiring` 时）：`expiring_domains_[模式]_[长度]_[后缀].txt`，每行为 `域名<TAB>到期日<TAB>删除阶段`（未公开时为 `-`），最接近释放的排在前面
- 字典模式：`available_domains_dict_[字典文件名]_[后缀].txt`（不同字典的结果不再互相覆盖）

## 准确度

端到端测试在 9 个后缀上随机抽取域名（品牌词、3 到 11 位的名字），把检测结果和各注册局自己的 RDAP 答复对比。以下为 2026 年 12 月的结果；完整方法、分后缀数据和局限见 **[docs/BENCHMARK.md](docs/BENCHMARK.md)**（英文）。

<img src="docs/img/benchmark_recall.png" alt="各后缀找出的可注册域名：v1.5.1 对比 v1.6.0" width="49%"/> <img src="docs/img/benchmark_time.png" alt="检测单个域名的耗时：v1.5.1 对比 v1.6.0" width="49%"/>

| 版本 | 找出的可注册域名（召回率） | 已注册却报可注册 | 每个域名耗时中位数 |
|------|----------------------------|------------------|--------------------|
| v1.5.1（DNS + WHOIS + TLS），seed 1 | 56 / 87 = 64%（95% 置信区间 53–74%） | 0 / 60 | 50.7 秒 |
| **v1.6.0（优先 RDAP）**，seed 1 | **84 / 84**（95% 置信区间 95.7–100%） | **0 / 58** | **0.3 秒** |
| **v1.6.0（优先 RDAP）**，seed 2 | **77 / 77**（95% 置信区间 95.3–100%） | **0 / 57** | **0.4 秒** |

请理解为"在这些样本上 v1.6.0 与注册局的答复全部一致"，而不是保证：每轮约 80 个可注册、60 个已注册的名字，只能排除漏报率高于约 5%、误报率高于约 6% 的情况（两轮合计约 2% 和 3%）。参考答案来自 RDAP，而 v1.6.0 本身也查 RDAP，所以这个测试验证的是"正确读取了 RDAP"；不依赖 RDAP 的对照是 v1.5.1 那一行。

局限：RDAP 说未注册，不代表一定不是溢价域名或注册局保留域名。SWITCH（`.li`、`.ch`）对 RDAP 限流很严且屏蔽 WHOIS，大批量扫描 `.li` 需要较长的 `-delay`；被拒绝的查询计为错误。

自己运行（需要联网）：

```bash
go test -tags e2e -run TestAccuracy -v -timeout 60m ./internal/domain
# E2E_SEED=2 换一组样本；E2E_TLDS=com,de 限定后缀
```

## 错误处理

工具包含强大的错误处理机制：
- RDAP 遇到限流（HTTP 429）或服务器错误会自动重试，遵守 `Retry-After`，每个注册局最多 4 个并发请求。如果注册局返回 429 且 `Retry-After` 很长（有些注册局超出每日配额后会封禁 IP 数小时），在此期间不再向它查询，这些域名改用 DNS/WHOIS 判断
- WHOIS 查询自动重试机制（3次尝试）
- 注册局拒绝回答（限流）或没有任何服务器应答时，该域名计为**错误**，既不算已注册也不算可注册——请放慢速度（`-delay`、减少 `-workers`）后重新扫描
- SSL 证书检查超时设置
- 优雅处理网络问题
- 详细的错误报告

## 贡献

[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg)](./CONTRIBUTING.md)

我们欢迎社区贡献！无论您是修复错误、添加新功能、改进文档还是报告问题，我们都非常感谢您的帮助。

### 如何贡献

1. **Fork 仓库**：创建项目的副本
2. **创建功能分支**：在专用分支中进行更改
3. **进行修改**：遵循编码规范并彻底测试
4. **提交 Pull Request**：描述您的更改并链接相关问题

有关详细的贡献指南、开发环境设置和编码标准，请阅读我们的 [CONTRIBUTING.md](./CONTRIBUTING.md) 文件。

### 贡献者快速开始

```bash
# Fork 并克隆仓库
git clone https://github.com/YOUR_USERNAME/domain-scanner.git
cd domain-scanner

# 设置开发环境
go mod download
go build -o domain-scanner main.go

# 创建功能分支
git checkout -b feature/your-feature-name

# 进行更改并测试
go run main.go -l 2 -s .test -p D

# 提交并推送
git commit -m "feat: 您的功能描述"
git push origin feature/your-feature-name
```

## Star 趋势

![Star History Chart](https://api.star-history.com/svg?repos=xuemian168/domain-scanner&type=Date)

## 许可证

本项目采用 AGPL-3.0 许可证 - 详情请参阅 [LICENSE](LICENSE) 文件。

## 最近更新

### v1.8.1 - 2026-12-27
- **Windows 上保存的字典文件**：文件开头的 UTF-8 BOM（记事本等编辑器可能添加）会被去掉，第一个词不再查错（感谢 @Paradoxicaly，#31）

### v1.8.0 - 2026-12-24
- **遵守注册局限流**：注册局返回 429 且 `Retry-After` 很长，或返回 403（超出查询配额，如 CentralNic 和 .tv）时，在封禁结束前不再向它查询剩余名字；同一注册局下的后缀共用限额
- **减少误报"可注册"**："not available for registration"（.ky）这类 WHOIS 答复不再被当成可注册
- **超大扫描**：预计耗时和实时剩余时间不再溢出成负数，一年以上按年显示（感谢 @Branson404，#28）

### v1.7.0 - 2026-12-19
- **快到期域名**：`-expiring N`（图形界面里的「快到期」标签页）列出 N 天内到期或已进入删除流程的已注册域名，直接读取注册局的 RDAP 答复，不增加查询次数
- **依赖**：`golang.org/x/net` 升级到 v0.55.0（修复三个安全公告）；从源码编译或用 `go install` 安装需要 Go 1.25 以上

### v1.6.0
- **优先问注册局**：先通过 RDAP 查询。端到端测试中找出了 84 个可注册名字中的 84 个（v1.5.1：87 个中 56 个），58 个已注册名字没有一个被报成可注册；耗时中位数 0.3 秒（v1.5.1：51 秒）。样本量和局限见 [docs/BENCHMARK.md](docs/BENCHMARK.md)
- **`.li`、`.cx` 恢复可用**：它们的 WHOIS 服务器拒绝或超时，改由 RDAP 回答
- **如实报错**：注册局限流或无服务器应答时计为错误，不再悄悄当成"已注册"
- **`go install` 版本号**：`-version` 显示安装的模块版本
- **测试**：覆盖率 90%+，`e2e` 构建标签下的实网准确度测试，覆盖率上报 Codecov
- **API**：删除未使用的 `domain.CheckDomainAvailability`，请使用 `domain.Check`

### v1.5.1 - 2026-12-18
- **Go 安装**：现在可以用 `go install github.com/xuemian168/domain-scanner@latest` 安装
- **文档**：补充各平台下载说明、快速开始和适用场景

### v1.5.0 - 2026-12-18
- **图形界面**：`domain-scanner ui` 打开本地网页，无需记忆命令（#15）
- **交互菜单与向导**：在终端中不带参数运行时，可选择打开网页界面或按步骤回答问题
- **优雅停止**：按 `Ctrl+C` 会保存已找到的结果
- **检查更快**：每个域名只检查一次（此前会重复检查两次）

### v1.3.4 - 2025-09-02
- **字典输入**：新增 `-dict` 参数，支持从文本文件进行基于单词的域名生成
- **智能模式检测**：智能切换字典模式和模式生成模式
- **增强灵活性**：支持对字典单词进行正则表达式过滤，实现精确的域名匹配
- **实用功能**：支持使用常见单词列表检查实际域名
- **文档完善**：提供字典模式的全面示例和使用指南

### v1.3.3 - 2025-09-02
- **性能警告**：大型域名扫描的智能警告系统，提供详细影响分析
- **用户安全**：防止意外多天扫描操作，提供确认提示
- **Windows 修复**：解决发布二进制文件执行问题，修复空结果问题
- **稳定性**：修复所有平台的并发处理竞争条件

### v1.3.2 - 2025-08-26
- **安全**：添加 ReDoS 攻击防护，正则表达式超时机制（100毫秒）
- **安全**：实现正则表达式复杂度验证和危险模式检测
- **性能**：恢复内存高效的流式架构
- **增强**：升级到 regexp2，支持高级正则功能（回溯引用、环视）
- **增强**：添加全面的正则表达式安全指南和示例
- **稳定性**：改进正则匹配操作的错误处理

### v1.3.1 - 2025-08-24
- **新增**：多 WHOIS 服务器支持，提升可靠性
- **新增**：指数退避重试机制，优化 WHOIS 查询  
- **新增**：全面的保留域名标识符（139 个模式）
- **性能**：误报率降低 67%（15% → 5%）
- **性能**：WHOIS 查询成功率提升 23%（~75% → ~92%）

### v1.3.0
- **性能优化**：显著提升域名检查速度
- **错误修复**：修复 .de 域名和其他 TLD 的 WHOIS 解析问题
- **代码质量**：重构内部架构，提高可维护性

📋 **[查看完整更新日志](docs/CHANGELOG.md)** - 查看详细版本历史、技术改进和所有变更。