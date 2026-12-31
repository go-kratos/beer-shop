import { describe, expect, it } from 'vitest'
import { centsToInput, formatMoney, inputToCents, sumCents } from '../lib/money'

describe('金额工具', () => {
  it('将整数分格式化为人民币', () => {
    expect(formatMoney(19900)).toBe('¥199.00')
    expect(formatMoney(5)).toBe('¥0.05')
    expect(formatMoney(0)).toBe('¥0.00')
  })

  it('拒绝非安全整数', () => {
    expect(formatMoney(1.5)).toBe('¥0.00')
    expect(formatMoney(Number.MAX_SAFE_INTEGER + 1)).toBe('¥0.00')
  })

  it('将元输入精确转换为分，避免浮点误差', () => {
    expect(inputToCents('0.07')).toBe(7)
    expect(inputToCents('19.90')).toBe(1990)
    expect(inputToCents('199')).toBe(19900)
    expect(inputToCents(0.1)).toBe(10)
  })

  it('拒绝负数、三位小数和非法文本', () => {
    expect(() => inputToCents('-1.00')).toThrow('金额格式不正确')
    expect(() => inputToCents('1.234')).toThrow('金额格式不正确')
    expect(() => inputToCents('abc')).toThrow('金额格式不正确')
  })

  it('在编辑表单中保留两位小数', () => {
    expect(centsToInput(5)).toBe('0.05')
    expect(centsToInput(19900)).toBe('199.00')
  })

  it('以整数分求和并检查每项', () => {
    expect(sumCents([1, 2, 997])).toBe(1000)
    expect(() => sumCents([100, 1.1])).toThrow('整数分')
  })
})
