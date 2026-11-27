<template>
  <div class="mx-auto max-w-[1222px] px-4 py-6 sm:px-6">
    <!-- Loading Skeleton -->
    <div v-if="loading" class="grid gap-8 lg:grid-cols-[440px_1fr]">
      <div class="aspect-square animate-pulse rounded-[16px] bg-slate-100"></div>
      <div class="space-y-4">
        <div class="h-8 w-3/4 animate-pulse rounded-lg bg-slate-100"></div>
        <div class="h-6 w-1/3 animate-pulse rounded-lg bg-slate-100"></div>
        <div class="h-24 animate-pulse rounded-xl bg-slate-100"></div>
        <div class="h-12 animate-pulse rounded-xl bg-slate-100"></div>
      </div>
    </div>

    <!-- Not Found -->
    <div v-else-if="!product" class="rounded-[16px] border border-dashed border-[#cbd5e1] py-16 text-center">
      <p class="text-base font-bold text-[#0f172a]">Không tìm thấy sản phẩm</p>
      <RouterLink to="/products" class="mt-4 inline-flex rounded-full bg-[#1c61e7] px-5 py-2 text-sm font-bold text-white">
        Quay lại danh sách sản phẩm
      </RouterLink>
    </div>

    <template v-else>
      <!-- Breadcrumb -->
      <nav class="mb-5 flex flex-wrap items-center gap-2 text-xs font-medium text-[#64748b]">
        <RouterLink to="/" class="hover:text-[#1c61e7]">Trang chủ</RouterLink>
        <span>/</span>
        <RouterLink :to="backToListTo" class="hover:text-[#1c61e7]">{{ categoryName || 'Sản phẩm' }}</RouterLink>
        <span>/</span>
        <span class="font-bold text-[#0f172a]">{{ title }}</span>
      </nav>

      <!-- Main 2-Column Product Hero -->
      <div class="grid items-start gap-7 lg:grid-cols-[440px_1fr]">
        <!-- Left: 1:1 Image + Gallery -->
        <div>
          <div class="relative aspect-square overflow-hidden rounded-[16px] border border-[#e5edf7] bg-white shadow-[0_10px_28px_rgba(15,23,42,0.06)]">
            <img
              v-if="activeImage"
              :src="activeImage"
              :alt="title"
              class="h-full w-full object-cover"
            />
            <div v-else class="flex h-full w-full items-center justify-center bg-[#f5f8ff] text-[#1c61e7]">
              <Sparkles class="h-14 w-14" />
            </div>

            <span
              v-if="discountPercent > 0"
              class="absolute left-3 top-3 rounded-full bg-[#1c61e7] px-3 py-1 text-xs font-extrabold text-white shadow"
            >
              -{{ discountPercent }}%
            </span>
          </div>

          <!-- Thumbnail Strip if multiple images -->
          <div v-if="images.length > 1" class="mt-3 flex gap-2.5 overflow-x-auto pb-1">
            <button
              v-for="(img, idx) in images"
              :key="idx"
              type="button"
              class="h-16 w-16 shrink-0 overflow-hidden rounded-xl border-2 transition"
              :class="activeImage === img ? 'border-[#1c61e7]' : 'border-[#e5edf7] opacity-75 hover:opacity-100'"
              @click="currentImage = img"
            >
              <img :src="img" :alt="title" class="h-full w-full object-cover" />
            </button>
          </div>
        </div>

        <!-- Right: Product Info & Purchase Box -->
        <div>
          <!-- Title -->
          <h1 class="text-xl font-extrabold leading-snug text-[#0f172a] sm:text-2xl">
            Mua {{ title }} - {{ deliveryLabel }}
          </h1>

          <!-- Rating & Sold Row -->
          <div class="mt-2.5 flex flex-wrap items-center gap-2.5 text-xs">
            <div class="flex items-center gap-0.5 text-amber-400">
              <Star v-for="s in 5" :key="s" class="h-3.5 w-3.5 fill-amber-400" />
            </div>
            <span class="font-bold text-[#0f172a]">4,8 <span class="font-medium text-[#1c61e7]">(234)</span></span>
            <span class="text-[#64748b]">· 8,7k đã bán</span>
            <span class="rounded-full bg-[#dcfce7] px-2.5 py-0.5 text-[11px] font-bold text-[#15803d]">
              Đánh giá cao
            </span>
          </div>

          <!-- Price Row -->
          <div class="mt-4 flex flex-wrap items-baseline gap-3">
            <span v-if="hasDiscount" class="text-lg font-semibold text-[#94a3b8] line-through tabular-nums">
              {{ formatMoney(effectiveOriginalPrice) }}
            </span>
            <span class="text-[28px] font-extrabold leading-none text-[#e53935] tabular-nums">
              {{ formatMoney(currentDisplayPrice) }}
            </span>
            <span
              v-if="saveAmount > 0"
              class="rounded-md border border-[#fca5a5] bg-[#fff5f5] px-2 py-0.5 text-xs font-bold text-[#e53935]"
            >
              Tiết kiệm {{ formatShortSave(saveAmount) }}
            </span>
          </div>

          <!-- Flash Sale Purple Banner Box -->
          <div class="mt-4 overflow-hidden rounded-2xl border border-[#e9d5ff] bg-gradient-to-r from-[#3e2a66] via-[#5b21b6] to-[#7c3aed] p-3.5 text-white shadow-sm">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div class="flex items-center gap-2">
                <span class="text-xs font-extrabold italic tracking-wide text-amber-300">⚡ FLASH SALE</span>
                <span class="rounded-full bg-white px-2.5 py-0.5 text-[11px] font-extrabold text-[#6d28d9]">
                  GIÁ ƯU ĐÃI ĐẶC BIỆT
                </span>
              </div>
              <span class="rounded-full bg-white/15 px-3 py-0.5 text-[11px] font-bold">
                Giao tự động · Bảo hành 1 đổi 1
              </span>
            </div>
            <div class="mt-2.5 rounded-xl bg-white p-2 text-[#1f2b45]">
              <div class="h-2 w-full overflow-hidden rounded-full bg-[#f3e8ff]">
                <div class="h-full w-[78%] rounded-full bg-gradient-to-r from-[#f97316] to-[#ef4444]"></div>
              </div>
              <div class="mt-1.5 flex items-center justify-between text-[11px] font-bold">
                <span class="text-[#64748b]">Đã bán nhiều · Đang mở bán</span>
                <span class="text-[#0f172a]">{{ stockTextDisplay }}</span>
              </div>
            </div>
          </div>

          <!-- SKU Selection (Loại gói) -->
          <div v-if="activeSkus.length > 0" class="mt-5">
            <div class="mb-2 text-xs font-bold text-[#0f172a]">Loại gói:</div>
            <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
              <button
                v-for="sku in activeSkus"
                :key="sku.id"
                type="button"
                :disabled="!isSkuPurchasable(sku)"
                class="flex flex-col items-center justify-center rounded-xl border px-4 py-2.5 text-center transition"
                :class="[
                  selectedSkuId === sku.id
                    ? 'border-[#1c61e7] bg-[#1c61e7] text-white shadow-sm'
                    : 'border-[#dce6f7] bg-[#f8faff] text-[#0f172a] hover:border-[#1c61e7]',
                  !isSkuPurchasable(sku) ? 'cursor-not-allowed opacity-45' : ''
                ]"
                @click="selectedSkuId = sku.id"
              >
                <span class="text-xs font-bold">{{ skuDisplayText(sku) }}</span>
                <span
                  class="mt-0.5 text-xs font-extrabold tabular-nums"
                  :class="selectedSkuId === sku.id ? 'text-white' : 'text-[#1c61e7]'"
                >
                  {{ formatMoney(sku.price_amount) }}
                </span>
              </button>
            </div>
          </div>

          <!-- Purchase Warning -->
          <div v-if="purchaseWarning" class="mt-3 rounded-xl border border-amber-200 bg-amber-50 px-3.5 py-2 text-xs font-semibold text-amber-800">
            {{ purchaseWarning }}
          </div>

          <!-- Quantity + Add to Cart + Buy Now -->
          <div class="mt-5 flex flex-wrap items-center gap-3">
            <!-- Quantity -->
            <div class="flex h-11 items-center rounded-xl border border-[#dce6f7] bg-white">
              <button
                type="button"
                class="grid h-full w-10 place-items-center text-base font-bold text-[#475569] hover:text-[#1c61e7] disabled:opacity-40"
                :disabled="quantity <= quantityEffectiveMin"
                @click="quantity = Math.max(quantityEffectiveMin, quantity - 1)"
              >
                -
              </button>
              <input
                :value="quantity"
                type="number"
                :min="quantityEffectiveMin"
                :max="quantityEffectiveLimit ?? undefined"
                class="h-full w-12 border-x border-[#eef2fb] bg-transparent text-center text-sm font-bold text-[#0f172a] focus:outline-none"
                @input="handleQuantityInput"
              />
              <button
                type="button"
                class="grid h-full w-10 place-items-center text-base font-bold text-[#475569] hover:text-[#1c61e7] disabled:opacity-40"
                :disabled="quantityEffectiveLimit !== null && quantity >= quantityEffectiveLimit"
                @click="quantity = quantityEffectiveLimit !== null ? Math.min(quantityEffectiveLimit, quantity + 1) : quantity + 1"
              >
                +
              </button>
            </div>

            <template v-if="requiresLogin">
              <button
                type="button"
                class="h-11 flex-1 rounded-xl bg-[#1c61e7] px-6 text-sm font-bold text-white shadow transition hover:bg-[#1552cc]"
                @click="goLogin"
              >
                Đăng nhập để mua
              </button>
            </template>
            <template v-else>
              <button
                type="button"
                :disabled="!canPurchase"
                class="h-11 flex-1 rounded-xl bg-[#1c61e7] px-5 text-sm font-bold text-white shadow transition hover:bg-[#1552cc] disabled:cursor-not-allowed disabled:opacity-50"
                @click="addToCart"
              >
                Thêm Vào Giỏ Hàng
              </button>
              <button
                type="button"
                :disabled="!canPurchase"
                class="h-11 flex-1 rounded-xl bg-[#ef4444] px-5 text-sm font-bold text-white shadow transition hover:bg-[#dc2626] disabled:cursor-not-allowed disabled:opacity-50"
                @click="buyNow"
              >
                Mua Ngay
              </button>
            </template>
          </div>

          <p v-if="!canPurchase && cannotPurchaseReason" class="mt-2 text-xs font-semibold text-[#e53935]">
            {{ cannotPurchaseReason }}
          </p>

          <!-- Recent Buyer Ticker -->
          <div class="mt-4 flex items-center gap-2.5 rounded-xl border border-[#eef2fb] bg-[#f8faff] px-3.5 py-2 text-xs text-[#475569]">
            <span class="grid h-6 w-6 shrink-0 place-items-center rounded-full bg-[#ec4899] text-[11px] font-extrabold text-white">
              P
            </span>
            <span>
              <strong class="text-[#0f172a]">Phú</strong> vừa mua <strong class="text-[#0f172a]">{{ title }}</strong> · vừa xong
            </span>
          </div>

          <!-- 3 Guarantees Strip -->
          <div class="mt-3 grid grid-cols-3 divide-x divide-[#e5edf7] rounded-xl border border-[#e5edf7] bg-white py-3 text-center text-xs font-bold text-[#1f2b45]">
            <div class="flex flex-col items-center gap-1 px-2">
              <Zap class="h-4 w-4 text-[#1c61e7]" />
              <span>Giao tức thì</span>
            </div>
            <div class="flex flex-col items-center gap-1 px-2">
              <ShieldCheck class="h-4 w-4 text-[#1c61e7]" />
              <span>Bảo hành 1 đổi 1</span>
            </div>
            <div class="flex flex-col items-center gap-1 px-2">
              <RotateCcw class="h-4 w-4 text-[#1c61e7]" />
              <span>Hoàn tiền nếu lỗi</span>
            </div>
          </div>
        </div>
      </div>

      <!-- Amber Notice Box (LƯU Ý KHI MUA SẢN PHẨM) -->
      <div class="mt-8 rounded-[16px] border border-[#fde68a] bg-[#fffbeb] p-5">
        <div class="flex items-center gap-2 text-sm font-extrabold uppercase tracking-wide text-[#b45309]">
          <AlertTriangle class="h-4 w-4" />
          <span>Lưu ý khi mua sản phẩm</span>
        </div>
        <ul class="mt-2.5 space-y-1.5 text-sm text-[#78350f]">
          <li class="flex items-start gap-2">
            <CheckCircle2 class="mt-0.5 h-4 w-4 shrink-0 text-[#d97706]" />
            <span><strong>Giao hàng tự động / Hỗ trợ nâng cấp:</strong> Sau khi thanh toán thành công qua mã QR, thông tin tài khoản sẽ hiển thị ngay tại trang Đơn hàng và gửi về email của bạn.</span>
          </li>
          <li class="flex items-start gap-2">
            <CheckCircle2 class="mt-0.5 h-4 w-4 shrink-0 text-[#d97706]" />
            <span><strong>Bảo hành trọn gói:</strong> Hỗ trợ 1 đổi 1 trong suốt thời gian sử dụng nếu phát sinh lỗi từ hệ thống.</span>
          </li>
        </ul>
      </div>

      <!-- Product Description & Rich Content -->
      <div class="mt-6 rounded-[16px] border border-[#e5edf7] bg-white p-6 shadow-sm">
        <h2 class="border-b border-[#eef2fb] pb-3 text-lg font-extrabold text-[#0f172a]">Chi tiết sản phẩm</h2>
        <div
          v-if="contentHtml"
          class="prose prose-sm mt-4 max-w-none text-[#334155]"
          v-html="contentHtml"
        ></div>
        <p v-else class="mt-4 text-sm text-[#475569]">
          {{ descriptionText || title }}
        </p>
      </div>
    </template>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import {
  AlertTriangle,
  CheckCircle2,
  RotateCcw,
  ShieldCheck,
  Sparkles,
  Star,
  Zap,
} from 'lucide-vue-next'
import { useProductDetail } from '../../composables/useProductDetail'

