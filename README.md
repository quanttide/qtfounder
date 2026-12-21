# 量潮创始人(`qtfounder`)

创始人平台，当前只做一件事：**家庭记忆**（记住家里东西放在哪、快递到没到，家人共用）。`src/lite` 是家人用的入口，`src/provider` 是数据与提醒。其余端位功能（创作数据、资产抽查、标注规则）一律算过时，只做清理。

> **走向**：本仓内容逐渐提交到各个 `qtcloud-*` 独立仓（先例：`meta` → `qtcloud-meta`；`infra` → `qtcloud-infra` 已定未迁）。

## 结构

```
├── src/
│   ├── site/      → 创始人官网（React + Vite）
│   ├── studio/    → 创始人工作台（Flutter）
│   ├── provider/  → 服务端（旧 fiction/memory 代码清理中，让位新需求）
│   ├── lite/      → 微信小程序（Taro）
│   └── cli/       → CLI（Rust）
├── tests/         → 端到端测试（pytest）
├── STATUS.md      → 项目状态
└── README.md
```

## 许可

Apache 2.0
