<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <BellRing class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">{{ t('channels.noPermTitle') }}</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('channels.noPermDesc') }}</p>
      <router-link to="/dashboard" class="tb-btn-ghost">{{ t('channels.backDashboard') }}</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 class="text-base font-semibold tracking-tight">{{ t('channels.title') }}</h2>
          <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
            {{ t('channels.subtitle') }}
          </p>
        </div>
        <button type="button" class="tb-btn-primary shrink-0" @click="openCreate">
          <Plus class="w-4 h-4" />{{ t('channels.createBtn') }}
        </button>
      </div>

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
        {{ t('channels.loading') }}
      </div>

      <div v-else-if="channels.length === 0" class="tb-card py-12 text-center space-y-2.5">
        <BellRing class="w-8 h-8 mx-auto opacity-35" />
        <div class="text-sm font-medium">{{ t('channels.emptyTitle') }}</div>
        <p class="text-xs" style="color: var(--tb-text-muted);">
          {{ t('channels.emptyDesc') }}
        </p>
      </div>

      <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-3.5">
        <article
          v-for="ch in channels"
          :key="ch.id"
          class="tb-card p-4 sm:p-5 flex flex-col justify-between gap-3.5 transition-colors"
        >
          <div class="space-y-3">
            <!-- Header row -->
            <div class="flex items-start justify-between gap-3">
              <div class="min-w-0 space-y-1.5">
                <div class="flex flex-wrap items-center gap-2">
                  <span
                    class="inline-flex items-center gap-1.5 text-[11px] px-2 py-0.5 rounded-md font-medium shrink-0"
                    :style="providerMeta(ch.provider).badgeStyle"
                  >
                    <component :is="providerMeta(ch.provider).icon" class="w-3 h-3" />
                    {{ providerMeta(ch.provider).label }}
                  </span>
                  <h3 class="text-[15px] font-semibold truncate">{{ ch.name }}</h3>
                </div>

                <div class="text-xs font-mono truncate" style="color: var(--tb-text-secondary);" :title="channelTargetSummary(ch)">
                  {{ channelTargetSummary(ch) }}
                </div>
              </div>

              <!-- Active toggle -->
              <button
                type="button"
                class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-medium shrink-0 cursor-pointer transition-opacity hover:opacity-85"
                :style="ch.is_active
                  ? 'background: var(--tb-success-soft); color: var(--tb-success);'
                  : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
                :title="ch.is_active ? t('channels.disableTooltip') : t('channels.enableTooltip')"
                @click="toggleActive(ch)"
              >
                <span
                  class="w-1.5 h-1.5 rounded-full"
                  :style="{ backgroundColor: ch.is_active ? 'var(--tb-success)' : 'var(--tb-text-muted)' }"
                />
                {{ ch.is_active ? t('channels.activeBadge') : t('channels.inactiveBadge') }}
              </button>
            </div>

            <!-- Subscribed events -->
            <div class="flex flex-wrap items-center gap-1.5">
              <span
                class="text-[11px] px-2 py-0.5 rounded-md font-medium"
                style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
              >
                {{ t('channels.subscribedCount', { count: ch.events?.length || 0 }) }}
              </span>
              <span
                v-for="ev in (ch.events || []).slice(0, 4)"
                :key="ev"
                class="text-[11px] font-mono px-2 py-0.5 rounded-md border"
                style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
              >{{ eventShortLabel(ev) }}</span>
              <span
                v-if="(ch.events || []).length > 4"
                class="text-[11px] px-1.5 py-0.5"
                style="color: var(--tb-text-muted);"
              >+{{ ch.events.length - 4 }}</span>
            </div>
          </div>

          <!-- Footer: last delivery + actions -->
          <div class="space-y-2.5 pt-2.5 border-t" style="border-color: var(--tb-border);">
            <div class="flex flex-wrap items-center justify-between gap-2 text-xs" style="color: var(--tb-text-muted);">
              <div class="flex items-center gap-1.5 min-w-0">
                <span>{{ t('channels.lastDelivery') }}</span>
                <span
                  v-if="ch.last_status"
                  class="font-mono px-1.5 py-0.5 rounded text-[11px]"
                  :style="statusBadgeStyle(ch.last_status)"
                >{{ statusLabel(ch.last_status) }}</span>
                <span v-else>{{ t('channels.neverTriggered') }}</span>
                <span v-if="ch.last_error" class="truncate" style="color: var(--tb-danger);" :title="ch.last_error">
                  {{ ch.last_error }}
                </span>
              </div>
              <span v-if="ch.last_triggered_at" class="font-mono text-[11px] tabular-nums">
                {{ fmtTime(ch.last_triggered_at) }}
              </span>
            </div>

            <div class="flex flex-wrap items-center justify-end gap-2">
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-3 text-xs"
                :disabled="testingId === ch.id"
                @click="testChannel(ch)"
              >
                <Send class="w-3.5 h-3.5" />
                {{ testingId === ch.id ? t('channels.sending') : t('channels.sendTest') }}
              </button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="openEdit(ch)"
              >
                <Pencil class="w-3.5 h-3.5" />{{ t('channels.edit') }}
              </button>
              <button
                type="button"
                class="tb-btn-danger !py-1.5 !px-2.5 text-xs"
                @click="removeChannel(ch)"
              >
                <Trash2 class="w-3.5 h-3.5" />{{ t('channels.delete') }}
              </button>
            </div>
          </div>
        </article>
      </div>

      <!-- Create / Edit Drawer -->
      <SlideDrawer
        :open="drawerOpen"
        subtitle="NOTIFICATION CHANNELS"
        :title="editingId ? t('channels.drawer.editTitle') : t('channels.drawer.createTitle')"
        @close="drawerOpen = false"
      >
        <form class="space-y-4" @submit.prevent="saveChannel">
          <!-- Name -->
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.nameLabel') }}</label>
            <input
              v-model="form.name"
              type="text"
              class="tb-input"
              :placeholder="t('channels.drawer.namePlaceholder')"
              maxlength="60"
              required
            />
          </div>

          <!-- 6-Provider Selector -->
          <div class="space-y-1.5">
            <label class="text-xs font-medium block" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.providerLabel') }}</label>
            <div class="grid grid-cols-2 sm:grid-cols-3 gap-2">
              <button
                v-for="p in PROVIDERS"
                :key="p.value"
                type="button"
                class="flex flex-col items-start gap-1 p-2.5 rounded-xl border text-left cursor-pointer transition-all"
                :style="form.provider === p.value
                  ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                  : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
                @click="selectProvider(p.value)"
              >
                <div class="flex items-center gap-1.5 w-full">
                  <component :is="p.icon" class="w-3.5 h-3.5 shrink-0" />
                  <span class="text-xs font-semibold truncate">{{ p.shortLabel }}</span>
                </div>
                <span class="text-[10px] opacity-75 truncate w-full">{{ p.sub }}</span>
              </button>
            </div>
          </div>

          <!-- Setup Hint Box -->
          <div
            class="flex items-start gap-2 p-2.5 rounded-xl text-[11px] leading-relaxed"
            style="background: var(--tb-info-soft); color: var(--tb-info);"
          >
            <Info class="w-3.5 h-3.5 shrink-0 mt-0.5" />
            <span>{{ activeProviderMeta.hint }}</span>
          </div>

          <!-- Dynamic Config Per Provider -->
          <div class="space-y-3 p-3.5 rounded-xl border" style="border-color: var(--tb-border); background: var(--tb-subtle);">
            <!-- 1. SMTP -->
            <template v-if="form.provider === 'smtp'">
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-2.5">
                <div class="sm:col-span-2 space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.smtpHost') }}</label>
                  <input v-model="form.config.host" type="text" class="tb-input font-mono text-xs" placeholder="smtp.qq.com" />
                </div>
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.smtpPort') }}</label>
                  <input v-model="form.config.port" type="text" class="tb-input font-mono text-xs" placeholder="587" />
                </div>
              </div>

              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.smtpTls') }}</label>
                <select v-model="form.config.tls_mode" class="tb-input text-xs">
                  <option value="starttls">{{ t('channels.drawer.smtpTlsStarttls') }}</option>
                  <option value="ssl">{{ t('channels.drawer.smtpTlsSsl') }}</option>
                  <option value="none">{{ t('channels.drawer.smtpTlsNone') }}</option>
                </select>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.smtpUser') }}</label>
                  <input v-model="form.config.username" type="text" class="tb-input font-mono text-xs" placeholder="notice@qq.com" />
                </div>
                <div class="space-y-1">
                  <div class="flex items-center justify-between gap-2">
                    <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.smtpPwd') }}</label>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? t('channels.drawer.hide') : t('channels.drawer.show') }}</button>
                  </div>
                  <input
                    v-model="form.config.password"
                    :type="showSecret ? 'text' : 'password'"
                    class="tb-input font-mono text-xs"
                    :placeholder="t('channels.drawer.smtpPwdPlaceholder')"
                  />
                </div>
              </div>

              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.smtpFrom') }}</label>
                <input v-model="form.config.from" type="text" class="tb-input font-mono text-xs" placeholder="TeamBoard <notice@qq.com>" />
              </div>

              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.smtpTo') }}</label>
                <input v-model="form.config.to" type="text" class="tb-input font-mono text-xs" placeholder="dev@example.com, pm@example.com" />
              </div>
            </template>

            <!-- 2. QQ OneBot v11 -->
            <template v-else-if="form.provider === 'qq_onebot'">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.onebotUrl') }}</label>
                <input v-model="form.config.api_url" type="url" class="tb-input font-mono text-xs" placeholder="http://napcat:3000" />
              </div>

              <div class="space-y-1">
                <div class="flex items-center justify-between gap-2">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.onebotToken') }}</label>
                  <div class="flex items-center gap-2">
                    <button
                      v-if="form.config.access_token === '******'"
                      type="button"
                      class="text-[11px] underline cursor-pointer"
                      style="color: var(--tb-danger);"
                      @click="form.config.access_token = ''"
                    >{{ t('channels.drawer.clear') }}</button>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? t('channels.drawer.hide') : t('channels.drawer.show') }}</button>
                  </div>
                </div>
                <input
                  v-model="form.config.access_token"
                  :type="showSecret ? 'text' : 'password'"
                  class="tb-input font-mono text-xs"
                  :placeholder="t('channels.drawer.onebotTokenPlaceholder')"
                />
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.onebotTargetType') }}</label>
                  <select v-model="form.config.target_type" class="tb-input text-xs">
                    <option value="group">{{ t('channels.drawer.onebotGroupOpt') }}</option>
                    <option value="private">{{ t('channels.drawer.onebotPrivateOpt') }}</option>
                  </select>
                </div>
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
                    {{ form.config.target_type === 'private' ? t('channels.drawer.onebotTargetQq') : t('channels.drawer.onebotTargetGroup') }}
                  </label>
                  <input
                    v-model="form.config.target_id"
                    type="text"
                    class="tb-input font-mono text-xs"
                    :placeholder="form.config.target_type === 'private' ? t('channels.drawer.onebotTargetQqPlaceholder') : t('channels.drawer.onebotTargetGroupPlaceholder')"
                  />
                </div>
              </div>
            </template>

            <!-- 3. QQ Official -->
            <template v-else-if="form.provider === 'qq_official'">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.qqOfficialAppId') }}</label>
                  <input v-model="form.config.app_id" type="text" class="tb-input font-mono text-xs" :placeholder="t('channels.drawer.qqOfficialAppIdPlaceholder')" />
                </div>
                <div class="space-y-1">
                  <div class="flex items-center justify-between gap-2">
                    <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.qqOfficialSecret') }}</label>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? t('channels.drawer.hide') : t('channels.drawer.show') }}</button>
                  </div>
                  <input
                    v-model="form.config.app_secret"
                    :type="showSecret ? 'text' : 'password'"
                    class="tb-input font-mono text-xs"
                    :placeholder="t('channels.drawer.qqOfficialSecretPlaceholder')"
                  />
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.qqOfficialTargetType') }}</label>
                  <select v-model="form.config.target_type" class="tb-input text-xs">
                    <option value="group">{{ t('channels.drawer.qqOfficialGroupOpt') }}</option>
                    <option value="channel">{{ t('channels.drawer.qqOfficialChannelOpt') }}</option>
                  </select>
                </div>
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
                    {{ form.config.target_type === 'channel' ? t('channels.drawer.qqOfficialChannelId') : t('channels.drawer.qqOfficialGroupOpenId') }}
                  </label>
                  <input
                    v-model="form.config.target_openid"
                    type="text"
                    class="tb-input font-mono text-xs"
                    :placeholder="form.config.target_type === 'channel' ? t('channels.drawer.qqOfficialChannelPlaceholder') : t('channels.drawer.qqOfficialGroupPlaceholder')"
                  />
                </div>
              </div>
            </template>

            <!-- 4. Feishu / 5. DingTalk -->
            <template v-else-if="form.provider === 'feishu' || form.provider === 'dingtalk'">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.webhookUrl') }}</label>
                <input
                  v-model="form.config.webhook_url"
                  type="url"
                  class="tb-input font-mono text-xs"
                  :placeholder="form.provider === 'feishu'
                    ? 'https://open.feishu.cn/open-apis/bot/v2/hook/...'
                    : 'https://oapi.dingtalk.com/robot/send?access_token=...'"
                />
              </div>

              <div class="space-y-1">
                <div class="flex items-center justify-between gap-2">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
                    {{ form.provider === 'feishu' ? t('channels.drawer.feishuSecret') : t('channels.drawer.dingtalkSecret') }}
                  </label>
                  <div class="flex items-center gap-2">
                    <button
                      v-if="form.config.secret === '******'"
                      type="button"
                      class="text-[11px] underline cursor-pointer"
                      style="color: var(--tb-danger);"
                      @click="form.config.secret = ''"
                    >{{ t('channels.drawer.clear') }}</button>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? t('channels.drawer.hide') : t('channels.drawer.show') }}</button>
                  </div>
                </div>
                <input
                  v-model="form.config.secret"
                  :type="showSecret ? 'text' : 'password'"
                  class="tb-input font-mono text-xs"
                  :placeholder="form.provider === 'feishu' ? t('channels.drawer.feishuSecretPlaceholder') : t('channels.drawer.dingtalkSecretPlaceholder')"
                />
              </div>
            </template>

            <!-- 6. WeCom -->
            <template v-else-if="form.provider === 'wecom'">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('channels.drawer.wecomUrl') }}</label>
                <input
                  v-model="form.config.webhook_url"
                  type="url"
                  class="tb-input font-mono text-xs"
                  placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
                />
              </div>
            </template>

            <p v-if="editingId && hasMaskedSecret" class="text-[11px]" style="color: var(--tb-text-muted);">
              {{ t('channels.drawer.maskedHintPrefix') }} <span class="font-mono">******</span> {{ t('channels.drawer.maskedHintSuffix') }}
            </p>
          </div>

          <!-- Subscribed Events (checkboxes + quick buttons) -->
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
                {{ t('channels.drawer.eventsLabel', { selected: form.events.length, total: EVENT_OPTIONS.length }) }}
              </label>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  class="px-2 py-0.5 rounded-md text-[11px] border cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                  style="border-color: var(--tb-border-strong); color: var(--tb-text-secondary);"
                  @click="selectAllEvents"
                >{{ t('channels.drawer.selectAll') }}</button>
                <button
                  type="button"
                  class="px-2 py-0.5 rounded-md text-[11px] border cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                  style="border-color: var(--tb-border-strong); color: var(--tb-text-secondary);"
                  @click="selectApprovalEvents"
                >{{ t('channels.drawer.approvalsOnly') }}</button>
              </div>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-1.5">
              <label
                v-for="ev in EVENT_OPTIONS"
                :key="ev.value"
                class="flex items-center gap-2 px-2.5 py-2 rounded-lg border text-xs cursor-pointer transition-colors"
                :style="form.events.includes(ev.value)
                  ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                  : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
              >
                <input
                  v-model="form.events"
                  type="checkbox"
                  :value="ev.value"
                  class="w-3.5 h-3.5 accent-indigo-600 shrink-0"
                />
                <span class="font-medium truncate">{{ ev.label }}</span>
                <span class="font-mono text-[10px] opacity-70 ml-auto shrink-0">{{ ev.value }}</span>
              </label>
            </div>
          </div>

          <!-- Active Toggle -->
          <label
            class="flex items-center justify-between p-3 rounded-xl border cursor-pointer"
            style="border-color: var(--tb-border); background: var(--tb-subtle);"
          >
            <div>
              <div class="text-xs font-medium">{{ t('channels.drawer.enableTitle') }}</div>
              <div class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('channels.drawer.enableDesc') }}</div>
            </div>
            <input v-model="form.is_active" type="checkbox" class="w-4 h-4 accent-indigo-600" />
          </label>

          <p
            v-if="formErr"
            class="text-xs px-2.5 py-1.5 rounded-md"
            style="background: var(--tb-danger-soft); color: var(--tb-danger);"
          >{{ formErr }}</p>
        </form>

        <template #footer>
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">{{ t('channels.drawer.cancel') }}</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveChannel">
            {{ saving ? t('channels.drawer.saving') : (editingId ? t('channels.drawer.saveEdit') : t('channels.drawer.saveCreate')) }}
          </button>
        </template>
      </SlideDrawer>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  BellRing, Plus, Send, Pencil, Trash2, Info,
  Mail, Bot, ShieldCheck, MessageSquare, Sparkles, Building2,
} from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { t } = useI18n()
const { hasPermission, showToast } = useAuth()

