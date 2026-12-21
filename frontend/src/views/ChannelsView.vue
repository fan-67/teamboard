<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <BellRing class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">需要管理员权限</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">通知渠道管理仅对拥有 team:manage 权限的管理员开放。</p>
      <router-link to="/dashboard" class="tb-btn-ghost">返回总览看板</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 class="text-base font-semibold tracking-tight">通知渠道</h2>
          <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
            可插拔多端消息推送中心，支持 SMTP 邮件、QQ 机器人（OneBot / 官方）、飞书、钉钉与企业微信。
          </p>
        </div>
        <button type="button" class="tb-btn-primary shrink-0" @click="openCreate">
          <Plus class="w-4 h-4" />新增通知渠道
        </button>
      </div>

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
        加载通知渠道中…
      </div>

      <div v-else-if="channels.length === 0" class="tb-card py-12 text-center space-y-2.5">
        <BellRing class="w-8 h-8 mx-auto opacity-35" />
        <div class="text-sm font-medium">尚未配置通知渠道</div>
        <p class="text-xs" style="color: var(--tb-text-muted);">
          点击右上角「新增通知渠道」，接入 SMTP 邮件、QQ、飞书、钉钉或企业微信接收团队动态。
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
                :title="ch.is_active ? '点击停用该渠道' : '点击启用该渠道'"
                @click="toggleActive(ch)"
              >
                <span
                  class="w-1.5 h-1.5 rounded-full"
                  :style="{ backgroundColor: ch.is_active ? 'var(--tb-success)' : 'var(--tb-text-muted)' }"
                />
                {{ ch.is_active ? '已启用' : '已停用' }}
              </button>
            </div>

            <!-- Subscribed events -->
            <div class="flex flex-wrap items-center gap-1.5">
              <span
                class="text-[11px] px-2 py-0.5 rounded-md font-medium"
                style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
              >
                已订阅 {{ ch.events?.length || 0 }} 个事件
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
                <span>最近投递：</span>
                <span
                  v-if="ch.last_status"
                  class="font-mono px-1.5 py-0.5 rounded text-[11px]"
                  :style="statusBadgeStyle(ch.last_status)"
                >{{ statusLabel(ch.last_status) }}</span>
                <span v-else>尚未触发</span>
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
                {{ testingId === ch.id ? '发送中…' : '发送测试' }}
              </button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="openEdit(ch)"
              >
                <Pencil class="w-3.5 h-3.5" />编辑
              </button>
              <button
                type="button"
                class="tb-btn-danger !py-1.5 !px-2.5 text-xs"
                @click="removeChannel(ch)"
              >
                <Trash2 class="w-3.5 h-3.5" />删除
              </button>
            </div>
          </div>
        </article>
      </div>

      <!-- Create / Edit Drawer -->
      <SlideDrawer
        :open="drawerOpen"
        subtitle="NOTIFICATION CHANNELS"
        :title="editingId ? '编辑通知渠道' : '新增通知渠道'"
        @close="drawerOpen = false"
      >
        <form class="space-y-4" @submit.prevent="saveChannel">
          <!-- Name -->
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">渠道名称 *</label>
            <input
              v-model="form.name"
              type="text"
              class="tb-input"
              placeholder="如：研发群 QQ 通知 / 审批邮件提醒"
              maxlength="60"
              required
            />
          </div>

          <!-- 6-Provider Selector -->
          <div class="space-y-1.5">
            <label class="text-xs font-medium block" style="color: var(--tb-text-secondary);">通知类型 *</label>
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
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">SMTP 服务器 *</label>
                  <input v-model="form.config.host" type="text" class="tb-input font-mono text-xs" placeholder="smtp.qq.com" />
                </div>
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">端口 *</label>
                  <input v-model="form.config.port" type="text" class="tb-input font-mono text-xs" placeholder="587" />
                </div>
              </div>

              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">加密方式 (TLS)</label>
                <select v-model="form.config.tls_mode" class="tb-input text-xs">
                  <option value="starttls">STARTTLS（常用端口 587）</option>
                  <option value="ssl">SSL / TLS（常用端口 465）</option>
                  <option value="none">无加密（仅内网 25 端口）</option>
                </select>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">认证账号 *</label>
                  <input v-model="form.config.username" type="text" class="tb-input font-mono text-xs" placeholder="notice@qq.com" />
                </div>
                <div class="space-y-1">
                  <div class="flex items-center justify-between gap-2">
                    <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">密码 / 授权码 *</label>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? '隐藏' : '显示' }}</button>
                  </div>
                  <input
                    v-model="form.config.password"
                    :type="showSecret ? 'text' : 'password'"
                    class="tb-input font-mono text-xs"
                    placeholder="邮箱密码或 SMTP 授权码"
                  />
                </div>
              </div>

              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">发件人地址 (From) *</label>
                <input v-model="form.config.from" type="text" class="tb-input font-mono text-xs" placeholder="TeamBoard <notice@qq.com>" />
              </div>

              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">收件人邮箱 (To，逗号分隔) *</label>
                <input v-model="form.config.to" type="text" class="tb-input font-mono text-xs" placeholder="dev@example.com, pm@example.com" />
              </div>
            </template>

            <!-- 2. QQ OneBot v11 -->
            <template v-else-if="form.provider === 'qq_onebot'">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">OneBot HTTP API 地址 *</label>
                <input v-model="form.config.api_url" type="url" class="tb-input font-mono text-xs" placeholder="http://napcat:3000" />
              </div>

              <div class="space-y-1">
                <div class="flex items-center justify-between gap-2">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">Access Token（可选）</label>
                  <div class="flex items-center gap-2">
                    <button
                      v-if="form.config.access_token === '******'"
                      type="button"
                      class="text-[11px] underline cursor-pointer"
                      style="color: var(--tb-danger);"
                      @click="form.config.access_token = ''"
                    >清除</button>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? '隐藏' : '显示' }}</button>
                  </div>
                </div>
                <input
                  v-model="form.config.access_token"
                  :type="showSecret ? 'text' : 'password'"
                  class="tb-input font-mono text-xs"
                  placeholder="可选，服务端未设置 Token 可留空"
                />
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">推送目标类型 *</label>
                  <select v-model="form.config.target_type" class="tb-input text-xs">
                    <option value="group">QQ 群聊 (group)</option>
                    <option value="private">好友私聊 (private)</option>
                  </select>
                </div>
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
                    {{ form.config.target_type === 'private' ? '目标 QQ 号 *' : '目标群号 *' }}
                  </label>
                  <input
                    v-model="form.config.target_id"
                    type="text"
                    class="tb-input font-mono text-xs"
                    :placeholder="form.config.target_type === 'private' ? '如：10001234' : '如：987654321'"
                  />
                </div>
              </div>
            </template>

            <!-- 3. QQ Official -->
            <template v-else-if="form.provider === 'qq_official'">
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">AppID *</label>
                  <input v-model="form.config.app_id" type="text" class="tb-input font-mono text-xs" placeholder="如：102030405" />
                </div>
                <div class="space-y-1">
                  <div class="flex items-center justify-between gap-2">
                    <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">AppSecret *</label>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? '隐藏' : '显示' }}</button>
                  </div>
                  <input
                    v-model="form.config.app_secret"
                    :type="showSecret ? 'text' : 'password'"
                    class="tb-input font-mono text-xs"
                    placeholder="机器人 AppSecret"
                  />
                </div>
              </div>

              <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">推送场景 *</label>
                  <select v-model="form.config.target_type" class="tb-input text-xs">
                    <option value="group">QQ 群 (group)</option>
                    <option value="channel">频道子频道 (channel)</option>
                  </select>
                </div>
                <div class="space-y-1">
                  <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
                    {{ form.config.target_type === 'channel' ? '子频道 Channel ID *' : '群 Group OpenID *' }}
                  </label>
                  <input
                    v-model="form.config.target_openid"
                    type="text"
                    class="tb-input font-mono text-xs"
                    :placeholder="form.config.target_type === 'channel' ? '子频道 ID' : '群 OpenID'"
                  />
                </div>
              </div>
            </template>

            <!-- 4. Feishu / 5. DingTalk -->
            <template v-else-if="form.provider === 'feishu' || form.provider === 'dingtalk'">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">机器人 Webhook 地址 *</label>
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
                    {{ form.provider === 'feishu' ? '签名密钥（可选）' : '加签密钥（可选）' }}
                  </label>
                  <div class="flex items-center gap-2">
                    <button
                      v-if="form.config.secret === '******'"
                      type="button"
                      class="text-[11px] underline cursor-pointer"
                      style="color: var(--tb-danger);"
                      @click="form.config.secret = ''"
                    >清除</button>
                    <button
                      type="button"
                      class="text-[11px] cursor-pointer"
                      style="color: var(--tb-text-muted);"
                      @click="showSecret = !showSecret"
                    >{{ showSecret ? '隐藏' : '显示' }}</button>
                  </div>
                </div>
                <input
                  v-model="form.config.secret"
                  :type="showSecret ? 'text' : 'password'"
                  class="tb-input font-mono text-xs"
                  :placeholder="form.provider === 'feishu' ? '未开启签名校验可留空' : '如：SECxxxxxxxxxxxxxxxx'"
                />
              </div>
            </template>

            <!-- 6. WeCom -->
            <template v-else-if="form.provider === 'wecom'">
              <div class="space-y-1">
                <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">企业微信机器人 Webhook 地址 *</label>
                <input
                  v-model="form.config.webhook_url"
                  type="url"
                  class="tb-input font-mono text-xs"
                  placeholder="https://qyapi.weixin.qq.com/cgi-bin/webhook/send?key=..."
                />
              </div>
            </template>

            <p v-if="editingId && hasMaskedSecret" class="text-[11px]" style="color: var(--tb-text-muted);">
              密钥字段保留 <span class="font-mono">******</span> 表示沿用服务器已保存密钥，输入新值即可覆盖。
            </p>
          </div>

          <!-- Subscribed Events (checkboxes + quick buttons) -->
          <div class="space-y-2">
            <div class="flex items-center justify-between gap-2">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
                订阅事件 ({{ form.events.length }}/{{ EVENT_OPTIONS.length }})
              </label>
              <div class="flex items-center gap-1.5">
                <button
                  type="button"
                  class="px-2 py-0.5 rounded-md text-[11px] border cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                  style="border-color: var(--tb-border-strong); color: var(--tb-text-secondary);"
                  @click="selectAllEvents"
                >全选</button>
                <button
                  type="button"
                  class="px-2 py-0.5 rounded-md text-[11px] border cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                  style="border-color: var(--tb-border-strong); color: var(--tb-text-secondary);"
                  @click="selectApprovalEvents"
                >仅审批</button>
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
              <div class="text-xs font-medium">启用该渠道</div>
              <div class="text-[11px]" style="color: var(--tb-text-muted);">关闭后将暂停通过该渠道推送事件通知</div>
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
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">取消</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveChannel">
            {{ saving ? '保存中…' : (editingId ? '保存修改' : '创建渠道') }}
          </button>
        </template>
      </SlideDrawer>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import {
  BellRing, Plus, Send, Pencil, Trash2, Info,
  Mail, Bot, ShieldCheck, MessageSquare, Sparkles, Building2,
} from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { hasPermission, showToast } = useAuth()

