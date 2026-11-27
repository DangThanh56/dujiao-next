<template>
  <div class="pb-10">
    <!-- ==================== 1. HERO BENTO GRID ==================== -->
    <section class="mx-auto max-w-[1222px] px-4 pt-5 sm:px-6">
      <div class="grid items-stretch gap-3.5 lg:grid-cols-2">
        <!-- Left (50%): Main Banner Carousel matching right column height -->
        <div
          class="relative min-h-[220px] overflow-hidden rounded-[16px] bg-gradient-to-br from-[#0f172a] via-[#1e3a8a] to-[#1c61e7] shadow-md"
          @touchstart="onBannerTouchStart"
          @touchend="onBannerTouchEnd"
        >
          <template v-if="banners.length > 0 && heroImage">
            <img
              :src="heroImage"
              :alt="heroTitle"
              class="block h-full w-full cursor-pointer object-cover lg:absolute lg:inset-0"
              @click="goToHeroLink"
            />
          </template>
          <template v-else>
            <div class="flex h-full min-h-[240px] flex-col justify-between p-6 text-white sm:min-h-[340px] sm:p-8">
              <div>
                <span class="inline-flex items-center gap-1.5 rounded-full bg-white/15 px-3 py-1 text-xs font-bold backdrop-blur-sm">
                  <Sparkles class="h-3.5 w-3.5 text-amber-300" />
                  Giao hàng tự động 24/7
                </span>
                <h2 class="mt-4 max-w-md text-2xl font-extrabold leading-tight sm:text-3xl">
                  Tài khoản Premium &amp; Công cụ AI bản quyền giá tốt
                </h2>
              </div>
              <RouterLink
                to="/products"
                class="inline-flex w-fit items-center gap-1.5 rounded-full bg-white px-5 py-2.5 text-sm font-bold text-[#1c61e7] shadow transition hover:bg-[#eaf3ff]"
              >
                Khám phá ngay <ArrowRight class="h-4 w-4" />
              </RouterLink>
            </div>
          </template>

          <!-- Carousel Controls -->
          <template v-if="bannerCount > 1">
            <button
              type="button"
              aria-label="Banner trước"
              class="absolute left-3 top-1/2 grid h-9 w-9 -translate-y-1/2 place-items-center rounded-full bg-black/35 text-white backdrop-blur-sm transition hover:bg-black/55"
              @click.stop="handlePrevHeroBanner"
            >
              <ChevronLeft class="h-4 w-4" />
            </button>
            <button
              type="button"
              aria-label="Banner tiếp"
              class="absolute right-3 top-1/2 grid h-9 w-9 -translate-y-1/2 place-items-center rounded-full bg-black/35 text-white backdrop-blur-sm transition hover:bg-black/55"
              @click.stop="handleNextHeroBanner"
            >
              <ChevronRight class="h-4 w-4" />
            </button>
            <div class="absolute bottom-3 left-1/2 flex -translate-x-1/2 gap-1.5">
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
        <div class="flex flex-col gap-3.5">
          <!-- Top Promo Banner -->
          <RouterLink
            to="/products/tai-khoan-capcut-pro"
            class="group relative block overflow-hidden rounded-[16px] bg-[#1e1b4b] shadow-md transition hover:-translate-y-0.5"
          >
            <img
              src="https://khotaikhoan.net/wp-content/uploads/2026/11/capcut-pro-banner-1111.webp"
              alt="CapCut Pro Mega Sale"
              class="block h-auto w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]"
            />
          </RouterLink>

          <!-- Bottom 2 Half Cards -->
          <div class="grid grid-cols-2 gap-3.5">
            <RouterLink
              to="/products/key-api-claude"
              class="group relative block overflow-hidden rounded-[16px] bg-[#0f172a] shadow-sm transition hover:-translate-y-0.5"
            >
              <img
                src="https://khotaikhoan.net/wp-content/uploads/2026/11/key-api-claude-banner-1111.webp"
                alt="Key API Claude"
                class="block h-auto w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]"
              />
            </RouterLink>
            <RouterLink
              to="/products/tai-khoan-google-ai-ultra"
              class="group relative block overflow-hidden rounded-[16px] bg-[#0f172a] shadow-sm transition hover:-translate-y-0.5"
            >
              <img
                src="https://khotaikhoan.net/wp-content/uploads/2026/11/google-ai-pro-banner-1111.webp"
                alt="Google AI Pro"
                class="block h-auto w-full object-contain transition-transform duration-300 group-hover:scale-[1.02]"
              />
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== 2. INTRO & QUICK CATEGORY STRIP ==================== -->
    <section class="mx-auto mt-5 max-w-[1222px] px-4 sm:px-6">
      <div class="relative overflow-hidden rounded-[16px] border border-[#e5edf7] border-l-4 border-l-[#1c61e7] bg-white px-5 py-4 shadow-[0_10px_28px_rgba(15,23,42,0.05)] sm:px-6 sm:py-5">
        <div class="flex flex-col gap-4 lg:flex-row lg:items-center lg:justify-between">
          <div class="min-w-0">
            <h1 class="text-lg font-extrabold leading-snug text-[#0f172a] sm:text-[21px] lg:whitespace-nowrap">
              {{ brandName }}: hỗ trợ nâng cấp tài khoản premium <span class="text-[#1c61e7]">giá tốt</span>
            </h1>
            <p class="mt-1 text-[13px] text-[#64748b] lg:whitespace-nowrap">
              Công cụ AI và phần mềm bản quyền cho học tập, thiết kế, công việc. Thanh toán QR tự xác nhận.
            </p>
          </div>

          <div class="grid shrink-0 grid-cols-2 gap-2">
            <RouterLink
              v-for="cat in quickCategories"
              :key="cat.id"
              :to="`/categories/${cat.slug}`"
              class="inline-flex items-center gap-2 whitespace-nowrap rounded-full bg-[#f0f6ff] px-4 py-2 text-xs font-bold text-[#1f2b45] transition hover:bg-[#1c61e7] hover:text-white"
            >
              <Sparkles class="h-3.5 w-3.5 shrink-0 text-[#1c61e7]" />
              <span>{{ getLocalizedText(cat.name) }}</span>
            </RouterLink>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== 3. FLASH SALE SECTION ==================== -->
    <section id="flash-sale" v-if="flashSaleProducts.length" class="mx-auto mt-8 max-w-[1222px] px-4 sm:px-6">
      <div class="relative overflow-hidden rounded-[20px] bg-gradient-to-br from-[#3e2a66] via-[#4c1d95] to-[#2e1065] p-5 text-white shadow-xl sm:p-7">
        <div class="pointer-events-none absolute -right-4 -top-6 select-none text-[110px] font-black leading-none text-white/5">
          11.11
        </div>

        <div class="relative z-10 flex flex-wrap items-center justify-between gap-4">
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

        <div class="relative z-10 mt-5 kho-grid-5">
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

    <!-- ==================== 4. CÔNG CỤ AI NỔI BẬT ==================== -->
    <section v-if="aiProducts.length" class="mx-auto mt-10 max-w-[1222px] px-4 sm:px-6">
      <div class="mb-5 flex items-center justify-between gap-4">
        <div class="flex flex-1 items-center gap-3">
          <h2 class="shrink-0 text-xl font-extrabold text-[#1c61e7] sm:text-2xl">Công cụ AI nổi bật</h2>
          <div class="h-[2px] flex-1 bg-gradient-to-r from-[#1c61e7]/30 to-transparent"></div>
        </div>
        <RouterLink to="/categories/cong-cu-ai" class="shrink-0 text-sm font-bold text-[#1c61e7] hover:underline">
          Xem tất cả →
        </RouterLink>
      </div>

      <div class="kho-grid-5">
        <KhoProductCard
          v-for="product in aiProducts"
          :key="product.id"
          :product="product"
          @quick-buy="openQuickBuy"
        />
      </div>
    </section>

    <!-- ==================== 5. GÓI ĐƯỢC CHỌN NHIỀU NHẤT ==================== -->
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

    <!-- ==================== 6. TÀI KHOẢN HỌC TẬP (WITH TABS) ==================== -->
    <section v-if="studyProducts.length" class="mx-auto mt-12 max-w-[1222px] px-4 sm:px-6">
      <div class="mb-5 flex flex-wrap items-center justify-between gap-4 border-b border-[#e5edf7] pb-3">
        <h2 class="text-xl font-extrabold text-[#0f172a] sm:text-2xl">Tài Khoản Học Tập</h2>
        <div class="flex flex-wrap items-center gap-5 text-sm font-bold">
          <button
            v-for="tab in studyTabs"
            :key="tab"
            type="button"
            class="border-b-2 pb-1.5 transition"
            :class="activeStudyTab === tab ? 'border-[#1c61e7] text-[#1c61e7]' : 'border-transparent text-[#64748b] hover:text-[#0f172a]'"
            @click="activeStudyTab = tab"
          >
            {{ tab }}
          </button>
        </div>
      </div>

      <div class="kho-grid-5">
        <KhoProductCard
          v-for="product in studyProducts"
          :key="product.id"
          :product="product"
          @quick-buy="openQuickBuy"
        />
      </div>
    </section>

    <!-- ==================== 7. VÌ SAO CHỌN TẠP HÓA AI ==================== -->
    <section class="mx-auto mt-14 max-w-[1222px] px-4 sm:px-6">
      <div class="rounded-[20px] border border-[#e5edf7] bg-[#f8faff] p-6 sm:p-8">
        <div class="text-center">
          <span class="rounded-full bg-[#eaf3ff] px-3 py-1 text-xs font-extrabold uppercase tracking-wider text-[#1c61e7]">
            VÌ SAO CHỌN {{ brandName }}
          </span>
          <h2 class="mt-2 text-2xl font-extrabold text-[#0f172a] sm:text-3xl">Hơn 18.000 khách đã tin dùng</h2>
          <p class="mt-1.5 text-sm text-[#475569]">Giao tự động, bảo hành 1 đổi 1, hỗ trợ 1-1 mỗi ngày.</p>
        </div>

        <!-- 4 Stats -->
        <div class="mt-6 grid grid-cols-2 gap-3 sm:grid-cols-4">
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-4 text-center shadow-sm">
            <div class="text-2xl font-extrabold text-[#1c61e7]">18.000+</div>
            <div class="mt-0.5 text-xs font-medium text-[#64748b]">khách đã mua</div>
          </div>
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-4 text-center shadow-sm">
            <div class="text-2xl font-extrabold text-[#1c61e7]">6.000+</div>
            <div class="mt-0.5 text-xs font-medium text-[#64748b]">đơn mỗi tháng</div>
          </div>
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-4 text-center shadow-sm">
            <div class="text-2xl font-extrabold text-[#1c61e7]">4,9/5</div>
            <div class="mt-0.5 text-xs font-medium text-[#64748b]">điểm đánh giá</div>
          </div>
          <div class="rounded-2xl border border-[#e5edf7] bg-white p-4 text-center shadow-sm">
            <div class="text-2xl font-extrabold text-[#1c61e7]">~1 phút</div>
            <div class="mt-0.5 text-xs font-medium text-[#64748b]">giao tài khoản</div>
          </div>
        </div>

        <!-- 4 Feature Cards -->
        <div class="mt-5 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <div class="flex flex-col justify-between rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div>
              <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
                <Zap class="h-5 w-5" />
              </div>
              <h3 class="mt-3 text-base font-bold text-[#0f172a]">Giao nhanh, tự động</h3>
              <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
                Thanh toán xong, tài khoản về email và trang Đơn hàng sau vài phút (8h–22h).
              </p>
            </div>
            <RouterLink to="/products" class="mt-3 text-xs font-bold text-[#1c61e7] hover:underline">Xem cách mua →</RouterLink>
          </div>
          <div class="flex flex-col justify-between rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div>
              <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
                <CreditCard class="h-5 w-5" />
              </div>
              <h3 class="mt-3 text-base font-bold text-[#0f172a]">Giá tốt, trả bằng VNĐ</h3>
              <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
                Rẻ hơn mua từ hãng, chuyển khoản ngân hàng QR nhanh chóng, không cần thẻ quốc tế.
              </p>
            </div>
            <RouterLink to="/products" class="mt-3 text-xs font-bold text-[#1c61e7] hover:underline">Xem deal đang giảm →</RouterLink>
          </div>
          <div class="flex flex-col justify-between rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div>
              <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
                <ShieldCheck class="h-5 w-5" />
              </div>
              <h3 class="mt-3 text-base font-bold text-[#0f172a]">Bảo hành 1 đổi 1</h3>
              <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
                Tài khoản lỗi được đổi mới trong suốt thời hạn gói đã mua.
              </p>
            </div>
            <RouterLink to="/about" class="mt-3 text-xs font-bold text-[#1c61e7] hover:underline">Xem chính sách →</RouterLink>
          </div>
          <div class="flex flex-col justify-between rounded-2xl border border-[#e5edf7] bg-white p-5 shadow-sm">
            <div>
              <div class="grid h-10 w-10 place-items-center rounded-xl bg-[#eaf3ff] text-[#1c61e7]">
                <Headphones class="h-5 w-5" />
              </div>
              <h3 class="mt-3 text-base font-bold text-[#0f172a]">Hỗ trợ 1-1 tận tâm</h3>
              <p class="mt-1 text-xs leading-relaxed text-[#64748b]">
                Zalo, Telegram 8h–22h, hướng dẫn kích hoạt và cách dùng chi tiết.
              </p>
            </div>
            <a href="https://zalo.me/0865890208" target="_blank" rel="noopener noreferrer" class="mt-3 text-xs font-bold text-[#1c61e7] hover:underline">Nhắn Zalo →</a>
          </div>
        </div>
      </div>
    </section>

    <!-- ==================== 8. KHÁM PHÁ CÔNG CỤ AI SPLIT BANNER ==================== -->
    <section class="mx-auto mt-12 max-w-[1222px] px-4 sm:px-6">
      <div class="grid overflow-hidden rounded-[20px] border border-[#e5edf7] bg-white shadow-[0_12px_32px_rgba(15,23,42,0.06)] lg:grid-cols-[1.2fr_1fr]">
        <div class="flex flex-col justify-center p-6 sm:p-9">
          <span class="w-fit rounded-full bg-[#eaf3ff] px-3 py-1 text-xs font-extrabold uppercase tracking-wider text-[#1c61e7]">
            CÔNG CỤ AI
          </span>
          <h2 class="mt-3 text-2xl font-extrabold text-[#0f172a] sm:text-3xl">Khám phá công cụ AI</h2>
          <p class="mt-2 text-sm text-[#475569]">
            ChatGPT, Gemini, Grok, Kling… giá tốt hơn mua trực tiếp, dùng ngay sau khi thanh toán.
          </p>

          <div class="mt-4 grid grid-cols-2 gap-2.5 text-xs font-semibold text-[#1f2b45] sm:text-sm">
            <div class="flex items-center gap-2"><CheckCircle2 class="h-4 w-4 text-[#16a34a]" /> Rẻ hơn mua từ hãng</div>
            <div class="flex items-center gap-2"><CheckCircle2 class="h-4 w-4 text-[#16a34a]" /> Dùng ngay sau khi mua</div>
            <div class="flex items-center gap-2"><CheckCircle2 class="h-4 w-4 text-[#16a34a]" /> Bảo hành 1 đổi 1</div>
            <div class="flex items-center gap-2"><CheckCircle2 class="h-4 w-4 text-[#16a34a]" /> Hỗ trợ 1-1</div>
          </div>

          <div class="mt-5 flex flex-wrap gap-2">
            <RouterLink
              v-for="chip in ['ChatGPT Plus', 'Key API Claude', 'Muse AI', 'Kling AI', 'Grok AI']"
              :key="chip"
              :to="{ path: '/products', query: { q: chip } }"
              class="rounded-full border border-[#dce6f7] bg-[#f8faff] px-3 py-1 text-xs font-semibold text-[#1f2b45] transition hover:border-[#1c61e7] hover:text-[#1c61e7]"
            >
              {{ chip }}
            </RouterLink>
          </div>

          <RouterLink
            to="/categories/cong-cu-ai"
            class="mt-6 inline-flex w-fit items-center gap-2 rounded-full bg-[#1c61e7] px-6 py-3 text-sm font-bold text-white shadow transition hover:bg-[#1552cc]"
          >
            Xem tất cả công cụ AI
            <ArrowRight class="h-4 w-4" />
          </RouterLink>
        </div>

        <div class="relative flex min-h-[260px] items-center justify-center bg-gradient-to-br from-[#1c61e7] via-[#2563eb] to-[#4f46e5] p-6">
          <img
            src="https://khotaikhoan.net/wp-content/uploads/2026/10/robot-cong-cu-ai.webp?v=2"
            alt="Khám phá công cụ AI"
            loading="lazy"
            class="max-h-[280px] w-auto object-contain drop-shadow-2xl"
          />
        </div>
      </div>
    </section>

    <!-- ==================== 9. QUY TRÌNH MUA TÀI KHOẢN (3 STEPS) ==================== -->
    <section class="mx-auto mt-14 max-w-[1222px] px-4 sm:px-6">
      <div class="text-center">
        <h2 class="text-2xl font-extrabold text-[#0f172a]">Quy trình mua tài khoản tại {{ brandName }}</h2>
        <p class="mt-1.5 text-sm text-[#64748b]">Mua nhanh – nhận tài khoản trong 5–15 phút – kích hoạt linh hoạt tùy từng dịch vụ</p>
      </div>

      <div class="mt-7 grid gap-5 md:grid-cols-3">
        <div class="rounded-[16px] border border-[#e5edf7] bg-white p-6 shadow-sm">
          <span class="inline-flex h-9 w-9 items-center justify-center rounded-full bg-[#1c61e7] text-sm font-extrabold text-white">1</span>
          <h3 class="mt-3 text-base font-bold text-[#0f172a]">Chọn tài khoản phù hợp</h3>
          <p class="mt-1.5 text-xs leading-relaxed text-[#64748b]">
            Lựa chọn tài khoản AI, học tập, giải trí hoặc các dịch vụ bạn cần sử dụng.
          </p>
        </div>
        <div class="rounded-[16px] border border-[#e5edf7] bg-white p-6 shadow-sm">
          <span class="inline-flex h-9 w-9 items-center justify-center rounded-full bg-[#1c61e7] text-sm font-extrabold text-white">2</span>
          <h3 class="mt-3 text-base font-bold text-[#0f172a]">Thanh toán nhanh chóng</h3>
          <p class="mt-1.5 text-xs leading-relaxed text-[#64748b]">
            Chuyển khoản ngân hàng qua mã QR. Hệ thống tự xác nhận giao dịch trong 30 giây, không cần gửi biên lai.
          </p>
        </div>
        <div class="rounded-[16px] border border-[#e5edf7] bg-white p-6 shadow-sm">
          <span class="inline-flex h-9 w-9 items-center justify-center rounded-full bg-[#1c61e7] text-sm font-extrabold text-white">3</span>
          <h3 class="mt-3 text-base font-bold text-[#0f172a]">Nhận tài khoản &amp; kích hoạt</h3>
          <p class="mt-1.5 text-xs leading-relaxed text-[#64748b]">
            Tài khoản được gửi tự động sau khi thanh toán. Một số dịch vụ nâng cấp có thể mất thêm thời gian xử lý.
          </p>
        </div>
      </div>
    </section>

    <!-- ==================== 10. KHÁCH HÀNG NÓI GÌ ==================== -->
    <section class="mx-auto mt-14 max-w-[1222px] px-4 sm:px-6">
      <div class="text-center">
        <h2 class="text-2xl font-extrabold text-[#0f172a]">Khách hàng nói gì về {{ brandName }}?</h2>
        <p class="mt-1.5 text-sm text-[#64748b]">Phản hồi chân thật từ khách hàng đã sử dụng</p>
      </div>

      <div class="mt-7 grid gap-5 md:grid-cols-3">
        <div
          v-for="rv in testimonials"
          :key="rv.name"
          class="flex flex-col justify-between rounded-[16px] border border-[#e5edf7] bg-white p-6 shadow-[0_8px_24px_rgba(15,23,42,0.05)]"
        >
          <div>
            <div class="flex items-center gap-0.5 text-amber-400">
              <Star v-for="s in 5" :key="s" class="h-4 w-4 fill-amber-400" />
            </div>
            <p class="mt-3 text-sm leading-relaxed text-[#334155]">“{{ rv.quote }}”</p>
          </div>
          <div class="mt-4 flex items-center gap-3 border-t border-[#f1f5f9] pt-3">
            <span class="grid h-9 w-9 place-items-center rounded-full bg-[#eaf3ff] text-xs font-extrabold text-[#1c61e7]">
              {{ rv.name.charAt(0) }}
            </span>
            <div>
              <div class="text-sm font-bold text-[#0f172a]">{{ rv.name }}</div>
              <div class="text-xs text-[#64748b]">{{ rv.role }}</div>
            </div>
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
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  CreditCard,
  Headphones,
  ShieldCheck,
  Sparkles,
  Star,
  Zap,
} from 'lucide-vue-next'
import { categoryAPI, productAPI } from '../../api'
import { useAppStore } from '../../stores/app'
import { useBannerCarousel } from '../../composables/useBannerCarousel'
import { useLocalized } from '../../composables/useProduct'
import { usePageSeo } from '../../composables/usePageSeo'
import KhoProductCard from './components/KhoProductCard.vue'
import ProductQuickBuy from '../../components/ProductQuickBuy.vue'

