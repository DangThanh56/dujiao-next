<template>
  <div class="khotaikhoan-scope flex min-h-screen flex-col bg-white text-[#0f172a]">
    <!-- ==================== STICKY 2-ROW HEADER ==================== -->
    <header class="sticky top-0 z-40 w-full bg-white shadow-[0_2px_12px_rgba(15,23,42,0.05)]">
      <!-- Row 1: Brand + Search + Support / Order Lookup -->
      <div class="border-b border-[#eef2fb] bg-white">
        <div class="mx-auto flex h-[68px] max-w-[1222px] items-center justify-between gap-4 px-4 sm:px-6">
          <!-- Brand Logo -->
          <RouterLink to="/" class="flex shrink-0 items-center gap-2.5">
            <img
              :src="brandLogo || defaultLogo"
              :alt="brandName"
              class="h-12 w-12 rounded-xl object-cover shadow-sm"
            />
            <div class="flex flex-col leading-tight">
              <span class="text-[18px] font-extrabold tracking-tight text-[#0f172a]">{{ brandName }}</span>
              <span class="hidden text-[11px] font-medium text-[#64748b] sm:block">Phần mềm bản quyền giá tốt</span>
            </div>
          </RouterLink>

          <!-- Pill Search Bar -->
          <form class="relative hidden max-w-[460px] flex-1 md:block" @submit.prevent="submitSearch">
            <Search class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#64748b]" />
            <input
              v-model="searchKeyword"
              type="text"
              placeholder="Tìm ChatGPT, CapCut, Canva, Office..."
              class="h-10 w-full rounded-full border border-[#dce6f7] bg-[#f8faff] pl-10 pr-20 text-sm text-[#0f172a] placeholder:text-[#64748b] focus:border-[#1c61e7] focus:bg-white focus:outline-none"
            />
            <button
              type="submit"
              class="absolute right-1.5 top-1/2 -translate-y-1/2 rounded-full bg-[#1c61e7] px-3.5 py-1 text-xs font-bold text-white transition hover:bg-[#1552cc]"
            >
              Tìm
            </button>
          </form>

          <!-- Right Utility Links -->
          <div class="flex shrink-0 items-center gap-3 sm:gap-5">
            <a
              v-if="supportLink"
              :href="supportLink"
              target="_blank"
              rel="noopener noreferrer"
              class="hidden items-center gap-2 text-xs font-semibold text-[#1f2b45] transition hover:text-[#1c61e7] lg:flex"
            >
              <span class="grid h-8 w-8 place-items-center rounded-full bg-[#eaf3ff] text-[#1c61e7]">
                <Headphones class="h-4 w-4" />
              </span>
              <span class="flex flex-col leading-tight">
                <span class="text-[11px] text-[#64748b]">Hỗ trợ nhanh</span>
                <span class="font-bold text-[#0f172a]">Liên hệ ngay</span>
              </span>
            </a>

            <RouterLink
              to="/guest/orders"
              class="hidden items-center gap-2 text-xs font-semibold text-[#1f2b45] transition hover:text-[#1c61e7] sm:flex"
            >
              <span class="grid h-8 w-8 place-items-center rounded-full bg-[#f1f5f9] text-[#475569]">
                <ClipboardList class="h-4 w-4" />
              </span>
              <span class="flex flex-col leading-tight">
                <span class="text-[11px] text-[#64748b]">Kiểm tra</span>
                <span class="font-bold text-[#0f172a]">Tra cứu đơn hàng</span>
              </span>
            </RouterLink>

            <!-- Mobile Menu Toggle -->
            <button
              type="button"
              class="grid h-9 w-9 place-items-center rounded-lg border border-[#e5edf7] text-[#0f172a] md:hidden"
              @click="mobileMenuOpen = !mobileMenuOpen"
            >
              <Menu v-if="!mobileMenuOpen" class="h-5 w-5" />
              <X v-else class="h-5 w-5" />
            </button>
          </div>
        </div>
      </div>

      <!-- Row 2: Category Button + Nav Links + Auth/Cart -->
      <div class="border-b border-[#e6edfb] bg-[#f5f8ff]">
        <div class="mx-auto flex h-[50px] max-w-[1222px] items-center justify-between gap-3 px-4 sm:px-6">
          <!-- Category Dropdown + Main Nav -->
          <div class="flex min-w-0 items-center gap-4 lg:gap-6">
            <!-- Danh mục button -->
            <div ref="catMenuEl" class="relative shrink-0">
              <button
                type="button"
                class="flex items-center gap-2 rounded-full bg-white py-1 pl-1.5 pr-3.5 text-sm font-bold text-[#0f172a] shadow-sm ring-1 ring-[#dce6f7] transition hover:ring-[#1c61e7]"
                @click="catMenuOpen = !catMenuOpen"
              >
                <span class="grid h-7 w-7 place-items-center rounded-full bg-[#1c61e7] text-white">
                  <LayoutGrid class="h-3.5 w-3.5" />
                </span>
                <span>Danh mục</span>
                <ChevronDown class="h-3.5 w-3.5 text-[#64748b]" />
              </button>

              <!-- Category Dropdown Panel -->
              <div
                v-if="catMenuOpen"
                class="absolute left-0 top-full z-50 mt-2 w-64 rounded-2xl border border-[#e5edf7] bg-white p-2 shadow-xl"
              >
                <RouterLink
                  to="/products"
                  class="flex items-center justify-between rounded-xl px-3 py-2 text-sm font-semibold text-[#0f172a] transition hover:bg-[#eaf3ff] hover:text-[#1c61e7]"
                  @click="catMenuOpen = false"
                >
                  <span>Tất cả sản phẩm</span>
                  <ChevronRight class="h-4 w-4 text-[#94a3b8]" />
                </RouterLink>
                <RouterLink
                  v-for="cat in topCategories"
                  :key="cat.id"
                  :to="`/categories/${cat.slug}`"
                  class="flex items-center justify-between rounded-xl px-3 py-2 text-sm font-medium text-[#1f2b45] transition hover:bg-[#eaf3ff] hover:text-[#1c61e7]"
                  @click="catMenuOpen = false"
                >
                  <span class="truncate">{{ getLocalizedText(cat.name) }}</span>
                  <ChevronRight class="h-4 w-4 shrink-0 text-[#94a3b8]" />
                </RouterLink>
              </div>
            </div>

            <!-- Horizontal Nav Links -->
            <nav class="hidden items-center gap-5 overflow-x-auto text-[13.5px] font-semibold text-[#1f2b45] md:flex">
              <RouterLink
                v-for="cat in topCategories.slice(0, 6)"
                :key="cat.id"
                :to="`/categories/${cat.slug}`"
                class="whitespace-nowrap transition hover:text-[#1c61e7]"
              >
                {{ getLocalizedText(cat.name) }}
              </RouterLink>
              <a
                href="/#flash-sale"
                class="whitespace-nowrap font-bold text-[#ff5a55] transition hover:opacity-80"
              >
                ⚡ Flash Sale
              </a>
              <RouterLink
                to="/blog"
                class="whitespace-nowrap transition hover:text-[#1c61e7]"
              >
                Bài viết
              </RouterLink>
              <RouterLink
                to="/notice"
                class="whitespace-nowrap transition hover:text-[#1c61e7]"
              >
                Thông báo
              </RouterLink>
            </nav>
          </div>

          <!-- Right: Auth + Cart + Language -->
          <div class="flex shrink-0 items-center gap-2.5">
            <!-- Language Selector -->
            <div ref="langEl" class="relative hidden sm:block">
              <button
                type="button"
                class="flex items-center gap-1 rounded-full border border-[#dce6f7] bg-white px-2.5 py-1.5 text-xs font-bold text-[#1f2b45] transition hover:border-[#1c61e7]"
                @click="langOpen = !langOpen"
              >
                <Globe class="h-3.5 w-3.5 text-[#1c61e7]" />
                <span>{{ currentLangShort }}</span>
              </button>
              <div
                v-if="langOpen"
                class="absolute right-0 top-full z-50 mt-1.5 w-36 rounded-xl border border-[#e5edf7] bg-white p-1 shadow-lg"
              >
                <button
                  v-for="lang in languages"
                  :key="lang.code"
                  type="button"
                  class="flex w-full items-center justify-between rounded-lg px-3 py-1.5 text-left text-xs font-semibold transition hover:bg-[#eaf3ff]"
                  :class="appStore.locale === lang.code ? 'bg-[#eaf3ff] text-[#1c61e7]' : 'text-[#1f2b45]'"
                  @click="changeLanguage(lang.code)"
                >
                  <span>{{ lang.name }}</span>
                </button>
              </div>
            </div>

            <!-- Login / Personal Center -->
            <RouterLink
              v-if="userAuthStore.isAuthenticated"
              to="/me"
              class="flex items-center gap-1.5 rounded-full border border-[#dce6f7] bg-white px-3 py-1.5 text-xs font-bold text-[#0f172a] transition hover:border-[#1c61e7] hover:text-[#1c61e7]"
            >
              <User class="h-3.5 w-3.5 text-[#1c61e7]" />
              <span class="max-w-[90px] truncate">{{ userDisplayName }}</span>
            </RouterLink>
            <RouterLink
              v-else
              to="/auth/login"
              class="flex items-center gap-1.5 rounded-full border border-[#dce6f7] bg-white px-3.5 py-1.5 text-xs font-bold text-[#0f172a] transition hover:border-[#1c61e7] hover:text-[#1c61e7]"
            >
              <User class="h-3.5 w-3.5 text-[#1c61e7]" />
              <span>Đăng nhập</span>
            </RouterLink>

            <!-- Cart Pill Button -->
            <RouterLink
              to="/cart"
              class="flex items-center gap-1.5 rounded-full bg-[#1c61e7] px-3.5 py-1.5 text-xs font-bold text-white shadow-sm transition hover:bg-[#1552cc]"
            >
              <ShoppingCart class="h-3.5 w-3.5" />
              <span>Giỏ hàng</span>
              <span
                v-if="cartCount > 0"
                class="ml-0.5 grid h-4 min-w-[16px] place-items-center rounded-full bg-[#ff5a55] px-1 text-[10px] font-extrabold text-white"
              >
                {{ cartCount }}
              </span>
            </RouterLink>
          </div>
        </div>
      </div>

      <!-- Mobile Search & Drawer -->
      <div v-if="mobileMenuOpen" class="border-b border-[#e5edf7] bg-white px-4 py-3 md:hidden">
        <form class="relative mb-3" @submit.prevent="submitSearch">
          <Search class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#64748b]" />
          <input
            v-model="searchKeyword"
            type="text"
            placeholder="Tìm kiếm sản phẩm..."
            class="h-10 w-full rounded-full border border-[#dce6f7] bg-[#f8faff] pl-10 pr-16 text-sm text-[#0f172a] focus:border-[#1c61e7] focus:outline-none"
          />
          <button type="submit" class="absolute right-1.5 top-1/2 -translate-y-1/2 rounded-full bg-[#1c61e7] px-3 py-1 text-xs font-bold text-white">
            Tìm
          </button>
        </form>
        <div class="flex flex-col gap-1">
          <RouterLink to="/" class="rounded-lg px-3 py-2 text-sm font-semibold hover:bg-[#f5f8ff]" @click="mobileMenuOpen = false">Trang chủ</RouterLink>
          <RouterLink to="/products" class="rounded-lg px-3 py-2 text-sm font-semibold hover:bg-[#f5f8ff]" @click="mobileMenuOpen = false">Tất cả sản phẩm</RouterLink>
          <RouterLink to="/guest/orders" class="rounded-lg px-3 py-2 text-sm font-semibold hover:bg-[#f5f8ff]" @click="mobileMenuOpen = false">Tra cứu đơn hàng</RouterLink>
          <RouterLink to="/blog" class="rounded-lg px-3 py-2 text-sm font-semibold hover:bg-[#f5f8ff]" @click="mobileMenuOpen = false">Bài viết</RouterLink>
          <RouterLink to="/notice" class="rounded-lg px-3 py-2 text-sm font-semibold hover:bg-[#f5f8ff]" @click="mobileMenuOpen = false">Thông báo</RouterLink>
        </div>
      </div>
    </header>

    <!-- ==================== MAIN CONTENT ==================== -->
    <main class="flex-1">
      <slot />
    </main>

    <!-- ==================== 4-COLUMN FOOTER ==================== -->
    <footer class="mt-16 border-t border-[#e5edf7] bg-[#f8faff] text-[#475569]">
      <div class="mx-auto max-w-[1222px] px-4 py-12 sm:px-6">
        <div class="grid gap-8 sm:grid-cols-2 lg:grid-cols-4">
          <!-- Col 1: Brand -->
          <div>
            <div class="flex items-center gap-2.5">
              <img
                :src="brandLogo || defaultLogo"
                :alt="brandName"
                class="h-12 w-12 rounded-xl object-cover shadow-sm"
              />
              <span class="text-lg font-extrabold text-[#0f172a]">{{ brandName }}</span>
            </div>
            <p class="mt-3 text-sm leading-relaxed text-[#64748b]">
              Cửa hàng tài khoản số &amp; phần mềm bản quyền uy tín. Giao hàng tự động 24/7 ngay sau khi thanh toán.
            </p>
            <p class="mt-3 text-xs font-medium text-[#64748b]">
              Giờ hỗ trợ: 08:00 – 23:00 hàng ngày
            </p>
          </div>

          <!-- Col 2: Giới thiệu -->
          <div>
            <h4 class="text-sm font-bold uppercase tracking-wider text-[#0f172a]">Thông tin</h4>
            <ul class="mt-3 space-y-2 text-sm">
              <li><RouterLink to="/about" class="hover:text-[#1c61e7]">Giới thiệu</RouterLink></li>
              <li><RouterLink to="/blog" class="hover:text-[#1c61e7]">Tin tức &amp; Hướng dẫn</RouterLink></li>
              <li><RouterLink to="/notice" class="hover:text-[#1c61e7]">Thông báo</RouterLink></li>
              <li><RouterLink to="/terms" class="hover:text-[#1c61e7]">Điều khoản dịch vụ</RouterLink></li>
              <li><RouterLink to="/privacy" class="hover:text-[#1c61e7]">Chính sách bảo mật</RouterLink></li>
            </ul>
          </div>

          <!-- Col 3: Hỗ trợ -->
          <div>
            <h4 class="text-sm font-bold uppercase tracking-wider text-[#0f172a]">Hỗ trợ khách hàng</h4>
            <ul class="mt-3 space-y-2 text-sm">
              <li><RouterLink to="/guest/orders" class="hover:text-[#1c61e7]">Tra cứu đơn hàng</RouterLink></li>
              <li v-if="contact?.email"><a :href="`mailto:${contact.email}`" class="hover:text-[#1c61e7]">Email: {{ contact.email }}</a></li>
              <li v-if="contact?.telegram"><a :href="contact.telegram" target="_blank" rel="noopener noreferrer" class="hover:text-[#1c61e7]">Telegram Hỗ trợ</a></li>
              <li v-if="contact?.support_url"><a :href="contact.support_url" target="_blank" rel="noopener noreferrer" class="hover:text-[#1c61e7]">Kênh CSKH</a></li>
              <li v-for="entry in footerLinks" :key="entry.url">
                <a :href="entry.url" target="_blank" rel="noopener noreferrer" class="hover:text-[#1c61e7]">{{ entry.name }}</a>
              </li>
            </ul>
          </div>

          <!-- Col 4: Danh mục chính -->
          <div>
            <h4 class="text-sm font-bold uppercase tracking-wider text-[#0f172a]">Danh mục nổi bật</h4>
            <ul class="mt-3 space-y-2 text-sm">
              <li v-for="cat in topCategories.slice(0, 5)" :key="cat.id">
                <RouterLink :to="`/categories/${cat.slug}`" class="hover:text-[#1c61e7]">
                  {{ getLocalizedText(cat.name) }}
                </RouterLink>
              </li>
              <li v-if="!topCategories.length">
                <RouterLink to="/products" class="hover:text-[#1c61e7]">Xem tất cả sản phẩm</RouterLink>
              </li>
            </ul>
          </div>
        </div>

        <div class="mt-10 flex flex-col items-center justify-between gap-3 border-t border-[#e5edf7] pt-6 text-xs text-[#64748b] sm:flex-row">
          <span>© {{ year }} {{ brandName }}. Mọi quyền được bảo lưu.</span>
          <span>Thanh toán an toàn · Giao tài khoản tự động 24/7</span>
        </div>
      </div>
    </footer>

    <!-- Floating AI Assistant Pill (Bottom-Left) -->
    <RouterLink
      to="/categories/cong-cu-ai"
      class="fixed bottom-5 left-5 z-40 hidden items-center gap-2.5 rounded-full border border-[#dce6f7] bg-white px-4 py-2.5 shadow-lg transition hover:-translate-y-0.5 hover:border-[#1c61e7] sm:flex"
    >
      <span class="grid h-8 w-8 place-items-center rounded-full bg-gradient-to-br from-[#1c61e7] to-[#4f46e5] text-xs font-extrabold text-white">
        AI
      </span>
      <span class="flex flex-col leading-tight">
        <span class="text-xs font-extrabold text-[#0f172a]">Trợ lý AI</span>
        <span class="text-[11px] text-[#64748b]">Hỏi giá, chọn gói trong vài giây</span>
      </span>
    </RouterLink>

    <!-- Floating Support Button -->
    <a
      v-if="supportLink"
      :href="supportLink"
      target="_blank"
      rel="noopener noreferrer"
      aria-label="Hỗ trợ trực tuyến"
      class="fixed bottom-5 right-5 z-40 flex h-12 w-12 items-center justify-center rounded-full bg-[#1c61e7] text-white shadow-lg transition hover:scale-105 hover:bg-[#1552cc]"
    >
      <MessageCircle class="h-6 w-6" />
    </a>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  ChevronDown,
  ChevronRight,
  ClipboardList,
  Globe,
  Headphones,
  LayoutGrid,
  Menu,
  MessageCircle,
  Search,
  ShoppingCart,
  User,
  X,
} from 'lucide-vue-next'
import { categoryAPI } from '../../../api'
import { useAppStore } from '../../../stores/app'
import { useCartStore } from '../../../stores/cart'
import { useUserAuthStore } from '../../../stores/userAuth'
import { useLocalized } from '../../../composables/useProduct'
import { useFooterConfig } from '../../../composables/useFooterConfig'
import { getImageUrl } from '../../../utils/image'
import defaultLogo from '../assets/logo.jpg'
import '../styles/khotaikhoan.css'

