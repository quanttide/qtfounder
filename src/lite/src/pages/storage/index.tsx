import { useMemo, useState } from 'react'
import { View, Text, Input, ScrollView } from '@tarojs/components'
import { useLoad } from '@tarojs/taro'

import { homeRooms, storageItems, type FamilyEvent, type StorageItem } from '../../data/family'
import './index.scss'

const ALL_ROOM = '全部'

interface SpotGroup {
  spot: string
  items: StorageItem[]
  /** 同格全量件数（搜索时提示「匹配 x / 共 y 件」用） */
  fullCount: number
}

interface RoomGroup {
  room: string
  spots: SpotGroup[]
  totalItems: number
  totalSpots: number
}

const roomOrder = (name: string) => {
  const index = homeRooms.indexOf(name)
  return index === -1 ? homeRooms.length : index
}

export default function Storage () {
  const [query, setQuery] = useState('')
  const [room, setRoom] = useState(ALL_ROOM)
  const [expandedId, setExpandedId] = useState<number | null>(null)

  useLoad(() => {})

  const roomCount = new Set(storageItems.map((item) => item.room)).size

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase()
    return storageItems.filter((item) => {
      if (room !== ALL_ROOM && item.room !== room) {
        return false
      }
      if (q === '') {
        return true
      }
      return [item.name, item.room, item.spot, item.note]
        .some((field) => field.toLowerCase().includes(q))
    })
  }, [query, room])

  // 区域 → 格子 → 物品，照原型的层级归组
  const groups = useMemo<RoomGroup[]>(() => {
    const roomMap = new Map<string, Map<string, StorageItem[]>>()
    filtered.forEach((item) => {
      const spots = roomMap.get(item.room) ?? new Map<string, StorageItem[]>()
      const list = spots.get(item.spot) ?? []
      list.push(item)
      spots.set(item.spot, list)
      roomMap.set(item.room, spots)
    })

    return Array.from(roomMap.entries())
      .sort(([a], [b]) => roomOrder(a) - roomOrder(b) || a.localeCompare(b))
      .map(([roomName, spots]) => {
        const spotGroups: SpotGroup[] = Array.from(spots.entries()).map(([spot, items]) => ({
          spot,
          items,
          fullCount: storageItems.filter((x) => x.room === roomName && x.spot === spot).length
        }))
        return {
          room: roomName,
          spots: spotGroups,
          totalItems: spotGroups.reduce((n, group) => n + group.items.length, 0),
          totalSpots: spotGroups.length
        }
      })
  }, [filtered])

  const rooms = [ALL_ROOM, ...homeRooms]
  const trimmedQuery = query.trim()

  return (
    <View className='storage-page'>
      <View className='header'>
        <View className='header-text'>
          <Text className='title'>家里东西在哪</Text>
          <Text className='subtitle'>{`已记 ${storageItems.length} 件 · ${roomCount} 个区域 · 全家可搜`}</Text>
        </View>
      </View>

      <View className='search-box'>
        <Text className='search-icon'>🔍</Text>
        <Input
          className='search-input'
          value={query}
          placeholder='搜一下：护照、红糖、备用钥匙...'
          confirmType='search'
          onInput={(event) => setQuery(event.detail.value)}
        />
      </View>

      <ScrollView className='room-chips' scrollX showScrollbar={false} enhanced>
        {rooms.map((name) => (
          <Text
            className={room === name ? 'room-chip active' : 'room-chip'}
            key={name}
            onClick={() => {
              setRoom(name)
              setExpandedId(null)
            }}
          >
            {name}
          </Text>
        ))}
      </ScrollView>

      {groups.map((group) => (
        <View className='room-block' key={group.room}>
          <View className='room-head'>
            <Text className='room-name'>{group.room}</Text>
            <Text className='room-count'>{`${group.totalSpots} 个格子 · ${group.totalItems} 件`}</Text>
          </View>

          {group.spots.map((spotGroup) => {
            const latest = spotGroup.items[spotGroup.items.length - 1]
            const countText = spotGroup.items.length < spotGroup.fullCount
              ? `匹配 ${spotGroup.items.length} / 共 ${spotGroup.fullCount} 件`
              : `${spotGroup.items.length} 件`

            return (
              <View className='spot-card' key={`${group.room}/${spotGroup.spot}`}>
                <View className='spot-head'>
                  <View className='spot-path'>
                    <Text className='pin'>📍</Text>
                    <Text className='spot-text'>{spotGroup.spot}</Text>
                  </View>
                  <Text className='spot-count'>{countText}</Text>
                </View>

                <View className='spot-items'>
                  {spotGroup.items.map((item) => {
                    const siblings = storageItems.filter(
                      (x) => x.id !== item.id && x.room === item.room && x.spot === item.spot
                    )
                    const events = [...item.events].reverse()

                    return (
                      <View className='spot-item-wrap' key={item.id}>
                        <View
                          className='spot-item'
                          onClick={() => setExpandedId(expandedId === item.id ? null : item.id)}
                        >
                          <View className='item-left'>
                            <View className='item-name-row'>
                              <Text className='item-name'>{item.name}</Text>
                              {item.isFromExpress === true && <Text className='item-src'>快递取回</Text>}
                            </View>
                            {item.note !== '' && <Text className='item-note'>{item.note}</Text>}
                          </View>
                          <Text className='item-arrow'>{expandedId === item.id ? '⌄' : '›'}</Text>
                        </View>

                        {expandedId === item.id && (
                          <View className='item-detail'>
                            <View className='detail-hero'>
                              <Text className='hero-label'>在 这 里</Text>
                              <Text className='hero-room'>{item.room}</Text>
                              <Text className='hero-spot'>{item.spot}</Text>
                            </View>

                            <View className='info-grid'>
                              <View className='info-row'>
                                <Text className='info-key'>记录人：</Text>
                                <Text className='info-val'>{item.recordedBy}</Text>
                              </View>
                              <View className='info-row'>
                                <Text className='info-key'>更新时间：</Text>
                                <Text className='info-val'>{item.updatedAt}</Text>
                              </View>
                              {item.isFromExpress === true && (
                                <View className='info-row'>
                                  <Text className='info-key'>来源：</Text>
                                  <Text className='info-val'>快递取回后同步记入</Text>
                                </View>
                              )}
                            </View>

                            {item.note !== '' && (
                              <View className='note-box'>
                                <Text className='note-label'>备 注</Text>
                                <Text className='note-text'>{item.note}</Text>
                              </View>
                            )}

                            {siblings.length > 0 && (
                              <View className='sibling-block'>
                                <Text className='section-title'>同 一 格 还 有</Text>
                                <View className='mine-section'>
                                  {siblings.map((sibling) => (
                                    <View
                                      className='sibling-row'
                                      key={sibling.id}
                                      onClick={() => setExpandedId(sibling.id)}
                                    >
                                      <Text className='sibling-name'>{sibling.name}</Text>
                                      <Text className='sibling-meta'>{`${sibling.recordedBy} 记的 ›`}</Text>
                                    </View>
                                  ))}
                                </View>
                              </View>
                            )}

                            <Text className='section-title'>动 态</Text>
                            <View className='timeline'>
                              {events.map((event: FamilyEvent, index: number) => (
                                <View className='ev' key={`${item.id}-${index}`}>
                                  <View className='ev-dot' />
                                  <View className='ev-body'>
                                    <Text className='ev-text'>{event.text}</Text>
                                    <Text className='ev-time'>{event.time}</Text>
                                  </View>
                                </View>
                              ))}
                            </View>
                          </View>
                        )}
                      </View>
                    )
                  })}
                </View>

                {latest !== undefined && (
                  <View className='spot-foot'>
                    <Text className='foot-left'>{`最近：${latest.recordedBy} 记于 ${latest.updatedAt}`}</Text>
                    <Text className='foot-right'>点物品看详情</Text>
                  </View>
                )}
              </View>
            )
          })}
        </View>
      ))}

      {groups.length === 0 && (
        <View className='empty'>
          <Text className='empty-text'>
            {trimmedQuery !== '' ? `没搜到「${trimmedQuery}」` : '这个区域还没有记录'}
          </Text>
        </View>
      )}
    </View>
  )
}