const appStore = useAppStore()
const { getLocalizedText } = useLocalized()
const {
  banners,
  currentBannerIndex,
  bannerCount,
  heroImage,
  heroTitle,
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
  title: () => appStore.config?.brand?.site_name || 'Tạp Hóa AI',
})

const allProducts = ref<any[]>([])
const categories = ref<any[]>([])
const activeStudyTab = ref('Ngoại Ngữ')
const studyTabs = ['Ngoại Ngữ', 'Khoá Học', 'Đọc Sách', 'Tài Khoản Khác']

const quickBuyOpen = ref(false)
const quickBuyProduct = ref<any>(null)

const brandName = computed(() => String(appStore.config?.brand?.site_name || '').trim() || 'Tạp Hóa AI')
const quickCategories = computed(() => categories.value.slice(0, 4))

const hasTag = (p: any, tag: string) => Array.isArray(p?.tags) && p.tags.includes(tag)

const flashSaleProducts = computed(() => {
  const list = allProducts.value.filter((p) => hasTag(p, 'section:flash'))
  return (list.length ? list : allProducts.value).slice(0, 5)
})

const aiProducts = computed(() => {
  const list = allProducts.value.filter((p) => hasTag(p, 'section:ai'))
  return (list.length ? list : allProducts.value).slice(0, 10)
})

