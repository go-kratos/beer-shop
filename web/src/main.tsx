import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter } from 'react-router'
import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { QueryClientProvider } from '@tanstack/react-query'
import dayjs from 'dayjs'
import 'dayjs/locale/zh-cn'
import 'antd/dist/reset.css'
import App from './App'
import { queryClient } from './lib/query'
import './styles/global.css'

dayjs.locale('zh-cn')

ReactDOM.createRoot(document.getElementById('root')!).render(
  <React.StrictMode>
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        <ConfigProvider
          locale={zhCN}
          theme={{
            cssVar: { key: 'malt' },
            token: {
              colorPrimary: '#a9601b',
              colorInfo: '#a9601b',
              colorSuccess: '#26735c',
              colorText: '#20352e',
              colorTextBase: '#20352e',
              colorBgBase: '#fffdf8',
              colorBorder: '#ded9cc',
              colorError: '#b44536',
              borderRadius: 10,
              fontFamily: 'Inter, "PingFang SC", "Microsoft YaHei", system-ui, sans-serif',
              controlHeight: 42,
            },
            components: {
              Button: { primaryShadow: 'none', fontWeight: 600 },
              Card: { paddingLG: 24 },
              Table: { headerBg: '#f4f1e9', headerColor: '#50615a', rowHoverBg: '#faf7ef' },
              Tabs: { titleFontSize: 16 },
              Menu: { itemBorderRadius: 8 },
            },
          }}
        >
          <App />
        </ConfigProvider>
      </BrowserRouter>
    </QueryClientProvider>
  </React.StrictMode>,
)
