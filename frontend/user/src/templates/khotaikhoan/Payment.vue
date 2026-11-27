<template>
  <div class="mx-auto max-w-[1140px] px-4 py-8 sm:px-6">
    <!-- Loading -->
    <div v-if="loading && !order" class="grid gap-6 lg:grid-cols-[1fr_1.1fr]">
      <div class="h-96 animate-pulse rounded-[16px] bg-slate-100"></div>
      <div class="h-96 animate-pulse rounded-[16px] bg-slate-100"></div>
    </div>

    <!-- Guest Auth Form if needed -->
    <div v-else-if="showGuestAuthForm" class="mx-auto max-w-md rounded-[16px] border border-[#e5edf7] bg-white p-6 shadow-sm">
      <h2 class="text-lg font-extrabold text-[#0f172a]">Xác thực đơn hàng khách</h2>
      <p class="mt-1 text-xs text-[#64748b]">Nhập email và mật khẩu đơn hàng đã dùng khi đặt hàng</p>
      <form class="mt-4 space-y-3" @submit.prevent="handleGuestAuthSubmit">
        <input
          v-model="guestAuth.email"
          type="email"
          placeholder="Email đặt hàng"
          class="h-10 w-full rounded-xl border border-[#dce6f7] px-3.5 text-sm focus:border-[#1c61e7] focus:outline-none"
        />
        <input
          v-model="guestAuth.order_password"
          type="password"
          placeholder="Mật khẩu đơn hàng"
          class="h-10 w-full rounded-xl border border-[#dce6f7] px-3.5 text-sm focus:border-[#1c61e7] focus:outline-none"
        />
        <p v-if="guestAuthError" class="text-xs font-semibold text-[#e53935]">{{ guestAuthError }}</p>
        <button type="submit" class="w-full rounded-xl bg-[#1c61e7] py-2.5 text-sm font-bold text-white hover:bg-[#1552cc]">
          Xác nhận
        </button>
      </form>
    </div>

    <!-- Main 2-Column Payment View -->
    <div v-else-if="order" class="grid items-start gap-6 lg:grid-cols-[1fr_1.15fr]">
      <!-- ==================== LEFT COLUMN: THEO DÕI ĐƠN HÀNG ==================== -->
      <div class="space-y-4">
        <div class="rounded-[16px] border border-[#e5edf7] bg-white p-5 shadow-[0_8px_24px_rgba(15,23,42,0.05)] sm:p-6">
          <div class="text-[11px] font-extrabold uppercase tracking-wider text-[#1c61e7]">THEO DÕI ĐƠN HÀNG</div>
          <h1 class="mt-1 text-2xl font-extrabold text-[#0f172a]">Đơn hàng #{{ order.order_no }}</h1>
          <p class="mt-1.5 text-xs text-[#64748b]">
            <template v-if="isPaidOrDone">
              Đơn hàng đã được thanh toán thành công!
            </template>
            <template v-else>
              Vui lòng chuyển khoản {{ bankDisplayName }} theo hướng dẫn bên cạnh. Hệ thống sẽ cập nhật trạng thái ngay sau khi xác nhận.
            </template>
          </p>

          <!-- 3-Step Progress Bar -->
          <div class="mt-5 grid grid-cols-3 items-start gap-2 text-center">
            <!-- Step 1 -->
            <div class="flex flex-col items-center">
              <span class="grid h-8 w-8 place-items-center rounded-full bg-[#16a34a] text-white shadow-sm">
                <Check class="h-4 w-4" />
              </span>
              <span class="mt-1.5 text-xs font-bold text-[#0f172a]">Đặt hàng</span>
              <span class="text-[11px] text-[#64748b]">Đã tạo đơn</span>
            </div>
            <!-- Step 2 -->
            <div class="flex flex-col items-center">
              <span
                class="grid h-8 w-8 place-items-center rounded-full border-2 text-xs font-bold"
                :class="isPaidOrDone
                  ? 'border-[#16a34a] bg-[#16a34a] text-white'
                  : 'border-[#1c61e7] bg-[#eaf3ff] text-[#1c61e7]'"
              >
                <Check v-if="isPaidOrDone" class="h-4 w-4" />
                <Clock v-else class="h-4 w-4" />
              </span>
              <span class="mt-1.5 text-xs font-bold" :class="isPaidOrDone ? 'text-[#0f172a]' : 'text-[#1c61e7]'">
                Xác nhận {{ bankDisplayName }}
              </span>
              <span class="text-[11px]" :class="isPaidOrDone ? 'text-[#16a34a]' : 'text-[#1c61e7]'">
                {{ isPaidOrDone ? 'Đã xác nhận' : 'Đang chờ...' }}
              </span>
            </div>
            <!-- Step 3 -->
            <div class="flex flex-col items-center">
              <span
                class="grid h-8 w-8 place-items-center rounded-full border-2 text-xs font-bold"
                :class="isPaidOrDone
                  ? 'border-[#16a34a] bg-[#16a34a] text-white'
                  : 'border-[#e2e8f0] bg-white text-[#94a3b8]'"
              >
                <Check v-if="isPaidOrDone" class="h-4 w-4" />
                <Package v-else class="h-4 w-4" />
              </span>
              <span class="mt-1.5 text-xs font-bold" :class="isPaidOrDone ? 'text-[#0f172a]' : 'text-[#94a3b8]'">
                Nhận tài khoản
              </span>
              <span class="text-[11px] text-[#94a3b8]">Sau thanh toán</span>
            </div>
          </div>

          <!-- Order Details Summary -->
          <div class="mt-5 rounded-xl border border-[#e5edf7] bg-[#f8faff] p-4">
            <div class="flex items-center justify-between border-b border-[#e5edf7] pb-2.5">
              <span class="text-xs font-extrabold text-[#0f172a]">Chi tiết đơn hàng</span>
              <span class="text-sm font-extrabold text-[#1c61e7] tabular-nums">{{ formatVnd(order.total_amount) }}</span>
            </div>
            <div class="mt-3 space-y-2 text-xs">
              <div class="flex justify-between">
                <span class="text-[#64748b]">Ngày đặt</span>
                <span class="font-semibold text-[#0f172a]">{{ formatDate(order.created_at) }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-[#64748b]">Phương thức</span>
                <span class="font-semibold text-[#0f172a]">{{ resultChannelName || selectedChannelName || bankDisplayName }}</span>
              </div>
              <div v-if="order.email" class="flex justify-between">
                <span class="text-[#64748b]">Email mua hàng</span>
                <span class="font-semibold text-[#0f172a]">{{ order.email }}</span>
              </div>
              <div class="flex justify-between">
                <span class="text-[#64748b]">Tổng thanh toán</span>
                <span class="font-extrabold text-[#1c61e7] tabular-nums">{{ formatVnd(payableAmountDisplay || order.total_amount) }}</span>
              </div>
            </div>

            <!-- Items -->
            <div v-if="orderItems.length" class="mt-3 space-y-2 border-t border-[#e5edf7] pt-3">
              <div v-for="item in orderItems" :key="item.id" class="flex items-center justify-between text-xs">
                <div>
                  <div class="font-bold text-[#0f172a]">{{ getLocalizedText(item.title) }} × {{ item.quantity }}</div>
                  <div v-if="orderItemSkuText(item)" class="text-[11px] text-[#64748b]">{{ orderItemSkuText(item) }}</div>
                </div>
                <span class="font-bold text-[#1f2b45] tabular-nums">{{ formatVnd(item.total_price) }}</span>
              </div>
            </div>
          </div>

          <!-- Support Card -->
          <div class="mt-4 flex flex-wrap items-center justify-between gap-3 rounded-xl border border-[#e5edf7] bg-white p-4">
            <div>
              <div class="text-xs font-extrabold text-[#0f172a]">Cần hỗ trợ?</div>
              <div class="mt-0.5 text-[11px] text-[#64748b]">Nhắn shop kèm mã đơn #{{ order.order_no }} để được hỗ trợ nhanh.</div>
            </div>
            <RouterLink
              to="/about"
              class="inline-flex items-center gap-1.5 rounded-full bg-[#1c61e7] px-4 py-2 text-xs font-bold text-white hover:bg-[#1552cc]"
            >
              <MessageCircle class="h-3.5 w-3.5" />
              Liên hệ hỗ trợ
            </RouterLink>
          </div>
        </div>
      </div>

      <!-- ==================== RIGHT COLUMN: QR & BANK INFO ==================== -->
      <div class="space-y-4">
        <!-- Paid / Delivered View -->
        <div v-if="isPaidOrDone" class="rounded-[16px] border border-[#bbf7d0] bg-[#f0fdf4] p-6 text-center shadow-sm">
          <div class="mx-auto grid h-14 w-14 place-items-center rounded-full bg-[#16a34a] text-white">
            <Check class="h-8 w-8" />
          </div>
          <h2 class="mt-3 text-xl font-extrabold text-[#14532d]">Thanh toán thành công!</h2>
          <p class="mt-1 text-sm text-[#166534]">Đơn hàng #{{ order.order_no }} đã được xác nhận.</p>
          <RouterLink
            :to="backLink"
            class="mt-5 inline-flex items-center gap-2 rounded-full bg-[#16a34a] px-6 py-2.5 text-sm font-bold text-white hover:bg-[#15803d]"
          >
            Xem chi tiết đơn &amp; nhận tài khoản →
          </RouterLink>
        </div>

        <!-- Pending Payment View -->
        <template v-else>
          <!-- Green Header Banner -->
          <div class="rounded-[16px] border border-[#bbf7d0] bg-gradient-to-r from-[#f0fdf4] to-[#ffffff] p-5 shadow-sm">
            <div class="text-[11px] font-extrabold uppercase tracking-wider text-[#16a34a]">
              THANH TOÁN {{ bankDisplayName }}
            </div>
            <h2 class="mt-0.5 text-xl font-extrabold text-[#0f172a]">Quét mã QR chuyển khoản</h2>
            <p class="mt-1 text-xs text-[#64748b]">
              Hỗ trợ Ví điện tử <strong>MoMo / ZaloPay</strong> hoặc ứng dụng ngân hàng bất kỳ để chuyển khoản nhanh 24/7.
            </p>
          </div>

          <!-- If QR not generated yet: Channel selection / Generate QR button -->
          <div v-if="!showResultView" class="rounded-[16px] border border-[#e5edf7] bg-white p-6 shadow-sm">
            <div v-if="channels.length" class="space-y-2.5">
              <div class="text-xs font-bold text-[#0f172a]">Chọn phương thức thanh toán:</div>
              <button
                v-for="ch in channels"
                :key="ch.id"
                type="button"
                class="flex w-full items-center justify-between rounded-xl border p-3.5 text-left transition"
                :class="selectedChannelId === ch.id ? 'border-[#1c61e7] bg-[#eaf3ff]/50' : 'border-[#e5edf7] hover:border-[#1c61e7]'"
                @click="selectedChannelId = ch.id"
              >
                <span class="text-sm font-bold text-[#0f172a]">{{ ch.name }}</span>
                <span class="h-4 w-4 rounded-full border-2" :class="selectedChannelId === ch.id ? 'border-[#1c61e7] bg-[#1c61e7]' : 'border-[#cbd5e1]'"></span>
              </button>
            </div>

            <p v-if="paymentAlert" class="mt-3 text-xs font-semibold text-[#e53935]">{{ paymentAlert.message }}</p>

            <button
              type="button"
              :disabled="submitting || !canSubmitPayment"
              class="mt-4 w-full rounded-xl bg-[#1c61e7] py-3 text-sm font-bold text-white shadow transition hover:bg-[#1552cc] disabled:opacity-50"
              @click="handlePayment"
            >
              {{ submitting ? 'Đang tạo mã QR...' : 'Tạo mã QR thanh toán' }}
            </button>
          </div>

          <!-- QR & Bank Details Box -->
          <div v-else class="rounded-[16px] border border-[#e5edf7] bg-white p-5 text-center shadow-[0_10px_28px_rgba(15,23,42,0.06)] sm:p-6">
            <div class="space-y-0.5 text-xs font-semibold text-[#475569]">
              <div>Bước 1: Mở Ví điện tử (<strong>MoMo / ZaloPay</strong>) hoặc App Ngân hàng</div>
              <div>Bước 2: Chọn tính năng quét mã QR và quét mã bên dưới</div>
            </div>

            <!-- QR Image -->
            <div class="mt-4 flex flex-col items-center">
              <div class="overflow-hidden rounded-2xl border border-[#e5edf7] bg-white p-2 shadow-sm">
                <img
                  v-if="qrImageUrl"
                  :src="qrImageUrl"
                  alt="Mã QR chuyển khoản VietQR"
                  class="h-60 w-60 object-contain sm:h-64 sm:w-64"
                />
              </div>

              <a
                v-if="qrImageUrl"
                :href="qrImageUrl"
                target="_blank"
                download="vietqr.png"
                class="mt-3 inline-flex items-center gap-1.5 rounded-full bg-[#16a34a] px-4 py-1.5 text-xs font-bold text-white shadow-sm hover:bg-[#15803d]"
              >
                <Download class="h-3.5 w-3.5" />
                Tải xuống QR
              </a>
            </div>

            <div class="mt-4 text-xs font-semibold text-[#475569]">
              Bước 3: Xác nhận chuyển khoản
            </div>

            <!-- Bank Transfer Info Table -->
            <div class="mt-4 border-t border-[#eef2fb] pt-4 text-left">
              <div class="text-center">
                <div class="text-sm font-extrabold uppercase tracking-wide text-[#0f172a]">THÔNG TIN CHUYỂN KHOẢN</div>
                <div class="mt-0.5 text-[11px] text-[#64748b]">Hỗ trợ Ví điện tử MoMo / ZaloPay hoặc ngân hàng 24/7</div>
                <div class="mt-1.5 text-base font-extrabold text-[#0f172a]">{{ bankAccountName }}</div>
              </div>

              <div class="mt-4 space-y-2.5 text-sm">
                <div class="flex items-center justify-between rounded-xl bg-[#f8faff] px-3.5 py-2.5">
                  <span class="text-xs font-semibold text-[#64748b]">Ngân Hàng:</span>
                  <span class="font-extrabold text-[#1c61e7]">{{ bankDisplayName }}</span>
                </div>

                <div class="flex items-center justify-between rounded-xl bg-[#f8faff] px-3.5 py-2.5">
                  <span class="text-xs font-semibold text-[#64748b]">Tài Khoản:</span>
                  <div class="flex items-center gap-2">
                    <span class="font-extrabold text-[#0f172a] tabular-nums">{{ bankAccountNo }}</span>
                    <button
                      type="button"
                      class="rounded-md bg-[#dcfce7] p-1 text-[#15803d] hover:bg-[#bbf7d0]"
                      title="Sao chép số tài khoản"
                      @click="copyField(bankAccountNo, 'stk')"
                    >
                      <Check v-if="copiedKey === 'stk'" class="h-3.5 w-3.5" />
                      <Copy v-else class="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>

                <div class="flex items-center justify-between rounded-xl bg-[#f8faff] px-3.5 py-2.5">
                  <span class="text-xs font-semibold text-[#64748b]">Số Tiền:</span>
                  <div class="flex items-center gap-2">
                    <span class="font-extrabold text-[#0f172a] tabular-nums">{{ formatVnd(payableAmountDisplay || order.total_amount) }}</span>
                    <button
                      type="button"
                      class="rounded-md bg-[#dcfce7] p-1 text-[#15803d] hover:bg-[#bbf7d0]"
                      title="Sao chép số tiền"
                      @click="copyField(String(Math.round(Number(payableAmountDisplay || order.total_amount || 0))), 'amount')"
                    >
                      <Check v-if="copiedKey === 'amount'" class="h-3.5 w-3.5" />
                      <Copy v-else class="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>

                <div class="flex items-center justify-between rounded-xl bg-[#f8faff] px-3.5 py-2.5">
                  <span class="text-xs font-semibold text-[#64748b]">Nội Dung*:</span>
                  <div class="flex items-center gap-2">
                    <span class="rounded-lg border-2 border-[#ef4444] bg-white px-2.5 py-0.5 text-xs font-extrabold text-[#dc2626]">
                      {{ transferContent }}
                    </span>
                    <button
                      type="button"
                      class="rounded-md bg-[#dcfce7] p-1 text-[#15803d] hover:bg-[#bbf7d0]"
                      title="Sao chép nội dung"
                      @click="copyField(transferContent, 'content')"
                    >
                      <Check v-if="copiedKey === 'content'" class="h-3.5 w-3.5" />
                      <Copy v-else class="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              </div>

              <!-- Warning Box -->
              <div class="mt-4 rounded-xl bg-[#f1f5f9] p-3 text-center text-xs font-semibold text-[#dc2626]">
                Vui lòng nhập chính xác nội dung chuyển khoản, thanh toán xong vui lòng không tắt trình duyệt cho tới khi đơn hàng được xác nhận.
              </div>

              <!-- Polling / Refresh Status -->
              <div class="mt-4 flex flex-col items-center gap-2">
                <div v-if="pollingActive" class="flex items-center gap-2 text-xs font-semibold text-[#64748b]">
                  <Loader2 class="h-4 w-4 animate-spin text-[#e53935]" />
                  <span>Đang chờ xác nhận thanh toán... <span v-if="showCountdown">({{ countdownText }})</span></span>
                </div>
                <button
                  type="button"
                  class="rounded-full border border-[#dce6f7] bg-white px-4 py-1.5 text-xs font-bold text-[#1c61e7] hover:bg-[#eaf3ff]"
                  @click="handleRefresh"
                >
                  Tôi đã chuyển khoản · Kiểm tra ngay
                </button>
              </div>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Check, Clock, Copy, Download, Loader2, MessageCircle, Package } from 'lucide-vue-next'
import { usePayment } from '../../composables/usePayment'

const {
  loading,
  submitting,
  order,
  paymentResult,
  selectedChannelId,
  backLink,
  showGuestAuthForm,
  guestAuth,
  guestAuthError,
  channels,
  selectedChannelName,
  resultChannelName,
  showQRCode,
  qrImageUrl,
  paymentAlert,
  countdownText,
  showCountdown,
  showResultView,
  pollingActive,
  orderItems,
  payableAmountDisplay,
  canSubmitPayment,
  formatDate,
  getLocalizedText,
  orderItemSkuText,
  handlePayment,
  handleGuestAuthSubmit,
  handleRefresh,
} = usePayment()

const copiedKey = ref('')
const copyField = async (val: string, key: string) => {
  try {
    await navigator.clipboard.writeText(val)
    copiedKey.value = key
    setTimeout(() => { copiedKey.value = '' }, 1800)
  } catch {
    /* ignore */
  }
}

const isPaidOrDone = computed(() => {
  const st = String(order.value?.status || '')
  return st !== '' && st !== 'pending_payment' && st !== 'canceled' && st !== 'expired'
})

// Bank info from paymentResult or BIDV defaults
const bankDisplayName = computed(() => {
  const raw = (paymentResult.value as any)?.raw_payload || {}
  return String(raw.bank_id || 'BIDV')
})
const bankAccountNo = computed(() => {
  const raw = (paymentResult.value as any)?.raw_payload || {}
  return String(raw.account_no || '2141638767')
})
const bankAccountName = computed(() => {
  const raw = (paymentResult.value as any)?.raw_payload || {}
  return String(raw.account_name || 'TRUONG DANG THANH')
})
const transferContent = computed(() => {
  const raw = (paymentResult.value as any)?.raw_payload || {}
  if (raw.transfer_content) return String(raw.transfer_content)
  return `TAPHOAAI ${order.value?.order_no || ''}`.trim()
})

const formatVnd = (val: any) => {
  const num = Number(val)
  if (!Number.isFinite(num)) return String(val ?? '0₫')
  return `${Math.round(num).toLocaleString('vi-VN')}₫`
}

// Auto-select first channel and auto-generate QR if there is only 1 channel
watch(
  () => [channels.value, order.value?.status, showResultView.value],
  () => {
    if (order.value?.status === 'pending_payment' && !showResultView.value && !submitting.value) {
      if (channels.value.length === 1 && !selectedChannelId.value) {
        selectedChannelId.value = channels.value[0].id
      }
      if (channels.value.length === 1 && selectedChannelId.value && canSubmitPayment.value && !showQRCode.value) {
        void handlePayment()
      }
    }
  },
  { immediate: true }
)

onMounted(() => {
  if (channels.value.length === 1 && !selectedChannelId.value) {
    selectedChannelId.value = channels.value[0].id
  }
})
</script>
