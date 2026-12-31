import { Button, Result } from 'antd'

export default function NotFoundPage() {
  return <Result status="404" title="这一页不在酒单上" subTitle="也许链接已过期，或者它从未存在。回到商店继续探索吧。" extra={<Button type="primary" href="/">返回首页</Button>} />
}
