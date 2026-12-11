//! `qtfounder asset`：资产契约、清单、关系与公理。
//!
//! 四个入口都是只读视图，数据源是资产契约——十八类长期记忆加两端，共二十种资产。
//! 整理 context 并搬进长期记忆仓的 `maintain` 已下线（2026-12-11），归位改由外部流程做；
//! 这里只留「estate 根怎么找」这一条共用能力，`catalog` 还要用。

pub mod axiom;
pub mod catalog;
pub mod contract;
pub mod relation;

use std::path::{Path, PathBuf};

use clap::{Args, Subcommand};

use self::contract::Contract;

/// 打「根」那一行：向上定位过就把起点也写出来，让人看得见它不是按给的路径直算的。
/// `catalog` 用它，措辞只此一处。
pub fn root_line(root: &std::path::Path, upward: bool, start: &std::path::Path) {
    if upward {
        println!(
            "根：{}（自 {} 向上定位）",
            root.display(),
            start.display()
        );
    } else {
        println!("根：{}", root.display());
    }
}

#[derive(Args, Debug)]
pub struct AssetArgs {
    #[command(subcommand)]
    pub command: AssetCommand,
    /// 契约路径（缺省按 src/asset/default-contract.toml 逐级往上找）
    #[arg(long, global = true)]
    pub rules: Option<PathBuf>,
}

#[derive(Subcommand, Debug)]
pub enum AssetCommand {
    /// 看资产契约：每类资产的边界、分档与写法
    Contract(contract::ContractArgs),
    /// 看资产清单：路径、家族与仓库里在不在
    Catalog(catalog::CatalogArgs),
    /// 看资产关系：家族与目录分组
    Relation(relation::RelationArgs),
    /// 看资产领域的公理：管这个领域怎么运转的前提
    Axiom(axiom::AxiomArgs),
}

pub fn run(args: &AssetArgs) -> Result<i32, String> {
    match &args.command {
        AssetCommand::Contract(command) => contract::run(command, args.rules.as_deref()),
        AssetCommand::Catalog(command) => catalog::run(command, args.rules.as_deref()),
        AssetCommand::Relation(command) => relation::run(command, args.rules.as_deref()),
        AssetCommand::Axiom(command) => axiom::run(command, args.rules.as_deref()),
    }
}

/// Estate 根：从 `start` 起沿祖先目录向上，找第一个直接含契约 source 资产路径的目录；
/// 起点本身含就直接用。返回（仓根，是否向上才找到）。
///
/// 刻意不问 git：`data/roadmap` 这类子模块的 `--show-toplevel` 是它自己，不是 estate 根，
/// 用 git 版在子模块里会认错家。对照 `git::common::git_root`。
///
/// 找不到必须报错——「路径指错了」和「真没东西可搬」不能混成同一种输出。
/// 查找键取自契约 `source.path`，不写死：契约换路径，解析跟着换。
///
/// 这条原先住在 `maintain` 里，`maintain` 下线后留在这儿，因为 `catalog` 还在用。
pub(super) fn estate_root(contract: &Contract, start: &Path) -> Result<(PathBuf, bool), String> {
    let source = contract
        .source()
        .ok_or_else(|| "契约缺少 source 资产：context".to_string())?;
    let start = std::fs::canonicalize(start)
        .map_err(|error| format!("{} 走不到：{error}", start.display()))?;
    let mut searched = Vec::new();
    let mut dir = Some(start.as_path());
    while let Some(current) = dir {
        searched.push(current.display().to_string());
        if current.join(&source.path).is_dir() {
            return Ok((current.to_path_buf(), current != start));
        }
        dir = current.parent();
    }
    Err(format!(
        "找不到 {}：自 {} 向上 {} 级目录都查过（{}）；--root 指到直接包含它的仓根",
        source.path,
        start.display(),
        searched.len(),
        searched.join(" ")
    ))
}
