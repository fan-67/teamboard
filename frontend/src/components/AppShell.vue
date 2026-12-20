<template>
  <div class="min-h-screen flex" style="background: var(--tb-shell); color: var(--tb-text);">
    <!-- Mobile Sidebar Backdrop -->
    <Transition name="tb-fade">
      <div
        v-if="mobileMenuOpen"
        class="fixed inset-0 z-30 bg-black/35 backdrop-blur-[1px] lg:hidden"
        @click="mobileMenuOpen = false"
      />
    </Transition>

    <!-- Sidebar (floats seamlessly on soft shell background) -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-40 w-[244px] flex flex-col transition-transform duration-200 lg:static lg:translate-x-0 shrink-0 px-3.5 py-4',
        mobileMenuOpen ? 'translate-x-0 shadow-2xl' : '-translate-x-full',
      ]"
      style="background: var(--tb-shell);"
    >
      <!-- Brand Header -->
      <div class="flex items-center justify-between px-2 pb-4">
        <router-link to="/dashboard" class="flex items-center gap-3 min-w-0" @click="mobileMenuOpen = false">
          <div
            class="w-9 h-9 rounded-xl flex items-center justify-center text-xs font-bold text-white shadow-sm shrink-0"
            style="background: linear-gradient(135deg, var(--tb-accent), var(--tb-accent-hover));"
          >TB</div>
          <div class="min-w-0">
            <div class="text-[15px] font-semibold tracking-tight leading-tight truncate">TeamBoard</div>
            <div class="text-[12px] truncate mt-0.5" style="color: var(--tb-text-muted);">团队协作工作台</div>
          </div>
        </router-link>
        <span class="text-[11px] font-mono px-1.5 py-0.5 rounded-md" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">v0.2</span>
      </div>

      <!-- Subtle Space Switcher -->
      <div class="relative mb-3" ref="spaceMenuRef">
        <button
          type="button"
          class="w-full flex items-center justify-between gap-2 px-3 py-2 rounded-xl text-[13px] cursor-pointer transition-colors hover:bg-[var(--tb-surface)]"
          style="background: color-mix(in srgb, var(--tb-surface) 68%, transparent); border: 1px solid var(--tb-border); color: var(--tb-text);"
          @click.stop="spaceMenuOpen = !spaceMenuOpen; notifOpen = false"
        >
          <span class="flex items-center gap-2 min-w-0">
            <span
              class="w-2 h-2 rounded-full shrink-0"
              :style="activeProject
                ? `background: ${projectColorHex(activeProject.color)};`
                : 'background: var(--tb-text-muted);'"
            />
            <span class="truncate font-medium">{{ activeProject ? activeProject.name : '全部空间' }}</span>
            <span
              v-if="activeProject"
              class="text-[10px] font-mono px-1 py-0.2 rounded shrink-0"
              style="background: var(--tb-subtle); color: var(--tb-text-muted);"
            >{{ activeProject.key_code }}</span>
          </span>
          <ChevronsUpDown class="w-3.5 h-3.5 shrink-0" style="color: var(--tb-text-muted);" />
        </button>

        <Transition name="tb-fade">
          <div
            v-if="spaceMenuOpen"
            class="absolute left-0 right-0 mt-1.5 z-50 rounded-xl border p-1.5 shadow-xl space-y-0.5"
            style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong);"
          >
            <button
              type="button"
              class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
              :style="activeProjectId === 0 ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 600;' : 'color: var(--tb-text);'"
              @click="selectSpace(0)"
            >
              <span class="flex items-center gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full shrink-0" style="background: var(--tb-text-muted);" />
                <span class="truncate">全部空间</span>
              </span>
              <Check v-if="activeProjectId === 0" class="w-3.5 h-3.5 shrink-0" />
            </button>

            <button
              v-for="p in visibleProjects"
              :key="p.id"
              type="button"
              class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
              :style="activeProjectId === p.id ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 600;' : 'color: var(--tb-text);'"
              @click="selectSpace(p.id)"
            >
              <span class="flex items-center gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full shrink-0" :style="`background: ${projectColorHex(p.color)};`" />
                <span class="truncate">{{ p.name }}</span>
                <span class="text-[10px] font-mono opacity-65 shrink-0">{{ p.key_code }}</span>
              </span>
              <Check v-if="activeProjectId === p.id" class="w-3.5 h-3.5 shrink-0" />
            </button>

            <template v-if="hasPermission('team:manage')">
              <div class="my-1 border-t" style="border-color: var(--tb-border);" />
              <button
                type="button"
                class="w-full flex items-center gap-2 px-2.5 py-2 rounded-lg text-xs cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                style="color: var(--tb-accent-text);"
                @click="openSpaceManager"
              >
                <Plus class="w-3.5 h-3.5 shrink-0" />
                <span>新建或管理空间</span>
              </button>
            </template>
          </div>
        </Transition>
      </div>

      <!-- Command Search Pill -->
      <button
        type="button"
        class="w-full flex items-center justify-between gap-2 px-3 py-2.5 mb-5 rounded-xl text-[13px] cursor-pointer transition-colors"
        style="background: var(--tb-surface); color: var(--tb-text-muted); box-shadow: var(--tb-shadow-sm);"
        @click="cmdOpen = true"
      >
        <span class="flex items-center gap-2 truncate"><Search class="w-4 h-4 shrink-0" /><span>搜索或命令…</span></span>
        <kbd class="font-mono text-[11px] px-1.5 py-0.5 rounded-md shrink-0" style="background: var(--tb-subtle); color: var(--tb-text-secondary);">⌘K</kbd>
      </button>

      <!-- Navigation -->
      <nav class="flex-1 overflow-y-auto space-y-6 text-[13.5px]">
        <div class="space-y-1">
          <div class="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider" style="color: var(--tb-text-muted);">工作空间</div>
          <router-link
            v-for="item in workspaceNav"
            :key="item.to"
            :to="item.to"
            class="flex items-center justify-between gap-2.5 px-3 py-2.5 rounded-xl transition-all"
            :style="isActive(item.to)
              ? 'background: var(--tb-surface); color: var(--tb-text); font-weight: 600; box-shadow: var(--tb-shadow-sm);'
              : 'color: var(--tb-text-secondary);'"
            @click="mobileMenuOpen = false"
          >
            <span class="flex items-center gap-3 min-w-0">
              <component :is="item.icon" class="w-[18px] h-[18px] shrink-0" :style="isActive(item.to) ? 'color: var(--tb-accent);' : 'opacity: 0.78;'" />
              <span class="truncate">{{ item.label }}</span>
            </span>
            <span
              v-if="item.badge && item.badge > 0"
              class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full tabular-nums"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ item.badge }}</span>
          </router-link>
        </div>

        <div v-if="hasPermission('team:manage')" class="space-y-1">
          <div class="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider" style="color: var(--tb-text-muted);">管理与安全</div>
          <router-link
            v-for="item in adminNav"
            :key="item.to"
            :to="item.to"
            class="flex items-center gap-3 px-3 py-2.5 rounded-xl transition-all"
            :style="isActive(item.to)
              ? 'background: var(--tb-surface); color: var(--tb-text); font-weight: 600; box-shadow: var(--tb-shadow-sm);'
              : 'color: var(--tb-text-secondary);'"
            @click="mobileMenuOpen = false"
          >
            <component :is="item.icon" class="w-[18px] h-[18px] shrink-0" :style="isActive(item.to) ? 'color: var(--tb-accent);' : 'opacity: 0.78;'" />
            <span class="truncate">{{ item.label }}</span>
          </router-link>
        </div>
      </nav>

      <!-- User Footer Card -->
      <div class="pt-4 mt-auto">
        <div
          class="flex items-center justify-between gap-2 px-3 py-2.5 rounded-xl"
          style="background: var(--tb-surface); box-shadow: var(--tb-shadow-sm);"
        >
          <router-link to="/personal" class="flex items-center gap-2.5 min-w-0 flex-1" @click="mobileMenuOpen = false">
            <div
              class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold text-white shrink-0"
              style="background: var(--tb-accent);"
            >{{ userInitials }}</div>
            <div class="min-w-0">
              <div class="text-[13px] font-medium truncate">{{ user?.name || '用户' }}</div>
              <div class="text-[11px] truncate" style="color: var(--tb-text-muted);">{{ user?.role || '成员' }}</div>
            </div>
          </router-link>
          <button
            type="button"
            class="p-1.5 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
            style="color: var(--tb-text-muted);"
            title="退出登录"
            @click="onLogout"
          >
            <LogOut class="w-4 h-4" />
          </button>
        </div>
      </div>
    </aside>

    <!-- Inset Floating Workspace Panel (distinct modern SaaS feel) -->
    <div class="flex-1 flex flex-col min-w-0 lg:p-2.5 lg:pl-0">
      <div
        class="flex-1 flex flex-col min-w-0 lg:rounded-2xl overflow-hidden"
        style="background: var(--tb-bg); box-shadow: var(--tb-shadow-sm);"
      >
        <!-- Top Bar -->
        <header
          class="h-14 sm:h-16 px-4 sm:px-7 flex items-center justify-between gap-3 border-b sticky top-0 z-20 shrink-0 backdrop-blur-md"
          style="background: color-mix(in srgb, var(--tb-bg) 88%, transparent); border-color: var(--tb-border);"
        >
          <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
            <button
              type="button"
              class="p-2 -ml-1 rounded-xl lg:hidden cursor-pointer hover:bg-[var(--tb-hover)]"
              style="color: var(--tb-text-secondary);"
              aria-label="打开菜单"
              @click="mobileMenuOpen = true"
            >
              <Menu class="w-5 h-5" />
            </button>
            <div class="flex items-center gap-2 min-w-0">
              <span class="text-[13px] hidden sm:inline" style="color: var(--tb-text-muted);">工作空间</span>
              <span class="text-[13px] hidden sm:inline" style="color: var(--tb-border-strong);">/</span>
              <h1 class="text-[15px] sm:text-base font-semibold tracking-tight truncate">{{ pageTitle }}</h1>
            </div>
            <!-- Compact Mobile Space Selector -->
            <select
              v-if="visibleProjects.length > 0"
              :value="activeProjectId"
              aria-label="切换项目空间"
              class="lg:hidden text-[11px] font-medium px-2 py-1 rounded-lg border max-w-[112px] truncate outline-none"
              style="background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);"
              @change="setActiveProject(Number($event.target.value))"
            >
              <option :value="0">全部空间</option>
              <option v-for="p in visibleProjects" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <button
              type="button"
              class="p-2 sm:hidden rounded-xl cursor-pointer hover:bg-[var(--tb-hover)]"
              style="color: var(--tb-text-secondary);"
              aria-label="搜索"
              @click="cmdOpen = true"
            >
              <Search class="w-[18px] h-[18px]" />
            </button>

            <!-- Notifications Bell -->
            <div class="relative" ref="notifMenuRef">
              <button
                type="button"
                class="relative p-2 sm:px-2.5 sm:py-1.5 rounded-xl border cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                style="background: var(--tb-surface); border-color: var(--tb-border-strong); color: var(--tb-text-secondary);"
                aria-label="通知中心"
                @click.stop="toggleNotifications"
              >
                <Bell class="w-4 h-4" />
                <span
                  v-if="unreadCount > 0"
                  class="absolute -top-1 -right-1 min-w-[17px] h-[17px] px-1 rounded-full text-[10px] font-mono font-semibold flex items-center justify-center text-white"
                  style="background: var(--tb-accent);"
                >{{ unreadCount > 99 ? '99+' : unreadCount }}</span>
              </button>

              <Transition name="tb-fade">
                <div
                  v-if="notifOpen"
                  class="fixed sm:absolute left-3 right-3 sm:left-auto sm:right-0 top-16 sm:top-full sm:mt-2 sm:w-[360px] z-50 rounded-2xl border shadow-2xl overflow-hidden"
                  style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong);"
                >
                  <div class="flex items-center justify-between px-4 py-3 border-b" style="border-color: var(--tb-border);">
                    <div class="flex items-center gap-2">
                      <span class="text-xs font-semibold">通知</span>
                      <span
                        v-if="unreadCount > 0"
                        class="text-[10px] font-mono px-1.5 py-0.5 rounded-full"
                        style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                      >{{ unreadCount }} 未读</span>
                    </div>
                    <button
                      v-if="unreadCount > 0"
                      type="button"
                      class="text-[11px] font-medium flex items-center gap-1 cursor-pointer hover:opacity-80"
                      style="color: var(--tb-accent-text);"
                      @click="markAllRead"
                    >
                      <CheckCheck class="w-3.5 h-3.5" />全部已读
                    </button>
                  </div>

                  <div class="max-h-[62vh] sm:max-h-[380px] overflow-y-auto divide-y" style="border-color: var(--tb-border);">
                    <div v-if="notifLoading && notifications.length === 0" class="py-10 text-center text-xs" style="color: var(--tb-text-muted);">
                      加载通知中…
                    </div>
                    <div v-else-if="notifications.length === 0" class="py-10 text-center text-xs" style="color: var(--tb-text-muted);">
                      暂无通知消息
                    </div>
                    <button
                      v-for="n in notifications"
                      :key="n.id"
                      type="button"
                      class="w-full text-left px-4 py-3 flex items-start gap-2.5 cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                      :style="!n.is_read ? 'background: color-mix(in srgb, var(--tb-accent-soft) 35%, transparent);' : ''"
                      @click="onClickNotif(n)"
                    >
                      <span
                        class="w-2 h-2 rounded-full mt-1.5 shrink-0"
                        :style="!n.is_read ? 'background: var(--tb-accent);' : 'background: transparent;'"
                      />
                      <div class="min-w-0 flex-1 space-y-0.5">
                        <div class="text-xs font-medium leading-snug">{{ n.title }}</div>
                        <div v-if="n.body" class="text-[11px] line-clamp-2" style="color: var(--tb-text-secondary);">{{ n.body }}</div>
                        <div class="text-[10px] font-mono pt-0.5" style="color: var(--tb-text-muted);">{{ fmtTime(n.created_at) }}</div>
                      </div>
                    </button>
                  </div>
                </div>
              </Transition>
            </div>

            <button
              type="button"
              class="tb-btn-ghost !px-3 !py-1.5 !rounded-xl"
              :title="isDark ? '切换亮色模式' : '切换暗色模式'"
              @click="toggleTheme"
            >
              <Sun v-if="isDark" class="w-4 h-4" />
              <Moon v-else class="w-4 h-4" />
              <span class="hidden sm:inline text-[13px]">{{ isDark ? '亮色' : '暗色' }}</span>
            </button>
            <router-link to="/personal" class="tb-btn-ghost !px-3 !py-1.5 !rounded-xl hidden sm:inline-flex">
              <UserCircle class="w-4 h-4" />
              <span class="text-[13px]">个人设置</span>
            </router-link>
          </div>
        </header>

        <!-- Subtle Network / SSE Status Banner (ONLY when offline or reconnecting) -->
        <Transition name="tb-fade">
          <div
            v-if="showNetworkBanner"
            class="px-4 sm:px-7 py-1.5 border-b text-xs flex items-center justify-center gap-2 shrink-0"
            :style="!isOnline || sseState === 'offline'
              ? 'background: var(--tb-danger-soft); color: var(--tb-danger); border-color: var(--tb-border);'
              : 'background: var(--tb-warning-soft); color: var(--tb-warning); border-color: var(--tb-border);'"
          >
            <WifiOff v-if="!isOnline || sseState === 'offline'" class="w-3.5 h-3.5 shrink-0" />
            <RefreshCw v-else class="w-3.5 h-3.5 shrink-0 animate-spin" />
            <span>
              {{ !isOnline || sseState === 'offline'
                ? '当前处于离线状态，恢复网络后将自动同步'
                : '网络波动，正在重新连接实时同步...' }}
            </span>
          </div>
        </Transition>

        <!-- Scrollable Page Body with generous breathing room -->
        <main class="flex-1 px-4 sm:px-7 lg:px-10 py-6 sm:py-8 pb-24 lg:pb-10 w-full max-w-[1280px] mx-auto min-w-0">
          <router-view />
        </main>
      </div>
    </div>

    <!-- Mobile Bottom Tab Bar (native-app feel on phones) -->
    <nav
      class="lg:hidden fixed bottom-0 inset-x-0 z-30 border-t backdrop-blur-lg safe-bottom"
      style="background: color-mix(in srgb, var(--tb-surface) 92%, transparent); border-color: var(--tb-border);"
    >
      <div class="grid grid-cols-4 h-16">
        <router-link
          v-for="item in mobileTabs"
          :key="item.to"
          :to="item.to"
          class="relative flex flex-col items-center justify-center gap-1 text-[11px] transition-colors"
          :style="isActive(item.to) ? 'color: var(--tb-accent); font-weight: 600;' : 'color: var(--tb-text-muted);'"
        >
          <component :is="item.icon" class="w-5 h-5" />
          <span>{{ item.shortLabel }}</span>
          <span
            v-if="item.badge && item.badge > 0"
            class="absolute top-2 right-[24%] min-w-[16px] h-4 px-1 rounded-full text-[10px] font-mono font-semibold flex items-center justify-center text-white"
            style="background: var(--tb-warning);"
          >{{ item.badge }}</span>
        </router-link>
        <button
          type="button"
          class="flex flex-col items-center justify-center gap-1 text-[11px] cursor-pointer"
          style="color: var(--tb-text-muted);"
          @click="mobileMenuOpen = true"
        >
          <Menu class="w-5 h-5" />
          <span>更多</span>
        </button>
      </div>
    </nav>

    <!-- Command Palette -->
    <CommandPalette :open="cmdOpen" @close="cmdOpen = false" />

    <!-- Space Management Drawer (team:manage) -->
    <SlideDrawer
      :open="spaceDrawerOpen"
      subtitle="空间管理"
      title="项目空间设置"
      @close="spaceDrawerOpen = false"
    >
      <div class="space-y-6">
        <!-- Create / Edit Space Form -->
        <form class="p-4 rounded-xl border space-y-3" style="background: var(--tb-subtle); border-color: var(--tb-border);" @submit.prevent="saveSpace">
          <div class="flex items-center justify-between">
            <span class="text-xs font-semibold">{{ editingSpaceId ? '编辑项目空间' : '+ 新建项目空间' }}</span>
            <button
              v-if="editingSpaceId"
              type="button"
              class="text-[11px] underline cursor-pointer"
              style="color: var(--tb-text-muted);"
              @click="resetSpaceForm"
            >取消编辑</button>
          </div>
          <div class="grid grid-cols-2 gap-2.5">
            <div class="space-y-1">
              <label class="text-[11px] font-medium" style="color: var(--tb-text-secondary);">空间名称 *</label>
              <input v-model="spaceForm.name" type="text" class="tb-input !py-1.5 text-xs" placeholder="如：前端重构" maxlength="60" required />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-medium" style="color: var(--tb-text-secondary);">标识 Key *</label>
              <input
                v-model="spaceForm.key_code"
                type="text"
                class="tb-input !py-1.5 text-xs font-mono uppercase"
                placeholder="如：FE"
                maxlength="16"
                required
              />
            </div>
          </div>
          <div class="space-y-1">
            <label class="text-[11px] font-medium" style="color: var(--tb-text-secondary);">描述</label>
            <input v-model="spaceForm.description" type="text" class="tb-input !py-1.5 text-xs" placeholder="可选，简要说明空间用途" />
          </div>
          <div class="flex items-center justify-between gap-2 pt-1">
            <div class="flex items-center gap-1.5">
              <span class="text-[11px] mr-1" style="color: var(--tb-text-secondary);">颜色：</span>
              <button
                v-for="c in PROJECT_COLORS"
                :key="c.key"
                type="button"
                class="w-5 h-5 rounded-full cursor-pointer transition-transform"
                :class="spaceForm.color === c.key ? 'scale-115 ring-2 ring-offset-1 ring-[var(--tb-text)]' : 'opacity-75 hover:opacity-100'"
                :style="`background: ${c.hex};`"
                :title="c.label"
                @click="spaceForm.color = c.key"
              />
            </div>
            <button type="submit" class="tb-btn-primary !py-1.5 !px-3 text-xs" :disabled="spaceSaving">
              {{ spaceSaving ? '保存中…' : (editingSpaceId ? '保存修改' : '创建空间') }}
            </button>
          </div>
          <p v-if="spaceErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ spaceErr }}</p>
        </form>

        <!-- Existing Spaces List -->
        <div class="space-y-2">
          <div class="text-xs font-semibold" style="color: var(--tb-text-secondary);">已有空间（{{ projects.length }}）</div>
          <div class="space-y-2">
            <div
              v-for="p in projects"
              :key="p.id"
              class="p-3 rounded-xl border flex items-center justify-between gap-2"
              style="background: var(--tb-surface); border-color: var(--tb-border);"
            >
              <div class="flex items-center gap-2.5 min-w-0">
                <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="`background: ${projectColorHex(p.color)};`" />
                <div class="min-w-0">
                  <div class="flex items-center gap-1.5">
                    <span class="text-xs font-semibold truncate">{{ p.name }}</span>
                    <span class="text-[10px] font-mono px-1.5 py-0.2 rounded" style="background: var(--tb-subtle); color: var(--tb-text-muted);">{{ p.key_code }}</span>
                    <span v-if="p.id === 1" class="text-[10px] px-1.5 py-0.2 rounded" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">默认</span>
                    <span v-if="p.is_archived" class="text-[10px] px-1.5 py-0.2 rounded" style="background: var(--tb-subtle); color: var(--tb-text-muted);">已归档</span>
                  </div>
                  <div v-if="p.description" class="text-[11px] truncate" style="color: var(--tb-text-muted);">{{ p.description }}</div>
                </div>
              </div>

              <div class="flex items-center gap-1 shrink-0">
                <button
                  type="button"
                  class="p-1.5 rounded-lg cursor-pointer hover:bg-[var(--tb-subtle)]"
                  style="color: var(--tb-text-secondary);"
                  title="编辑"
                  @click="startEditSpace(p)"
                >
                  <Pencil class="w-3.5 h-3.5" />
                </button>
                <button
                  v-if="p.id !== 1"
                  type="button"
                  class="p-1.5 rounded-lg cursor-pointer hover:bg-[var(--tb-subtle)]"
                  style="color: var(--tb-text-secondary);"
                  :title="p.is_archived ? '取消归档' : '归档'"
                  @click="toggleArchiveSpace(p)"
                >
                  <Archive class="w-3.5 h-3.5" />
                </button>
                <button
                  v-if="p.id !== 1"
                  type="button"
                  class="p-1.5 rounded-lg cursor-pointer hover:bg-[var(--tb-danger-soft)]"
                  style="color: var(--tb-danger);"
                  title="删除空间"
                  @click="removeSpace(p)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </SlideDrawer>

    <!-- Force Password Change Modal -->
    <div
      v-if="user?.must_change_password"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm"
    >
      <div class="tb-card w-full max-w-sm p-6 shadow-2xl space-y-4">
        <div class="space-y-1.5">
          <div class="flex items-center gap-2 text-base font-semibold">
            <Lock class="w-4 h-4" style="color: var(--tb-accent);" />
            <span>首次登录请修改初始密码</span>
          </div>
          <p class="text-[13px]" style="color: var(--tb-text-muted);">为了保障账号安全，修改密码后即可正常使用全部功能。</p>
        </div>
        <form class="space-y-3.5" @submit.prevent="submitForcePwd">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">当前密码</label>
            <input v-model="oldPwd" type="password" class="tb-input" required />
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">新密码（至少 6 位）</label>
            <input v-model="newPwd" type="password" class="tb-input" minlength="6" required />
          </div>
          <p v-if="pwdErr" class="text-xs px-3 py-2 rounded-lg" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ pwdErr }}</p>
          <button type="submit" class="tb-btn-primary w-full" :disabled="pwdSaving">
            {{ pwdSaving ? '提交中…' : '确认修改并继续' }}
          </button>
        </form>
      </div>
    </div>

    <!-- Global Toast -->
    <Transition name="tb-toast">
      <div
        v-if="toast.visible"
        class="fixed bottom-20 lg:bottom-6 right-4 lg:right-6 z-50 px-4 py-3 rounded-xl border shadow-lg text-[13px] font-medium max-w-xs"
        :style="toastStyle"
      >
        {{ toast.message }}
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  LayoutDashboard, KanbanSquare, GitPullRequestArrow, Users, ShieldCheck,
  UserCircle, Search, LogOut, Menu, Sun, Moon, Lock, Webhook, Zap, Bell,
  CheckCheck, ChevronsUpDown, Check, Plus, Pencil, Trash2, Archive,
  WifiOff, RefreshCw,
} from 'lucide-vue-next'
import CommandPalette from './CommandPalette.vue'
import SlideDrawer from './SlideDrawer.vue'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'
import { useRealtime } from '../stores/realtime'
import { useProjects, PROJECT_COLORS } from '../stores/projects'
import { useNotifications } from '../stores/notifications'

