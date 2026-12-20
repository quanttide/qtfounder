// 家庭记忆：快递、收纳、成员，三块静态数据。
// 正本＝data/context/family/platform/lite.html；改内容＝改这份文件，推 lite/* tag 发布。
// 快递与收纳的事件用「时间标签 + 一句话」，页面上按时间倒序展示。

/** 快递卡片的状态：待取 → 已认领 → 已取·待放 → 已存放 → 已完成 */
export type ExpressStatus = 'waiting' | 'claimed' | 'picked' | 'stored' | 'archived'

/** 一条动态：谁在什么时候说了/做了什么 */
export interface FamilyEvent {
  /** 时间标签，如「昨天 16:18」「3天前」 */
  time: string
  /** 事件原话 */
  text: string
}

/** 一件快递 */
export interface ExpressItem {
  id: number
  /** 包裹名，如「古法红糖」 */
  title: string
  /** 收件人 */
  recipient: string
  /** 取件码 */
  code: string
  /** 取件码尾号；无尾号为空串 */
  tail: string
  /** 驿站 / 代收点全称 */
  station: string
  /** 快递公司 */
  courier: string
  /** 运单号；没有为空串 */
  trackingNo: string
  /** 送达描述，如「今天 14:18 送达」 */
  deliveredAt: string
  /** 取件时限说明，如「驿站营业时尽快取」 */
  deadline: string
  /** 所属区域，如「港汇中心」 */
  area: string
  status: ExpressStatus
  /** 备注 / 异常；没有为空串 */
  note: string
  /** 认领人；未认领为 null */
  claimedBy: string | null
  /** 取件人；未取件为 null */
  pickedBy: string | null
  /** 放好的位置；未存放为 null */
  location: string | null
  events: FamilyEvent[]
}

/** 一件收纳物：东西叫什么、放在哪 */
export interface StorageItem {
  id: number
  name: string
  /** 区域，如「书房」 */
  room: string
  /** 具体位置，如「书柜第二层 · 蓝色文件袋」 */
  spot: string
  /** 备注；没有为空串 */
  note: string
  /** 记录人 */
  recordedBy: string
  /** 更新时间描述，如「3天前」 */
  updatedAt: string
  /** 由快递取回后同步记入 */
  isFromExpress?: boolean
  events: FamilyEvent[]
}

/** 家庭成员 */
export interface Member {
  id: string
  /** 称呼，如「我」「爸」「妈（王光霞）」 */
  name: string
  /** 关系，如「本人」「父亲」「母亲」 */
  role: string
}

/** 状态对应的标签文案与配色，四组颜色与原型一致 */
export const expressStatusLabel: Record<ExpressStatus, { label: string; tone: string }> = {
  waiting: { label: '待取', tone: 'waiting' },
  claimed: { label: '已认领', tone: 'claimed' },
  picked: { label: '已取·待放', tone: 'picked' },
  stored: { label: '已存放', tone: 'stored' },
  archived: { label: '已完成', tone: 'archived' }
}

/** 区域顺序：收纳页按这个顺序排，常用位置也取自这里 */
export const homeRooms = ['玄关', '客厅', '厨房', '书房', '鞋柜', '冰箱', '阳台']

/** 放好快递时可选的常用位置 */
export const homeLocations = ['鞋柜', '玄关', '客厅', '厨房', '冰箱', '阳台']

export const members: Member[] = [
  { id: 'me', name: '我', role: '本人' },
  { id: 'dad', name: '爸', role: '父亲' },
  { id: 'mom', name: '妈（王光霞）', role: '母亲' }
]

export const expressItems: ExpressItem[] = [
  {
    id: 21,
    title: '古法红糖',
    recipient: '家',
    code: 'H-3-19004',
    tail: '',
    station: '兔喜快递超市代收点（港汇中心商业街菜鸟驿站-101）',
    courier: '中通快递',
    trackingNo: '79170109462716',
    deliveredAt: '今天 14:18 送达',
    deadline: '驿站营业时尽快取',
    area: '港汇中心',
    status: 'waiting',
    note: '上午没拿到，门没开；和极兔那个都没拿',
    claimedBy: null,
    pickedBy: null,
    location: null,
    events: [
      { time: '昨天 上午', text: '妈妈：红糖到了。去拿一下哦' },
      { time: '昨天 16:18', text: '妈妈：两个都没拿哦。红糖上午没拿到，门没开' }
    ]
  },
  {
    id: 22,
    title: '极兔速递包裹',
    recipient: '家',
    code: '16-5-0578',
    tail: '4974',
    station: '港汇极兔专营形象店',
    courier: '极兔速递',
    trackingNo: '',
    deliveredAt: '昨天 到店',
    deadline: '尽快取',
    area: '港汇中心',
    status: 'waiting',
    note: '两个都没拿哦，和红糖一起还没取',
    claimedBy: null,
    pickedBy: null,
    location: null,
    events: [
      { time: '昨天 16:16', text: '妈妈转发：【极兔速递】凭16-5-0578到港汇极兔专营形象店取尾号4974包裹' }
    ]
  }
]

export const storageItems: StorageItem[] = [
  {
    id: 101,
    name: '护照（2本）',
    room: '书房',
    spot: '书柜第二层 · 蓝色文件袋',
    note: '全家护照都在这个袋子里，办证/出国拿',
    recordedBy: '妈',
    updatedAt: '3天前',
    events: [{ time: '3天前', text: '妈妈 记下了位置：书房 书柜第二层 蓝色文件袋' }]
  },
  {
    id: 102,
    name: '户口本 / 房产证',
    room: '书房',
    spot: '书柜第二层 · 蓝色文件袋',
    note: '和护照放一起，别和旧文件混',
    recordedBy: '妈',
    updatedAt: '3天前',
    events: [{ time: '3天前', text: '妈妈 记下了位置：书房 书柜第二层 蓝色文件袋' }]
  },
  {
    id: 103,
    name: '备用钥匙',
    room: '玄关',
    spot: '鞋柜顶抽屉',
    note: '家门钥匙 + 电瓶车备用钥匙',
    recordedBy: '爸',
    updatedAt: '昨天',
    events: [{ time: '昨天', text: '爸爸 记下了位置：玄关 鞋柜顶抽屉' }]
  },
  {
    id: 104,
    name: '常用药（降压药/创可贴）',
    room: '客厅',
    spot: '电视柜左抽屉',
    note: '降压药在左边，创可贴放小盒里',
    recordedBy: '妈',
    updatedAt: '2天前',
    events: [{ time: '2天前', text: '妈妈 记下了位置：客厅 电视柜左抽屉' }]
  },
  {
    id: 105,
    name: '充电器与数据线',
    room: '客厅',
    spot: '电视柜右抽屉',
    note: 'Type-C 两根，苹果线一根',
    recordedBy: '我',
    updatedAt: '昨天',
    events: [{ time: '昨天', text: '我 记下了位置：客厅 电视柜右抽屉' }]
  },
  {
    id: 106,
    name: '针线盒 / 剪刀',
    room: '阳台',
    spot: '储物柜第一层',
    note: '红色收纳盒里',
    recordedBy: '妈',
    updatedAt: '1周前',
    events: [{ time: '1周前', text: '妈妈 记下了位置：阳台 储物柜第一层' }]
  }
]
