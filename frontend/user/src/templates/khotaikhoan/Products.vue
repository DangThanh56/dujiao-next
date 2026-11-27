<template>
  <div class="mx-auto max-w-[1222px] px-4 py-8 sm:px-6">
    <!-- Header & Search -->
    <div class="mb-6 flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-extrabold text-[#0f172a]">Kho sản phẩm</h1>
        <p class="mt-1 text-sm text-[#64748b]">Chọn gói tài khoản phù hợp nhu cầu của bạn</p>
      </div>

      <div class="relative w-full sm:w-80">
        <Search class="pointer-events-none absolute left-3.5 top-1/2 h-4 w-4 -translate-y-1/2 text-[#64748b]" />
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Tìm kiếm sản phẩm..."
          class="h-10 w-full rounded-full border border-[#dce6f7] bg-white pl-10 pr-9 text-sm text-[#0f172a] focus:border-[#1c61e7] focus:outline-none"
          @input="handleSearch"
        />
        <button
          v-if="searchQuery"
          type="button"
          class="absolute right-3 top-1/2 -translate-y-1/2 text-[#64748b] hover:text-[#0f172a]"
          @click="clearSearch"
        >
          <X class="h-4 w-4" />
        </button>
      </div>
    </div>

    <!-- Category Pills -->
    <div v-if="categories.length" class="mb-6 flex flex-wrap gap-2">
      <button
        type="button"
        class="rounded-full px-4 py-1.5 text-xs font-bold transition"
        :class="!selectedCategory ? 'bg-[#1c61e7] text-white shadow-sm' : 'bg-[#f5f8ff] text-[#1f2b45] hover:bg-[#eaf3ff]'"
        @click="selectCategory(null)"
      >
        Tất cả
      </button>
      <button
        v-for="cat in categories"
        :key="cat.id"
        type="button"
        class="rounded-full px-4 py-1.5 text-xs font-bold transition"
        :class="selectedCategory === cat.id ? 'bg-[#1c61e7] text-white shadow-sm' : 'bg-[#f5f8ff] text-[#1f2b45] hover:bg-[#eaf3ff]'"
        @click="selectCategory(cat.id)"
      >
        {{ getLocalizedText(cat.name) }}
      </button>
    </div>

    <!-- Product Grid -->
    <div v-if="loading" class="kho-grid-5">
      <div v-for="i in 10" :key="i" class="h-[320px] animate-pulse rounded-[16px] bg-slate-100"></div>
    </div>
    <div v-else-if="products.length" class="kho-grid-5">
      <KhoProductCard
        v-for="product in products"
        :key="product.id"
        :product="product"
        @quick-buy="openQuickBuy"
      />
    </div>
    <div v-else class="rounded-[16px] border border-dashed border-[#cbd5e1] py-16 text-center text-sm text-[#64748b]">
      Không tìm thấy sản phẩm phù hợp.
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="mt-8 flex justify-center gap-2">
      <button
        type="button"
        :disabled="currentPage <= 1"
        class="rounded-full border border-[#e5edf7] bg-white px-4 py-2 text-xs font-bold text-[#1f2b45] disabled:opacity-40"
        @click="changePage(currentPage - 1)"
      >
        Trước
      </button>
      <span class="flex items-center px-3 text-xs font-bold text-[#475569]">
        Trang {{ currentPage }} / {{ totalPages }}
      </span>
      <button
        type="button"
        :disabled="currentPage >= totalPages"
        class="rounded-full border border-[#e5edf7] bg-white px-4 py-2 text-xs font-bold text-[#1f2b45] disabled:opacity-40"
        @click="changePage(currentPage + 1)"
      >
        Sau
      </button>
    </div>

    <ProductQuickBuy
      v-model:visible="quickBuyOpen"
      :product="quickBuyProduct"
    />
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { Search, X } from 'lucide-vue-next'
import { categoryAPI, productAPI } from '../../api'
import { useLocalized } from '../../composables/useProduct'
import { usePageSeo } from '../../composables/usePageSeo'
import KhoProductCard from './components/KhoProductCard.vue'
import ProductQuickBuy from '../../components/ProductQuickBuy.vue'

const route = useRoute()
const { getLocalizedText } = useLocalized()

usePageSeo({ title: () => 'Sản phẩm' })

const loading = ref(true)
const products = ref<any[]>([])
const categories = ref<any[]>([])
const selectedCategory = ref<number | null>(null)
const searchQuery = ref('')
const currentPage = ref(1)
const totalPages = ref(1)

const quickBuyOpen = ref(false)
const quickBuyProduct = ref<any>(null)

const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyOpen.value = true
}

const fetchProducts = async () => {
  loading.value = true
  try {
    const params: Record<string, any> = {
      page: currentPage.value,
      page_size: 20,
    }
    if (selectedCategory.value) params.category_id = selectedCategory.value
    if (searchQuery.value.trim()) params.search = searchQuery.value.trim()
    const res = await productAPI.list(params)
    products.value = res.data?.data || []
    const pag = res.data?.pagination
    totalPages.value = pag?.total_page || 1
  } catch {
    products.value = []
  } finally {
    loading.value = false
  }
}

const selectCategory = (id: number | null) => {
  selectedCategory.value = id
  currentPage.value = 1
  fetchProducts()
}

let searchTimer: ReturnType<typeof setTimeout> | null = null
const handleSearch = () => {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    currentPage.value = 1
    fetchProducts()
  }, 300)
}

const clearSearch = () => {
  searchQuery.value = ''
  currentPage.value = 1
  fetchProducts()
}

const changePage = (p: number) => {
  currentPage.value = p
  fetchProducts()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

const syncFromRoute = () => {
  const q = typeof route.query.q === 'string' ? route.query.q : ''
  searchQuery.value = q
  const slug = typeof route.params.slug === 'string' ? route.params.slug : ''
  if (slug && categories.value.length) {
    const matched = categories.value.find((c) => c.slug === slug)
    selectedCategory.value = matched ? matched.id : null
  } else if (!slug) {
    selectedCategory.value = null
  }
}

watch(() => [route.params.slug, route.query.q], () => {
  syncFromRoute()
  currentPage.value = 1
  fetchProducts()
})

onMounted(async () => {
  try {
    const catRes = await categoryAPI.list()
    categories.value = catRes.data?.data || []
  } catch {
    categories.value = []
  }
  syncFromRoute()
  await fetchProducts()
})
</script>