const PROVIDERS = computed(() => [
  {
    value: 'smtp',
    label: t('channels.providers.smtp.label'),
    shortLabel: t('channels.providers.smtp.shortLabel'),
    sub: t('channels.providers.smtp.sub'),
    icon: Mail,
    badgeStyle: 'background: var(--tb-info-soft); color: var(--tb-info);',
    hint: t('channels.providers.smtp.hint'),
  },
  {
    value: 'qq_onebot',
    label: t('channels.providers.qq_onebot.label'),
    shortLabel: t('channels.providers.qq_onebot.shortLabel'),
    sub: t('channels.providers.qq_onebot.sub'),
    icon: Bot,
    badgeStyle: 'background: var(--tb-accent-soft); color: var(--tb-accent-text);',
    hint: t('channels.providers.qq_onebot.hint'),
  },
  {
    value: 'qq_official',
    label: t('channels.providers.qq_official.label'),
    shortLabel: t('channels.providers.qq_official.shortLabel'),
    sub: t('channels.providers.qq_official.sub'),
    icon: ShieldCheck,
    badgeStyle: 'background: var(--tb-accent-soft); color: var(--tb-accent-text);',
    hint: t('channels.providers.qq_official.hint'),
  },
  {
    value: 'feishu',
    label: t('channels.providers.feishu.label'),
    shortLabel: t('channels.providers.feishu.shortLabel'),
    sub: t('channels.providers.feishu.sub'),
    icon: MessageSquare,
    badgeStyle: 'background: var(--tb-success-soft); color: var(--tb-success);',
    hint: t('channels.providers.feishu.hint'),
  },
  {
    value: 'dingtalk',
    label: t('channels.providers.dingtalk.label'),
    shortLabel: t('channels.providers.dingtalk.shortLabel'),
    sub: t('channels.providers.dingtalk.sub'),
    icon: Sparkles,
    badgeStyle: 'background: var(--tb-warning-soft); color: var(--tb-warning);',
    hint: t('channels.providers.dingtalk.hint'),
  },
  {
    value: 'wecom',
    label: t('channels.providers.wecom.label'),
    shortLabel: t('channels.providers.wecom.shortLabel'),
    sub: t('channels.providers.wecom.sub'),
    icon: Building2,
    badgeStyle: 'background: var(--tb-success-soft); color: var(--tb-success);',
    hint: t('channels.providers.wecom.hint'),
  },
])

