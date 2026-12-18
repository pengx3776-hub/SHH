import './style.css';
import { getLocale, setLocale, subscribeLocale, t } from './i18n';

const root = document.querySelector<HTMLDivElement>('#app');
if (!root) throw new Error('App root element was not found');

type Page = 'home' | 'market' | 'tasks' | 'escrow' | 'orders' | 'account';
let page: Page = 'home';
let category = 'all';
const zh = () => getLocale() === 'zh-CN';
const text = (cn: string, en: string) => zh() ? cn : en;

const products = [
  { name: '多语言商城系统源码', en: 'Multilingual marketplace source', category: 'source', desc: '支持 Web3 支付 / 开源可二开', price: '199', rating: '4.9', icon: '🖥️' },
  { name: 'AI 绘图生成器', en: 'AI image generator', category: 'ai', desc: '含部署教程 / 持续更新', price: '149', rating: '4.8', icon: '🎨' },
  { name: 'VPN 节点管理系统', en: 'VPN node manager', category: 'tools', desc: '多节点 / 用户后台 / 支持订阅', price: '99', rating: '4.9', icon: '🛡️' },
  { name: '企业官网响应式模板', en: 'Responsive business template', category: 'template', desc: '多行业模板 / 易于修改', price: '29', rating: '4.8', icon: '🌐' },
  { name: '定制软件开发服务', en: 'Custom software development', category: 'service', desc: '网站 / 系统 / DApp', price: '500', rating: '5.0', icon: '⌨️' },
];
const tasks = [
  { title: '开发一款 Telegram 机器人', en: 'Build a Telegram bot', desc: '需要开发一个 Telegram 机器人，并对接支付接口。', budget: '1,200', offers: 5, days: 3 },
  { title: '企业官网定制开发', en: 'Custom corporate website', desc: '多语言、响应式，包含后台管理。', budget: '800', offers: 3, days: 5 },
  { title: '设计品牌 LOGO 与网站 UI', en: 'Brand logo and website UI', desc: '需要 LOGO、网页界面及配色方案。', budget: '200', offers: 8, days: 2 },
];

