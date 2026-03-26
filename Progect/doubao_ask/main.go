package main

import (
	"bufio"
	"context"
	"log"
	"os"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/chromedp"
)

func main() {
	// -------------------------- 1. 取消无头模式，配置浏览器选项 --------------------------
	const userProfileDir = "F:\\chromedp_login"
	// 创建浏览器配置：关闭无头、设置窗口大小、忽略证书错误
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false), // 核心：取消无头模式，显示浏览器窗口
		chromedp.WindowSize(1200, 800),   // 设置浏览器窗口大小
		chromedp.Flag("user-data-dir", userProfileDir),
	)

	// 创建浏览器分配器
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()

	// -------------------------- 2. 初始化 chromedp 上下文 --------------------------
	// 创建chromedp上下文
	ctx, cancel := chromedp.NewContext(allocCtx)
	//defer cancel() // 退出时关闭浏览器

	// 设置超时时间，避免卡死
	//ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	//defer cancel()
	var nodes []*cdp.Node
	// -------------------------- 3. 执行自动化操作 --------------------------
	err := chromedp.Run(ctx,
		// 1. 打开豆包页面
		chromedp.Navigate("https://www.doubao.com"),

		// 2. 等待输入框加载完成（CSS选择器定位输入框）
		chromedp.WaitVisible(`[data-testid="chat_input_input"]`, chromedp.ByQuery),

		// 3. 输入「你好」 + 【回车发送】（推荐方式）
		//chromedp.SendKeys(`[data-testid="chat_input_input"]`, "你好"+kb.Enter, chromedp.ByQuery),

		// 可选：如果不想用回车，用【点击发送按钮】，注释上面一行，打开下面两行
		chromedp.SendKeys(`[data-testid="chat_input_input"]`, "你好", chromedp.ByQuery),
		chromedp.Sleep(1*time.Second),
		chromedp.Click(`button[data-testid="chat_input_send_button"]`, chromedp.ByQuery),
		// 4. 等待3秒，查看发送效果
		chromedp.Sleep(3*time.Second),
		// ==============================================
		// 🔥 核心1：等待目标元素【完整渲染完毕】（包含子DOM）
		// ==============================================
		chromedp.WaitVisible(
			`[data-testid="message_text_content"]`,
			chromedp.ByQueryAll, // 搜索所有匹配元素
			chromedp.NodeVisible,
			//chromedp.(1), // 索引 1 = 第二个元素
		),
		chromedp.Nodes(
			`[data-testid="message_text_content"]`,
			&nodes,
			chromedp.ByQueryAll, // 对应querySelectorAll，获取全部
			chromedp.AtLeast(2), // 确保至少有2个元素
		),
		//chromedp.WaitReady(`[data-testid="message_text_content"]:nth-of-type(2)`, chromedp.ByQuery),
		chromedp.Remove(
			nodes[1], // 直接传入第二个节点（纯chromedp）
			chromedp.FromNode(nodes[1]),
		),
		// ==============================================
		// 🔥 核心2：执行JS代码【删除该DOM元素】
		// ==============================================
		chromedp.Evaluate(`document.querySelector('[data-testid="message_text_content"]:nth-of-type(2)').remove()`, nil),
	)

	// 错误处理
	if err != nil {
		log.Fatalf("执行失败：%v", err)
	}

	log.Println("自动化执行完成！")
	// -------------------------- 核心：等待手动回车再关闭 --------------------------
	// 阻塞程序，等待用户输入回车
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	// 用户按回车后，手动关闭浏览器
	cancel()
	cancelAlloc()

	log.Println("🛑 浏览器已手动关闭")
}

//2026/03/25 22:55:50 执行失败：context deadline exceeded
