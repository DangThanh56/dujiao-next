<template>
  <div class="pb-8">
    <!-- ==================== 1. HERO BENTO GRID ==================== -->
    <section class="mx-auto max-w-[1222px] px-4 pt-5 sm:px-6">
      <div class="grid gap-4 lg:grid-cols-[1.38fr_1fr]">
        <!-- Left (~58%): Main Banner Carousel -->
        <div
          class="relative min-h-[240px] overflow-hidden rounded-[16px] bg-gradient-to-br from-[#0f172a] via-[#1e3a8a] to-[#1c61e7] shadow-md sm:min-h-[320px]"
          @touchstart="onBannerTouchStart"
          @touchend="onBannerTouchEnd"
        >
          <template v-if="banners.length > 0 && heroImage">
            <img
              :src="heroImage"
              :alt="heroTitle"
              class="h-full w-full cursor-pointer object-cover"
              @click="goToHeroLink"
            />
            <div class="pointer-events-none absolute inset-0 bg-gradient-to-t from-black/60 via-black/15 to-transparent"></div>
            <div class="absolute bottom-5 left-5 right-5 flex flex-col items-start gap-2 text-white">
              <span v-if="heroBadge" class="rounded-full bg-white/20 px-3 py-1 text-xs font-bold backdrop-blur-sm">
                {{ heroBadge }}
              </span>
              <h2 class="text-xl font-extrabold leading-snug sm:text-2xl">{{ heroTitle }}</h2>
              <p v-if="heroSubtitle" class="line-clamp-2 text-xs text-white/85 sm:text-sm">{{ heroSubtitle }}</p>
              <button
                type="button"
                class="mt-1 rounded-full bg-white px-4 py-1.5 text-xs font-bold text-[#1c61e7] shadow transition hover:bg-[#eaf3ff]"
                @click="goToHeroLink"
              >
                {{ heroPrimaryButtonText }} →
              </button>
            </div>
          </template>

          <!-- Clean Fallback Hero Slide when no banners configured yet -->
          <template v-else>
            <div class="flex h-full min-h-[240px] flex-col justify-between p-6 text-white sm:min-h-[320px] sm:p-8">
              <div>
                <span class="inline-flex items-center gap-1.5 rounded-full bg-white/15 px-3 py-1 text-xs font-bold backdrop-blur-sm">
                  <Sparkles class="h-3.5 w-3.5 text-amber-300" />
                  Giao hàng tự động 24/7
                </span>
                <h2 class="mt-4 max-w-md text-2xl font-extrabold leading-tight sm:text-3xl">
                  Tài khoản Premium &amp; Công cụ AI bản quyền giá tốt
                </h2>
                <p class="mt-2.5 max-w-md text-sm text-blue-100">
                  Nhận tài khoản ngay lập tức sau khi thanh toán. Bảo hành uy tín suốt thời gian sử dụng.
                </p>
              </div>
              <div class="mt-6 flex flex-wrap gap-3">
                <RouterLink
                  to="/products"
                  class="inline-flex items-center gap-1.5 rounded-full bg-white px-5 py-2.5 text-sm font-bold text-[#1c61e7] shadow transition hover:bg-[#eaf3ff]"
                >
                  Khám phá ngay
                  <ArrowRight class="h-4 w-4" />
                </RouterLink>
                <RouterLink
                  to="/guest/orders"
                  class="inline-flex items-center gap-1.5 rounded-full border border-white/30 bg-white/10 px-4 py-2.5 text-sm font-bold text-white backdrop-blur-sm transition hover:bg-white/20"
                >
                  Tra cứu đơn hàng
                </RouterLink>
              </div>
            </div>
          </template>

          <!-- Carousel Controls -->
          <template v-if="bannerCount > 1">
            <button
              type="button"
              aria-label="Banner trước"
              class="absolute left-3 top-1/2 grid h-8 w-8 -translate-y-1/2 place-items-center rounded-full bg-black/35 text-white backdrop-blur-sm transition hover:bg-black/55"
              @click.stop="handlePrevHeroBanner"
            >
              <ChevronLeft class="h-4 w-4" />
            </button>
            <button
              type="button"
              aria-label="Banner tiếp"
              class="absolute right-3 top-1/2 grid h-8 w-8 -translate-y-1/2 place-items-center rounded-full bg-black/35 text-white backdrop-blur-sm transition hover:bg-black/55"
              @click.stop="handleNextHeroBanner"
            >
              <ChevronRight class="h-4 w-4" />
            </button>
            <div class="absolute bottom-3 right-4 flex gap-1.5">
              <button
                v-for="(_, idx) in banners"
                :key="idx"
                type="button"
                class="h-2 rounded-full transition-all"
                :class="idx === currentBannerIndex ? 'w-6 bg-white' : 'w-2 bg-white/50'"
                @click.stop="selectHeroBanner(idx)"
              ></button>
            </div>
          </template>
        </div>

        <!-- Right (~42%): 1 Wide Top Promo + 2 Bottom Half Cards -->
        <div class="flex flex-col gap-4">
          <!-- Top Promo Card -->
          <RouterLink
            :to="featuredHeroProduct ? `/products/${featuredHeroProduct.slug}` : '/products'"
            class="group relative flex flex-1 flex-col justify-between overflow-hidden rounded-[16px] bg-gradient-to-r from-[#3e2a66] via-[#5b21b6] to-[#7c3aed] p-5 text-white shadow-md transition hover:-translate-y-0.5"
          >
            <div class="flex items-center justify-between gap-2">
              <span class="rounded-full bg-[#ff5a55] px-2.5 py-0.5 text-[11px] font-extrabold uppercase tracking-wide">
                ⚡ MEGA SALE
              </span>
              <span class="text-xs font-semibold text-purple-200">Giao tự động</span>
            </div>
            <div class="mt-3">
              <h3 class="line-clamp-1 text-lg font-extrabold">
                {{ featuredHeroProduct ? getLocalizedText(featuredHeroProduct.title) : 'Tài khoản AI & Thiết kế Pro' }}
              </h3>
              <p class="mt-1 text-sm font-bold text-amber-300">
                <template v-if="featuredHeroProduct">
                  CHỈ TỪ {{ formatPrice(getProductPrice(featuredHeroProduct), siteCurrency) }}
                </template>
                <template v-else>
                  TIẾT KIỆM ĐẾN 70% GIÁ GỐC
                </template>
              </p>
            </div>
            <span class="mt-3 inline-flex w-fit items-center gap-1 rounded-full bg-white px-3.5 py-1 text-xs font-bold text-[#3e2a66] transition group-hover:bg-amber-300">
              Mua ngay →
            </span>
          </RouterLink>

          <!-- Bottom 2 Half Cards -->
          <div class="grid grid-cols-2 gap-4">
            <RouterLink
              v-for="(item, idx) in secondaryHeroProducts"
              :key="item ? item.id : `fallback-${idx}`"
              :to="item ? `/products/${item.slug}` : '/products'"
              class="flex flex-col justify-between rounded-[16px] p-4 text-white shadow-sm transition hover:-translate-y-0.5"
              :class="idx === 0 ? 'bg-gradient-to-br from-[#0284c7] to-[#1c61e7]' : 'bg-gradient-to-br from-[#4f46e5] to-[#06b6d4]'"
            >
              <span class="text-[11px] font-bold uppercase tracking-wider text-white/80">
                {{ idx === 0 ? 'Bán chạy' : 'Ưu đãi hot' }}
              </span>
              <div class="mt-2">
                <div class="line-clamp-2 text-sm font-extrabold leading-snug">
                  {{ item ? getLocalizedText(item.title) : (idx === 0 ? 'Công cụ AI Pro' : 'Phần mềm bản quyền') }}
                </div>
                <div class="mt-1 text-xs font-bold text-amber-200">
                  {{ item ? `Từ ${formatPrice(getProductPrice(item), siteCurrency)}` : 'Xem ngay →' }}
                </div>
              </div>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== 2. INTRO & QUICK CATEGORY STRIP ==================== -->
    <section class="mx-auto mt-5 max-w-[1222px] px-4 sm:px-6">
      <div class="rounded-[16px] border border-[#e5edf7] bg-white p-5 shadow-[0_10px_28px_rgba(15,23,42,0.05)] sm:p-6">
        <div class="grid items-center gap-5 lg:grid-cols-[1.3fr_1fr]">
          <div>
            <h1 class="text-xl font-extrabold leading-snug text-[#0f172a] sm:text-2xl">
              {{ brandName }}: hỗ trợ nâng cấp tài khoản premium <span class="text-[#1c61e7]">giá tốt</span>
            </h1>
            <p class="mt-2 text-sm text-[#475569]">
              Công cụ AI, thiết kế, học tập và phần mềm bản quyền cho công việc. Thanh toán nhanh, giao tài khoản tự động ngay lập tức.
            </p>
          </div>

          <div class="grid grid-cols-2 gap-2.5">
            <RouterLink
              v-for="cat in quickCategories"
              :key="cat.id"
              :to="`/categories/${cat.slug}`"
              class="flex items-center gap-2.5 rounded-xl bg-[#eaf3ff] px-3.5 py-2.5 text-xs font-bold text-[#1c61e7] transition hover:bg-[#1c61e7] hover:text-white sm:text-sm"
            >
              <Sparkles class="h-4 w-4 shrink-0" />
              <span class="truncate">{{ getLocalizedText(cat.name) }}</span>
            </RouterLink>
            <RouterLink
              v-if="!quickCategories.length"
              to="/products"
              class="col-span-2 flex items-center justify-center gap-2 rounded-xl bg-[#eaf3ff] px-4 py-3 text-sm font-bold text-[#1c61e7] transition hover:bg-[#1c61e7] hover:text-white"
            >
              <LayoutGrid class="h-4 w-4" />
              <span>Xem tất cả danh mục sản phẩm</span>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== 3. FLASH SALE SECTION ==================== -->
    <section v-if="flashSaleProducts.length" class="mx-auto mt-8 max-w-[1222px] px-4 sm:px-6">
      <div class="overflow-hidden rounded-[20px] bg-gradient-to-br from-[#3e2a66] via-[#4c1d95] to-[#2e1065] p-5 text-white shadow-xl sm:p-7">
        <div class="flex flex-wrap items-center justify-between gap-4">
          <div class="flex flex-wrap items-center gap-3">
            <span class="inline-flex items-center gap-1.5 rounded-full bg-gradient-to-r from-[#ff5a55] to-[#f97316] px-3.5 py-1 text-xs font-extrabold uppercase tracking-wider shadow">
              ⚡ FLASH SALE
            </span>
            <h2 class="text-xl font-extrabold sm:text-2xl">Giá sốc giới hạn hôm nay</h2>
          </div>

          <!-- Live Countdown -->
          <div class="flex items-center gap-2 text-xs font-bold">
            <span class="text-purple-200">Kết thúc sau:</span>
            <span class="rounded-lg bg-white/15 px-2.5 py-1 font-mono text-sm">{{ countdown.hours }}</span>
            <span>:</span>
            <span class="rounded-lg bg-white/15 px-2.5 py-1 font-mono text-sm">{{ countdown.minutes }}</span>
            <span>:</span>
            <span class="rounded-lg bg-white/15 px-2.5 py-1 font-mono text-sm">{{ countdown.seconds }}</span>
          </div>
        </div>

        <div class="mt-5 kho-grid-5">
          <KhoProductCard
            v-for="product in flashSaleProducts"
            :key="product.id"
            :product="product"
            variant="flash"
            @quick-buy="openQuickBuy"
          />
        </div>
      </div>
    </section>

    <!-- ==================== 4. SẢN PHẨM NỔI BẬT (5-COL GRID) ==================== -->
    <section class="mx-auto mt-10 max-w-[1222px] px-4 sm:px-6">
      <div class="mb-5 flex items-center justify-between gap-4">
        <div class="flex flex-1 items-center gap-3">
          <h2 class="shrink-0 text-xl font-extrabold text-[#1c61e7] sm:text-2xl">Sản phẩm nổi bật</h2>
          <div class="h-[2px] flex-1 bg-gradient-to-r from-[#1c61e7]/30 to-transparent"></div>
        </div>
        <RouterLink
          to="/products"
          class="shrink-0 text-sm font-bold text-[#1c61e7] transition hover:underline"
        >
          Xem tất cả →
        </RouterLink>
      </div>

      <div v-if="loading" class="kho-grid-5">
        <div v-for="i in 5" :key="i" class="h-[320px] animate-pulse rounded-[16px] bg-slate-100"></div>
      </div>
      <div v-else-if="featuredProducts.length" class="kho-grid-5">
        <KhoProductCard
          v-for="product in featuredProducts"
          :key="product.id"
          :product="product"
          @quick-buy="openQuickBuy"
        />
      </div>
      <div v-else class="rounded-[16px] border border-dashed border-[#cbd5e1] py-12 text-center text-sm text-[#64748b]">
        Chưa có sản phẩm nào. Hãy vào trang quản trị (/admin) để thêm sản phẩm đầu tiên!
      </div>
    </section>

    <!-- ==================== 5. GÓI ĐƯỢC CHỌN NHIỀU NHẤT (CYAN-BLUE GRADIENT) ==================== -->
    <section v-if="popularProducts.length" class="mt-12 bg-gradient-to-r from-[#0ea5e9] via-[#1c61e7] to-[#4f46e5] py-10">
      <div class="mx-auto max-w-[1222px] px-4 sm:px-6">
        <div class="mb-6 flex flex-wrap items-end justify-between gap-3 text-white">
          <div>
            <span class="rounded-full bg-white/20 px-3 py-1 text-xs font-bold backdrop-blur-sm">
              🔥 Được yêu thích nhất
            </span>
            <h2 class="mt-2 text-2xl font-extrabold">Gói được chọn nhiều nhất</h2>
          </div>
          <RouterLink
            to="/products"
            class="rounded-full bg-white px-4 py-2 text-xs font-bold text-[#1c61e7] shadow transition hover:bg-[#eaf3ff]"
          >
            Xem kho sản phẩm →
          </RouterLink>
        </div>

        <div class="kho-grid-5">
          <KhoProductCard
            v-for="product in popularProducts"
            :key="product.id"
            :product="product"
            @quick-buy="openQuickBuy"
          />
        </div>
      </div>
    </section>

    <!-- ==================== 6. KHÁM PHÁ THEO DANH MỤC (TABS) ==================== -->
    <section v-if="categories.length && allProducts.length" class="mx-auto mt-12 max-w-[1222px] px-4 sm:px-6">
      <div class="mb-5 flex flex-wrap items-center justify-between gap-4 border-b border-[#e5edf7] pb-3">
        <h2 class="text-xl font-extrabold text-[#0f172a] sm:text-2xl">Khám phá theo danh mục</h2>
        <div class="flex flex-wrap items-center gap-4">
          <button
            type="button"
            class="border-b-2 pb-1.5 text-sm font-bold transition"
            :class="selectedTabCategory === 0 ? 'border-[#1c61e7] text-[#1c61e7]' : 'border-transparent text-[#64748b] hover:text-[#0f172a]'"
            @click="selectedTabCategory = 0"
          >
            Tất cả
          </button>
          <button
            v-for="cat in categories.slice(0, 6)"
            :key="cat.id"
            type="button"
            class="border-b-2 pb-1.5 text-sm font-bold transition"
            :class="selectedTabCategory === cat.id ? 'border-[#1c61e7] text-[#1c61e7]' : 'border-transparent text-[#64748b] hover:text-[#0f172a]'"
            @click="selectedTabCategory = cat.id"
          >
            {{ getLocalizedText(cat.name) }}
          </button>
        </div>
      </div>

      <div class="kho-grid-5">
        <KhoProductCard
          v-for="product in tabFilteredProducts"
          :key="product.id"
          :product="product"
          @quick-buy="openQuickBuy"
        />
      </div>
    </section>

    <!-- ==================== 7. VÌ SAO CHỌN & QUY TRÌNH MUA ==================== -->
    <section class="mx-auto mt-14 max-w-[1222px] px-4 sm:px-6">
      <div class="rounded-[20px] border border-[#e5edf7] bg-[#f8faff] p-6 sm:p-8">
        <div class="text-center">
          <span class="rounded-full bg-[#eaf3ff] px-3 py-1 text-xs font-bold text-[#1c61e7]">
            Cam kết chất lượng
          </span>
          <h2 class="mt-2 text-2xl font-extrabold text-[#0f172a]">Vì sao chọn {{ brandName }}?</h2>
          <p class="mt-1 text-sm text-[#64748b]">Mua nhanh – nhận tài khoản tự động trong tích tắc</p>
        </div>

        <div class="mt-7 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
              <Zap class="h-5 w-5" />
            </div>
            <h3 class="mt-3 text-base font-bold text-[#0f172a]">Giao tự động 24/7</h3>
            <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
              Hệ thống tự động trả tài khoản/key ngay trên web và qua email sau khi thanh toán.
            </p>
          </div>
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
              <ShieldCheck class="h-5 w-5" />
            </div>
            <h3 class="mt-3 text-base font-bold text-[#0f172a]">Bảo hành uy tín</h3>
            <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
              Tài khoản chính chủ, ổn định và được hỗ trợ xử lý nhanh chóng suốt thời gian sử dụng.
            </p>
          </div>
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
              <CreditCard class="h-5 w-5" />
            </div>
            <h3 class="mt-3 text-base font-bold text-[#0f172a]">Giá tiết kiệm tới 70%</h3>
            <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
              Chi phí hợp lý cho học sinh, sinh viên, designer, lập trình viên và doanh nghiệp.
            </p>
          </div>
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
              <Headphones class="h-5 w-5" />
            </div>
            <h3 class="mt-3 text-base font-bold text-[#0f172a]">Hỗ trợ 1-1 tận tâm</h3>
            <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
              Đội ngũ kỹ thuật luôn sẵn sàng hỗ trợ cài đặt, kích hoạt và giải đáp thắc mắc.
            </p>
          </div>
        </div>
      </div>
    </section>

    <!-- Modals -->
    <ProductQuickBuy
      v-model:visible="quickBuyOpen"
      :product="quickBuyProduct"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import {
  ArrowRight,
  ChevronLeft,
  ChevronRight,
  CreditCard,
  Headphones,
  LayoutGrid,
  ShieldCheck,
  Sparkles,
  Zap,
} from 'lucide-vue-next'
import { categoryAPI, productAPI } from '../../api'
import { useAppStore } from '../../stores/app'
import { useBannerCarousel } from '../../composables/useBannerCarousel'
import { useLocalized, useProductLabels } from '../../composables/useProduct'
import { usePageSeo } from '../../composables/usePageSeo'
import KhoProductCard from './components/KhoProductCard.vue'
import ProductQuickBuy from '../../components/ProductQuickBuy.vue'