function shell(content: string): string {
  const nav: [Page,string,string][] = [
    ['home','⌂',text('首页','Home')],['market','▦',text('商品商城','Marketplace')],['tasks','▤',text('任务大厅','Task board')],['escrow','◇',text('自助担保','Escrow')],['orders','▣',text('我的订单','My orders')],['account','♙',text('个人中心','Account')],
  ];
  return `
    <header class="topbar">
      <a class="brand" href="#" data-page="home"><span class="brand-mark">S</span><span>SHH <small>DAPP</small></span></a>
      <div class="topbar-right">
        <span class="network-pill"><i></i> ${text('测试环境预览','Test environment preview')}</span>
        <label class="sr-only" for="locale">Language</label>
        <select id="locale" aria-label="Language"><option value="en-US" ${getLocale()==='en-US'?'selected':''}>English</option><option value="zh-CN" ${getLocale()==='zh-CN'?'selected':''}>简体中文</option></select>
        <button class="wallet-button" type="button" disabled title="Wallet integration is not available yet">◈ ${text('连接钱包','Connect wallet')}</button>
      </div>
    </header>
    <div class="app-layout">
      <aside class="sidebar"><div class="side-caption">${text('工作台','WORKSPACE')}</div>${nav.map(([id,icon,label])=>`<button class="side-link ${page===id?'active':''}" data-page="${id}"><span>${icon}</span>${label}</button>`).join('')}<div class="side-bottom"><div class="avatar">S</div><div><b>SHH DApp</b><small>${text('开发预览版本','Development preview')}</small></div></div></aside>
      <main class="workspace">${content}<footer><span>© ${new Date().getFullYear()} SHH</span><span>${text('去中心化担保交易平台 · 演示环境','Decentralized escrow marketplace · Preview')}</span></footer></main>
    </div>`;
}
function productCards(): string {
  const filtered = products.filter(p => category==='all' || p.category===category);
  return filtered.map(p=>`<article class="product-card"><div class="product-art"><span>${p.icon}</span><small>${text('数字商品','DIGITAL')}</small></div><div class="product-info"><span class="chip">${p.category.toUpperCase()}</span><h3>${zh()?p.name:p.en}</h3><p>${p.desc}</p><div class="product-bottom"><b>${p.price} USDT</b><span>★ ${p.rating}</span></div><button class="small-action" data-page="escrow">${text('发起担保购买','Buy with escrow')}</button></div></article>`).join('');
}
function homePage(): string {
  return `<section class="welcome"><div class="eyebrow"><i></i> GLOBAL WEB3 ESCROW MARKETPLACE</div><h1>${text('全球数字服务，','Global digital services,')}<br><em>${text('安全担保交易。','traded with confidence.')}</em></h1><p>${text('为买家、卖家和商家提供智能合约担保交易。覆盖电子产品、虚拟商品与软件开发服务。','Smart-contract escrow for buyers, sellers, and merchants across electronics, digital goods, and software services.')}</p><div class="hero-actions"><button class="primary-button" data-page="market">${text('浏览商品','Explore marketplace')} →</button><button class="outline-button" data-page="escrow">${text('创建担保订单','Create escrow')}</button></div><div class="stats"><div><b>24/7</b><span>${text('全球访问','Global access')}</span></div><div><b>USDT</b><span>${text('加密资产结算设计','Crypto settlement design')}</span></div><div><b>3-Way</b><span>${text('买卖双方与仲裁','Buyer, seller & arbitration')}</span></div></div></section>
  <section class="section-head"><div><span class="eyebrow">${text('精选数字商品','CURATED DIGITAL GOODS')}</span><h2>${text('热门推荐','Popular picks')}</h2></div><button class="text-button" data-page="market">${text('查看全部','View all')} →</button></section><section class="product-grid">${products.slice(0,4).map(p=>`<article class="product-card"><div class="product-art"><span>${p.icon}</span><small>SHH MARKET</small></div><div class="product-info"><span class="chip">${p.category.toUpperCase()}</span><h3>${zh()?p.name:p.en}</h3><p>${p.desc}</p><div class="product-bottom"><b>${p.price} USDT</b><span>★ ${p.rating}</span></div><button class="small-action" data-page="escrow">${text('担保购买','Buy with escrow')}</button></div></article>`).join('')}</section>
  <section class="three-steps"><div><b>01</b><h3>${text('创建订单','Create order')}</h3><p>${text('买卖双方确认商品、价格和交付条件。','Agree on item, price, and delivery terms.')}</p></div><div><b>02</b><h3>${text('托管资金','Secure funds')}</h3><p>${text('买家按订单约定将资金存入托管。','Buyer funds the escrow according to the order.')}</p></div><div><b>03</b><h3>${text('验收与放款','Accept & release')}</h3><p>${text('验收完成后释放，发生争议则进入仲裁。','Release after acceptance, or enter dispute resolution.')}</p></div></section>`;
}
function marketPage(): string {
  const cats:[string,string][]=[['all',text('全部','All')],['source',text('源码','Source code')],['template',text('模板','Templates')],['tools',text('软件工具','Software tools')],['ai',text('AI 应用','AI apps')],['service',text('开发服务','Services')]];
  return `<div class="page-heading"><div><span class="eyebrow">SHH MARKETPLACE</span><h1>${text('商品商城','Marketplace')}</h1><p>${text('发现数字商品与专业服务，通过担保订单完成交易。','Discover digital products and professional services with escrow-backed orders.')}</p></div><input class="search-box" placeholder="${text('搜索商品…','Search products…')}" aria-label="Search products"></div><div class="tabs">${cats.map(([id,label])=>`<button class="tab ${category===id?'selected':''}" data-category="${id}">${label}</button>`).join('')}</div><section class="product-grid">${productCards()}</section>`;
}
function tasksPage(): string {
 return `<div class="page-heading"><div><span class="eyebrow">SERVICE REQUEST BOARD</span><h1>${text('任务大厅','Task board')}</h1><p>${text('发布需求，寻找开发者与设计师；报价和交付通过担保订单管理。','Post a request and find developers or designers. Manage milestones through escrow.')}</p></div><button class="primary-button" disabled title="${text('需求发布接口尚未接入','Request API is not connected yet')}">＋ ${text('发布需求','Post a request')}</button></div><div class="task-list">${tasks.map((x,i)=>`<article class="task-card"><div><span class="chip purple">${text('需求','REQUEST')}</span><h3>${zh()?x.title:x.en}</h3><p>${x.desc}</p><small>${text('预算','Budget')}: <b>${x.budget} USDT</b>　·　${x.offers} ${text('人报价','offers')}　·　${text('剩余','left')} ${x.days} ${text('天','days')}</small></div><button class="outline-button" data-page="escrow">${text('查看需求','View request')}</button></article>`).join('')}</div>`;
}
function escrowPage(): string {
 return `<div class="page-heading"><div><span class="eyebrow">SELF-SERVICE ESCROW</span><h1>${text('自助担保交易','Self-service escrow')}</h1><p>${text('创建交易条款，确认双方责任，再由智能合约托管资金。','Create trade terms, confirm responsibilities, then secure funds with an escrow contract.')}</p></div></div><section class="escrow-banner"><div class="shield">✓</div><h2>${text('双方约定 · 平台担保 · 安全交易','Agreed terms · Escrow protection · Secure trade')}</h2><p>USDT · ${text('智能合约托管 · 纠纷仲裁','Smart-contract escrow · Dispute resolution')}</p></section><section class="form-panel"><h2>${text('创建担保订单','Create escrow order')}</h2><div class="form-grid"><label>${text('卖家钱包地址','Seller wallet address')}<input placeholder="0x…"></label><label>${text('订单金额（USDT）','Order amount (USDT)')}<input type="number" min="0" step="0.01" placeholder="0.00"></label><label class="wide">${text('商品或服务说明','Item or service description')}<textarea rows="3" placeholder="${text('描述交付内容、期限和验收标准','Describe deliverables, deadline, and acceptance criteria')}"></textarea></label></div><button class="primary-button" disabled title="${text('钱包签名与测试网合约尚未接入','Wallet signing and testnet contract are not connected')}">${text('连接钱包后创建订单','Connect wallet to create order')} →</button><p class="form-note">${text('当前为交互原型，未连接钱包或资金合约，不会产生真实订单。','Prototype only. No wallet or fund contract is connected; no real order will be created.')}</p></section><section class="three-steps"><div><b>01</b><h3>${text('创建订单','Create order')}</h3></div><div><b>02</b><h3>${text('买家托管 USDT','Buyer funds escrow')}</h3></div><div><b>03</b><h3>${text('交付验收 / 争议','Accept / dispute')}</h3></div></section>`;
}
function ordersPage(): string {
 return `<div class="page-heading"><div><span class="eyebrow">ORDER CENTER</span><h1>${text('订单详情与进度','Orders & progress')}</h1><p>${text('查看托管、交付、验收、放款和退款状态。','Track escrow funding, delivery, acceptance, release, and refunds.')}</p></div></div><article class="order-panel"><div class="order-top"><div><span class="chip">SHH DEMO ORDER</span><h2>${text('定制开发网站系统（含后台）','Custom website system with admin')}</h2><small>SHH-261218-0001</small></div><span class="status amber">${text('待买家验收','Awaiting acceptance')}</span></div><div class="progress-track"><div class="step done"><i>✓</i><span>${text('创建订单','Created')}</span></div><div class="step done"><i>✓</i><span>${text('托管资金','Funded')}</span></div><div class="step current"><i>3</i><span>${text('交付验收','Acceptance')}</span></div><div class="step"><i>4</i><span>${text('完成放款','Released')}</span></div></div><dl class="order-details"><div><dt>${text('订单金额','Order amount')}</dt><dd>1,000 USDT</dd></div><div><dt>${text('托管状态','Escrow status')}</dt><dd class="green">${text('演示：已托管','Demo: secured')}</dd></div><div><dt>${text('卖家交付','Seller delivery')}</dt><dd>${text('已提交交付文件','Deliverables submitted')}</dd></div><div><dt>${text('订单状态','Order status')}</dt><dd class="amber">${text('待买家验收','Awaiting acceptance')}</dd></div></dl><div class="order-actions"><button disabled class="primary-button">${text('验收并放款（未开放）','Accept & release (disabled)')}</button><button disabled class="outline-button">${text('申请仲裁（未开放）','Open dispute (disabled)')}</button><button disabled class="outline-button">${text('申请退款（未开放）','Request refund (disabled)')}</button></div><p class="form-note">${text('以上为演示订单数据，不代表链上真实托管状态。','Demo order data only; this is not an on-chain escrow state.')}</p></article>`;
}
function accountPage(): string {
 return `<div class="page-heading"><div><span class="eyebrow">ACCOUNT & WALLET</span><h1>${text('个人中心','Account')}</h1><p>${text('管理账户资料、钱包连接和商家身份。','Manage your profile, wallet connection, and merchant identity.')}</p></div></div><section class="profile-card"><div class="avatar large">S</div><div><h2>SHH ${text('访客账户','Guest account')}</h2><p>UID: PREVIEW-0001 · <span class="status amber">${text('未连接钱包','Wallet not connected')}</span></p></div><button class="outline-button" disabled>${text('连接钱包','Connect wallet')}</button></section><section class="balance-card"><span>${text('资产钱包','Asset wallet')}</span><h2>— USDT</h2><p>${text('连接钱包后显示链上余额','On-chain balance appears after wallet connection')}</p><div class="balance-actions"><button disabled>${text('充值','Deposit')}</button><button disabled>${text('提现','Withdraw')}</button><button disabled>${text('转账','Transfer')}</button></div></section><section class="account-links"><button disabled>▣　${text('我的订单','My orders')}　›</button><button disabled>✎　${text('我发布的需求','My requests')}　›</button><button disabled>▤　${text('我的店铺（商家中心）','My store (merchant center)')}　›</button><button disabled>♢　${text('我的收藏','Favorites')}　›</button><button disabled>⚿　${text('安全与认证','Security & verification')}　›</button></section>`;
}
function render(): void {
 const pages:Record<Page,()=>string>={home:homePage,market:marketPage,tasks:tasksPage,escrow:escrowPage,orders:ordersPage,account:accountPage};
 const titles:Record<Page,string>={home:text('首页','Home'),market:text('商品商城','Marketplace'),tasks:text('任务大厅','Task board'),escrow:text('自助担保','Escrow'),orders:text('我的订单','My orders'),account:text('个人中心','Account')};
 root.innerHTML=shell(`<div class="workspace-heading"><div><span class="crumb">SHH / ${titles[page]}</span><span class="preview-badge">${text('演示环境','PREVIEW')}</span></div><span class="date-label">${text('全球数字服务担保交易','Global digital escrow commerce')}</span></div>${pages[page]()}`);
 root.querySelector<HTMLSelectElement>('#locale')?.addEventListener('change',e=>setLocale((e.target as HTMLSelectElement).value as 'en-US'|'zh-CN'));
 root.querySelectorAll<HTMLElement>('[data-page]').forEach(el=>el.addEventListener('click',()=>{page=el.dataset.page as Page;render();}));
 root.querySelectorAll<HTMLElement>('[data-category]').forEach(el=>el.addEventListener('click',()=>{category=el.dataset.category??'all';render();}));
}
render();
subscribeLocale(render);
