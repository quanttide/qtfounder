import { View, Text } from '@tarojs/components'
import Taro, { useLoad } from '@tarojs/taro'

import './index.scss'

// 入口页：家庭记忆已拆成三个 tab（快递 / 收纳 / 我的），这里只负责跳到第一个 tab，不留空页面。
export default function Index () {
  useLoad(() => {
    Taro.switchTab({ url: '/pages/express/index' })
  })

  return (
    <View className='index'>
      <Text className='tip'>正在打开家庭记忆…</Text>
    </View>
  )
}