const EVENT_OPTIONS = computed(() => [
  { value: 'task.created', label: t('channels.events.task_created') },
  { value: 'task.updated', label: t('channels.events.task_updated') },
  { value: 'task.commented', label: t('channels.events.task_commented') },
  { value: 'flow.created', label: t('channels.events.flow_created') },
  { value: 'flow.step_approved', label: t('channels.events.flow_step_approved') },
  { value: 'flow.approved', label: t('channels.events.flow_approved') },
  { value: 'flow.rejected', label: t('channels.events.flow_rejected') },
  { value: 'flow.cancelled', label: t('channels.events.flow_cancelled') },
  { value: 'project.created', label: t('channels.events.project_created') },
])

const APPROVAL_EVENTS = [
  'flow.created',
  'flow.step_approved',
  'flow.approved',
  'flow.rejected',
  'flow.cancelled',
]

function defaultConfigFor(provider) {
  switch (provider) {
    case 'smtp':
      return { host: '', port: '587', tls_mode: 'starttls', username: '', password: '', from: '', to: '' }
    case 'qq_onebot':
      return { api_url: '', access_token: '', target_type: 'group', target_id: '' }
    case 'qq_official':
      return { app_id: '', app_secret: '', target_type: 'group', target_openid: '' }
    case 'feishu':
    case 'dingtalk':
      return { webhook_url: '', secret: '' }
    case 'wecom':
      return { webhook_url: '' }
    default:
      return {}
  }
}

