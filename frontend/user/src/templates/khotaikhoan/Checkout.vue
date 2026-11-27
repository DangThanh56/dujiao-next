<template>
  <div class="mx-auto max-w-[1140px] px-4 py-7 sm:px-6">
    <!-- Top 3-Step Progress -->
    <div class="mb-5 flex flex-wrap items-center gap-4 text-xs font-bold">
      <RouterLink to="/cart" class="flex items-center gap-2 text-[#16a34a]">
        <span class="grid h-6 w-6 place-items-center rounded-full bg-[#16a34a] text-white">
          <Check class="h-3.5 w-3.5" />
        </span>
        <span>Giỏ hàng</span>
      </RouterLink>
      <div class="h-[2px] w-8 bg-[#cbd5e1]"></div>
      <div class="flex items-center gap-2 text-[#1c61e7]">
        <span class="grid h-6 w-6 place-items-center rounded-full bg-[#1c61e7] text-white">2</span>
        <span>Thanh toán</span>
      </div>
      <div class="h-[2px] w-8 bg-[#e2e8f0]"></div>
      <div class="flex items-center gap-2 text-[#94a3b8]">
        <span class="grid h-6 w-6 place-items-center rounded-full bg-[#e2e8f0] text-[#64748b]">3</span>
        <span>Nhận tài khoản</span>
      </div>
    </div>

    <div class="grid items-start gap-6 lg:grid-cols-[1.25fr_1fr]">
      <!-- ==================== LEFT COLUMN ==================== -->
      <div class="space-y-5">
        <!-- Card 1: Thông tin nhận tài khoản -->
        <div class="rounded-[16px] border border-[#e5edf7] bg-white p-5 shadow-[0_8px_24px_rgba(15,23,42,0.04)] sm:p-6">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="flex items-center gap-2.5">
              <span class="grid h-6 w-6 place-items-center rounded-full bg-[#eaf3ff] text-xs font-extrabold text-[#1c61e7]">1</span>
              <h2 class="text-base font-extrabold text-[#0f172a]">Thông tin nhận tài khoản</h2>
            </div>

            <div class="flex rounded-full bg-[#f1f5f9] p-1 text-xs font-bold">
              <button
                type="button"
                class="rounded-full px-3 py-1 transition"
                :class="checkoutMode === 'guest' ? 'bg-[#0f172a] text-white' : 'text-[#64748b] hover:text-[#0f172a]'"
                @click="checkoutMode = 'guest'"
              >
                Mua không cần tài khoản
              </button>
              <RouterLink
                to="/auth/login"
                class="rounded-full px-3 py-1 text-[#64748b] transition hover:text-[#0f172a]"
              >
                Đăng nhập
              </RouterLink>
            </div>
          </div>

          <div v-if="checkoutMode === 'guest'" class="mt-4 grid gap-4 sm:grid-cols-2">
            <div>
              <label class="mb-1.5 block text-xs font-bold text-[#0f172a]">
                Email nhận tài khoản <span class="text-[#ef4444]">*</span>
              </label>
              <input
                v-model="guestEmail"
                type="email"
                placeholder="tenban@gmail.com"
                class="h-11 w-full rounded-xl border border-[#dce6f7] bg-white px-3.5 text-sm text-[#0f172a] focus:border-[#1c61e7] focus:outline-none"
              />
              <p class="mt-1 text-[11px] text-[#64748b]">Shop gửi tài khoản qua email này.</p>
            </div>

            <div>
              <label class="mb-1.5 block text-xs font-bold text-[#0f172a]">
                Mật khẩu đơn hàng <span class="text-[#ef4444]">*</span>
              </label>
              <input
                v-model="guestPassword"
                type="password"
                placeholder="Tự đặt tối thiểu 6 ký tự (VD: 123456)"
                class="h-11 w-full rounded-xl border border-[#dce6f7] bg-white px-3.5 text-sm text-[#0f172a] focus:border-[#1c61e7] focus:outline-none"
              />
              <p class="mt-1 text-[11px] text-[#64748b]">Dùng để tra cứu lại đơn hàng đã mua.</p>
            </div>
          </div>

          <!-- Coupon toggle -->
          <div class="mt-4 border-t border-[#f1f5f9] pt-3">
            <button
              type="button"
              class="text-xs font-bold text-[#1c61e7] hover:underline"
              @click="showCoupon = !showCoupon"
            >
              {{ showCoupon ? '− Ẩn mã giảm giá' : '+ Có mã giảm giá? Nhập mã' }}
            </button>
            <div v-if="showCoupon" class="mt-2.5">
              <input
                v-model="couponCode"
                type="text"
                placeholder="Nhập mã giảm giá (tùy chọn)"
                class="h-10 w-full rounded-xl border border-[#dce6f7] px-3.5 text-sm focus:border-[#1c61e7] focus:outline-none"
              />
            </div>
          </div>
        </div>

        <!-- Card 2: Thanh toán -->
        <div class="rounded-[16px] border border-[#e5edf7] bg-white p-5 shadow-[0_8px_24px_rgba(15,23,42,0.04)] sm:p-6">
          <div class="flex items-center gap-2.5">
            <span class="grid h-6 w-6 place-items-center rounded-full bg-[#eaf3ff] text-xs font-extrabold text-[#1c61e7]">2</span>
            <h2 class="text-base font-extrabold text-[#0f172a]">Thanh toán</h2>
          </div>

          <!-- Payment Channels -->
          <div class="mt-4 space-y-2.5">
            <button
              v-for="ch in paymentChannels"
              :key="ch.id"
              type="button"
              :disabled="isChannelDisabledForAmount(ch)"
              class="flex w-full items-center justify-between rounded-xl border-2 px-4 py-3 text-left transition"
              :class="Number(selectedChannelId) === Number(ch.id)
                ? 'border-[#1c61e7] bg-[#f5f8ff]'
                : 'border-[#e5edf7] bg-white hover:border-[#93c5fd]'"
              @click="handleSelectChannel(ch)"
            >
              <div class="flex items-center gap-3">
                <span class="rounded-lg bg-[#eaf3ff] px-2 py-1 text-xs font-extrabold text-[#1c61e7]">QR</span>
                <span class="text-sm font-bold text-[#0f172a]">{{ ch.name }}</span>
              </div>
              <span
                class="grid h-5 w-5 place-items-center rounded-full border-2"
                :class="Number(selectedChannelId) === Number(ch.id) ? 'border-[#1c61e7] bg-[#1c61e7]' : 'border-[#cbd5e1]'"
              >
                <span v-if="Number(selectedChannelId) === Number(ch.id)" class="h-2 w-2 rounded-full bg-white"></span>
              </span>
            </button>
          </div>

          <p class="mt-2.5 flex items-center gap-1.5 text-xs text-[#64748b]">
            <QrCode class="h-3.5 w-3.5 text-[#1c61e7]" />
            <span>Dùng app ngân hàng hoặc MoMo đều được. Bấm Đặt hàng để hiện mã QR.</span>
          </p>

          <!-- Alert / Validation message -->
          <div
            v-if="checkoutAlert"
            class="mt-3 rounded-xl border px-3.5 py-2.5 text-xs font-semibold"
            :class="checkoutAlert.level === 'error'
              ? 'border-[#fecaca] bg-[#fef2f2] text-[#dc2626]'
              : 'border-[#fde68a] bg-[#fffbeb] text-[#b45309]'"
          >
            {{ checkoutAlert.message }}
          </div>

          <!-- Primary Submit Button -->
          <button
            type="button"
            :disabled="!canSubmit || submitting"
            class="mt-4 flex h-12 w-full items-center justify-center rounded-xl bg-[#1c61e7] text-sm font-extrabold text-white shadow-md transition hover:bg-[#1552cc] disabled:cursor-not-allowed disabled:bg-[#94a3b8]"
            @click="handleSubmit"
          >
            <template v-if="submitting">Đang xử lý đơn hàng...</template>
            <template v-else>Đặt hàng · {{ formatPrice(previewTotal, previewCurrency) }}</template>
          </button>

          <!-- 3 Trust Badges -->
          <div class="mt-4 grid grid-cols-3 gap-2 border-t border-[#f1f5f9] pt-3 text-center text-[11px] font-medium text-[#475569]">
            <div class="flex items-center justify-center gap-1">
              <Zap class="h-3.5 w-3.5 text-[#1c61e7]" />
              <span>Tự xác nhận ~30 giây</span>
            </div>
            <div class="flex items-center justify-center gap-1">
              <Clock class="h-3.5 w-3.5 text-[#1c61e7]" />
              <span>Giao tức thì sau khi trả</span>
            </div>
            <div class="flex items-center justify-center gap-1">
              <ShieldCheck class="h-3.5 w-3.5 text-[#1c61e7]" />
              <span>Bảo hành 1 đổi 1</span>
            </div>
          </div>
        </div>
      </div>

      <!-- ==================== RIGHT COLUMN: ĐƠN HÀNG ==================== -->
      <div class="rounded-[16px] border border-[#e5edf7] bg-white p-5 shadow-[0_8px_24px_rgba(15,23,42,0.04)] sm:p-6">
        <div class="flex items-center justify-between border-b border-[#f1f5f9] pb-3">
          <h2 class="text-base font-extrabold text-[#0f172a]">
            Đơn hàng <span class="font-semibold text-[#64748b]">({{ totalItems }})</span>
          </h2>
          <RouterLink to="/cart" class="text-xs font-bold text-[#1c61e7] hover:underline">
            Sửa giỏ hàng
          </RouterLink>
        </div>

        <!-- Cart Items -->
        <div class="mt-4 space-y-3">
          <div
            v-for="item in cartItems"
            :key="cartItemKey(item)"
            class="flex items-center justify-between gap-3"
          >
            <div class="flex min-w-0 items-center gap-3">
              <img
                v-if="checkoutItemImage(item)"
                :src="checkoutItemImage(item)"
                :alt="getLocalizedText(item.title)"
                class="h-12 w-12 shrink-0 rounded-xl border border-[#e5edf7] object-cover"
              />
              <div class="min-w-0">
                <div class="truncate text-sm font-bold text-[#0f172a]">{{ getLocalizedText(item.title) }}</div>
                <div class="mt-0.5 flex flex-wrap gap-1.5 text-[11px] text-[#64748b]">
                  <span v-if="itemSkuDisplay(item)" class="rounded bg-[#f1f5f9] px-1.5 py-0.5">{{ itemSkuDisplay(item) }}</span>
                  <span>× {{ item.quantity }}</span>
                </div>
              </div>
            </div>
            <div class="shrink-0 text-right">
              <div class="text-sm font-extrabold text-[#0f172a] tabular-nums">
                {{ formatPrice(checkoutItemPriceParts(item).integer, checkoutItemCurrency) }}
              </div>
            </div>
          </div>
        </div>

        <!-- Totals -->
        <div class="mt-5 space-y-2 border-t border-[#f1f5f9] pt-4 text-sm">
          <div class="flex items-center justify-between text-xs text-[#64748b]">
            <span>Tạm tính</span>
            <span class="font-bold text-[#1c61e7] tabular-nums">{{ formatPrice(previewOriginal, previewCurrency) }}</span>
          </div>
          <div v-if="hasPositiveAmount(previewCoupon)" class="flex items-center justify-between text-xs text-[#16a34a]">
            <span>Mã giảm giá</span>
            <span class="font-bold tabular-nums">{{ formatDiscountPrice(previewCoupon, previewCurrency) }}</span>
          </div>
          <div class="flex items-center justify-between border-t border-[#f1f5f9] pt-3">
            <span class="text-sm font-extrabold text-[#0f172a]">Tổng thanh toán</span>
            <span class="text-2xl font-extrabold text-[#1c61e7] tabular-nums">
              {{ formatPrice(previewTotal, previewCurrency) }}
            </span>
          </div>
        </div>

        <div class="mt-4 flex items-center justify-between rounded-xl bg-[#f0fdf4] px-3.5 py-2 text-xs font-semibold text-[#15803d]">
          <span>● Hôm nay 178 đơn thành công</span>
          <span>An toàn 100%</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Check, Clock, QrCode, ShieldCheck, Zap } from 'lucide-vue-next'
import { useCheckout } from '../../composables/useCheckout'

const showCoupon = ref(false)

const {
  getLocalizedText,
  formatPrice,
  cartItems,
  totalItems,
  cartItemKey,
  checkoutItemImage,
  itemSkuDisplay,
  checkoutItemCurrency,
  checkoutItemPriceParts,
  couponCode,
  checkoutMode,
  guestEmail,
  guestPassword,
  previewCurrency,
  previewOriginal,
  previewCoupon,
  previewTotal,
  hasPositiveAmount,
  formatDiscountPrice,
  checkoutAlert,
  paymentChannels,
  selectedChannelId,
  isChannelDisabledForAmount,
  handleSelectChannel,
  submitting,
  canSubmit,
  handleSubmit,
} = useCheckout()

// Auto-select first payment channel so user doesn't have to click it manually
watch(
  () => paymentChannels.value,
  (list) => {
    if (list.length > 0 && !selectedChannelId.value) {
      const first = list.find((c: any) => !isChannelDisabledForAmount(c))
      if (first) handleSelectChannel(first)
    }
  },
  { immediate: true }
)
</script>