const {
  getLocalizedText,
  siteCurrency,
  formatPrice,
  hasPromotionPrice,
  getPromotionPriceAmount,
  hasSkuPromotionPrice,
  getSkuPromotionPriceAmount,
  loading,
  product,
  currentImage,
  selectedSkuId,
  quantity,
  purchaseWarning,
  activeSkus,
  selectedSku,
  isSkuPurchasable,
  skuDisplayText,
  skuStockText,
  quantityEffectiveLimit,
  quantityEffectiveMin,
  handleQuantityInput,
  requiresLogin,
  canPurchase,
  cannotPurchaseReason,
  categoryName,
  images,
  backToListTo,
  addToCart,
  buyNow,
  goLogin,
} = useProductDetail()

const title = computed(() => getLocalizedText(product.value?.title) || 'Sản phẩm')
const descriptionText = computed(() => getLocalizedText(product.value?.description))
const contentHtml = computed(() => getLocalizedText(product.value?.content))

const activeImage = computed(() => currentImage.value || images.value[0] || '')

const tagsList = computed<string[]>(() => Array.isArray(product.value?.tags) ? product.value.tags : [])

const deliveryLabel = computed(() => {
  const tag = tagsList.value.find((t) => typeof t === 'string' && t.startsWith('delivery:'))
  if (tag) return tag.slice('delivery:'.length)
  return product.value?.fulfillment_type === 'auto' ? 'Giao tự động 24/7' : 'Hỗ trợ nâng cấp'
})