const route = useRoute()
const router = useRouter()
const { user, todoCount, toast, hasPermission, logout, changePassword, refreshTodoCount, showToast } = useAuth()
const { isDark, toggleTheme } = useTheme()
const { isOnline, sseState, connect, disconnect, onEvent } = useRealtime()
const {
  projects, visibleProjects, activeProjectId, activeProject,
  setActiveProject, fetchProjects, createProject, updateProject, deleteProject,
  resetProjects, projectColorHex,
} = useProjects()
const {
  items: notifications, unreadCount, loading: notifLoading,
  fetchNotifications, markNotificationsRead, resetNotifications,
} = useNotifications()

const mobileMenuOpen = ref(false)
const cmdOpen = ref(false)
const oldPwd = ref('')
const newPwd = ref('')
const pwdErr = ref('')
const pwdSaving = ref(false)

// Space switcher & manager
const spaceMenuOpen = ref(false)
const spaceMenuRef = ref(null)
const spaceDrawerOpen = ref(false)
const editingSpaceId = ref(null)
const spaceSaving = ref(false)
const spaceErr = ref('')
const spaceForm = reactive({ name: '', key_code: '', description: '', color: 'indigo' })

// Notifications popover
const notifOpen = ref(false)
const notifMenuRef = ref(null)