const PROVIDERS = [
  {
    value: 'smtp',
    label: 'SMTP 邮件',
    shortLabel: 'SMTP 邮件',
    sub: '邮箱直投',
    icon: Mail,
    badgeStyle: 'background: var(--tb-info-soft); color: var(--tb-info);',
    hint: 'QQ 邮箱常用 smtp.qq.com（465/SSL 或 587/STARTTLS，密码填授权码）；163 邮箱 smtp.163.com（465/SSL）；Gmail smtp.gmail.com（587/STARTTLS，需应用专用密码）。',
  },
  {
    value: 'qq_onebot',
    label: 'QQ 机器人 · OneBot',
    shortLabel: 'QQ OneBot',
    sub: 'NapCat / Lagrange',
    icon: Bot,
    badgeStyle: 'background: var(--tb-accent-soft); color: var(--tb-accent-text);',
    hint: '兼容 NapCat、Lagrange、go-cqhttp 等 OneBot v11 HTTP 服务；填写服务地址与 Access Token（如已配置），支持推送到群聊或私聊。',
  },
  {
    value: 'qq_official',
    label: 'QQ 官方机器人',
    shortLabel: 'QQ 官方',
    sub: 'q.qq.com',
    icon: ShieldCheck,
    badgeStyle: 'background: var(--tb-accent-soft); color: var(--tb-accent-text);',
    hint: '前往 QQ 开放平台（q.qq.com）创建机器人获取 AppID 与 AppSecret；支持按群 Group OpenID 或频道子频道 ID 推送消息。',
  },
  {
    value: 'feishu',
    label: '飞书机器人',
    shortLabel: '飞书机器人',
    sub: '自定义 Webhook',
    icon: MessageSquare,
    badgeStyle: 'background: var(--tb-success-soft); color: var(--tb-success);',
    hint: '在飞书群「设置 → 群机器人 → 添加自定义机器人」获取 Webhook 地址；若开启了签名校验，请同步填入对应密钥。',
  },
  {
    value: 'dingtalk',
    label: '钉钉机器人',
    shortLabel: '钉钉机器人',
    sub: '群聊加签推送',
    icon: Sparkles,
    badgeStyle: 'background: var(--tb-warning-soft); color: var(--tb-warning);',
    hint: '在钉钉群「群设置 → 智能群助手 → 添加自定义机器人」获取 Webhook 地址；安全设置推荐勾选「加签」并填入 SEC 开头的密钥。',
  },
  {
    value: 'wecom',
    label: '企业微信机器人',
    shortLabel: '企业微信',
    sub: '群机器人 Webhook',
    icon: Building2,
    badgeStyle: 'background: var(--tb-success-soft); color: var(--tb-success);',
    hint: '在企业微信群「群聊设置 → 群机器人 → 添加机器人」复制 Webhook 地址即可推送通知。',
  },
]

