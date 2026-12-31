import { Button, Empty, Result, Spin } from 'antd'
import { ReloadOutlined } from '@ant-design/icons'
import type { ReactNode } from 'react'
import { getErrorMessage } from '../../lib/api'

export function LoadingState({ label = '正在准备内容…' }: { label?: string }) {
  return (
    <div className="state-panel" role="status" aria-live="polite">
      <Spin size="large" />
      <p>{label}</p>
    </div>
  )
}

export function ErrorState({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  return (
    <Result
      status="warning"
      title="这一页暂时没有准备好"
      subTitle={getErrorMessage(error)}
      extra={onRetry ? <Button icon={<ReloadOutlined />} onClick={onRetry}>重新加载</Button> : undefined}
    />
  )
}

export function EmptyState({ title, description, action }: { title: string; description: string; action?: ReactNode }) {
  return (
    <Empty className="empty-state" description={false}>
      <h3>{title}</h3>
      <p>{description}</p>
      {action}
    </Empty>
  )
}