let stopRealtime = null

const pageTitle = computed(() => route.meta.title || '工作台')
const userInitials = computed(() => (user.value?.initials || user.value?.name || 'U').slice(0, 2))
const showNetworkBanner = computed(() => !isOnline.value || sseState.value === 'offline' || sseState.value === 'reconnecting')

const workspaceNav = computed(() => [
  { to: '/dashboard', label: '总览看板', shortLabel: '总览', icon: LayoutDashboard },
  { to: '/tasks', label: '任务看板', shortLabel: '看板', icon: KanbanSquare },
  { to: '/flows', label: '审批中心', shortLabel: '审批', icon: GitPullRequestArrow, badge: todoCount.value },
])
const mobileTabs = computed(() => workspaceNav.value)
const adminNav = [
  { to: '/team', label: '成员与权限', icon: Users },
  { to: '/audit', label: '审计日志', icon: ShieldCheck },
  { to: '/webhooks', label: 'Webhook 集成', icon: Webhook },
  { to: '/automations', label: '自动化规则', icon: Zap },
]

function isActive(path) {
  return route.path === path || route.path.startsWith(path + '/')
}

const toastStyle = computed(() => {
  if (toast.value.type === 'error') {
    return 'background: var(--tb-danger-soft); color: var(--tb-danger); border-color: var(--tb-danger);'
  }
  if (toast.value.type === 'success') {
    return 'background: var(--tb-success-soft); color: var(--tb-success); border-color: var(--tb-success);'
  }
  return 'background: var(--tb-surface-elevated); color: var(--tb-text); border-color: var(--tb-border-strong);'
})