const EVENT_OPTIONS = [
  { value: 'task.created', label: '任务创建' },
  { value: 'task.updated', label: '任务更新' },
  { value: 'task.commented', label: '任务评论' },
  { value: 'flow.created', label: '发起审批' },
  { value: 'flow.step_approved', label: '节点通过' },
  { value: 'flow.approved', label: '审批通过' },
  { value: 'flow.rejected', label: '审批驳回' },
  { value: 'flow.cancelled', label: '审批撤销' },
  { value: 'project.created', label: '空间创建' },
]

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
  return PROVIDERS.find((p) => p.value === provider) || {
    value: provider,
    label: provider || '未知渠道',
    shortLabel: provider || '未知',
    sub: '',
    icon: BellRing,
    badgeStyle: 'background: var(--tb-subtle); color: var(--tb-text-secondary);',
    hint: '',
  }
}

function eventShortLabel(ev) {
  const found = EVENT_OPTIONS.find((item) => item.value === ev)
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
      return `${cfg.target_type === 'private' ? '私聊' : 'QQ群'} ${cfg.target_id || '-'} · ${maskUrl(cfg.api_url)}`
    case 'qq_official':
      return `${cfg.target_type === 'channel' ? '子频道' : 'QQ群'} ${cfg.target_openid || '-'} (AppID: ${cfg.app_id || '-'})`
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
  if (s === 'success' || s === 'ok') return '成功'
  if (s === 'failed') return '失败'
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
  form.events = EVENT_OPTIONS.map((e) => e.value)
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
    showToast(err.message || '加载通知渠道失败', 'error')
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
        return { error: '请填写完整的 SMTP 服务器、端口、账号、发件人与收件人' }
      }
      if (!password) {
        return { error: '请填写 SMTP 密码或授权码' }
      }
      return { config: { host, port, tls_mode, username, password, from, to } }
    }
    case 'qq_onebot': {
      const api_url = trim(cfg.api_url)
      const access_token = trim(cfg.access_token)
      const target_type = trim(cfg.target_type) || 'group'
      const target_id = trim(cfg.target_id)
      if (!api_url || !target_id) {
        return { error: '请填写 OneBot HTTP API 地址和目标群号/QQ号' }
      }
      return { config: { api_url, access_token, target_type, target_id } }
    }
    case 'qq_official': {
      const app_id = trim(cfg.app_id)
      const app_secret = trim(cfg.app_secret)
      const target_type = trim(cfg.target_type) || 'group'
      const target_openid = trim(cfg.target_openid)
      if (!app_id || !app_secret || !target_openid) {
        return { error: '请填写 AppID、AppSecret 与目标 OpenID / 子频道 ID' }
      }
      return { config: { app_id, app_secret, target_type, target_openid } }
    }
    case 'feishu':
    case 'dingtalk': {
      const webhook_url = trim(cfg.webhook_url)
      const secret = trim(cfg.secret)
      if (!webhook_url) {
        return { error: '请填写机器人 Webhook 地址' }
      }
      return { config: { webhook_url, secret } }
    }
    case 'wecom': {
      const webhook_url = trim(cfg.webhook_url)
      if (!webhook_url) {
        return { error: '请填写企业微信机器人 Webhook 地址' }
      }
      return { config: { webhook_url } }
    }
    default:
      return { error: '不支持的通知渠道类型' }
  }
}