const appStore = useAppStore()
const { getLocalizedText, siteCurrency, formatPrice } = useLocalized()
const { hasPromotionPrice, getPromotionPriceAmount, getCardExclusivePrice } = useProductLabels()
const {
  banners,
  currentBannerIndex,
  bannerCount,
  heroImage,
  heroBadge,
  heroTitle,
  heroSubtitle,
  heroPrimaryButtonText,
  onBannerTouchStart,
  onBannerTouchEnd,
  handleNextHeroBanner,
  handlePrevHeroBanner,
  selectHeroBanner,
  goToHeroLink,
  loadBanners,
  stopHeroAutoPlay,
} = useBannerCarousel()


usePageSeo({
  title: () => appStore.config?.brand?.site_name || 'Kho Tài Khoản',
})

const loading = ref(true)
const allProducts = ref<any[]>([])
const categories = ref<any[]>([])
const selectedTabCategory = ref<number>(0)

const quickBuyOpen = ref(false)
const quickBuyProduct = ref<any>(null)

const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || 'Kho Tài Khoản')

const getProductPrice = (p: any) => {
  const ex = getCardExclusivePrice(p)
  if (ex !== null) return ex
  if (hasPromotionPrice(p)) return getPromotionPriceAmount(p)
  return p?.price_amount ?? 0
}