function fmtTime(iso) {
  if (!iso) return ''
  return iso.replace('T', ' ').replace('Z', '')
}

function selectSpace(id) {
  setActiveProject(id)
  spaceMenuOpen.value = false
  mobileMenuOpen.value = false
}

function resetSpaceForm() {
  editingSpaceId.value = null
  spaceErr.value = ''
  Object.assign(spaceForm, { name: '', key_code: '', description: '', color: 'indigo' })
}

function openSpaceManager() {
  spaceMenuOpen.value = false
  mobileMenuOpen.value = false
  resetSpaceForm()
  spaceDrawerOpen.value = true
}

function startEditSpace(p) {
  editingSpaceId.value = p.id
  spaceErr.value = ''
  Object.assign(spaceForm, {
    name: p.name || '',
    key_code: p.key_code || '',
    description: p.description || '',
    color: p.color || 'indigo',
  })
}

async function saveSpace() {
  spaceErr.value = ''
  const name = spaceForm.name.trim()
  const key_code = spaceForm.key_code.trim().toUpperCase()
  if (!name || !key_code) {
    spaceErr.value = '空间名称和标识不能为空'
    return
  }
  spaceSaving.value = true
  try {
    const payload = {
      name,
      key_code,
      description: spaceForm.description.trim(),
      color: spaceForm.color,
    }
    if (editingSpaceId.value) {
      await updateProject(editingSpaceId.value, payload)
      showToast('项目空间已更新', 'success')
    } else {
      const created = await createProject(payload)
      setActiveProject(created.id)
      showToast('项目空间已创建', 'success')
    }
    resetSpaceForm()
  } catch (err) {
    spaceErr.value = err.message || '保存失败'
  } finally {
    spaceSaving.value = false
  }
}

