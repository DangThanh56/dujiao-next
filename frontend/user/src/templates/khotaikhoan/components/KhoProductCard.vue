<template>
  <RouterLink
    :to="`/products/${product.slug}`"
    class="group flex flex-col overflow-hidden rounded-[16px] border transition-all duration-200"
    :class="variant === 'flash'
      ? 'border-white/15 bg-white text-[#1f2b45] shadow-lg hover:-translate-y-1'
      : 'kho-card bg-white text-[#1f2b45]'"
  >
    <!-- 1:1 Square Thumbnail + Badge -->
    <div class="relative aspect-square w-full overflow-hidden bg-[#f8fafc]">
      <img
        v-if="imageSrc"
        :src="imageSrc"
        :alt="title"
        loading="lazy"
        class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
      />
      <div
        v-else
        class="flex h-full w-full flex-col items-center justify-center bg-gradient-to-br from-[#eaf3ff] via-[#f5f8ff] to-[#dbeafe] p-4 text-center"
      >
        <Sparkles class="mb-1.5 h-8 w-8 text-[#1c61e7]" />
        <span class="line-clamp-2 text-xs font-bold text-[#1f2b45]">{{ title }}</span>
      </div>

      <!-- Discount / Status Pill -->
      <span
        v-if="soldOut"
        class="absolute left-2.5 top-2.5 rounded-full bg-slate-800/85 px-2.5 py-1 text-[11px] font-bold text-white backdrop-blur-sm"
      >
        Hết hàng
      </span>
      <span
        v-else-if="discountPercent > 0"
        class="rounded-full px-2.5 py-1 text-[11px] font-bold text-white shadow-sm"
        :class="variant === 'flash'
          ? 'absolute bottom-2.5 left-2.5 bg-gradient-to-r from-[#ff4d4f] to-[#9333ea]'
          : 'absolute left-2.5 top-2.5 bg-[#ff5a55]'"
      >
        {{ variant === 'flash' ? `Giảm ${discountPercent}%` : `-${discountPercent}%` }}
      </span>
      <span
        v-else-if="product.fulfillment_type === 'auto'"
        class="absolute left-2.5 top-2.5 rounded-full bg-[#1c61e7] px-2.5 py-1 text-[11px] font-bold text-white shadow-sm"
      >
        Giao tự động
      </span>
    </div>

    <!-- Body -->
    <div class="flex flex-1 flex-col p-3.5">
      <h3 class="line-clamp-2 min-h-[42px] text-[15px] font-semibold leading-[1.4] text-[#1f2b45] group-hover:text-[#1c61e7]">
        {{ title }}
      </h3>

      <!-- Delivery Type Label -->
      <div class="mt-1.5 flex items-center gap-1.5 text-xs font-semibold">
        <span
          v-if="deliveryText.toLowerCase().includes('nâng cấp')"
          class="inline-flex items-center gap-1 text-[#1c61e7]"
        >
          <Zap class="h-3.5 w-3.5" />
          {{ deliveryText }}
        </span>
        <span
          v-else
          class="inline-flex items-center gap-1 text-[#16a34a]"
        >
          <ShieldCheck class="h-3.5 w-3.5" />
          {{ deliveryText }}
        </span>
      </div>

      <!-- Social Proof: 5 Stars + Sold -->
      <div class="mt-1.5 flex items-center gap-1 text-xs text-[#64748b]">
        <div class="flex items-center text-amber-400">
          <Star v-for="s in 5" :key="s" class="h-3 w-3 fill-amber-400" />
        </div>
        <strong class="font-bold text-[#1f2b45]">4,8</strong>
        <span class="truncate">· {{ soldDisplay }} đã bán</span>
      </div>

      <!-- Pricing -->
      <div class="mt-2.5 flex flex-col">
        <div class="flex items-baseline gap-1.5">
          <span class="text-xs font-medium text-[#64748b]">{{ variant === 'flash' ? 'Chỉ từ' : 'Từ' }}</span>
          <span class="text-[17px] font-extrabold tabular-nums text-[#e53935]">
            {{ formatMoney(displayPrice) }}
          </span>
        </div>
        <span
          v-if="hasDiscount"
          class="text-xs font-medium text-[#94a3b8] line-through tabular-nums"
        >
          {{ formatMoney(effectiveOriginalPrice) }}
        </span>
        <span v-else class="h-4"></span>
      </div>

      <!-- Flash Sale Stock Progress Bar -->
      <div v-if="variant === 'flash' && !soldOut" class="mt-2.5">
        <div class="relative h-5 w-full overflow-hidden rounded-full bg-[#f3e8ff]">
          <div
            class="h-full rounded-full bg-gradient-to-r from-[#f43f5e] to-[#9333ea]"
            :style="{ width: `${flashProgress}%` }"
          ></div>
          <span class="absolute inset-0 flex items-center justify-center gap-1 text-[10px] font-bold text-[#3e2a66]">
            ⚡ {{ stockLabel || 'Đang mở bán' }}
          </span>
        </div>
      </div>

      <!-- CTA Button -->
      <div class="mt-3 pt-1">
        <button
          v-if="soldOut"
          type="button"
          disabled
          class="w-full cursor-not-allowed rounded-[12px] bg-slate-100 py-2.5 text-center text-[13px] font-bold text-slate-400"
          @click.prevent
        >
          Hết hàng
        </button>
        <button
          v-else-if="variant === 'flash'"
          type="button"
          class="w-full rounded-full bg-gradient-to-r from-[#7c3aed] to-[#6d28d9] py-2.5 text-center text-[13px] font-bold text-white shadow-sm transition hover:opacity-95"
          @click.prevent.stop="$emit('quickBuy', product)"
        >
          Mua ngay
        </button>
        <button
          v-else
          type="button"
          class="kho-btn-soft w-full py-2.5 text-center text-[13px]"
          @click.prevent.stop="$emit('quickBuy', product)"
        >
          Chọn gói
        </button>
      </div>
    </div>
  </RouterLink>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { ShieldCheck, Sparkles, Star, Zap } from 'lucide-vue-next'
