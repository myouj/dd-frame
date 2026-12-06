/** 订单相关接口（对应 example/order 模块） */

import { request } from './request'
import type { CreateOrderRequest, CreateOrderResult } from './types'

/** POST /order */
export function createOrder(data: CreateOrderRequest): Promise<CreateOrderResult> {
  return request<CreateOrderResult>('/order', { method: 'POST', body: data })
}

/** POST /order/:orderNo/submit */
export function submitOrder(orderNo: string): Promise<void> {
  return request<void>(`/order/${encodeURIComponent(orderNo)}/submit`, { method: 'POST' })
}

/**
 * POST /order/:orderNo/cancel
 *
 * 后端通过 c.PostForm("reason") 读取取消原因，
 * 因此必须用 form-urlencoded 而非 JSON。
 */
export function cancelOrder(orderNo: string, reason: string): Promise<void> {
  return request<void>(`/order/${encodeURIComponent(orderNo)}/cancel`, {
    method: 'POST',
    form: { reason },
  })
}
