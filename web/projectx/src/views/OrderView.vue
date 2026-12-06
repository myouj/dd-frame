<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { cancelOrder, createOrder, submitOrder } from '@/api/order'
import { ApiError } from '@/api/request'
import type { CreateOrderResult } from '@/api/types'

const auth = useAuthStore()

const customerId = ref(1001)
const productId = ref(1)
const quantity = ref(2)
const unitPrice = ref(9900) // 分

const order = ref<CreateOrderResult | null>(null)
const message = ref('')
const error = ref('')
const busy = ref(false)

onMounted(() => {
  if (!auth.user) auth.loadUser().catch(() => undefined)
})

function showError(e: unknown) {
  error.value = e instanceof ApiError ? `[${e.code}] ${e.message}` : '操作失败'
}

async function handleCreate() {
  error.value = ''
  message.value = ''
  busy.value = true
  try {
    order.value = await createOrder({
      customerId: customerId.value,
      items: [
        {
          productId: productId.value,
          quantity: quantity.value,
          unitPrice: unitPrice.value,
        },
      ],
    })
    message.value = `订单 ${order.value.orderNo} 创建成功`
  } catch (e) {
    showError(e)
  } finally {
    busy.value = false
  }
}

async function handleSubmit() {
  if (!order.value) return
  error.value = ''
  message.value = ''
  busy.value = true
  try {
    await submitOrder(order.value.orderNo)
    order.value.status = 'Submitted'
    message.value = `订单 ${order.value.orderNo} 已提交`
  } catch (e) {
    showError(e)
  } finally {
    busy.value = false
  }
}

async function handleCancel() {
  if (!order.value) return
  error.value = ''
  message.value = ''
  busy.value = true
  try {
    await cancelOrder(order.value.orderNo, '前端示例取消')
    order.value.status = 'Cancelled'
    message.value = `订单 ${order.value.orderNo} 已取消`
  } catch (e) {
    showError(e)
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="page">
    <div class="page-head">
      <h1>订单示例</h1>
      <p class="hint">调用后端 example/order 模块的创建、提交、取消接口</p>
    </div>

    <section class="card">
      <h2>创建订单</h2>
      <div class="form-grid">
        <label class="field">
          <span>客户 ID</span>
          <input v-model.number="customerId" type="number" min="1" />
        </label>
        <label class="field">
          <span>商品 ID</span>
          <input v-model.number="productId" type="number" min="1" />
        </label>
        <label class="field">
          <span>数量</span>
          <input v-model.number="quantity" type="number" min="1" />
        </label>
        <label class="field">
          <span>单价（分）</span>
          <input v-model.number="unitPrice" type="number" min="1" />
        </label>
      </div>
      <button class="btn btn-primary" type="button" :disabled="busy" @click="handleCreate">
        创建订单
      </button>
    </section>

    <section v-if="order" class="card">
      <h2>订单结果</h2>
      <dl class="result">
        <div><dt>订单号</dt><dd class="mono">{{ order.orderNo }}</dd></div>
        <div><dt>订单 ID</dt><dd>{{ order.orderId }}</dd></div>
        <div><dt>状态</dt><dd><span class="badge">{{ order.status }}</span></dd></div>
        <div><dt>总金额</dt><dd>¥ {{ order.totalAmount }}</dd></div>
      </dl>
      <div class="actions">
        <button class="btn" type="button" :disabled="busy" @click="handleSubmit">提交</button>
        <button class="btn btn-danger" type="button" :disabled="busy" @click="handleCancel">取消</button>
      </div>
    </section>

    <p v-if="message" class="notice success">{{ message }}</p>
    <p v-if="error" class="notice error">{{ error }}</p>
  </div>
</template>
