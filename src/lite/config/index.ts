import { defineConfig, type UserConfigExport } from '@tarojs/cli'
import TsconfigPathsPlugin from 'tsconfig-paths-webpack-plugin'
import devConfig from './dev'
import prodConfig from './prod'

// 纯静态站：不接服务端，没有 env.local、没有注入的令牌（见 README）
// https://taro-docs.jd.com/docs/next/config#defineconfig-辅助函数
export default defineConfig<'webpack5'>(async (merge, { command, mode }) => {
  // h5 产物独立到 dist-h5，不覆盖小程序的 dist/（project.config.json 的 miniprogramRoot 指向 dist）
  const outputRoot = process.env.TARO_ENV === 'h5' ? 'dist-h5' : 'dist'

  const baseConfig: UserConfigExport<'webpack5'> = {
    projectName: 'lite',
    date: '2026-10-12',
    designWidth: 750,
    deviceRatio: {
      640: 2.34 / 2,
      750: 1,
      375: 2,
      828: 1.81 / 2
    },
    sourceRoot: 'src',
    outputRoot,
    plugins: [
      "@tarojs/plugin-generator"
    ],
    copy: {
      patterns: [
        // tabBar 图标：app.json 里的 iconPath 是字符串路径，不走 webpack，得原样复制到产物根目录
        { from: 'src/assets/tabbar', to: `${outputRoot}/assets/tabbar` }
      ],
      options: {
      }
    },
    framework: 'react',
    compiler: 'webpack5',
    cache: {
      enable: false // Webpack 持久化缓存配置，建议开启。默认配置请参考：https://docs.taro.zone/docs/config-detail#cache
    },
    mini: {
      postcss: {
        pxtransform: {
          enable: true,
          config: {

          }
        },
        cssModules: {
          enable: false, // 默认为 false，如需使用 css modules 功能，则设为 true
          config: {
            namingPattern: 'module', // 转换模式，取值为 global/module
            generateScopedName: '[name]__[local]___[hash:base64:5]'
          }
        }
      },
      webpackChain(chain) {
        chain.resolve.plugin('tsconfig-paths').use(TsconfigPathsPlugin)
      }
    },
  }


  if (process.env.NODE_ENV === 'development') {
    // 本地开发构建配置（不混淆压缩）
    return merge({}, baseConfig, devConfig)
  }
  // 生产构建配置（默认开启压缩混淆等）
  return merge({}, baseConfig, prodConfig)
})