async function toggleArchiveSpace(p) {
  try {
    await updateProject(p.id, { is_archived: !p.is_archived })
    showToast(p.is_archived ? '已取消归档' : '空间已归档', 'success')
  } catch (err) {
    showToast(err.message || '操作失败', 'error')
  }
}

async function removeSpace(p) {
  if (!confirm(`确定删除空间「${p.name}」吗？`)) return
  try {
    await deleteProject(p.id)
    showToast('项目空间已删除', 'success')
  } catch (err) {
    showToast(err.message || '删除失败', 'error')
  }
}

function toggleNotifications() {
  notifOpen.value = !notifOpen.value
  spaceMenuOpen.value = false
  if (notifOpen.value) {
    fetchNotifications()
  }
}

async function markAllRead() {
  try {
    await markNotificationsRead([])
  } catch (err) {
    showToast(err.message || '操作失败', 'error')
  }
}

async function onClickNotif(n) {
  if (!n.is_read) {
    markNotificationsRead([n.id]).catch(() => {})
  }
  notifOpen.value = false
  if (n.link) {
    router.push(n.link)
  }
}

async function onLogout() {
  disconnect()
  resetNotifications()
  resetProjects()
  await logout()
  router.push('/login')
}

async function submitForcePwd() {
  pwdErr.value = ''
  if (newPwd.value.length < 6) {
    pwdErr.value = '新密码至少 6 位'
    return
  }
  pwdSaving.value = true
  try {
    await changePassword(oldPwd.value, newPwd.value)
    oldPwd.value = ''
    newPwd.value = ''
    showToast('密码已更新', 'success')
    await refreshTodoCount()
  } catch (err) {
    pwdErr.value = err.message || '修改失败'
  } finally {
    pwdSaving.value = false
  }
}