const channels = ref([])
const loading = ref(false)
const testingId = ref(null)

const drawerOpen = ref(false)
const editingId = ref(null)
const saving = ref(false)
const formErr = ref('')
const showSecret = ref(false)

const form = reactive({
  name: '',
  provider: 'feishu',
  config: defaultConfigFor('feishu'),
  events: [...APPROVAL_EVENTS],
  is_active: true,
})

const activeProviderMeta = computed(() => providerMeta(form.provider))

const hasMaskedSecret = computed(() => {
  const cfg = form.config || {}
  return ['password', 'access_token', 'app_secret', 'secret'].some((k) => cfg[k] === '******')
})

function providerMeta(provider) {
  return PROVIDERS.value.find((p) => p.value === provider) || {
    value: provider,
    label: provider || t('channels.unknownProvider'),
    shortLabel: provider || t('channels.unknownShort'),
    sub: '',
    icon: BellRing,
    badgeStyle: 'background: var(--tb-subtle); color: var(--tb-text-secondary);',
    hint: '',
  }
}

function eventShortLabel(ev) {
  const found = EVENT_OPTIONS.value.find((item) => item.value === ev)
  return found ? found.label : ev
}

function maskUrl(raw) {
  if (!raw) return '-'
  try {
    const u = new URL(raw)
    const path = u.pathname || ''
    if (path.length <= 12) return `${u.origin}${path}`
    return `${u.origin}${path.slice(0, 8)}••••${path.slice(-4)}`
  } catch {
    if (raw.length <= 28) return raw
    return `${raw.slice(0, 16)}••••${raw.slice(-6)}`
  }
}

