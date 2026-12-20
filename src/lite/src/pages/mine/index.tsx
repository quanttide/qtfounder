import { View, Text } from '@tarojs/components'
import { useLoad } from '@tarojs/taro'

import { homeLocations, members, storageItems, expressItems } from '../../data/family'
import './index.scss'

// 我的：家庭共享记忆的概览——成员、待取快递、收纳家底、已启用模块。
export default function Mine () {
  useLoad(() => {})

  const waitingCount = expressItems.filter((item) => item.status !== 'archived').length
  const roomCount = new Set(storageItems.map((item) => item.room)).size
  const shortNames = members.map((member) => member.name.split('（')[0]).join(' · ')

  return (
    <View className='mine-page'>
      <View className='header'>
        <View className='header-text'>
          <Text className='title'>我的</Text>
          <Text className='subtitle'>{`咱们仨(${members.length}) · 家庭共享记忆`}</Text>
        </View>
      </View>

      <View className='mine-section'>
        <View className='mine-row'>
          <Text className='row-label'>家庭成员</Text>
          <Text className='row-value'>{shortNames}</Text>
        </View>
        <View className='mine-row'>
          <Text className='row-label'>待取快递</Text>
          <Text className='row-value'>{`${waitingCount} 件`}</Text>
        </View>
        <View className='mine-row'>
          <Text className='row-label'>收纳已记录</Text>
          <Text className='row-value'>{`${storageItems.length} 件 · ${roomCount} 个区域`}</Text>
        </View>
        <View className='mine-row'>
          <Text className='row-label'>常用存放位置</Text>
          <Text className='row-value'>{homeLocations.join(' / ')}</Text>
        </View>
      </View>

      <Text className='section-title'>家 庭 成 员</Text>
      <View className='mine-section'>
        {members.map((member) => (
          <View className='member-row' key={member.id}>
            <Text className='member-name'>{member.name}</Text>
            <Text className='member-role'>{member.role}</Text>
          </View>
        ))}
      </View>

      <Text className='section-title'>已 启 用 模 块</Text>
      <View className='mine-section'>
        <View className='mine-row'>
          <Text className='row-label'>快递协作</Text>
          <Text className='row-value'>已启用</Text>
        </View>
        <View className='mine-row'>
          <Text className='row-label'>家庭收纳</Text>
          <Text className='row-value'>已启用</Text>
        </View>
        <View className='mine-row'>
          <Text className='row-label'>后续扩展</Text>
          <Text className='row-value'>医药 · 长期位置记忆</Text>
        </View>
      </View>
    </View>
  )
}