import { getFirstImageUrl } from '../../../utils/image'
import { useLocalized, useProductLabels } from '../../../composables/useProduct'

const props = withDefaults(defineProps<{
  product: any
  variant?: 'default' | 'flash'
}>(), {
  variant: 'default',
})

defineEmits<{ quickBuy: [product: any] }>()

const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const {
  getStockStatusLabel,
  isSoldOut,
  hasPromotionPrice,
  getPromotionPriceAmount,
  getCardExclusivePrice,
} = useProductLabels()

const title = computed(() => getLocalizedText(props.product?.title) || 'Sản phẩm')
const imageSrc = computed(() => getFirstImageUrl(props.product?.images))
const soldOut = computed(() => isSoldOut(props.product))
const stockLabel = computed(() => getStockStatusLabel(props.product))

const tagsList = computed<string[]>(() => Array.isArray(props.product?.tags) ? props.product.tags : [])

const deliveryText = computed(() => {
  const tag = tagsList.value.find((t) => typeof t === 'string' && t.startsWith('delivery:'))
  if (tag) return tag.slice('delivery:'.length)
  return props.product?.fulfillment_type === 'auto' ? 'Giao tự động 24/7' : 'Hỗ trợ nâng cấp'
})

const tagOriginalPrice = computed(() => {
  const tag = tagsList.value.find((t) => typeof t === 'string' && t.startsWith('orig:'))
  if (!tag) return 0
  const n = Number(tag.slice('orig:'.length))
  return Number.isFinite(n) && n > 0 ? n : 0
})

const exclusivePrice = computed(() => getCardExclusivePrice(props.product))
const promo = computed(() => hasPromotionPrice(props.product))

const displayPrice = computed(() => {
  if (exclusivePrice.value !== null) return exclusivePrice.value
  if (promo.value) return getPromotionPriceAmount(props.product)
  return props.product?.price_amount ?? 0
})

const effectiveOriginalPrice = computed(() => {
  const base = Number(props.product?.price_amount ?? 0)
  const curr = Number(displayPrice.value ?? 0)
  if (base > curr) return base
  if (tagOriginalPrice.value > curr) return tagOriginalPrice.value
  return 0
})

const hasDiscount = computed(() => effectiveOriginalPrice.value > Number(displayPrice.value ?? 0))

const discountPercent = computed(() => {
  if (!hasDiscount.value) return 0
  const orig = effectiveOriginalPrice.value
  const curr = Number(displayPrice.value ?? 0)
  return Math.max(1, Math.round(((orig - curr) / orig) * 100))
})

const formatMoney = (val: any) => {
  const cur = String(siteCurrency.value || '').toUpperCase()
  const num = Number(val)
  if (cur === 'VND' && Number.isFinite(num)) {
    return `${Math.round(num).toLocaleString('vi-VN')}₫`
  }
  return formatPrice(val, siteCurrency.value)
}

const soldDisplay = computed(() => {
  const id = Number(props.product?.id || 1)
  const samples = ['11,9k', '8,7k', '5,4k', '3,2k', '6,8k', '4,1k', '9,3k', '2,6k']
  return samples[id % samples.length]
})

const flashProgress = computed(() => {
  const stock = Number(props.product?.stock_count ?? 0)
  if (stock <= 0) return 68
  return Math.min(92, Math.max(28, 100 - Math.min(stock, 70)))
})
</script>
