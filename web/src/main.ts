import './style.css';
import { getLocale, setLocale, subscribeLocale, t } from './i18n';

const root = document.querySelector<HTMLDivElement>('#app');
if (!root) throw new Error('App root element was not found');

function render(): void {
  const locale = getLocale();
  root.innerHTML = `
    <header class="topbar">
      <a class="brand" href="#home" aria-label="SHH home"><span class="brand-mark">S</span><span>SHH</span></a>
      <nav aria-label="Primary navigation"><a href="#market">${t('nav.marketplace')}</a><a href="#orders">${t('nav.orders')}</a><a href="#merchant">${t('nav.merchant')}</a></nav>
      <div class="top-actions">
        <label class="sr-only" for="locale">Language</label>
        <select id="locale" aria-label="Language"><option value="en-US" ${locale === 'en-US' ? 'selected' : ''}>English</option><option value="zh-CN" ${locale === 'zh-CN' ? 'selected' : ''}>简体中文</option></select>
        <button class="wallet-button" type="button" disabled title="Wallet connection is not implemented yet">${t('wallet.connect')}</button>
      </div>
    </header>
    <main id="home">
      <section class="hero">
        <div class="eyebrow"><span class="pulse"></span> GLOBAL WEB3 COMMERCE</div>
        <h1>${locale === 'zh-CN' ? '让每一笔交易，' : 'Trade globally.'}<br><span>${locale === 'zh-CN' ? '都有可信托管。' : 'Settle with confidence.'}</span></h1>
        <p>${locale === 'zh-CN' ? '面向全球买家、卖家与商家的加密资产担保交易平台。智能合约托管、透明订单状态与争议处理。' : 'A crypto escrow marketplace for buyers, sellers, and merchants worldwide — with transparent order states and dispute workflows.'}</p>
        <div class="hero-actions"><a class="primary-link" href="#market">${t('nav.marketplace')} <span>↗</span></a><a class="secondary-link" href="#how">${locale === 'zh-CN' ? '了解交易流程' : 'How escrow works'}</a></div>
        <div class="trust-line"><span>●</span> ${locale === 'zh-CN' ? '非托管钱包连接 · 链上结算设计 · 多语言优先' : 'Wallet-first · On-chain settlement design · Internationalization ready'}</div>
      </section>
      <section class="feature-grid" id="how" aria-label="Platform features">
        <article class="feature"><div class="feature-icon">◇</div><h2>${locale === 'zh-CN' ? '智能合约托管' : 'Smart-contract escrow'}</h2><p>${locale === 'zh-CN' ? '按明确的交易状态管理资金释放与退款。' : 'Funds follow explicit, auditable release and refund states.'}</p><span class="tag">01 / ESCROW</span></article>
        <article class="feature"><div class="feature-icon">◎</div><h2>${locale === 'zh-CN' ? '全球商品市场' : 'Global marketplace'}</h2><p>${locale === 'zh-CN' ? '支持电子产品、虚拟商品和软件开发服务。' : 'Discover electronics, digital goods, and software services.'}</p><span class="tag">02 / MARKET</span></article>
        <article class="feature"><div class="feature-icon">⚖</div><h2>${locale === 'zh-CN' ? '争议处理' : 'Dispute resolution'}</h2><p>${locale === 'zh-CN' ? '为证据提交、仲裁和处理结果预留完整流程。' : 'Structured evidence, arbitration, and resolution workflows.'}</p><span class="tag">03 / TRUST</span></article>
      </section>
      <section class="notice"><div><span class="notice-label">DEVELOPMENT PREVIEW</span><h2>${locale === 'zh-CN' ? '平台正在建设中' : 'The platform is under active development'}</h2><p>${locale === 'zh-CN' ? '当前页面仅为前端骨架。钱包连接、真实订单和资金操作尚未开放。请勿向此预览页面发送资金。' : 'This is a frontend shell only. Wallet connection, live orders, and fund operations are not enabled. Do not send funds to this preview.'}</p></div><span class="status-pill">${locale === 'zh-CN' ? '演示界面' : 'PREVIEW ONLY'}</span></section>
    </main>
    <footer><span>© ${new Date().getFullYear()} SHH</span><span>Built for a global Web3 economy</span></footer>
  `;
  root.querySelector<HTMLSelectElement>('#locale')?.addEventListener('change', (event) => setLocale((event.target as HTMLSelectElement).value as 'en-US' | 'zh-CN'));
}

render();
subscribeLocale(render);
