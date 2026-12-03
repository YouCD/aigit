package cmd

import "os"

type ExitCode int

const (
	// ExitOK 成功退出
	ExitOK ExitCode = 0
	// ExitError 通用错误（未分类）
	ExitError ExitCode = 1
	// ExitConfigLoad 配置文件加载失败
	ExitConfigLoad ExitCode = 2
	// ExitConfigSave 配置文件保存失败
	ExitConfigSave ExitCode = 3
	// ExitInvalidArgs 命令行参数无效（数量不足、格式错误等）
	ExitInvalidArgs ExitCode = 4
	// ExitUnsupportedProvider 不支持的 provider 或缺少必要参数
	ExitUnsupportedProvider ExitCode = 5
	// ExitGitDiff git diff 执行失败
	ExitGitDiff ExitCode = 6
	// ExitGitStage git add 执行失败
	ExitGitStage ExitCode = 7
	// ExitGitCommit git commit 执行失败
	ExitGitCommit ExitCode = 8
	// ExitGitPush git push 执行失败
	ExitGitPush ExitCode = 9
	// ExitLLM LLM API 调用失败
	ExitLLM ExitCode = 10
	// ExitPrompt 交互式 prompt 出错
	ExitPrompt ExitCode = 11
	// ExitUserAbort 用户主动取消或拒绝操作
	ExitUserAbort ExitCode = 12
	// ExitCommand cobra 命令执行错误
	ExitCommand ExitCode = 13
)

func exit(code ExitCode) {
	os.Exit(int(code))
}
