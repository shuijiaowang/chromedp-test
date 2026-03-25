package main

import (
	"context"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {
	// -------------------------- 1. 取消无头模式，配置浏览器选项 --------------------------
	// 创建浏览器配置：关闭无头、设置窗口大小、忽略证书错误
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false), // 核心：取消无头模式，显示浏览器窗口
		chromedp.WindowSize(1200, 800),   // 设置浏览器窗口大小
		chromedp.IgnoreCertErrors,        // 忽略证书错误
		chromedp.DisableGPU,              // 禁用GPU（避免部分电脑报错）
		chromedp.Flag("incognito", true), // 无痕模式（每次都是全新浏览器）
		chromedp.Flag("headless", false),
		chromedp.WindowSize(1920, 1080),
		chromedp.DisableGPU,
		chromedp.IgnoreCertErrors,

		// ========== 【关键：隐藏自动化特征，绕过网站检测】 ==========
		chromedp.Flag("disable-blink-features", "AutomationControlled"), // 隐藏webdriver核心参数
		chromedp.Flag("enable-automation", false),                       // 禁用自动化控制
		chromedp.Flag("disable-infobars", true),                         // 禁用「Chrome正受自动化控制」提示
		chromedp.Flag("no-sandbox", true),                               // 关闭沙箱
		chromedp.Flag("disable-dev-shm-usage", true),

		// 伪装真实浏览器指纹
		chromedp.Flag("lang", "zh-CN"),            // 中文语言
		chromedp.Flag("start-maximized", true),    // 最大化窗口（真人行为）
		chromedp.Flag("disable-extensions", true), // 禁用扩展
		chromedp.Flag("disable-default-apps", true),
		chromedp.Flag("disable-popup-blocking", true),
		chromedp.Flag("disable-notifications", true),
	)

	// 创建浏览器分配器
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancelAlloc()

	// -------------------------- 2. 初始化 chromedp 上下文 --------------------------
	// 创建chromedp上下文
	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel() // 退出时关闭浏览器

	// 设置超时时间，避免卡死
	ctx, cancel = context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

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
		chromedp.Click(`button[data-testid="chat_input_send_button"]`, chromedp.ByQuery),

		// 4. 等待3秒，查看发送效果
		chromedp.Sleep(3*time.Second),
	)

	// 错误处理
	if err != nil {
		log.Fatalf("执行失败：%v", err)
	}

	log.Println("自动化执行完成！")
}

//2026/03/25 22:55:50 执行失败：context deadline exceeded
