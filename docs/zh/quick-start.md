---
title: 快速开始
description: 安装 Kero，打开项目，启动你的第一个会话。
---

# 快速开始

安装 Kero，打开一个项目，然后在会话中运行你的第一个程序——再次打开 Kero 时，这个会话还会回来。

## 安装

从[发布页面](https://github.com/egoist/kero/releases)下载最新版 Kero。在 macOS 上，将 **Kero.app** 拖入“应用程序”文件夹；在 Windows 上，运行 **Kero Setup** 安装程序，无需管理员权限。

在 Windows 上，如果装有 PowerShell 7，会话默认使用它，否则使用 Windows PowerShell；如需其他 shell，例如 `cmd` 或 Git Bash 的 `bash`，可在 **设置 › Shell** 中选择。由于依赖伪控制台，Kero 需要 Windows 10 1809 或更高版本。

## 打开项目

按 <kbd>⌘</kbd> <kbd>O</kbd> 并选择一个文件夹。Kero 会将其作为项目添加到边栏，并在其中打开一个会话。

## 运行程序

像在任何终端中一样，在会话里运行一个程序：

```sh
npm run dev
```

在你用 <kbd>⌘</kbd> <kbd>R</kbd> 亲自命名之前，边栏会以会话中运行的程序为它命名。

## 退出后再回来

按 <kbd>⌘</kbd> <kbd>Q</kbd>。如果还有程序在运行，Kero 会先询问，因为退出会结束它。再次打开 Kero，你的会话都会在各自的文件夹中回来，回滚缓冲也完好无损。

## 下一步

- [窗格](./panes.md)：拆分会话，在编辑器旁边运行开发服务器
