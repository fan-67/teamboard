<template>
  <div class="space-y-4">
    <!-- Top Header: View Mode Tabs + Global Actions -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div
        class="inline-flex p-1 rounded-xl border text-[13px] self-start"
        style="background: var(--tb-surface); border-color: var(--tb-border);"
      >
        <button
          type="button"
          class="px-3.5 py-1.5 rounded-lg whitespace-nowrap cursor-pointer transition-colors flex items-center gap-1.5"
          :style="activeTab === 'calendar'
            ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
            : 'color: var(--tb-text-muted);'"
          @click="activeTab = 'calendar'"
        >
          <CalendarDays class="w-3.5 h-3.5" />
          <span>团队日历</span>
        </button>
        <button
          type="button"
          class="px-3.5 py-1.5 rounded-lg whitespace-nowrap cursor-pointer transition-colors flex items-center gap-1.5"
          :style="activeTab === 'polls'
            ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
            : 'color: var(--tb-text-muted);'"
          @click="activeTab = 'polls'"
        >
          <Vote class="w-3.5 h-3.5" />
          <span>开会时间投票</span>
          <span
            v-if="openPollsCount > 0"
            class="font-mono px-1.5 rounded-full text-[10px]"
            style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
          >{{ openPollsCount }}</span>
        </button>
      </div>

      <div class="flex flex-wrap items-center gap-2 shrink-0">
        <button type="button" class="tb-btn-ghost text-xs sm:text-[13px]" @click="openSubscribeModal">
          <Rss class="w-3.5 h-3.5" />
          <span>订阅日历 (.ics)</span>
        </button>
        <button type="button" class="tb-btn-ghost text-xs sm:text-[13px]" @click="openCreatePoll">
          <Plus class="w-3.5 h-3.5" />
          <span>发起约会投票</span>
        </button>
        <button type="button" class="tb-btn-primary text-xs sm:text-[13px]" @click="openCreateEvent(selectedDate)">
          <Plus class="w-3.5 h-3.5" />
          <span>新建日程</span>
        </button>
      </div>
    </div>

    <!-- ==================== TAB 1: TEAM CALENDAR ==================== -->
    <template v-if="activeTab === 'calendar'">
      <!-- Month Toolbar & Layer Toggles -->
      <div class="tb-card px-4 py-3 sm:px-5 flex flex-col md:flex-row md:items-center justify-between gap-3">
        <div class="flex items-center justify-between sm:justify-start gap-2">
          <div class="flex items-center gap-1">
            <button
              type="button"
              class="tb-btn-ghost !px-2.5 !py-1.5 text-xs"
              aria-label="上个月"
              @click="shiftMonth(-1)"
            >
              <ChevronLeft class="w-3.5 h-3.5" />
              <span class="hidden sm:inline">上月</span>
            </button>
            <button
              type="button"
              class="tb-btn-ghost !px-3 !py-1.5 text-xs"
              @click="jumpToday"
            >今天</button>
            <button
              type="button"
              class="tb-btn-ghost !px-2.5 !py-1.5 text-xs"
              aria-label="下个月"
              @click="shiftMonth(1)"
            >
              <span class="hidden sm:inline">下月</span>
              <ChevronRight class="w-3.5 h-3.5" />
            </button>
          </div>
          <h2 class="text-[15px] sm:text-base font-semibold tracking-tight pl-1 sm:pl-2 tabular-nums">
            {{ currentYear }} 年 {{ currentMonth + 1 }} 月
          </h2>
        </div>

        <!-- 3 Layer Toggle Pills -->
        <div class="flex flex-wrap items-center gap-2">
          <button
            v-for="layer in layerOptions"
            :key="layer.key"
            type="button"
            class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium border cursor-pointer transition-all"
            :style="layers[layer.key]
              ? `background: ${layer.soft}; border-color: color-mix(in srgb, ${layer.color} 35%, transparent); color: ${layer.color};`
              : 'background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted); opacity: 0.7;'"
            @click="layers[layer.key] = !layers[layer.key]"
          >
            <span
              class="w-2 h-2 rounded-full shrink-0"
              :style="`background: ${layers[layer.key] ? layer.color : 'var(--tb-text-muted)'};`"
            />
            <span>{{ layer.label }}</span>
          </button>
        </div>
      </div>

      <!-- Loading State -->
      <div v-if="calendarLoading && !calendarLoaded" class="tb-card py-16 text-center text-[13px]" style="color: var(--tb-text-muted);">
        正在加载团队日历…
      </div>

      <!-- Responsive Calendar Grid + Selected Day Agenda -->
      <div v-else class="grid grid-cols-1 xl:grid-cols-12 gap-4 items-start">
        <!-- 7-Column Month Grid -->
        <div class="xl:col-span-8 tb-card overflow-hidden">
          <!-- Weekday Header (Mon - Sun) -->
          <div class="grid grid-cols-7 border-b text-center text-[11px] sm:text-xs font-medium py-2.5" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
            <div v-for="w in WEEKDAYS" :key="w">周{{ w }}</div>
          </div>

          <!-- Day Cells -->
          <div class="grid grid-cols-7">
            <div
              v-for="(cell, idx) in calendarCells"
              :key="cell.dateKey"
              class="group relative min-h-[68px] sm:min-h-[108px] p-1.5 sm:p-2 border-b border-r cursor-pointer transition-colors flex flex-col gap-1"
              :class="[
                (idx + 1) % 7 === 0 ? '!border-r-0' : '',
                idx >= calendarCells.length - 7 ? '!border-b-0' : '',
              ]"
              :style="dayCellStyle(cell)"
              @click="onClickDayCell(cell)"
            >
              <!-- Day Number Row -->
              <div class="flex items-center justify-between gap-1">
                <span
                  class="inline-flex items-center justify-center w-6 h-6 rounded-full text-xs font-mono tabular-nums transition-colors"
                  :style="cell.isToday
                    ? 'background: var(--tb-accent); color: #ffffff; font-weight: 600;'
                    : cell.inMonth
                      ? 'color: var(--tb-text); font-weight: 500;'
                      : 'color: var(--tb-text-muted); opacity: 0.45;'"
                >{{ cell.day }}</span>
                <button
                  type="button"
                  class="opacity-0 group-hover:opacity-100 focus:opacity-100 p-0.5 rounded hover:bg-[var(--tb-hover)] transition-opacity cursor-pointer hidden sm:inline-flex"
                  style="color: var(--tb-text-muted);"
                  :title="`在 ${cell.dateKey} 新建日程`"
                  @click.stop="openCreateEvent(cell.dateKey)"
                >
                  <Plus class="w-3.5 h-3.5" />
                </button>
              </div>

              <!-- Desktop/Tablet Chips (up to 3) -->
              <div class="hidden sm:flex flex-col gap-1 min-w-0">
                <button
                  v-for="item in cell.items.slice(0, 3)"
                  :key="item.uid"
                  type="button"
                  class="w-full text-left px-1.5 py-0.5 rounded-md text-[11px] leading-tight truncate cursor-pointer transition-opacity hover:opacity-85 flex items-center gap-1"
                  :style="itemChipStyle(item)"
                  :title="itemTooltip(item)"
                  @click.stop="onClickCalendarItem(item, cell.dateKey)"
                >
                  <span class="w-1.5 h-1.5 rounded-full shrink-0" :style="`background: ${itemDotColor(item)};`" />
                  <span class="truncate">{{ item.shortLabel }}</span>
                </button>
                <div
                  v-if="cell.items.length > 3"
                  class="px-1 text-[10px] font-mono font-medium"
                  style="color: var(--tb-text-muted);"
                >
                  +{{ cell.items.length - 3 }} 项
                </div>
              </div>

              <!-- Mobile Compact Dot Indicators -->
              <div v-if="cell.items.length > 0" class="flex sm:hidden flex-wrap items-center gap-1 mt-auto pt-0.5">
                <span
                  v-for="item in cell.items.slice(0, 4)"
                  :key="item.uid"
                  class="w-1.5 h-1.5 rounded-full"
                  :style="`background: ${itemDotColor(item)};`"
                />
                <span v-if="cell.items.length > 4" class="text-[9px] font-mono leading-none" style="color: var(--tb-text-muted);">+</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Selected Day Agenda Panel (below grid on mobile/tablet, alongside on xl) -->
        <aside class="xl:col-span-4 tb-card p-4 sm:p-5 space-y-4">
          <div class="flex items-center justify-between gap-2 pb-3 border-b" style="border-color: var(--tb-border);">
            <div class="min-w-0">
              <div class="text-xs font-mono" style="color: var(--tb-text-muted);">{{ selectedDateWeekday }}</div>
              <h3 class="text-[15px] font-semibold tracking-tight flex items-center gap-2 mt-0.5">
                <span>{{ selectedDateLabel }}</span>
                <span
                  v-if="selectedDate === todayKey"
                  class="text-[10px] font-medium px-2 py-0.5 rounded-full"
                  style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                >今天</span>
              </h3>
            </div>
            <button
              type="button"
              class="tb-btn-ghost !px-2.5 !py-1.5 text-xs shrink-0"
              @click="openCreateEvent(selectedDate)"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>加日程</span>
            </button>
          </div>

          <div v-if="selectedDayItems.length === 0" class="py-8 text-center space-y-2.5">
            <div class="w-10 h-10 rounded-xl mx-auto flex items-center justify-center" style="background: var(--tb-subtle); color: var(--tb-text-muted);">
              <CalendarDays class="w-5 h-5" />
            </div>
            <div class="text-xs" style="color: var(--tb-text-muted);">当日暂无日程、任务截止或请假记录</div>
            <button
              type="button"
              class="tb-btn-ghost !py-1.5 !px-3 text-xs"
              @click="openCreateEvent(selectedDate)"
            >
              <Plus class="w-3.5 h-3.5" />在此日新建日程
            </button>
          </div>

          <div v-else class="space-y-2.5 max-h-[460px] overflow-y-auto pr-0.5">
            <button
              v-for="item in selectedDayItems"
              :key="item.uid"
              type="button"
              class="w-full text-left p-3 rounded-xl border cursor-pointer transition-colors hover:bg-[var(--tb-subtle)] space-y-1.5"
              style="border-color: var(--tb-border); background: var(--tb-bg);"
              @click="onClickCalendarItem(item, selectedDate)"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-[10px] font-medium px-2 py-0.5 rounded-full" :style="itemChipStyle(item)">
                  {{ itemKindLabel(item) }}
                </span>
                <span class="text-[11px] font-mono" style="color: var(--tb-text-muted);">
                  {{ itemTimeLabel(item) }}
                </span>
              </div>
              <div class="text-[13px] font-medium leading-snug">{{ item.title }}</div>
              <div v-if="item.meta" class="text-[11px] flex items-center gap-1.5 truncate" style="color: var(--tb-text-muted);">
                <MapPin v-if="item.kind === 'event' && item.raw.location" class="w-3 h-3 shrink-0" />
                <span class="truncate">{{ item.meta }}</span>
              </div>
            </button>
          </div>
        </aside>
      </div>
    </template>

    <!-- ==================== TAB 2: MEETING TIME POLLS ==================== -->
    <template v-else>
      <!-- Poll Filter Row -->
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="inline-flex p-0.5 rounded-lg border text-xs" style="background: var(--tb-surface); border-color: var(--tb-border);">
          <button
            v-for="f in pollFilters"
            :key="f.key"
            type="button"
            class="px-3 py-1 rounded-md cursor-pointer transition-colors"
            :style="pollFilter === f.key
              ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
              : 'color: var(--tb-text-muted);'"
            @click="pollFilter = f.key"
          >
            {{ f.label }}
          </button>
        </div>
        <span class="text-xs" style="color: var(--tb-text-muted);">点击时间段即可标记或取消「我有空」</span>
      </div>

      <div v-if="pollsLoading && !pollsLoaded" class="tb-card py-14 text-center text-[13px]" style="color: var(--tb-text-muted);">
        正在加载会议时间投票…
      </div>

      <div v-else-if="filteredPolls.length === 0" class="tb-card py-14 px-4 text-center space-y-3">
        <div class="w-12 h-12 rounded-2xl mx-auto flex items-center justify-center" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">
          <Vote class="w-6 h-6" />
        </div>
        <div class="space-y-1">
          <div class="text-sm font-medium">暂无开会时间投票</div>
          <p class="text-xs" style="color: var(--tb-text-muted);">发起一个轻量投票，收集团队成员的空闲时间并一键定档。</p>
        </div>
        <button type="button" class="tb-btn-primary text-xs" @click="openCreatePoll">
          <Plus class="w-3.5 h-3.5" />发起约会投票
        </button>
      </div>

      <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-4">
        <article
          v-for="poll in filteredPolls"
          :key="poll.id"
          class="tb-card p-5 space-y-4 flex flex-col justify-between"
        >
          <div class="space-y-3">
            <!-- Poll Card Header -->
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <h3 class="text-[15px] font-semibold tracking-tight">{{ poll.title }}</h3>
                  <span class="text-[11px] font-medium px-2 py-0.5 rounded-full" :style="pollStatusStyle(poll.status)">
                    {{ pollStatusLabel(poll.status) }}
                  </span>
                </div>
                <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs" style="color: var(--tb-text-muted);">
                  <span v-if="poll.location" class="inline-flex items-center gap-1">
                    <MapPin class="w-3.5 h-3.5 shrink-0" />{{ poll.location }}
                  </span>
                  <span class="inline-flex items-center gap-1">
                    <Users class="w-3.5 h-3.5 shrink-0" />{{ pollVoterCount(poll) }} 人已参与
                  </span>
                  <span>发起人：{{ poll.creator_name || '成员' }}</span>
                </div>
              </div>

              <button
                v-if="canManagePoll(poll)"
                type="button"
                class="p-1.5 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-danger-soft)] shrink-0"
                style="color: var(--tb-text-muted);"
                title="删除投票"
                @click="deletePoll(poll)"
              >
                <Trash2 class="w-4 h-4" />
              </button>
            </div>

            <p v-if="poll.description" class="text-xs leading-relaxed" style="color: var(--tb-text-secondary);">
              {{ poll.description }}
            </p>

            <!-- Candidate Slots Heatmap -->
            <div class="space-y-2.5 pt-1">
              <div
                v-for="slot in poll.slots"
                :key="slot.id"
                class="rounded-xl border p-3 transition-all relative overflow-hidden"
                :class="poll.status === 'open' ? 'cursor-pointer hover:border-[var(--tb-accent)]' : ''"
                :style="slotCardStyle(poll, slot)"
                @click="poll.status === 'open' && toggleVote(poll, slot.id)"
              >
                <!-- Heatmap Fill Bar -->
                <div
                  class="absolute inset-y-0 left-0 transition-all duration-300 pointer-events-none"
                  :style="slotHeatmapBarStyle(poll, slot)"
                />

                <div class="relative z-10 space-y-2">
                  <div class="flex flex-wrap items-center justify-between gap-2">
                    <div class="flex items-center gap-2 min-w-0">
                      <!-- Check Indicator -->
                      <span
                        class="w-5 h-5 rounded-md border flex items-center justify-center shrink-0 transition-colors"
                        :style="hasUserVoted(poll, slot.id)
                          ? 'background: var(--tb-accent); border-color: var(--tb-accent); color: #ffffff;'
                          : 'background: var(--tb-surface); border-color: var(--tb-border-strong); color: transparent;'"
                      >
                        <Check class="w-3.5 h-3.5" />
                      </span>
                      <div class="min-w-0">
                        <div class="text-[13px] font-medium truncate">
                          {{ slot.label || formatSlotRange(slot) }}
                        </div>
                        <div v-if="slot.label" class="text-[11px] font-mono" style="color: var(--tb-text-muted);">
                          {{ formatSlotRange(slot) }}
                        </div>
                      </div>
                    </div>

                    <div class="flex items-center gap-1.5 shrink-0">
                      <span
                        v-if="poll.status === 'scheduled' && poll.scheduled_slot_id === slot.id"
                        class="inline-flex items-center gap-1 text-[11px] font-medium px-2 py-0.5 rounded-full"
                        style="background: var(--tb-success-soft); color: var(--tb-success);"
                      >
                        <Check class="w-3 h-3" />已定档
                      </span>
                      <span
                        v-else-if="isBestSlot(poll, slot)"
                        class="inline-flex items-center gap-1 text-[11px] font-medium px-2 py-0.5 rounded-full"
                        style="background: var(--tb-success-soft); color: var(--tb-success);"
                      >
                        <Sparkles class="w-3 h-3" />最佳时段
                      </span>

                      <span class="text-xs font-mono font-medium tabular-nums px-1.5" style="color: var(--tb-text-secondary);">
                        {{ slotVoters(poll, slot.id).length }} 票
                      </span>

                      <button
                        v-if="poll.status === 'open' && canManagePoll(poll)"
                        type="button"
                        class="px-2.5 py-1 rounded-lg text-[11px] font-medium border cursor-pointer transition-colors hover:opacity-90"
                        style="background: var(--tb-surface); border-color: var(--tb-border-strong); color: var(--tb-text);"
                        :disabled="finalizingSlotId === slot.id"
                        @click.stop="finalizePoll(poll, slot.id)"
                      >
                        {{ finalizingSlotId === slot.id ? '定档中…' : '定档此时间' }}
                      </button>
                    </div>
                  </div>

                  <!-- Voter Pills -->
                  <div v-if="slotVoters(poll, slot.id).length > 0" class="flex flex-wrap items-center gap-1 pl-7">
                    <span
                      v-for="voterName in slotVoters(poll, slot.id)"
                      :key="voterName"
                      class="text-[11px] px-2 py-0.5 rounded-full border"
                      :style="voterName === user?.name
                        ? 'background: var(--tb-accent-soft); border-color: color-mix(in srgb, var(--tb-accent) 35%, transparent); color: var(--tb-accent-text); font-weight: 500;'
                        : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
                    >
                      {{ voterName }}
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <div v-if="poll.status === 'open'" class="pt-2 border-t flex items-center justify-between text-[11px]" style="border-color: var(--tb-border); color: var(--tb-text-muted);">
            <span>点击时段切换你的空闲状态，自动保存</span>
            <span v-if="votingPollId === poll.id">保存中…</span>
          </div>
        </article>
      </div>
    </template>

    <!-- ==================== EVENT SLIDE DRAWER ==================== -->
    <SlideDrawer
      :open="eventDrawerOpen"
      :subtitle="editingEventId ? (canEditActiveEvent ? '编辑日程' : '日程详情') : '团队日历'"
      :title="editingEventId ? (eventForm.title || '日程详情') : '新建团队日程'"
      @close="eventDrawerOpen = false"
    >
      <form id="tb-event-form" class="space-y-4" @submit.prevent="submitEvent">
        <div
          v-if="editingEventId && !canEditActiveEvent"
          class="text-xs px-3 py-2 rounded-lg border"
          style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);"
        >
          仅日程创建人或管理员可修改或删除此日程。
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            日程标题 <span style="color: var(--tb-danger);">*</span>
          </label>
          <input
            v-model="eventForm.title"
            type="text"
            class="tb-input"
            placeholder="例如：周例会 / 版本发布评审"
            :disabled="!canEditActiveEvent"
            required
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">日程类型</label>
            <select v-model="eventForm.event_type" class="tb-input" :disabled="!canEditActiveEvent">
              <option value="meeting">团队会议</option>
              <option value="milestone">项目里程碑</option>
              <option value="leave">请假 / 调休</option>
              <option value="other">其他日程</option>
            </select>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">所属空间</label>
            <select v-model.number="eventForm.project_id" class="tb-input" :disabled="!canEditActiveEvent">
              <option :value="0">全部空间（全局）</option>
              <option v-for="p in visibleProjects" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
          </div>
        </div>

        <label class="inline-flex items-center gap-2 text-xs font-medium cursor-pointer select-none" style="color: var(--tb-text-secondary);">
          <input
            v-model="eventForm.all_day"
            type="checkbox"
            class="rounded accent-[var(--tb-accent)]"
            :disabled="!canEditActiveEvent"
          />
          <span>全天日程</span>
        </label>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">开始日期</label>
            <input v-model="eventForm.start_date" type="date" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
          <div v-if="!eventForm.all_day" class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">开始时间</label>
            <input v-model="eventForm.start_hm" type="time" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
          <div v-else class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">结束日期</label>
            <input v-model="eventForm.end_date" type="date" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
        </div>

        <div v-if="!eventForm.all_day" class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">结束日期</label>
            <input v-model="eventForm.end_date" type="date" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">结束时间</label>
            <input v-model="eventForm.end_hm" type="time" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">地点 / 会议链接</label>
          <input
            v-model="eventForm.location"
            type="text"
            class="tb-input"
            placeholder="例如：3F 会议室 / 腾讯会议链接"
            :disabled="!canEditActiveEvent"
          />
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">日程说明</label>
          <textarea
            v-model="eventForm.description"
            rows="3"
            class="tb-input resize-none"
            placeholder="会议议程、参会说明或备注…"
            :disabled="!canEditActiveEvent"
          />
        </div>

        <div
          v-if="editingEventObj"
          class="text-[11px] pt-2 border-t flex items-center justify-between"
          style="border-color: var(--tb-border); color: var(--tb-text-muted);"
        >
          <span>创建人：{{ editingEventObj.creator_name || '成员' }}</span>
          <span v-if="editingEventObj.created_at" class="font-mono">{{ editingEventObj.created_at.slice(0, 10) }}</span>
        </div>

        <p v-if="eventFormErr" class="text-xs px-3 py-2 rounded-lg" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
          {{ eventFormErr }}
        </p>
      </form>

      <template #footer>
        <div class="w-full flex items-center justify-between gap-2">
          <div>
            <template v-if="editingEventId && canEditActiveEvent">
              <button
                v-if="!confirmDeleteEvent"
                type="button"
                class="tb-btn-danger text-xs"
                :disabled="eventSaving"
                @click="confirmDeleteEvent = true"
              >
                <Trash2 class="w-3.5 h-3.5" />删除
              </button>
              <button
                v-else
                type="button"
                class="tb-btn-danger text-xs"
                :disabled="eventSaving"
                @click="removeEvent"
              >
                确认删除此日程
              </button>
            </template>
          </div>
          <div class="flex items-center gap-2">
            <button type="button" class="tb-btn-ghost text-xs" @click="eventDrawerOpen = false">
              {{ canEditActiveEvent ? '取消' : '关闭' }}
            </button>
            <button
              v-if="canEditActiveEvent"
              type="submit"
              form="tb-event-form"
              class="tb-btn-primary text-xs"
              :disabled="eventSaving"
            >
              {{ eventSaving ? '保存中…' : (editingEventId ? '保存修改' : '创建日程') }}
            </button>
          </div>
        </div>
      </template>
    </SlideDrawer>

    <!-- ==================== CREATE POLL SLIDE DRAWER ==================== -->
    <SlideDrawer
      :open="pollDrawerOpen"
      subtitle="开会时间投票"
      title="发起约会投票"
      @close="pollDrawerOpen = false"
    >
      <form id="tb-poll-form" class="space-y-4" @submit.prevent="submitPoll">
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            会议主题 <span style="color: var(--tb-danger);">*</span>
          </label>
          <input
            v-model="pollForm.title"
            type="text"
            class="tb-input"
            placeholder="例如：Q1 需求对齐会"
            required
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">地点 / 会议形式</label>
            <input
              v-model="pollForm.location"
              type="text"
              class="tb-input"
              placeholder="会议室或线上链接"
            />
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">所属空间</label>
            <select v-model.number="pollForm.project_id" class="tb-input">
              <option :value="0">全部空间（全局）</option>
              <option v-for="p in visibleProjects" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
          </div>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">会议议程 / 说明</label>
          <textarea
            v-model="pollForm.description"
            rows="2"
            class="tb-input resize-none"
            placeholder="补充会议背景或前置准备…"
          />
        </div>

        <!-- Dynamic Candidate Slots -->
        <div class="space-y-2.5 pt-1">
          <div class="flex items-center justify-between">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              候选时间段 <span style="color: var(--tb-danger);">*</span>
            </label>
            <button
              type="button"
              class="inline-flex items-center gap-1 text-xs font-medium cursor-pointer hover:opacity-80"
              style="color: var(--tb-accent-text);"
              @click="addPollSlot"
            >
              <Plus class="w-3.5 h-3.5" />添加候选时段
            </button>
          </div>

          <div class="space-y-2.5">
            <div
              v-for="(slot, idx) in pollForm.slots"
              :key="idx"
              class="p-3 rounded-xl border space-y-2"
              style="background: var(--tb-bg); border-color: var(--tb-border);"
            >
              <div class="flex items-center justify-between gap-2">
                <span class="text-[11px] font-mono font-medium" style="color: var(--tb-text-muted);">
                  候选时段 #{{ idx + 1 }}
                </span>
                <button
                  v-if="pollForm.slots.length > 1"
                  type="button"
                  class="p-1 rounded hover:bg-[var(--tb-danger-soft)] cursor-pointer"
                  style="color: var(--tb-text-muted);"
                  title="移除此时段"
                  @click="removePollSlot(idx)"
                >
                  <Trash2 class="w-3.5 h-3.5" />
                </button>
              </div>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-2">
                <input v-model="slot.date" type="date" class="tb-input !py-1.5 text-xs" required />
                <input v-model="slot.start_hm" type="time" class="tb-input !py-1.5 text-xs" required />
                <input v-model="slot.end_hm" type="time" class="tb-input !py-1.5 text-xs" required />
              </div>
              <input
                v-model="slot.label"
                type="text"
                class="tb-input !py-1.5 text-xs"
                placeholder="可选时段备注（留空自动生成，如 周二上午）"
              />
            </div>
          </div>
        </div>

        <p v-if="pollFormErr" class="text-xs px-3 py-2 rounded-lg" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
          {{ pollFormErr }}
        </p>
      </form>

      <template #footer>
        <button type="button" class="tb-btn-ghost text-xs" @click="pollDrawerOpen = false">取消</button>
        <button
          type="submit"
          form="tb-poll-form"
          class="tb-btn-primary text-xs"
          :disabled="pollSaving"
        >
          {{ pollSaving ? '创建中…' : '发布投票' }}
        </button>
      </template>
    </SlideDrawer>

    <!-- ==================== .ICS SUBSCRIPTION MODAL ==================== -->
    <Teleport to="body">
      <Transition name="tb-fade">
        <div
          v-if="icsOpen"
          class="fixed inset-0 z-50 flex items-end sm:items-center justify-center sm:p-4 bg-black/35 backdrop-blur-[2px]"
          @mousedown.self="icsOpen = false"
        >
          <div
            class="w-full sm:max-w-lg max-h-[90vh] flex flex-col rounded-t-2xl sm:rounded-2xl border shadow-2xl overflow-hidden"
            style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong); color: var(--tb-text);"
            role="dialog"
            aria-modal="true"
            aria-label="订阅团队日历 (.ics)"
          >
            <!-- Modal Header -->
            <div class="flex items-center justify-between gap-3 px-5 sm:px-6 py-4 border-b shrink-0" style="border-color: var(--tb-border);">
              <div class="flex items-center gap-2.5 min-w-0">
                <div class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">
                  <Rss class="w-4 h-4" />
                </div>
                <div class="min-w-0">
                  <h2 class="text-[15px] font-semibold truncate">订阅团队日历 (.ics)</h2>
                  <p class="text-xs truncate" style="color: var(--tb-text-muted);">同步团队日程、任务截止与请假安排到系统日历</p>
                </div>
              </div>
              <button
                type="button"
                class="p-2 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-subtle)] shrink-0"
                style="color: var(--tb-text-muted);"
                aria-label="关闭订阅弹窗"
                @click="icsOpen = false"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Modal Body -->
            <div class="flex-1 overflow-y-auto p-5 sm:p-6 space-y-4">
              <div v-if="icsLoading" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">
                正在获取专属订阅链接…
              </div>
              <div
                v-else-if="icsErr"
                class="rounded-xl border p-3.5 text-xs flex items-center justify-between gap-3"
                style="background: var(--tb-danger-soft); border-color: var(--tb-danger); color: var(--tb-danger);"
              >
                <span>{{ icsErr }}</span>
                <button type="button" class="underline cursor-pointer shrink-0" @click="loadFeedUrl">重试</button>
              </div>
              <template v-else>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">个人专属订阅地址（请勿泄露给外部人员）</label>
                  <div class="flex items-center gap-2">
                    <input
                      ref="icsInputRef"
                      :value="icsUrl"
                      type="text"
                      readonly
                      class="tb-input font-mono text-xs select-all"
                      @focus="$event.target.select()"
                    />
                    <button
                      type="button"
                      class="tb-btn-primary text-xs shrink-0"
                      :disabled="!icsUrl"
                      @click="copyFeedUrl"
                    >
                      <Check v-if="icsCopied" class="w-3.5 h-3.5" />
                      <Copy v-else class="w-3.5 h-3.5" />
                      <span>{{ icsCopied ? '已复制' : '复制订阅链接' }}</span>
                    </button>
                  </div>
                </div>

                <!-- Client Setup Guide -->
                <div class="rounded-xl border p-4 space-y-2.5 text-xs" style="background: var(--tb-bg); border-color: var(--tb-border);">
                  <div class="font-semibold" style="color: var(--tb-text);">客户端订阅指南</div>
                  <div class="space-y-2" style="color: var(--tb-text-secondary);">
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">iOS / iPadOS：</span>
                      打开「设置 → 日历 → 账户 → 添加账户 → 其他 → 添加已订阅的日历」，粘贴上方链接。
                    </div>
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">macOS 日历：</span>
                      菜单栏点击「文件 → 新建日历订阅」，粘贴上方链接并选择自动刷新频率。
                    </div>
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">Android / Google 日历：</span>
                      在网页端 Google Calendar 左侧「其他日历 + → 通过网址添加」，粘贴链接后手机端自动同步。
                    </div>
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">Outlook：</span>
                      进入日历视图「添加日历 → 从 Web 订阅」，粘贴上方链接并命名保存。
                    </div>
                  </div>
                </div>
              </template>
            </div>
          </div>
        </div>
      </Transition>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import {
  CalendarDays, Vote, Rss, Plus, ChevronLeft, ChevronRight,
  MapPin, Users, Check, Sparkles, Trash2, Copy, X,
} from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'
import { useRealtime } from '../stores/realtime'

