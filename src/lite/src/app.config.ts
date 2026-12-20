export default defineAppConfig({
  pages: [
    'pages/express/index',
    'pages/storage/index',
    'pages/mine/index',
    'pages/index/index'
  ],
  window: {
    backgroundTextStyle: 'light',
    navigationBarBackgroundColor: '#fff',
    navigationBarTitleText: '家庭记忆',
    navigationBarTextStyle: 'black'
  },
  tabBar: {
    color: '#A0AEC0',
    selectedColor: '#2E7D5B',
    backgroundColor: '#ffffff',
    borderStyle: 'white',
    list: [
      {
        pagePath: 'pages/express/index',
        text: '快递',
        iconPath: 'assets/tabbar/express.png',
        selectedIconPath: 'assets/tabbar/express-active.png'
      },
      {
        pagePath: 'pages/storage/index',
        text: '收纳',
        iconPath: 'assets/tabbar/storage.png',
        selectedIconPath: 'assets/tabbar/storage-active.png'
      },
      {
        pagePath: 'pages/mine/index',
        text: '我的',
        iconPath: 'assets/tabbar/mine.png',
        selectedIconPath: 'assets/tabbar/mine-active.png'
      }
    ]
  }
})
