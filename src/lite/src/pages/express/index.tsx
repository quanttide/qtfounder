import { useState } from 'react'
import { View, Text, Button } from '@tarojs/components'
import { useLoad } from '@tarojs/taro'

import { expressItems, expressStatusLabel, type ExpressItem } from '../../data/family'
import './index.scss'

type ExpressFilter = 'waiting' | 'done'

// 快递页：待取 / 已完成两档筛选，卡片照原型的信息层级（标题+状态、取件码、尾号、驿站、备注、认领动作）。
// 认领只改本地状态：静态数据不动，页面每次打开都按原型样例重新开始。
export default function Express () {
  const [items, setItems] = useState<ExpressItem[]>(() =>
    expressItems.map((item) => ({ ...item, events: [...item.events] }))
  )
  const [filter, setFilter] = useState<ExpressFilter>('waiting')

  useLoad(() => {})

  const waitingCount = items.filter((item) => item.status !== 'archived').length
  const doneCount = items.filter((item) => item.status === 'archived').length
  const list = items.filter((item) =>
    filter === 'waiting' ? item.status !== 'archived' : item.status === 'archived'
  )

  const claim = (id: number) => {
    setItems((prev) =>
      prev.map((item) => {
        if (item.id !== id || item.status !== 'waiting') {
          return item
        }
        return {
          ...item,
          status: 'claimed',
          claimedBy: '我',
          events: [...item.events, { time: '刚刚', text: '我 认领了，顺路去取' }]
        }
      })
    )
  }

  return (
    <View className='express-page'>
      <View className='header'>
        <View className='header-text'>
          <Text className='title'>家庭快递</Text>
          <Text className='subtitle'>{`${waitingCount} 件待取 · 咱们仨共享`}</Text>
        </View>
      </View>

      <View className='filter'>
        <Button
          className={filter === 'waiting' ? 'filter-chip active' : 'filter-chip'}
          onClick={() => setFilter('waiting')}
        >
          {`待取 ${waitingCount}`}
        </Button>
        <Button
          className={filter === 'done' ? 'filter-chip active' : 'filter-chip'}
          onClick={() => setFilter('done')}
        >
          {`已完成 ${doneCount}`}
        </Button>
      </View>

      {list.map((item) => {
        const status = expressStatusLabel[item.status]
        return (
          <View className='card' key={item.id}>
            <View className='card-top'>
              <Text className='item-title'>{item.title}</Text>
              <Text className={`tag tag-${status.tone}`}>{status.label}</Text>
            </View>

            <Text className='code'>{item.code}</Text>
            {item.tail !== '' && <Text className='meta'>{`尾号 ${item.tail}`}</Text>}

            <View className='meta'>
              <Text className='meta-line'>{item.station}</Text>
              <Text className='meta-line'>
                {item.courier}
                {item.trackingNo !== '' ? ` · ${item.trackingNo}` : ''}
              </Text>
              <Text className='meta-line'>{item.deliveredAt}</Text>
            </View>

            {item.note !== '' && <Text className='warn-note'>{`备注：${item.note}`}</Text>}

            {item.status === 'waiting' && (
              <View className='card-bottom'>
                <Text className='who'>还没人认领</Text>
                <Button className='btn-mini green' onClick={() => claim(item.id)}>
                  我顺路
                </Button>
              </View>
            )}
            {item.status === 'claimed' && item.claimedBy !== null && (
              <View className='card-bottom'>
                <Text className='who'>{`${item.claimedBy} 顺路去取`}</Text>
              </View>
            )}
            {item.status === 'picked' && item.pickedBy !== null && (
              <View className='card-bottom'>
                <Text className='who'>{`${item.pickedBy} 已取，待放`}</Text>
              </View>
            )}
            {item.status === 'stored' && item.location !== null && (
              <View className='card-bottom'>
                <Text className='who'>{`放在 ${item.location} · 已同步收纳`}</Text>
              </View>
            )}
          </View>
        )
      })}

      {list.length === 0 && (
        <View className='empty'>
          <Text className='empty-text'>
            {filter === 'waiting' ? '暂时没有待取的快递' : '还没有已完成的记录'}
          </Text>
        </View>
      )}
    </View>
  )
}