const tagOriginalPrice = computed(() => {
  const tag = tagsList.value.find((t) => typeof t === 'string' && t.startsWith('orig:'))
  if (!tag) return 0
  const n = Number(tag.slice('orig:'.length))
  return Number.isFinite(n) && n > 0 ? n : 0
})

const currentDisplayPrice = computed(() => {
  if (selectedSku.value) {
    if (hasSkuPromotionPrice(selectedSku.value)) {
      return getSkuPromotionPriceAmount(selectedSku.value)
    }
    return selectedSku.value.price_amount
  }
  if (product.value && hasPromotionPrice(product.value)) {
    return getPromotionPriceAmount(product.value)
  }
  return product.value?.price_amount ?? 0
})

const effectiveOriginalPrice = computed(() => {
  const curr = Number(currentDisplayPrice.value ?? 0)
  const base = Number(selectedSku.value?.price_amount ?? product.value?.price_amount ?? 0)
  if (base > curr) return base
  if (tagOriginalPrice.value > curr) return tagOriginalPrice.value
  return 0
})

const hasDiscount = computed(() => effectiveOriginalPrice.value > Number(currentDisplayPrice.value ?? 0))
const saveAmount = computed(() => Math.max(0, effectiveOriginalPrice.value - Number(currentDisplayPrice.value ?? 0)))

const discountPercent = computed(() => {
  if (!hasDiscount.value) return 0
  return Math.max(1, Math.round((saveAmount.value / effectiveOriginalPrice.value) * 100))
})

const formatMoney = (val: any) => {
  const cur = String(siteCurrency.value || '').toUpperCase()
  const num = Number(val)
  if (cur === 'VND' && Number.isFinite(num)) {
    return `${Math.round(num).toLocaleString('vi-VN')}₫`
  }
  return formatPrice(val, siteCurrency.value)
}

const formatShortSave = (val: number) => {
  if (val >= 1000) return `${Math.round(val / 1000)}k`
  return formatMoney(val)
}

const stockTextDisplay = computed(() => {
  if (selectedSku.value) return skuStockText(selectedSku.value) || 'Còn hàng'
  const st = Number(product.value?.manual_stock_total ?? product.value?.auto_stock_available ?? 0)
  return st > 0 ? `Còn ${st} suất` : 'Đang mở bán'
})
</script>
