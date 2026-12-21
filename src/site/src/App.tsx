// 只展示公开信息：一句话、一张结构图、一个入口。
// 口径来源：仓根 README.md 与 ROADMAP.md 的「家庭记忆」定位，此处不新增产品细节。

const ENTRY_URL = 'https://lite.founder.quanttide.com/'
const REPO_URL = 'https://github.com/quanttide/qtfounder'

export default function App() {
  return (
    <div className="layout">
      <header className="header">
        <span className="brand">量潮创始人</span>
      </header>

      <main className="page">
        <section className="lead">
          <h1>家庭记忆</h1>
          <p className="lead-line">记住家里东西放在哪、快递到没到，家人共用。</p>
          <p className="lead-note">给家里人用：手机打开入口，记一件东西放在哪，或者看一眼快递到没到。</p>
        </section>

        <section className="block">
          <h2>结构</h2>
          <div className="diagram">
            <div className="node">
              <span className="node-title">家人</span>
              <span className="node-note">家人共用同一份数据</span>
            </div>
            <div className="node-link" aria-hidden="true">↓</div>
            <div className="node">
              <span className="node-title">lite</span>
              <span className="node-note">家人用的入口，手机上看：快递 · 收纳 · 我的</span>
            </div>
            <div className="node-link" aria-hidden="true">↓</div>
            <div className="node">
              <span className="node-title">provider</span>
              <span className="node-note">数据与提醒，家庭与事件接口</span>
            </div>
          </div>
        </section>

        <section className="block">
          <h2>入口</h2>
          <p>
            <a className="entry" href={ENTRY_URL}>
              打开 lite 入口 &rarr;
            </a>
          </p>
          <p className="note">lite 是家人用的入口：快递、收纳、我的三页，手机上用。</p>
        </section>
      </main>

      <footer className="footer">
        <span>&copy; 2026</span>
        <a href={REPO_URL}>qtfounder</a>
      </footer>
    </div>
  )
}
