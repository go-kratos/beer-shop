import { Form, Input, Modal, Switch, message } from 'antd'
import { useEffect } from 'react'
import { useAddressMutation } from '../../api/hooks'
import { getErrorMessage } from '../../lib/api'
import type { Address, AddressInput } from '../../types'

const emptyAddress: AddressInput = {
  recipient: '', phone: '', province: '', city: '', detail: '', postalCode: '', isDefault: false,
}

export function AddressFormModal({ open, address, onClose }: { open: boolean; address?: Address | null; onClose: () => void }) {
  const [form] = Form.useForm<AddressInput>()
  const mutations = useAddressMutation()
  const [messageApi, contextHolder] = message.useMessage()
  const saving = mutations.create.isPending || mutations.update.isPending

  useEffect(() => {
    if (open) form.setFieldsValue(address ? {
      recipient: address.recipient,
      phone: address.phone,
      province: address.province,
      city: address.city,
      detail: address.detail,
      postalCode: address.postalCode,
      isDefault: address.isDefault,
    } : emptyAddress)
  }, [address, form, open])

  const submit = async (values: AddressInput) => {
    try {
      if (address) await mutations.update.mutateAsync({ id: address.id, data: values })
      else await mutations.create.mutateAsync(values)
      messageApi.success(address ? '地址已更新' : '新地址已保存')
      form.resetFields()
      onClose()
    } catch (error) {
      messageApi.error(getErrorMessage(error))
    }
  }

  return (
    <Modal
      title={address ? '编辑收货地址' : '新增收货地址'}
      open={open}
      onCancel={onClose}
      onOk={() => form.submit()}
      okText="保存地址"
      cancelText="取消"
      confirmLoading={saving}
      destroyOnHidden
      forceRender
    >
      {contextHolder}
      <Form form={form} layout="vertical" onFinish={submit} requiredMark="optional" initialValues={emptyAddress}>
        <div className="form-grid form-grid--two">
          <Form.Item name="recipient" label="收货人" rules={[{ required: true, message: '请输入收货人姓名' }, { max: 40, message: '姓名不能超过 40 个字符' }]}>
            <Input autoComplete="name" placeholder="怎么称呼你" />
          </Form.Item>
          <Form.Item name="phone" label="手机号码" rules={[{ required: true, message: '请输入手机号码' }, { pattern: /^1[3-9]\d{9}$/, message: '请输入 11 位中国大陆手机号' }]}>
            <Input autoComplete="tel" inputMode="tel" maxLength={11} placeholder="用于配送联系" />
          </Form.Item>
          <Form.Item name="province" label="省份 / 直辖市" rules={[{ required: true, message: '请输入省份' }]}>
            <Input autoComplete="address-level1" placeholder="例如：上海市" />
          </Form.Item>
          <Form.Item name="city" label="城市 / 区县" rules={[{ required: true, message: '请输入城市或区县' }]}>
            <Input autoComplete="address-level2" placeholder="例如：上海市徐汇区" />
          </Form.Item>
        </div>
        <Form.Item name="detail" label="详细地址" rules={[{ required: true, message: '请输入街道、门牌号等详细地址' }, { min: 5, message: '请填写更完整的地址' }]}>
          <Input.TextArea autoComplete="street-address" rows={3} showCount maxLength={160} placeholder="街道、小区、楼栋和门牌号" />
        </Form.Item>
        <div className="form-grid form-grid--two">
          <Form.Item name="postalCode" label="邮政编码" rules={[{ pattern: /^\d{6}$/, message: '邮政编码应为 6 位数字' }]}>
            <Input autoComplete="postal-code" inputMode="numeric" maxLength={6} placeholder="选填" />
          </Form.Item>
          <Form.Item name="isDefault" label="设为默认地址" valuePropName="checked">
            <Switch aria-label="设为默认地址" />
          </Form.Item>
        </div>
      </Form>
    </Modal>
  )
}
