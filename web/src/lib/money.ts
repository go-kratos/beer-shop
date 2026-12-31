const currencyFormatter = new Intl.NumberFormat('zh-CN', {
  style: 'currency',
  currency: 'CNY',
  minimumFractionDigits: 2,
})

export function formatMoney(cents: number): string {
  if (!Number.isSafeInteger(cents)) return '¥0.00'
  return currencyFormatter.format(cents / 100)
}

export function centsToInput(cents: number): string {
  return (cents / 100).toFixed(2)
}

export function inputToCents(value: string | number): number {
  const normalized = String(value).trim()
  if (!/^\d+(?:\.\d{1,2})?$/.test(normalized)) {
    throw new Error('金额格式不正确，最多保留两位小数')
  }
  const [yuan, fraction = ''] = normalized.split('.')
  const cents = Number(yuan) * 100 + Number(fraction.padEnd(2, '0'))
  if (!Number.isSafeInteger(cents)) throw new Error('金额超出可处理范围')
  return cents
}

export function sumCents(values: number[]): number {
  return values.reduce((total, value) => {
    if (!Number.isSafeInteger(value)) throw new Error('金额必须为整数分')
    const result = total + value
    if (!Number.isSafeInteger(result)) throw new Error('金额合计超出可处理范围')
    return result
  }, 0)
}
