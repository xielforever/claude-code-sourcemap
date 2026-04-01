import { ConfigProvider } from 'antd'
import zhCN from 'antd/locale/zh_CN'
import { BrowserRouter } from 'react-router-dom'
import './styles/global.css'

function App() {
  return (
    <ConfigProvider locale={zhCN}>
      <BrowserRouter>
        <div style={{ padding: '20px', textAlign: 'center' }}>
          <h1>OneIT - IT门户网站</h1>
          <p>项目初始化成功！</p>
        </div>
      </BrowserRouter>
    </ConfigProvider>
  )
}

export default App
