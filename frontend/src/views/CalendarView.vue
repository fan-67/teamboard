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
          <span>{{ t('calendar.tabCalendar') }}</span>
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
          <span>{{ t('calendar.tabPolls') }}</span>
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
          <span>{{ t('calendar.subscribeIcs') }}</span>
        </button>
        <button type="button" class="tb-btn-ghost text-xs sm:text-[13px]" @click="openCreatePoll">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('calendar.newPoll') }}</span>
        </button>
        <button type="button" class="tb-btn-primary text-xs sm:text-[13px]" @click="openCreateEvent(selectedDate)">
          <Plus class="w-3.5 h-3.5" />
          <span>{{ t('calendar.newEvent') }}</span>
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
              :aria-label="t('calendar.prevMonthAria')"
              @click="shiftMonth(-1)"
            >
              <ChevronLeft class="w-3.5 h-3.5" />
              <span class="hidden sm:inline">{{ t('calendar.prevMonth') }}</span>
            </button>
            <button
              type="button"
              class="tb-btn-ghost !px-3 !py-1.5 text-xs"
              @click="jumpToday"
            >{{ t('common.today') }}</button>
            <button
              type="button"
              class="tb-btn-ghost !px-2.5 !py-1.5 text-xs"
              :aria-label="t('calendar.nextMonthAria')"
              @click="shiftMonth(1)"
            >
              <span class="hidden sm:inline">{{ t('calendar.nextMonth') }}</span>
              <ChevronRight class="w-3.5 h-3.5" />
            </button>
          </div>
          <h2 class="text-[15px] sm:text-base font-semibold tracking-tight pl-1 sm:pl-2 tabular-nums">
            {{ monthHeaderLabel }}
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
        {{ t('calendar.loadingCalendar') }}
      </div>

      <!-- Responsive Calendar Grid + Selected Day Agenda -->
      <div v-else class="grid grid-cols-1 xl:grid-cols-12 gap-4 items-start">
        <!-- 7-Column Month Grid -->
        <div class="xl:col-span-8 tb-card overflow-hidden">
          <!-- Weekday Header (Mon - Sun) -->
          <div class="grid grid-cols-7 border-b text-center text-[11px] sm:text-xs font-medium py-2.5" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
            <div v-for="wKey in WEEKDAY_KEYS" :key="wKey">{{ t(`calendar.weekdaysShort.${wKey}`) }}</div>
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
                  :title="t('calendar.addEventOnDateAria', { date: cell.dateKey })"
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
                  {{ t('calendar.moreItems', { count: cell.items.length - 3 }) }}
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
                >{{ t('common.today') }}</span>
              </h3>
            </div>
            <button
              type="button"
              class="tb-btn-ghost !px-2.5 !py-1.5 text-xs shrink-0"
              @click="openCreateEvent(selectedDate)"
            >
              <Plus class="w-3.5 h-3.5" />
              <span>{{ t('calendar.addEventShort') }}</span>
            </button>
          </div>

          <div v-if="selectedDayItems.length === 0" class="py-8 text-center space-y-2.5">
            <div class="w-10 h-10 rounded-xl mx-auto flex items-center justify-center" style="background: var(--tb-subtle); color: var(--tb-text-muted);">
              <CalendarDays class="w-5 h-5" />
            </div>
            <div class="text-xs" style="color: var(--tb-text-muted);">{{ t('calendar.noAgendaItems') }}</div>
            <button
              type="button"
              class="tb-btn-ghost !py-1.5 !px-3 text-xs"
              @click="openCreateEvent(selectedDate)"
            >
              <Plus class="w-3.5 h-3.5" />{{ t('calendar.createEventHere') }}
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
        <span class="text-xs" style="color: var(--tb-text-muted);">{{ t('calendar.polls.hintClickToggle') }}</span>
      </div>

      <div v-if="pollsLoading && !pollsLoaded" class="tb-card py-14 text-center text-[13px]" style="color: var(--tb-text-muted);">
        {{ t('calendar.polls.loading') }}
      </div>

      <div v-else-if="filteredPolls.length === 0" class="tb-card py-14 px-4 text-center space-y-3">
        <div class="w-12 h-12 rounded-2xl mx-auto flex items-center justify-center" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">
          <Vote class="w-6 h-6" />
        </div>
        <div class="space-y-1">
          <div class="text-sm font-medium">{{ t('calendar.polls.emptyTitle') }}</div>
          <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('calendar.polls.emptyDesc') }}</p>
        </div>
        <button type="button" class="tb-btn-primary text-xs" @click="openCreatePoll">
          <Plus class="w-3.5 h-3.5" />{{ t('calendar.newPoll') }}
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
                    <Users class="w-3.5 h-3.5 shrink-0" />{{ t('calendar.polls.votersCount', { count: pollVoterCount(poll) }) }}
                  </span>
                  <span>{{ t('calendar.polls.creatorLabel', { name: poll.creator_name || t('common.member') }) }}</span>
                </div>
              </div>

              <button
                v-if="canManagePoll(poll)"
                type="button"
                class="p-1.5 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-danger-soft)] shrink-0"
                style="color: var(--tb-text-muted);"
                :title="t('calendar.polls.deletePollTitle')"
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
                        <Check class="w-3 h-3" />{{ t('calendar.polls.scheduledBadge') }}
                      </span>
                      <span
                        v-else-if="isBestSlot(poll, slot)"
                        class="inline-flex items-center gap-1 text-[11px] font-medium px-2 py-0.5 rounded-full"
                        style="background: var(--tb-success-soft); color: var(--tb-success);"
                      >
                        <Sparkles class="w-3 h-3" />{{ t('calendar.polls.bestSlot') }}
                      </span>

                      <span class="text-xs font-mono font-medium tabular-nums px-1.5" style="color: var(--tb-text-secondary);">
                        {{ t('calendar.polls.voteCount', { count: slotVoters(poll, slot.id).length }) }}
                      </span>

                      <button
                        v-if="poll.status === 'open' && canManagePoll(poll)"
                        type="button"
                        class="px-2.5 py-1 rounded-lg text-[11px] font-medium border cursor-pointer transition-colors hover:opacity-90"
                        style="background: var(--tb-surface); border-color: var(--tb-border-strong); color: var(--tb-text);"
                        :disabled="finalizingSlotId === slot.id"
                        @click.stop="finalizePoll(poll, slot.id)"
                      >
                        {{ finalizingSlotId === slot.id ? t('calendar.polls.finalizingBtn') : t('calendar.polls.finalizeBtn') }}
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
            <span>{{ t('calendar.polls.autoSaveHint') }}</span>
            <span v-if="votingPollId === poll.id">{{ t('common.saving') }}</span>
          </div>
        </article>
      </div>
    </template>

    <!-- ==================== EVENT SLIDE DRAWER ==================== -->
    <SlideDrawer
      :open="eventDrawerOpen"
      :subtitle="editingEventId ? (canEditActiveEvent ? t('calendar.eventDrawer.editSubtitle') : t('calendar.eventDrawer.detailSubtitle')) : t('calendar.eventDrawer.newSubtitle')"
      :title="editingEventId ? (eventForm.title || t('calendar.eventDrawer.detailSubtitle')) : t('calendar.eventDrawer.newTitle')"
      @close="eventDrawerOpen = false"
    >
      <form id="tb-event-form" class="space-y-4" @submit.prevent="submitEvent">
        <div
          v-if="editingEventId && !canEditActiveEvent"
          class="text-xs px-3 py-2 rounded-lg border"
          style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);"
        >
          {{ t('calendar.eventDrawer.readOnlyHint') }}
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            {{ t('calendar.eventDrawer.titleLabel') }} <span style="color: var(--tb-danger);">*</span>
          </label>
          <input
            v-model="eventForm.title"
            type="text"
            class="tb-input"
            :placeholder="t('calendar.eventDrawer.titlePlaceholder')"
            :disabled="!canEditActiveEvent"
            required
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.typeLabel') }}</label>
            <select v-model="eventForm.event_type" class="tb-input" :disabled="!canEditActiveEvent">
              <option value="meeting">{{ t('calendar.eventDrawer.typeMeeting') }}</option>
              <option value="milestone">{{ t('calendar.eventDrawer.typeMilestone') }}</option>
              <option value="leave">{{ t('calendar.eventDrawer.typeLeave') }}</option>
              <option value="other">{{ t('calendar.eventDrawer.typeOther') }}</option>
            </select>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.spaceLabel') }}</label>
            <select v-model.number="eventForm.project_id" class="tb-input" :disabled="!canEditActiveEvent">
              <option :value="0">{{ t('calendar.eventDrawer.globalSpace') }}</option>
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
          <span>{{ t('calendar.eventDrawer.allDayLabel') }}</span>
        </label>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.startDate') }}</label>
            <input v-model="eventForm.start_date" type="date" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
          <div v-if="!eventForm.all_day" class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.startTime') }}</label>
            <input v-model="eventForm.start_hm" type="time" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
          <div v-else class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.endDate') }}</label>
            <input v-model="eventForm.end_date" type="date" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
        </div>

        <div v-if="!eventForm.all_day" class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.endDate') }}</label>
            <input v-model="eventForm.end_date" type="date" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.endTime') }}</label>
            <input v-model="eventForm.end_hm" type="time" class="tb-input" :disabled="!canEditActiveEvent" required />
          </div>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.locationLabel') }}</label>
          <input
            v-model="eventForm.location"
            type="text"
            class="tb-input"
            :placeholder="t('calendar.eventDrawer.locationPlaceholder')"
            :disabled="!canEditActiveEvent"
          />
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.eventDrawer.descLabel') }}</label>
          <textarea
            v-model="eventForm.description"
            rows="3"
            class="tb-input resize-none"
            :placeholder="t('calendar.eventDrawer.descPlaceholder')"
            :disabled="!canEditActiveEvent"
          />
        </div>

        <div
          v-if="editingEventObj"
          class="text-[11px] pt-2 border-t flex items-center justify-between"
          style="border-color: var(--tb-border); color: var(--tb-text-muted);"
        >
          <span>{{ t('calendar.eventDrawer.creatorMeta', { name: editingEventObj.creator_name || t('common.member') }) }}</span>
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
                <Trash2 class="w-3.5 h-3.5" />{{ t('common.delete') }}
              </button>
              <button
                v-else
                type="button"
                class="tb-btn-danger text-xs"
                :disabled="eventSaving"
                @click="removeEvent"
              >
                {{ t('calendar.eventDrawer.confirmDeleteEvent') }}
              </button>
            </template>
          </div>
          <div class="flex items-center gap-2">
            <button type="button" class="tb-btn-ghost text-xs" @click="eventDrawerOpen = false">
              {{ canEditActiveEvent ? t('common.cancel') : t('common.close') }}
            </button>
            <button
              v-if="canEditActiveEvent"
              type="submit"
              form="tb-event-form"
              class="tb-btn-primary text-xs"
              :disabled="eventSaving"
            >
              {{ eventSaving ? t('common.saving') : (editingEventId ? t('calendar.eventDrawer.saveChanges') : t('calendar.eventDrawer.createEvent')) }}
            </button>
          </div>
        </div>
      </template>
    </SlideDrawer>

    <!-- ==================== CREATE POLL SLIDE DRAWER ==================== -->
    <SlideDrawer
      :open="pollDrawerOpen"
      :subtitle="t('calendar.pollDrawer.subtitle')"
      :title="t('calendar.pollDrawer.title')"
      @close="pollDrawerOpen = false"
    >
      <form id="tb-poll-form" class="space-y-4" @submit.prevent="submitPoll">
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            {{ t('calendar.pollDrawer.topicLabel') }} <span style="color: var(--tb-danger);">*</span>
          </label>
          <input
            v-model="pollForm.title"
            type="text"
            class="tb-input"
            :placeholder="t('calendar.pollDrawer.topicPlaceholder')"
            required
          />
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.pollDrawer.locationLabel') }}</label>
            <input
              v-model="pollForm.location"
              type="text"
              class="tb-input"
              :placeholder="t('calendar.pollDrawer.locationPlaceholder')"
            />
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.pollDrawer.spaceLabel') }}</label>
            <select v-model.number="pollForm.project_id" class="tb-input">
              <option :value="0">{{ t('calendar.pollDrawer.globalSpace') }}</option>
              <option v-for="p in visibleProjects" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
          </div>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.pollDrawer.descLabel') }}</label>
          <textarea
            v-model="pollForm.description"
            rows="2"
            class="tb-input resize-none"
            :placeholder="t('calendar.pollDrawer.descPlaceholder')"
          />
        </div>

        <!-- Dynamic Candidate Slots -->
        <div class="space-y-2.5 pt-1">
          <div class="flex items-center justify-between">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              {{ t('calendar.pollDrawer.slotsLabel') }} <span style="color: var(--tb-danger);">*</span>
            </label>
            <button
              type="button"
              class="inline-flex items-center gap-1 text-xs font-medium cursor-pointer hover:opacity-80"
              style="color: var(--tb-accent-text);"
              @click="addPollSlot"
            >
              <Plus class="w-3.5 h-3.5" />{{ t('calendar.pollDrawer.addSlot') }}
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
                  {{ t('calendar.pollDrawer.slotItemTitle', { index: idx + 1 }) }}
                </span>
                <button
                  v-if="pollForm.slots.length > 1"
                  type="button"
                  class="p-1 rounded hover:bg-[var(--tb-danger-soft)] cursor-pointer"
                  style="color: var(--tb-text-muted);"
                  :title="t('calendar.pollDrawer.removeSlotTitle')"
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
                :placeholder="t('calendar.pollDrawer.slotNotePlaceholder')"
              />
            </div>
          </div>
        </div>

        <p v-if="pollFormErr" class="text-xs px-3 py-2 rounded-lg" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
          {{ pollFormErr }}
        </p>
      </form>

      <template #footer>
        <button type="button" class="tb-btn-ghost text-xs" @click="pollDrawerOpen = false">{{ t('common.cancel') }}</button>
        <button
          type="submit"
          form="tb-poll-form"
          class="tb-btn-primary text-xs"
          :disabled="pollSaving"
        >
          {{ pollSaving ? t('calendar.pollDrawer.creating') : t('calendar.pollDrawer.publishPoll') }}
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
            :aria-label="t('calendar.icsModal.title')"
          >
            <!-- Modal Header -->
            <div class="flex items-center justify-between gap-3 px-5 sm:px-6 py-4 border-b shrink-0" style="border-color: var(--tb-border);">
              <div class="flex items-center gap-2.5 min-w-0">
                <div class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">
                  <Rss class="w-4 h-4" />
                </div>
                <div class="min-w-0">
                  <h2 class="text-[15px] font-semibold truncate">{{ t('calendar.icsModal.title') }}</h2>
                  <p class="text-xs truncate" style="color: var(--tb-text-muted);">{{ t('calendar.icsModal.subtitle') }}</p>
                </div>
              </div>
              <button
                type="button"
                class="p-2 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-subtle)] shrink-0"
                style="color: var(--tb-text-muted);"
                :aria-label="t('calendar.icsModal.closeAria')"
                @click="icsOpen = false"
              >
                <X class="w-4 h-4" />
              </button>
            </div>

            <!-- Modal Body -->
            <div class="flex-1 overflow-y-auto p-5 sm:p-6 space-y-4">
              <div v-if="icsLoading" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">
                {{ t('calendar.icsModal.loading') }}
              </div>
              <div
                v-else-if="icsErr"
                class="rounded-xl border p-3.5 text-xs flex items-center justify-between gap-3"
                style="background: var(--tb-danger-soft); border-color: var(--tb-danger); color: var(--tb-danger);"
              >
                <span>{{ icsErr }}</span>
                <button type="button" class="underline cursor-pointer shrink-0" @click="loadFeedUrl">{{ t('common.retry') }}</button>
              </div>
              <template v-else>
                <div class="space-y-1.5">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('calendar.icsModal.urlLabel') }}</label>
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
                      <span>{{ icsCopied ? t('common.copied') : t('calendar.icsModal.copyBtn') }}</span>
                    </button>
                  </div>
                </div>

                <!-- Client Setup Guide -->
                <div class="rounded-xl border p-4 space-y-2.5 text-xs" style="background: var(--tb-bg); border-color: var(--tb-border);">
                  <div class="font-semibold" style="color: var(--tb-text);">{{ t('calendar.icsModal.guideTitle') }}</div>
                  <div class="space-y-2" style="color: var(--tb-text-secondary);">
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">{{ t('calendar.icsModal.iosLabel') }}</span>
                      {{ t('calendar.icsModal.iosDesc') }}
                    </div>
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">{{ t('calendar.icsModal.macLabel') }}</span>
                      {{ t('calendar.icsModal.macDesc') }}
                    </div>
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">{{ t('calendar.icsModal.androidLabel') }}</span>
                      {{ t('calendar.icsModal.androidDesc') }}
                    </div>
                    <div>
                      <span class="font-medium" style="color: var(--tb-text);">{{ t('calendar.icsModal.outlookLabel') }}</span>
                      {{ t('calendar.icsModal.outlookDesc') }}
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
import { useI18n } from 'vue-i18n'
import {
  CalendarDays, Vote, Rss, Plus, ChevronLeft, ChevronRight,
  MapPin, Users, Check, Sparkles, Trash2, Copy, X,
} from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'
import { useRealtime } from '../stores/realtime'

