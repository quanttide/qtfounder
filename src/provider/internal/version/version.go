// Package version 记录 provider 的发布版本。
//
// 三处逐字对齐：本文件的 Version、src/provider/CHANGELOG.md 的最新小节号、
// 触发部署的 `provider/v*` tag。发布流水线（deploy-provider.yml）在打包前校验
// tag 号与本文件一致，不一致直接不发。
package version

// Version 只在发版时改，写 tag 号去掉 `provider/v` 前缀的部分。
var Version = "0.1.0-alpha.10"
