import { formatMoney } from '../../lib/money'

export function Price({ cents, compareAt, large = false }: { cents: number; compareAt?: number; large?: boolean }) {
  return (
    <span className={large ? 'price price--large' : 'price'}>
      <strong>{formatMoney(cents)}</strong>
      {Boolean(compareAt && compareAt > cents) && <del>{formatMoney(compareAt!)}</del>}
    </span>
  )
}
