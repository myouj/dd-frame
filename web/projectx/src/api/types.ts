/**
 * 后端 API 类型定义
 *
 * 与 pkg/response.Response 及各模块 service DTO 一一对应。
 * 后端字段为 camelCase，此处保持一致。
 */

/** 统一响应包裹（pkg/response.Response） */
export interface ApiResponse<T> {
  code: number
  message: string
  data?: T
}

/** POST /auth/login */
export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResult {
  token: string
  roles: string[]
}

/** GET /auth/me */
export interface CurrentUser {
  userId: number
  username: string
  nickname: string
  email: string
  phone: string
  roles: string[]
  permissions: string[]
}

/** POST /order */
export interface CreateOrderRequest {
  customerId: number
  items: OrderItemRequest[]
}

export interface OrderItemRequest {
  productId: number
  quantity: number
  unitPrice: number // 单位：分
}

export interface CreateOrderResult {
  orderNo: string
  orderId: number
  status: string
  totalAmount: string // 后端返回元格式字符串，如 "198.00"
}

/** 业务错误码区间（见 api-conventions.md） */
export const ErrorCode = {
  BadRequest: 40000,
  Unauthorized: 40100,
  InvalidToken: 40101,
  Forbidden: 40300,
  NotFound: 40400,
  Conflict: 40900,
  Internal: 50000,
} as const