function onGlobalKey(e) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    cmdOpen.value = !cmdOpen.value
  } else if (e.key === 'Escape') {
    spaceMenuOpen.value = false
    notifOpen.value = false
  }
}

function onDocClick(e) {
  if (spaceMenuOpen.value && spaceMenuRef.value && !spaceMenuRef.value.contains(e.target)) {
    spaceMenuOpen.value = false
  }
  if (notifOpen.value && notifMenuRef.value && !notifMenuRef.value.contains(e.target)) {
    notifOpen.value = false
  }
}

const isReadyAuthed = computed(() => Boolean(user.value && !user.value.must_change_password))

watch(
  isReadyAuthed,
  (ok) => {
    if (ok) {
      connect()
      refreshTodoCount()
      fetchProjects()
      fetchNotifications()
    } else {
      disconnect()
      resetNotifications()
    }
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener('keydown', onGlobalKey)
  document.addEventListener('click', onDocClick)
  stopRealtime = onEvent((ev) => {
    fetchNotifications()
    const t = ev?.type || ''
    if (t.startsWith('flow.')) refreshTodoCount()
    if (t.startsWith('project.')) fetchProjects()
  })
})

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKey)
  document.removeEventListener('click', onDocClick)
  if (stopRealtime) stopRealtime()
  disconnect()
})
</script>

<style scoped>
.tb-fade-enter-active, .tb-fade-leave-active { transition: opacity 180ms ease; }
.tb-fade-enter-from, .tb-fade-leave-to { opacity: 0; }
.tb-toast-enter-active, .tb-toast-leave-active { transition: all 180ms ease; }
.tb-toast-enter-from, .tb-toast-leave-to { opacity: 0; transform: translateY(8px); }
</style>