const router = useRouter()
const appStore = useAppStore()
const cartStore = useCartStore()
const userAuthStore = useUserAuthStore()
const { getLocalizedText } = useLocalized()
const { footerLinks } = useFooterConfig()

const searchKeyword = ref('')
const catMenuOpen = ref(false)
const langOpen = ref(false)
const mobileMenuOpen = ref(false)
const catMenuEl = ref<HTMLElement | null>(null)
const langEl = ref<HTMLElement | null>(null)
const topCategories = ref<any[]>([])

const year = new Date().getFullYear()

const brandName = computed(() => {
  const s = String(appStore.config?.brand?.site_name || '').trim()
  return s || 'Tạp Hóa AI'
})

const brandLogo = computed(() => {
  const logo = appStore.config?.brand?.logo
  return logo ? getImageUrl(logo) : ''
})

const contact = computed(() => appStore.config?.contact as { telegram?: string; email?: string; support_url?: string } | undefined)
const supportLink = computed(() => contact.value?.telegram || contact.value?.support_url || (contact.value?.email ? `mailto:${contact.value.email}` : '/about'))

const cartCount = computed(() => cartStore.totalItems)
const userDisplayName = computed(() => userAuthStore.user?.nickname || userAuthStore.user?.email || 'Tài khoản')