const WEEKDAY_KEYS = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun']

const router = useRouter()
const { t, locale } = useI18n()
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

const layerOptions = computed(() => [
  { key: 'tasks', label: t('calendar.layers.tasks'), color: 'var(--tb-info)', soft: 'var(--tb-info-soft)' },
  { key: 'events', label: t('calendar.layers.events'), color: 'var(--tb-accent)', soft: 'var(--tb-accent-soft)' },
  { key: 'leaves', label: t('calendar.layers.leaves'), color: 'var(--tb-warning)', soft: 'var(--tb-warning-soft)' },
])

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
    showToast(err.message || t('calendar.loadCalendarFailed'), 'error')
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
      if (ev.creator_name) metaParts.push(t('calendar.creatorPrefix', { name: ev.creator_name }))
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
    for (const task of tasks.value) {
      const dueKey = extractDateKey(task.due_date)
      if (!dueKey) continue
      const metaParts = []
      if (task.assignee) metaParts.push(t('calendar.assigneePrefix', { name: task.assignee }))
      if (task.status) {
        metaParts.push(
          task.status === 'done'
            ? t('calendar.taskStatusDone')
            : task.status === 'doing'
              ? t('calendar.taskStatusDoing')
              : t('calendar.taskStatusTodo'),
        )
      }
      push(dueKey, {
        uid: `task-${task.id}`,
        kind: 'task',
        title: task.title,
        shortLabel: `TB-${task.id} ${task.title}`,
        meta: metaParts.join(' · '),
        raw: task,
      })
    }
  }

  if (layers.leaves) {
    for (const lv of leaves.value) {
      const startKey = extractDateKey(lv.start_date)
      const endKey = extractDateKey(lv.end_date) || startKey
      const applicant = lv.applicant_name || t('common.member')
      const item = {
        uid: `leave-${lv.id}`,
        kind: 'leave',
        title: lv.title ? `${applicant} · ${lv.title}` : t('calendar.leaveFallback', { name: applicant }),
        shortLabel: t('calendar.leaveFallback', { name: applicant }),
        meta: startKey === endKey ? startKey : t('calendar.dateRange', { start: startKey, end: endKey }),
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

const monthHeaderLabel = computed(() => {
  if (locale.value === 'en-US') {
    const monthName = new Intl.DateTimeFormat('en-US', { month: 'long' }).format(
      new Date(currentYear.value, currentMonth.value, 1),
    )
    return t('calendar.monthTitle', { year: currentYear.value, month: monthName })
  }
  return t('calendar.monthTitle', { year: currentYear.value, month: currentMonth.value + 1 })
})

const selectedDayItems = computed(() => itemsByDate.value.get(selectedDate.value) || [])

const selectedDateLabel = computed(() => {
  const d = parseDateKey(selectedDate.value)
  if (locale.value === 'en-US') {
    const monthShort = new Intl.DateTimeFormat('en-US', { month: 'short' }).format(d)
    return t('calendar.dateLabel', { year: d.getFullYear(), month: monthShort, day: d.getDate() })
  }
  return t('calendar.dateLabel', { year: d.getFullYear(), month: d.getMonth() + 1, day: d.getDate() })
})

const selectedDateWeekday = computed(() => {
  const d = parseDateKey(selectedDate.value)
  const idx = (d.getDay() + 6) % 7
  return t(`calendar.weekdaysFull.${WEEKDAY_KEYS[idx]}`)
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
  if (item.kind === 'task') return t('calendar.kindTask')
  if (item.kind === 'leave') return t('calendar.kindLeave')
  if (item.eventType === 'meeting') return t('calendar.kindMeeting')
  if (item.eventType === 'milestone') return t('calendar.kindMilestone')
  if (item.eventType === 'leave') return t('calendar.kindEventLeave')
  return t('calendar.kindOther')
}

function itemTimeLabel(item) {
  if (item.kind === 'task') return t('calendar.dueDay')
  if (item.kind === 'leave') return t('calendar.allDay')
  const ev = item.raw
  if (ev.all_day) return t('calendar.allDay')
  const s = extractTimeHm(ev.start_time, '')
  const e = extractTimeHm(ev.end_time, '')
  if (s && e) return `${s} - ${e}`
  return s || t('calendar.allDay')
}

function itemTooltip(item) {
  return `${itemKindLabel(item)}: ${item.title}${item.meta ? ` (${item.meta})` : ''}`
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
    showToast(`${item.title} (${item.meta || t('calendar.approvedFallback')})`, 'info')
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
    eventFormErr.value = t('calendar.eventDrawer.errTitleRequired')
    return
  }
  const sDate = eventForm.start_date
  const eDate = eventForm.end_date || sDate
  if (eDate < sDate) {
    eventFormErr.value = t('calendar.eventDrawer.errEndDateBeforeStart')
    return
  }
  const startTime = eventForm.all_day
    ? `${sDate}T00:00:00`
    : `${sDate}T${eventForm.start_hm || '09:00'}:00`
  const endTime = eventForm.all_day
    ? `${eDate}T23:59:59`
    : `${eDate}T${eventForm.end_hm || '10:00'}:00`

  if (!eventForm.all_day && endTime <= startTime) {
    eventFormErr.value = t('calendar.eventDrawer.errEndTimeBeforeStart')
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
      showToast(t('calendar.eventDrawer.updatedToast'), 'success')
    } else {
      await apiFetch('/calendar/events', { method: 'POST', body: payload })
      showToast(t('calendar.eventDrawer.createdToast'), 'success')
    }
    eventDrawerOpen.value = false
    await loadCalendar()
  } catch (err) {
    eventFormErr.value = err.message || t('calendar.eventDrawer.saveFailed')
  } finally {
    eventSaving.value = false
  }
}

async function removeEvent() {
  if (!editingEventId.value) return
  eventSaving.value = true
  try {
    await apiFetch(`/calendar/events/${editingEventId.value}`, { method: 'DELETE' })
    showToast(t('calendar.eventDrawer.deletedToast'), 'success')
    eventDrawerOpen.value = false
    await loadCalendar()
  } catch (err) {
    eventFormErr.value = err.message || t('calendar.eventDrawer.deleteFailed')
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

const pollFilters = computed(() => [
  { key: 'all', label: t('calendar.polls.filterAll') },
  { key: 'open', label: t('calendar.polls.filterOpen') },
  { key: 'scheduled', label: t('calendar.polls.filterScheduled') },
])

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
    showToast(err.message || t('calendar.polls.loadFailed'), 'error')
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
  if (status === 'scheduled') return t('calendar.polls.statusScheduled')
  if (status === 'closed') return t('calendar.polls.statusClosed')
  return t('calendar.polls.statusOpen')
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
    .map(v => v.user_name || `#${v.user_id}`)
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
  const startLabel = t('calendar.polls.slotDateFormat', { month: Number(sm), day: Number(sd) })
  if (sDate === eDate || !eDate) {
    return `${startLabel} ${sHm}${eHm ? ` - ${eHm}` : ''}`
  }
  const [, em, ed] = eDate.split('-')
  const endLabel = t('calendar.polls.slotDateFormat', { month: Number(em), day: Number(ed) })
  return `${startLabel} ${sHm} - ${endLabel} ${eHm}`
}

async function toggleVote(poll, slotId) {
  const uid = user.value?.id
  if (!uid) return
  const currentMine = (poll.votes || []).find(v => v.user_id === uid)
  const prevIds = Array.isArray(currentMine?.slot_ids) ? [...currentMine.slot_ids] : []
  const nextIds = prevIds.includes(slotId)
    ? prevIds.filter(id => id !== slotId)
    : [...prevIds, slotId]

  const prevVotesSnapshot = JSON.parse(JSON.stringify(poll.votes || []))
  if (currentMine) {
    currentMine.slot_ids = nextIds
  } else {
    if (!Array.isArray(poll.votes)) poll.votes = []
    poll.votes.push({
      user_id: uid,
      user_name: user.value?.name || t('common.member'),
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
    showToast(err.message || t('calendar.polls.voteSaveFailed'), 'error')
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
    showToast(t('calendar.polls.finalizedToast'), 'success')
    loadCalendar()
  } catch (err) {
    showToast(err.message || t('calendar.polls.finalizeFailed'), 'error')
  } finally {
    finalizingSlotId.value = null
  }
}

async function deletePoll(poll) {
  try {
    await apiFetch(`/calendar/polls/${poll.id}`, { method: 'DELETE' })
    polls.value = polls.value.filter(p => p.id !== poll.id)
    showToast(t('calendar.polls.deletedToast'), 'success')
  } catch (err) {
    showToast(err.message || t('calendar.polls.deleteFailed'), 'error')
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
    pollFormErr.value = t('calendar.pollDrawer.errTitleRequired')
    return
  }
  if (pollForm.slots.length === 0) {
    pollFormErr.value = t('calendar.pollDrawer.errSlotsRequired')
    return
  }

  const formattedSlots = []
  for (let i = 0; i < pollForm.slots.length; i++) {
    const s = pollForm.slots[i]
    if (!s.date || !s.start_hm || !s.end_hm) {
      pollFormErr.value = t('calendar.pollDrawer.errSlotIncomplete', { index: i + 1 })
      return
    }
    if (s.end_hm <= s.start_hm) {
      pollFormErr.value = t('calendar.pollDrawer.errSlotTimeOrder', { index: i + 1 })
      return
    }
    const startIso = `${s.date}T${s.start_hm}:00`
    const endIso = `${s.date}T${s.end_hm}:00`
    const [, m, d] = s.date.split('-')
    const dateLabel = t('calendar.polls.slotDateFormat', { month: Number(m), day: Number(d) })
    const autoLabel = `${dateLabel} ${s.start_hm} - ${s.end_hm}`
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
    showToast(t('calendar.pollDrawer.createdToast'), 'success')
  } catch (err) {
    pollFormErr.value = err.message || t('calendar.pollDrawer.createFailed')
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
      throw new Error(t('calendar.icsModal.noPathError'))
    }
    const origin = typeof window !== 'undefined' ? window.location.origin : ''
    icsUrl.value = rawPath.startsWith('http') ? rawPath : `${origin}${rawPath}`
  } catch (err) {
    icsErr.value = err.message || t('calendar.icsModal.loadFailed')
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
    showToast(t('calendar.icsModal.copiedToast'), 'success')
    setTimeout(() => { icsCopied.value = false }, 2200)
  } catch {
    icsInputRef.value?.select()
    showToast(t('calendar.icsModal.manualCopyToast'), 'info')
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
    const type = ev?.type || ''
    if (type.startsWith('calendar.') || type.startsWith('task.') || type.startsWith('flow.')) {
      loadCalendar()
    }
    if (type.startsWith('calendar.poll') || type.startsWith('poll.')) {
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