function channelTargetSummary(ch) {
  const cfg = ch?.config || {}
  switch (ch?.provider) {
    case 'smtp':
      return `${cfg.host || '-'}:${cfg.port || '587'} → ${cfg.to || '-'}`
    case 'qq_onebot':
      return `${cfg.target_type === 'private' ? t('channels.targetPrivate') : t('channels.targetGroup')} ${cfg.target_id || '-'} · ${maskUrl(cfg.api_url)}`
    case 'qq_official':
      return `${cfg.target_type === 'channel' ? t('channels.targetChannel') : t('channels.targetGroup')} ${cfg.target_openid || '-'} (AppID: ${cfg.app_id || '-'})`
    case 'feishu':
    case 'dingtalk':
    case 'wecom':
      return maskUrl(cfg.webhook_url)
    default:
      return '-'
  }
}

function statusBadgeStyle(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'success' || s === 'ok') {
    return 'background: var(--tb-success-soft); color: var(--tb-success);'
  }
  return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
}

function statusLabel(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'success' || s === 'ok') return t('channels.statusSuccess')
  if (s === 'failed') return t('channels.statusFailed')
  return status
}

function fmtTime(iso) {
  if (!iso) return ''
  return String(iso).replace('T', ' ').replace('Z', '')
}

function selectProvider(provider) {
  if (form.provider === provider) return
  form.provider = provider
  form.config = defaultConfigFor(provider)
  formErr.value = ''
  showSecret.value = false
}