const languages = [
  { code: 'vi-VN', name: 'Tiếng Việt' },
  { code: 'en-US', name: 'English' },
  { code: 'zh-CN', name: '简体中文' },
  { code: 'zh-TW', name: '繁體中文' },
]

const currentLangShort = computed(() => {
  if (appStore.locale === 'vi-VN') return 'VI'
  if (appStore.locale === 'en-US') return 'EN'
  return appStore.locale === 'zh-TW' ? '繁' : '简'
})

const changeLanguage = (code: string) => {
  appStore.setLocale(code)
  langOpen.value = false
}

const submitSearch = () => {
  const q = searchKeyword.value.trim()
  mobileMenuOpen.value = false
  router.push(q ? { path: '/products', query: { q } } : '/products')
}

const onDocClick = (e: MouseEvent) => {
  const target = e.target as Node
  if (catMenuOpen.value && catMenuEl.value && !catMenuEl.value.contains(target)) catMenuOpen.value = false
  if (langOpen.value && langEl.value && !langEl.value.contains(target)) langOpen.value = false
}

onMounted(async () => {
  document.addEventListener('click', onDocClick)
  try {
    const res = await categoryAPI.list()
    const list = res.data?.data || []
    topCategories.value = list.filter((c: any) => !c.parent_id).sort((a: any, b: any) => (a.sort_order ?? 0) - (b.sort_order ?? 0))
  } catch {
    topCategories.value = []
  }
})

onUnmounted(() => {
  document.removeEventListener('click', onDocClick)
})
</script>