const quickCategories = computed(() => categories.value.slice(0, 4))
const featuredHeroProduct = computed(() => allProducts.value[0] || null)
const secondaryHeroProducts = computed(() => [allProducts.value[1] || null, allProducts.value[2] || null])

const flashSaleProducts = computed(() => {
  const promos = allProducts.value.filter((p) => hasPromotionPrice(p))
  if (promos.length >= 2) return promos.slice(0, 5)
  return allProducts.value.slice(0, 5)
})

const featuredProducts = computed(() => allProducts.value.slice(0, 10))
const popularProducts = computed(() => allProducts.value.slice(0, 5))

const tabFilteredProducts = computed(() => {
  if (!selectedTabCategory.value) return allProducts.value.slice(0, 10)
  return allProducts.value.filter((p) => p.category_id === selectedTabCategory.value).slice(0, 10)
})

const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyOpen.value = true
}

// Live daily countdown
const countdown = ref({ hours: '02', minutes: '45', seconds: '00' })
let countdownTimer: ReturnType<typeof setInterval> | null = null

const updateCountdown = () => {
  const now = new Date()
  const end = new Date(now)
  end.setHours(23, 59, 59, 999)
  const diff = Math.max(0, Math.floor((end.getTime() - now.getTime()) / 1000))
  const h = String(Math.floor(diff / 3600)).padStart(2, '0')
  const m = String(Math.floor((diff % 3600) / 60)).padStart(2, '0')
  const s = String(diff % 60).padStart(2, '0')
  countdown.value = { hours: h, minutes: m, seconds: s }
}

onMounted(async () => {
  updateCountdown()
  countdownTimer = setInterval(updateCountdown, 1000)

  await Promise.allSettled([
    loadBanners(),
    (async () => {
      try {
        const [catRes, prodRes] = await Promise.all([
          categoryAPI.list(),
          productAPI.list({ page: 1, page_size: 40 }),
        ])
        categories.value = (catRes.data?.data || []).filter((c: any) => !c.parent_id)
        allProducts.value = prodRes.data?.data || []
      } catch {
        categories.value = []
        allProducts.value = []
      } finally {
        loading.value = false
      }
    })(),
  ])
})

onUnmounted(() => {
  stopHeroAutoPlay()
  if (countdownTimer) clearInterval(countdownTimer)
})
</script>