function selectAllEvents() {
  form.events = EVENT_OPTIONS.value.map((e) => e.value)
}

function selectApprovalEvents() {
  form.events = [...APPROVAL_EVENTS]
}

async function load() {
  if (!hasPermission('team:manage')) return
  loading.value = true
  try {
    const res = await apiFetch('/notification-channels')
    channels.value = Array.isArray(res?.items) ? res.items : []
  } catch (err) {
    showToast(err.message || t('channels.errors.loadFailed'), 'error')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  formErr.value = ''
  showSecret.value = false
  form.name = ''
  form.provider = 'feishu'
  form.config = defaultConfigFor('feishu')
  form.events = [...APPROVAL_EVENTS]
  form.is_active = true
  drawerOpen.value = true
}

function openEdit(ch) {
  editingId.value = ch.id
  formErr.value = ''
  showSecret.value = false
  const provider = ch.provider || 'feishu'
  form.name = ch.name || ''
  form.provider = provider
  form.config = {
    ...defaultConfigFor(provider),
    ...(ch.config || {}),
  }
  if (provider === 'smtp' && form.config.port !== undefined && form.config.port !== null) {
    form.config.port = String(form.config.port)
  }
  form.events = Array.isArray(ch.events) ? [...ch.events] : []
  form.is_active = Boolean(ch.is_active)
  drawerOpen.value = true
}

function buildValidatedConfig() {
  const cfg = form.config || {}
  const trim = (v) => String(v ?? '').trim()

  switch (form.provider) {
    case 'smtp': {
      const host = trim(cfg.host)
      const port = trim(cfg.port) || '587'
      const tls_mode = trim(cfg.tls_mode) || 'starttls'
      const username = trim(cfg.username)
      const password = trim(cfg.password)
      const from = trim(cfg.from)
      const to = trim(cfg.to)
      if (!host || !port || !username || !from || !to) {
        return { error: t('channels.errors.smtpFields') }
      }
      if (!password) {
        return { error: t('channels.errors.smtpPwd') }
      }
      return { config: { host, port, tls_mode, username, password, from, to } }
    }
    case 'qq_onebot': {
      const api_url = trim(cfg.api_url)
      const access_token = trim(cfg.access_token)
      const target_type = trim(cfg.target_type) || 'group'
      const target_id = trim(cfg.target_id)
      if (!api_url || !target_id) {
        return { error: t('channels.errors.onebotFields') }
      }
      return { config: { api_url, access_token, target_type, target_id } }
    }
    case 'qq_official': {
      const app_id = trim(cfg.app_id)
      const app_secret = trim(cfg.app_secret)
      const target_type = trim(cfg.target_type) || 'group'
      const target_openid = trim(cfg.target_openid)
      if (!app_id || !app_secret || !target_openid) {
        return { error: t('channels.errors.qqOfficialFields') }
      }
      return { config: { app_id, app_secret, target_type, target_openid } }
    }
    case 'feishu':
    case 'dingtalk': {
      const webhook_url = trim(cfg.webhook_url)
      const secret = trim(cfg.secret)
      if (!webhook_url) {
        return { error: t('channels.errors.webhookUrl') }
      }
      return { config: { webhook_url, secret } }
    }
    case 'wecom': {
      const webhook_url = trim(cfg.webhook_url)
      if (!webhook_url) {
        return { error: t('channels.errors.wecomUrl') }
      }
      return { config: { webhook_url } }
    }
    default:
      return { error: t('channels.errors.unsupportedProvider') }
  }
}

async function saveChannel() {
  formErr.value = ''
  if (!form.name.trim()) {
    formErr.value = t('channels.errors.nameRequired')
    return
  }
  const { config, error } = buildValidatedConfig()
  if (error) {
    formErr.value = error
    return
  }
  if (!form.events.length) {
    formErr.value = t('channels.errors.selectEvent')
    return
  }

  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      provider: form.provider,
      config,
      events: [...form.events],
      is_active: Boolean(form.is_active),
    }

    if (!editingId.value) {
      const res = await apiFetch('/notification-channels', { method: 'POST', body: payload })
      const created = res?.channel || res
      channels.value.unshift(created)
      showToast(t('channels.toasts.created'), 'success')
    } else {
      const res = await apiFetch(`/notification-channels/${editingId.value}`, { method: 'PUT', body: payload })
      const updated = res?.channel || res
      channels.value = channels.value.map((c) => (c.id === updated.id ? updated : c))
      showToast(t('channels.toasts.updated'), 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || t('channels.errors.saveFailed')
  } finally {
    saving.value = false
  }
}

async function toggleActive(ch) {
  try {
    const res = await apiFetch(`/notification-channels/${ch.id}`, {
      method: 'PUT',
      body: { is_active: !ch.is_active },
    })
    const updated = res?.channel || res
    channels.value = channels.value.map((c) => (c.id === updated.id ? updated : c))
    showToast(updated.is_active ? t('channels.toasts.enabled') : t('channels.toasts.disabled'), 'success')
  } catch (err) {
    showToast(err.message || t('channels.errors.opFailed'), 'error')
  }
}

async function testChannel(ch) {
  testingId.value = ch.id
  try {
    const res = await apiFetch(`/notification-channels/${ch.id}/test`, { method: 'POST' })
    const ok = res?.status === 'success' || res?.ok === true
    if (res?.channel) {
      channels.value = channels.value.map((c) => (c.id === res.channel.id ? res.channel : c))
    } else {
      channels.value = channels.value.map((c) => (
        c.id === ch.id
          ? {
              ...c,
              last_status: ok ? 'success' : 'failed',
              last_error: ok ? '' : (res?.error || t('channels.errors.testFailed')),
              last_triggered_at: new Date().toISOString(),
            }
          : c
      ))
    }
    if (ok) {
      showToast(t('channels.toasts.testSuccess'), 'success')
    } else {
      showToast(t('channels.toasts.testFailedDetail', { error: res?.error || t('channels.errors.unknownError') }), 'error')
    }
  } catch (err) {
    showToast(err.message || t('channels.errors.testFailed'), 'error')
  } finally {
    testingId.value = null
  }
}

async function removeChannel(ch) {
  if (!confirm(t('channels.deleteConfirm', { name: ch.name }))) return
  try {
    await apiFetch(`/notification-channels/${ch.id}`, { method: 'DELETE' })
    channels.value = channels.value.filter((c) => c.id !== ch.id)
    showToast(t('channels.toasts.deleted'), 'success')
  } catch (err) {
    showToast(err.message || t('channels.errors.deleteFailed'), 'error')
  }
}

onMounted(load)
</script>