async function saveChannel() {
  formErr.value = ''
  if (!form.name.trim()) {
    formErr.value = '渠道名称不能为空'
    return
  }
  const { config, error } = buildValidatedConfig()
  if (error) {
    formErr.value = error
    return
  }
  if (!form.events.length) {
    formErr.value = '请至少选择一个订阅事件'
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
      showToast('通知渠道已创建', 'success')
    } else {
      const res = await apiFetch(`/notification-channels/${editingId.value}`, { method: 'PUT', body: payload })
      const updated = res?.channel || res
      channels.value = channels.value.map((c) => (c.id === updated.id ? updated : c))
      showToast('通知渠道已更新', 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || '保存失败'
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
    showToast(updated.is_active ? '已启用通知渠道' : '已停用通知渠道', 'success')
  } catch (err) {
    showToast(err.message || '操作失败', 'error')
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
              last_error: ok ? '' : (res?.error || '测试发送失败'),
              last_triggered_at: new Date().toISOString(),
            }
          : c
      ))
    }
    if (ok) {
      showToast('测试通知发送成功', 'success')
    } else {
      showToast(`测试通知发送失败：${res?.error || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(err.message || '测试发送失败', 'error')
  } finally {
    testingId.value = null
  }
}

async function removeChannel(ch) {
  if (!confirm(`确定删除通知渠道「${ch.name}」吗？`)) return
  try {
    await apiFetch(`/notification-channels/${ch.id}`, { method: 'DELETE' })
    channels.value = channels.value.filter((c) => c.id !== ch.id)
    showToast('通知渠道已删除', 'success')
  } catch (err) {
    showToast(err.message || '删除失败', 'error')
  }
}

onMounted(load)
</script>