const popularProducts = computed(() => {
  const list = allProducts.value.filter((p) => hasTag(p, 'section:popular'))
  return (list.length ? list : allProducts.value).slice(0, 5)
})

const studyProducts = computed(() => {
  const list = allProducts.value.filter((p) => hasTag(p, 'section:study'))
  return (list.length ? list : allProducts.value).slice(0, 5)
})

const testimonials = [
  {
    name: 'Hoàng Minh Đức',
    role: 'Sinh viên',
    quote: 'Lấy combo Netflix + Spotify dùng êm, không bị out acc. Hướng dẫn kích hoạt chi tiết, người không rành cũng làm được. Giá quá hợp lý cho sinh viên.',
  },
  {
    name: 'Trương Hải Yến',
    role: 'Nhân viên văn phòng',
    quote: 'Acc dùng mượt, không bị out giữa chừng. Hướng dẫn chi tiết, mình làm theo là xong.',
  },
  {
    name: 'Nguyễn Văn Hùng',
    role: 'Freelancer',
    quote: 'Mua Canva Pro với Office 365 ở đây 2 lần, giá rẻ hơn ngoài 30%, giao acc nhanh 5p. Dùng ổn không lỗi, hỗ trợ chat rep liền.',
  },
]

const openQuickBuy = (product: any) => {
  quickBuyProduct.value = product
  quickBuyOpen.value = true
}

const countdown = ref({ hours: '02', minutes: '45', seconds: '00' })
let countdownTimer: ReturnType<typeof setInterval> | null = null

const updateCountdown = () => {
  const now = new Date()
  const end = new Date(now)
  end.setHours(23, 59, 59, 999)
  const diff = Math.max(0, Math.floor((end.getTime() - now.getTime()) / 1000))
  countdown.value = {
    hours: String(Math.floor(diff / 3600)).padStart(2, '0'),
    minutes: String(Math.floor((diff % 3600) / 60)).padStart(2, '0'),
    seconds: String(diff % 60).padStart(2, '0'),
  }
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
          productAPI.list({ page: 1, page_size: 50 }),
        ])
        categories.value = (catRes.data?.data || []).filter((c: any) => !c.parent_id).sort((a: any, b: any) => (a.sort_order ?? 0) - (b.sort_order ?? 0))
        allProducts.value = prodRes.data?.data || []
      } catch {
        categories.value = []
        allProducts.value = []
      }
    })(),
  ])
})

onUnmounted(() => {
  stopHeroAutoPlay()
  if (countdownTimer) clearInterval(countdownTimer)
})
</script>