const WEEKDAYS = ['一', '二', '三', '四', '五', '六', '日']

const router = useRouter()
const { user, showToast } = useAuth()
const { visibleProjects, activeProjectId } = useProjects()
const { onEvent } = useRealtime()

// View tabs
const activeTab = ref('calendar')

// Date helpers
function pad2(n) {
  return String(n).padStart(2, '0')
}

function formatDateKey(date) {
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`
}

function extractDateKey(str) {
  if (!str) return ''
  const s = String(str).trim()
  const m = s.match(/^(\d{4}-\d{2}-\d{2})/)
  if (m) return m[1]
  const d = new Date(s)
  if (Number.isNaN(d.getTime())) return ''
  return formatDateKey(d)
}

function extractTimeHm(str, fallback = '09:00') {
  if (!str) return fallback
  const m = String(str).match(/[T\s](\d{2}:\d{2})/)
  return m ? m[1] : fallback
}

function parseDateKey(key) {
  const [y, m, d] = key.split('-').map(Number)
  return new Date(y, (m || 1) - 1, d || 1)
}

function expandDateRange(startKey, endKey, maxDays = 60) {
  if (!startKey) return []
  const end = endKey && endKey >= startKey ? endKey : startKey
  const result = []
  const cur = parseDateKey(startKey)
  const last = parseDateKey(end)
  for (let i = 0; i < maxDays && cur <= last; i++) {
    result.push(formatDateKey(cur))
    cur.setDate(cur.getDate() + 1)
  }
  return result
}

const todayDate = new Date()
const todayKey = formatDateKey(todayDate)
const currentYear = ref(todayDate.getFullYear())
const currentMonth = ref(todayDate.getMonth())
const selectedDate = ref(todayKey)

// Layer toggles
const layers = reactive({
  tasks: true,
  events: true,
  leaves: true,
})

const layerOptions = [
  { key: 'tasks', label: '任务截止', color: 'var(--tb-info)', soft: 'var(--tb-info-soft)' },
  { key: 'events', label: '团队日程', color: 'var(--tb-accent)', soft: 'var(--tb-accent-soft)' },
  { key: 'leaves', label: '请假审批', color: 'var(--tb-warning)', soft: 'var(--tb-warning-soft)' },
]

// Calendar data
const events = ref([])
const tasks = ref([])
const leaves = ref([])
const calendarLoading = ref(false)
const calendarLoaded = ref(false)

async function loadCalendar() {
  calendarLoading.value = true
  try {
    const query = activeProjectId.value > 0 ? `?project_id=${activeProjectId.value}` : ''
    const data = await apiFetch(`/calendar/overview${query}`)
    events.value = Array.isArray(data?.events) ? data.events : []
    tasks.value = Array.isArray(data?.tasks) ? data.tasks : []
    leaves.value = Array.isArray(data?.leaves) ? data.leaves : []
    calendarLoaded.value = true
  } catch (err) {
    showToast(err.message || '加载日历失败', 'error')
  } finally {
    calendarLoading.value = false
  }
}

// Build map dateKey -> items[]
const itemsByDate = computed(() => {
  const map = new Map()
  const push = (dateKey, item) => {
    if (!dateKey) return
    if (!map.has(dateKey)) map.set(dateKey, [])
    map.get(dateKey).push(item)
  }

  if (layers.events) {
    for (const ev of events.value) {
      const startKey = extractDateKey(ev.start_time)
      const endKey = extractDateKey(ev.end_time) || startKey
      const timePrefix = ev.all_day ? '' : extractTimeHm(ev.start_time, '')
      const metaParts = []
      if (ev.location) metaParts.push(ev.location)
      if (ev.creator_name) metaParts.push(`发起人：${ev.creator_name}`)
      const item = {
        uid: `ev-${ev.id}`,
        kind: 'event',
        eventType: ev.event_type || 'other',
        title: ev.title,
        shortLabel: timePrefix ? `${timePrefix} ${ev.title}` : ev.title,
        meta: metaParts.join(' · '),
        raw: ev,
      }
      for (const dKey of expandDateRange(startKey, endKey)) {
        push(dKey, item)
      }
    }
  }

  if (layers.tasks) {
    for (const t of tasks.value) {
      const dueKey = extractDateKey(t.due_date)
      if (!dueKey) continue
      const metaParts = []
      if (t.assignee) metaParts.push(`负责人：${t.assignee}`)
      if (t.status) metaParts.push(t.status === 'done' ? '已完成' : t.status === 'doing' ? '进行中' : '待处理')
      push(dueKey, {
        uid: `task-${t.id}`,
        kind: 'task',
        title: t.title,
        shortLabel: `TB-${t.id} ${t.title}`,
        meta: metaParts.join(' · '),
        raw: t,
      })
    }
  }

  if (layers.leaves) {
    for (const lv of leaves.value) {
      const startKey = extractDateKey(lv.start_date)
      const endKey = extractDateKey(lv.end_date) || startKey
      const applicant = lv.applicant_name || '成员'
      const item = {
        uid: `leave-${lv.id}`,
        kind: 'leave',
        title: lv.title ? `${applicant} · ${lv.title}` : `${applicant} 请假`,
        shortLabel: `${applicant} 请假`,
        meta: startKey === endKey ? startKey : `${startKey} 至 ${endKey}`,
        raw: lv,
      }
      for (const dKey of expandDateRange(startKey, endKey)) {
        push(dKey, item)
      }
    }
  }

  return map
})

// Month Grid Cells (Monday - Sunday)
const calendarCells = computed(() => {
  const year = currentYear.value
  const month = currentMonth.value
  const firstOfMonth = new Date(year, month, 1)
  const lastOfMonth = new Date(year, month + 1, 0)

  // Convert JS getDay() (0=Sun..6=Sat) to Mon=0..Sun=6
  const startOffset = (firstOfMonth.getDay() + 6) % 7
  const gridStart = new Date(year, month, 1 - startOffset)

  const endOffset = 6 - ((lastOfMonth.getDay() + 6) % 7)
  const gridEnd = new Date(year, month + 1, lastOfMonth.getDate() + endOffset)

  const cells = []
  const cursor = new Date(gridStart)
  while (cursor <= gridEnd) {
    const dateKey = formatDateKey(cursor)
    cells.push({
      dateKey,
      day: cursor.getDate(),
      inMonth: cursor.getMonth() === month,
      isToday: dateKey === todayKey,
      items: itemsByDate.value.get(dateKey) || [],
    })
    cursor.setDate(cursor.getDate() + 1)
  }
  return cells
})

const selectedDayItems = computed(() => itemsByDate.value.get(selectedDate.value) || [])

const selectedDateLabel = computed(() => {
  const d = parseDateKey(selectedDate.value)
  return `${d.getFullYear()} 年 ${d.getMonth() + 1} 月 ${d.getDate()} 日`
})

const selectedDateWeekday = computed(() => {
  const d = parseDateKey(selectedDate.value)
  const idx = (d.getDay() + 6) % 7
  return `星期${WEEKDAYS[idx]}`
})

function shiftMonth(delta) {
  const d = new Date(currentYear.value, currentMonth.value + delta, 1)
  currentYear.value = d.getFullYear()
  currentMonth.value = d.getMonth()
}

function jumpToday() {
  const now = new Date()
  currentYear.value = now.getFullYear()
  currentMonth.value = now.getMonth()
  selectedDate.value = formatDateKey(now)
}

function dayCellStyle(cell) {
  const isSelected = selectedDate.value === cell.dateKey
  if (isSelected) {
    return 'border-color: var(--tb-border); background: color-mix(in srgb, var(--tb-accent-soft) 52%, var(--tb-surface)); box-shadow: inset 0 0 0 1.5px var(--tb-accent);'
  }
  if (!cell.inMonth) {
    return 'border-color: var(--tb-border); background: color-mix(in srgb, var(--tb-subtle) 55%, var(--tb-surface));'
  }
  return 'border-color: var(--tb-border); background: var(--tb-surface);'
}

function itemDotColor(item) {
  if (item.kind === 'task') return 'var(--tb-info)'
  if (item.kind === 'leave') return 'var(--tb-warning)'
  if (item.eventType === 'milestone') return 'var(--tb-success)'
  if (item.eventType === 'leave') return 'var(--tb-warning)'
  return 'var(--tb-accent)'
}

function itemChipStyle(item) {
  if (item.kind === 'task') {
    return 'background: var(--tb-info-soft); color: var(--tb-info);'
  }
  if (item.kind === 'leave' || item.eventType === 'leave') {
    return 'background: var(--tb-warning-soft); color: var(--tb-warning);'
  }
  if (item.eventType === 'milestone') {
    return 'background: var(--tb-success-soft); color: var(--tb-success);'
  }
  return 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
}

function itemKindLabel(item) {
  if (item.kind === 'task') return '任务截止'
  if (item.kind === 'leave') return '请假审批'
  if (item.eventType === 'meeting') return '团队会议'
  if (item.eventType === 'milestone') return '里程碑'
  if (item.eventType === 'leave') return '请假'
  return '日程'
}

function itemTimeLabel(item) {
  if (item.kind === 'task') return '截止日'
  if (item.kind === 'leave') return '全天'
  const ev = item.raw
  if (ev.all_day) return '全天'
  const s = extractTimeHm(ev.start_time, '')
  const e = extractTimeHm(ev.end_time, '')
  if (s && e) return `${s} - ${e}`
  return s || '全天'
}

function itemTooltip(item) {
  return `${itemKindLabel(item)}：${item.title}${item.meta ? ` (${item.meta})` : ''}`
}

function onClickDayCell(cell) {
  selectedDate.value = cell.dateKey
  if (!cell.inMonth) {
    const d = parseDateKey(cell.dateKey)
    currentYear.value = d.getFullYear()
    currentMonth.value = d.getMonth()
  }
  if (cell.items.length === 0) {
    openCreateEvent(cell.dateKey)
  }
}

function onClickCalendarItem(item, dateKey) {
  if (dateKey) selectedDate.value = dateKey
  if (item.kind === 'task') {
    router.push('/tasks')
    return
  }
  if (item.kind === 'event') {
    openEditEvent(item.raw)
    return
  }
  if (item.kind === 'leave') {
    showToast(`${item.title}（${item.meta || '已批准'}）`, 'info')
  }
}

// ==================== EVENT SLIDE DRAWER ====================
const eventDrawerOpen = ref(false)
const editingEventId = ref(null)
const editingEventObj = ref(null)
const eventSaving = ref(false)
const eventFormErr = ref('')
const confirmDeleteEvent = ref(false)

const eventForm = reactive({
  title: '',
  event_type: 'meeting',
  project_id: 0,
  all_day: false,
  start_date: todayKey,
  start_hm: '10:00',
  end_date: todayKey,
  end_hm: '11:00',
  location: '',
  description: '',
})

const canEditActiveEvent = computed(() => {
  if (!editingEventId.value) return true
  const ev = editingEventObj.value
  const u = user.value
  if (!ev || !u) return false
  return Boolean(u.is_admin || ev.creator_id === u.id)
})

function openCreateEvent(dateKey) {
  const targetDate = dateKey || selectedDate.value || todayKey
  editingEventId.value = null
  editingEventObj.value = null
  confirmDeleteEvent.value = false
  eventFormErr.value = ''
  eventForm.title = ''
  eventForm.event_type = 'meeting'
  eventForm.project_id = activeProjectId.value > 0 ? activeProjectId.value : 0
  eventForm.all_day = false
  eventForm.start_date = targetDate
  eventForm.start_hm = '10:00'
  eventForm.end_date = targetDate
  eventForm.end_hm = '11:00'
  eventForm.location = ''
  eventForm.description = ''
  eventDrawerOpen.value = true
}

function openEditEvent(ev) {
  editingEventId.value = ev.id
  editingEventObj.value = ev
  confirmDeleteEvent.value = false
  eventFormErr.value = ''
  const sDate = extractDateKey(ev.start_time) || todayKey
  const eDate = extractDateKey(ev.end_time) || sDate
  eventForm.title = ev.title || ''
  eventForm.event_type = ev.event_type || 'other'
  eventForm.project_id = Number(ev.project_id) || 0
  eventForm.all_day = Boolean(ev.all_day)
  eventForm.start_date = sDate
  eventForm.start_hm = extractTimeHm(ev.start_time, '09:00')
  eventForm.end_date = eDate
  eventForm.end_hm = extractTimeHm(ev.end_time, '10:00')
  eventForm.location = ev.location || ''
  eventForm.description = ev.description || ''
  eventDrawerOpen.value = true
}

async function submitEvent() {
  eventFormErr.value = ''
  if (!eventForm.title.trim()) {
    eventFormErr.value = '请填写日程标题'
    return
  }
  const sDate = eventForm.start_date
  const eDate = eventForm.end_date || sDate
  if (eDate < sDate) {
    eventFormErr.value = '结束日期不能早于开始日期'
    return
  }
  const startTime = eventForm.all_day
    ? `${sDate}T00:00:00`
    : `${sDate}T${eventForm.start_hm || '09:00'}:00`
  const endTime = eventForm.all_day
    ? `${eDate}T23:59:59`
    : `${eDate}T${eventForm.end_hm || '10:00'}:00`

  if (!eventForm.all_day && endTime <= startTime) {
    eventFormErr.value = '结束时间必须晚于开始时间'
    return
  }

  const payload = {
    project_id: Number(eventForm.project_id) || 0,
    title: eventForm.title.trim(),
    description: eventForm.description.trim(),
    event_type: eventForm.event_type,
    start_time: startTime,
    end_time: endTime,
    all_day: Boolean(eventForm.all_day),
    location: eventForm.location.trim(),
  }

  eventSaving.value = true
  try {
    if (editingEventId.value) {
      await apiFetch(`/calendar/events/${editingEventId.value}`, { method: 'PUT', body: payload })
      showToast('日程已更新', 'success')
    } else {
      await apiFetch('/calendar/events', { method: 'POST', body: payload })
      showToast('日程已创建', 'success')
    }
    eventDrawerOpen.value = false
    await loadCalendar()
  } catch (err) {
    eventFormErr.value = err.message || '保存日程失败'
  } finally {
    eventSaving.value = false
  }
}

async function removeEvent() {
  if (!editingEventId.value) return
  eventSaving.value = true
  try {
    await apiFetch(`/calendar/events/${editingEventId.value}`, { method: 'DELETE' })
    showToast('日程已删除', 'success')
    eventDrawerOpen.value = false
    await loadCalendar()
  } catch (err) {
    eventFormErr.value = err.message || '删除失败'
  } finally {
    eventSaving.value = false
  }
}

// ==================== TAB 2: MEETING TIME POLLS ====================
const polls = ref([])
const pollsLoading = ref(false)
const pollsLoaded = ref(false)
const pollFilter = ref('all')
const votingPollId = ref(null)
const finalizingSlotId = ref(null)

const pollFilters = [
  { key: 'all', label: '全部投票' },
  { key: 'open', label: '投票中' },
  { key: 'scheduled', label: '已定档' },
]

const openPollsCount = computed(() => polls.value.filter(p => p.status === 'open').length)

const filteredPolls = computed(() => {
  const list = pollFilter.value === 'all'
    ? polls.value
    : polls.value.filter(p => p.status === pollFilter.value)
  return [...list].sort((a, b) => {
    if (a.status === 'open' && b.status !== 'open') return -1
    if (a.status !== 'open' && b.status === 'open') return 1
    return (b.id || 0) - (a.id || 0)
  })
})

async function loadPolls() {
  pollsLoading.value = true
  try {
    const query = activeProjectId.value > 0 ? `?project_id=${activeProjectId.value}` : ''
    const data = await apiFetch(`/calendar/polls${query}`)
    polls.value = Array.isArray(data?.items) ? data.items : []
    pollsLoaded.value = true
  } catch (err) {
    showToast(err.message || '加载投票列表失败', 'error')
  } finally {
    pollsLoading.value = false
  }
}

function canManagePoll(poll) {
  const u = user.value
  if (!u || !poll) return false
  return Boolean(u.is_admin || poll.creator_id === u.id)
}

function pollStatusLabel(status) {
  if (status === 'scheduled') return '已定档'
  if (status === 'closed') return '已结束'
  return '投票中'
}

function pollStatusStyle(status) {
  if (status === 'scheduled') return 'background: var(--tb-success-soft); color: var(--tb-success);'
  if (status === 'closed') return 'background: var(--tb-subtle); color: var(--tb-text-muted);'
  return 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
}

function pollVoterCount(poll) {
  return Array.isArray(poll.votes) ? poll.votes.filter(v => (v.slot_ids || []).length > 0).length : 0
}

function slotVoters(poll, slotId) {
  if (!Array.isArray(poll.votes)) return []
  return poll.votes
    .filter(v => Array.isArray(v.slot_ids) && v.slot_ids.includes(slotId))
    .map(v => v.user_name || `用户${v.user_id}`)
}

function maxSlotVotes(poll) {
  if (!Array.isArray(poll.slots) || poll.slots.length === 0) return 0
  return Math.max(...poll.slots.map(s => slotVoters(poll, s.id).length))
}

function isBestSlot(poll, slot) {
  if (poll.status !== 'open') return false
  const max = maxSlotVotes(poll)
  return max > 0 && slotVoters(poll, slot.id).length === max
}

function hasUserVoted(poll, slotId) {
  const uid = user.value?.id
  if (!uid || !Array.isArray(poll.votes)) return false
  const mine = poll.votes.find(v => v.user_id === uid)
  return Boolean(mine && Array.isArray(mine.slot_ids) && mine.slot_ids.includes(slotId))
}

function slotCardStyle(poll, slot) {
  if (poll.status === 'scheduled' && poll.scheduled_slot_id === slot.id) {
    return 'border-color: var(--tb-success); background: var(--tb-bg);'
  }
  if (hasUserVoted(poll, slot.id)) {
    return 'border-color: color-mix(in srgb, var(--tb-accent) 45%, var(--tb-border)); background: var(--tb-bg);'
  }
  return 'border-color: var(--tb-border); background: var(--tb-bg);'
}

function slotHeatmapBarStyle(poll, slot) {
  const count = slotVoters(poll, slot.id).length
  const totalVoters = Math.max(1, pollVoterCount(poll))
  const maxVotes = Math.max(1, maxSlotVotes(poll))
  const widthPct = count === 0 ? 0 : Math.min(100, Math.round((count / totalVoters) * 100))
  const intensity = Math.round(8 + (count / maxVotes) * 20)
  const colorVar = poll.status === 'scheduled' && poll.scheduled_slot_id === slot.id
    ? 'var(--tb-success)'
    : 'var(--tb-accent)'
  return `width: ${widthPct}%; background: color-mix(in srgb, ${colorVar} ${intensity}%, transparent);`
}

function formatSlotRange(slot) {
  const sDate = extractDateKey(slot.start)
  const sHm = extractTimeHm(slot.start, '')
  const eDate = extractDateKey(slot.end)
  const eHm = extractTimeHm(slot.end, '')
  if (!sDate) return `${slot.start} ~ ${slot.end}`
  const [, sm, sd] = sDate.split('-')
  if (sDate === eDate || !eDate) {
    return `${Number(sm)}月${Number(sd)}日 ${sHm}${eHm ? ` - ${eHm}` : ''}`
  }
  const [, em, ed] = eDate.split('-')
  return `${Number(sm)}月${Number(sd)}日 ${sHm} - ${Number(em)}月${Number(ed)}日 ${eHm}`
}

async function toggleVote(poll, slotId) {
  const uid = user.value?.id
  if (!uid) return
  const currentMine = (poll.votes || []).find(v => v.user_id === uid)
  const prevIds = Array.isArray(currentMine?.slot_ids) ? [...currentMine.slot_ids] : []
  const nextIds = prevIds.includes(slotId)
    ? prevIds.filter(id => id !== slotId)
    : [...prevIds, slotId]

  // Optimistic update
  const prevVotesSnapshot = JSON.parse(JSON.stringify(poll.votes || []))
  if (currentMine) {
    currentMine.slot_ids = nextIds
  } else {
    if (!Array.isArray(poll.votes)) poll.votes = []
    poll.votes.push({
      user_id: uid,
      user_name: user.value?.name || '我',
      slot_ids: nextIds,
    })
  }

  votingPollId.value = poll.id
  try {
    const updated = await apiFetch(`/calendar/polls/${poll.id}/vote`, {
      method: 'POST',
      body: { slot_ids: nextIds },
    })
    if (updated && updated.id) {
      polls.value = polls.value.map(p => (p.id === updated.id ? updated : p))
    }
  } catch (err) {
    poll.votes = prevVotesSnapshot
    showToast(err.message || '投票保存失败', 'error')
  } finally {
    votingPollId.value = null
  }
}

async function finalizePoll(poll, slotId) {
  finalizingSlotId.value = slotId
  try {
    const updated = await apiFetch(`/calendar/polls/${poll.id}/finalize`, {
      method: 'POST',
      body: { slot_id: slotId },
    })
    if (updated && updated.id) {
      polls.value = polls.value.map(p => (p.id === updated.id ? updated : p))
    } else {
      await loadPolls()
    }
    showToast('已定档并同步添加到团队日历', 'success')
    loadCalendar()
  } catch (err) {
    showToast(err.message || '定档失败', 'error')
  } finally {
    finalizingSlotId.value = null
  }
}

async function deletePoll(poll) {
  try {
    await apiFetch(`/calendar/polls/${poll.id}`, { method: 'DELETE' })
    polls.value = polls.value.filter(p => p.id !== poll.id)
    showToast('投票已删除', 'success')
  } catch (err) {
    showToast(err.message || '删除投票失败', 'error')
  }
}

// Create Poll SlideDrawer
const pollDrawerOpen = ref(false)
const pollSaving = ref(false)
const pollFormErr = ref('')

const pollForm = reactive({
  title: '',
  location: '',
  project_id: 0,
  description: '',
  slots: [],
})

function defaultNextDate(offsetDays = 1) {
  const d = new Date()
  d.setDate(d.getDate() + offsetDays)
  return formatDateKey(d)
}

function openCreatePoll() {
  pollFormErr.value = ''
  pollForm.title = ''
  pollForm.location = ''
  pollForm.project_id = activeProjectId.value > 0 ? activeProjectId.value : 0
  pollForm.description = ''
  const tomorrow = defaultNextDate(1)
  const dayAfter = defaultNextDate(2)
  pollForm.slots = [
    { date: tomorrow, start_hm: '10:00', end_hm: '11:00', label: '' },
    { date: tomorrow, start_hm: '14:00', end_hm: '15:00', label: '' },
    { date: dayAfter, start_hm: '10:00', end_hm: '11:00', label: '' },
  ]
  pollDrawerOpen.value = true
}

function addPollSlot() {
  const last = pollForm.slots[pollForm.slots.length - 1]
  pollForm.slots.push({
    date: last?.date || defaultNextDate(1),
    start_hm: '15:00',
    end_hm: '16:00',
    label: '',
  })
}

function removePollSlot(idx) {
  if (pollForm.slots.length <= 1) return
  pollForm.slots.splice(idx, 1)
}

async function submitPoll() {
  pollFormErr.value = ''
  if (!pollForm.title.trim()) {
    pollFormErr.value = '请填写会议主题'
    return
  }
  if (pollForm.slots.length === 0) {
    pollFormErr.value = '请至少添加一个候选时段'
    return
  }

  const formattedSlots = []
  for (let i = 0; i < pollForm.slots.length; i++) {
    const s = pollForm.slots[i]
    if (!s.date || !s.start_hm || !s.end_hm) {
      pollFormErr.value = `请完整填写第 ${i + 1} 个候选时段的日期和时间`
      return
    }
    if (s.end_hm <= s.start_hm) {
      pollFormErr.value = `第 ${i + 1} 个候选时段的结束时间必须晚于开始时间`
      return
    }
    const startIso = `${s.date}T${s.start_hm}:00`
    const endIso = `${s.date}T${s.end_hm}:00`
    const [, m, d] = s.date.split('-')
    const autoLabel = `${Number(m)}月${Number(d)}日 ${s.start_hm} - ${s.end_hm}`
    formattedSlots.push({
      start: startIso,
      end: endIso,
      label: s.label.trim() || autoLabel,
    })
  }

  pollSaving.value = true
  try {
    const created = await apiFetch('/calendar/polls', {
      method: 'POST',
      body: {
        title: pollForm.title.trim(),
        description: pollForm.description.trim(),
        location: pollForm.location.trim(),
        project_id: Number(pollForm.project_id) || 0,
        slots: formattedSlots,
      },
    })
    if (created && created.id) {
      polls.value.unshift(created)
    } else {
      await loadPolls()
    }
    pollDrawerOpen.value = false
    activeTab.value = 'polls'
    showToast('会议时间投票已发布', 'success')
  } catch (err) {
    pollFormErr.value = err.message || '发布投票失败'
  } finally {
    pollSaving.value = false
  }
}

// ==================== .ICS SUBSCRIPTION MODAL ====================
const icsOpen = ref(false)
const icsLoading = ref(false)
const icsErr = ref('')
const icsUrl = ref('')
const icsCopied = ref(false)
const icsInputRef = ref(null)

async function loadFeedUrl() {
  icsLoading.value = true
  icsErr.value = ''
  try {
    const res = await apiFetch('/calendar/feed-url')
    const rawPath = res?.path || ''
    if (!rawPath) {
      throw new Error('未能获取订阅路径')
    }
    const origin = typeof window !== 'undefined' ? window.location.origin : ''
    icsUrl.value = rawPath.startsWith('http') ? rawPath : `${origin}${rawPath}`
  } catch (err) {
    icsErr.value = err.message || '获取订阅链接失败'
  } finally {
    icsLoading.value = false
  }
}

function openSubscribeModal() {
  icsCopied.value = false
  icsOpen.value = true
  loadFeedUrl()
}

async function copyFeedUrl() {
  if (!icsUrl.value) return
  try {
    await navigator.clipboard.writeText(icsUrl.value)
    icsCopied.value = true
    showToast('已复制日历订阅链接', 'success')
    setTimeout(() => { icsCopied.value = false }, 2200)
  } catch {
    icsInputRef.value?.select()
    showToast('请手动复制输入框中的链接', 'info')
  }
}

// ==================== LIFECYCLE & SYNC ====================
function loadAll() {
  loadCalendar()
  loadPolls()
}

watch(activeProjectId, () => {
  loadAll()
})

let stopRealtime = null

function onKey(e) {
  if (e.key === 'Escape' && icsOpen.value) {
    icsOpen.value = false
  }
}

onMounted(() => {
  loadAll()
  window.addEventListener('keydown', onKey)
  stopRealtime = onEvent((ev) => {
    const t = ev?.type || ''
    if (t.startsWith('calendar.') || t.startsWith('task.') || t.startsWith('flow.')) {
      loadCalendar()
    }
    if (t.startsWith('calendar.poll') || t.startsWith('poll.')) {
      loadPolls()
    }
  })
})

onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  if (stopRealtime) stopRealtime()
})
</script>

<style scoped>
.tb-fade-enter-active, .tb-fade-leave-active { transition: opacity 180ms ease; }
.tb-fade-enter-from, .tb-fade-leave-to { opacity: 0; }
</style>
