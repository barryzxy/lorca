# Lorca

[![Build Status](https://img.shields.io/github/workflow/status/zserge/lorca/CI%20Pipeline)](https://gitee.com/barryzxy/lorca)
[![GoDoc](https://godoc.org/gitee.com/barryzxy/lorca?status.svg)](https://godoc.org/gitee.com/barryzxy/lorca)
[![Go Report Card](https://goreportcard.com/badge/gitee.com/barryzxy/lorca)](https://goreportcard.com/report/gitee.com/barryzxy/lorca)

<div>
<img align="left" src="https://raw.githubusercontent.com/zserge/lorca/master/lorca.png" alt="Lorca" width="128px" height="128px" />
<br/>
<p>
	一个非常小巧的库，用于在 Go 中构建现代 HTML5 桌面应用。它使用 Chrome 浏览器作为 UI 层。与 Electron 不同，它不将 Chrome 捆绑到应用包中，而是复用已经安装的那个。Lorca 建立与浏览器窗口的连接，允许从 UI 调用 Go 代码，以及以无缝的方式从 Go 操纵 UI。
</p>
<br/>
</div>


## 特性

* 纯 Go 库（无 cgo），API 非常简单
* 应用程序体积小（通常 5-10MB）
* 两全其美 - 利用 HTML/CSS 的全部功能让 UI 美观，结合 Go 的性能和开发便利性
* 暴露 Go 函数/方法并从 JavaScript 调用它们
* 从 Go 调用任意 JavaScript 代码
* 两种语言之间的 UI 和主应用之间的异步流（async/await 和 Goroutines）
* 支持从本地 Web 服务器或通过数据 URL 加载 Web UI
* 支持在无头模式下测试您的应用 UI
* 支持多应用窗口
* 支持打包和品牌化（例如自定义应用图标）。可以使用 GOOS 和 GOARCH 变量在一台机器上完成所有三个操作系统的打包。

此外，设计上的限制：

* 需要安装 Chrome/Chromium >= 70。
* 尚无法控制 Chrome 窗口（例如，您无法移除边框、使其透明、控制位置或大小）。
* 无窗口菜单（托盘菜单和原生 OS 对话框仍可通过第三方库实现）

如果您想对浏览器窗口有更多控制 - 请考虑使用具有类似 API 的 [webview](https://github.com/zserge/webview) 库，这样迁移会很平滑。

## 示例

```go
ui, _ := lorca.New("", "", 480, 320)
defer ui.Close()

// 绑定 Go 函数以在 JS 中可用。Go 函数可以是长时间运行和阻塞的 - 在 JS 中它表示为 Promise。
ui.Bind("add", func(a, b int) int { return a + b })

// 从 Go 调用 JS 函数。函数可以是异步的，即返回 promise
n := ui.Eval(`Math.random()`).Float()
fmt.Println(n)

// 调用 JS，该 JS 再调用 Go，依此类推...
m := ui.Eval(`add(2, 3)`).Int()
fmt.Println(m)

// 等待浏览器窗口关闭
<-ui.Done()
```

<p align="center"><img src="examples/counter/counter.gif" /></p>

此外，请参阅 [examples](examples) 了解有关绑定函数和打包二进制文件的更多详细信息。

## Hello World

以下是运行 hello world 示例的步骤。

```
cd examples/counter
go get
go run ./
```

## 工作原理

在底层，Lorca 使用 [Chrome DevTools Protocol](https://chromedevtools.github.io/devtools-protocol/) 来检测 Chrome 实例。首先，Lorca 尝试定位您安装的 Chrome，启动一个绑定到临时端口的远程调试实例，并从 `stderr` 读取实际的 WebSocket 端点。然后，Lorca 打开到 WebSocket 服务器的新客户端连接，并通过 WebSocket 发送 Chrome DevTools Protocol 方法的 JSON 消息来检测 Chrome。JavaScript 函数在 Chrome 中评估，而 Go 函数实际上在 Go 运行时中运行，返回值被发送到 Chrome。

## 名字的由来？

> 有一种传说，Garcia Lorca 在被处决前看到了士兵头顶上的日出，他说“然而，太阳升起了……”。这可能是一首诗的开头。（J. Brodsky）

Lorca 是 [Carlo](https://github.com/GoogleChromeLabs/carlo/) 的变位词，Carlo 是一个针对 Node.js 的具有类似目标的项目。

## 许可证

代码根据 MIT 许可证分发，也可以在您的专有项目中使用。
