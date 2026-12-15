<template>
  <view class="chat-page">
    <scroll-view
      class="messages"
      scroll-y
      :scroll-into-view="scrollTarget"
      :scroll-with-animation="true"
      @scrolltoupper="loadOlder"
    >
      <view v-if="hasMore" class="load-more" @tap="loadOlder">查看更早的消息</view>
      <view v-for="message in messages" :id="`msg-${message.id}`" :key="message.id" class="message-row" :class="rowClass(message)">
        <view v-if="message.sender_type !== 'user'" class="mini-avatar">
          {{ (message.sender && message.sender.name ? message.sender.name : '企').slice(0, 1) }}
        </view>
        <view class="bubble-wrap">
          <view class="bubble" :class="bubbleClass(message)">
            <text v-if="message.type === 'text'">{{ message.content }}</text>
            <text v-else-if="message.type === 'image'">[图片消息]</text>
            <text v-else>{{ (message.file && message.file.name) || '[文件消息]' }}</text>
          </view>
          <text class="time">{{ formatTime(message.created_at) }}</text>
        </view>
      </view>
      <view v-if="!messages.length && !loading" class="spinner">还没有消息，打个招呼吧</view>
      <view class="bottom-anchor" />
    </scroll-view>

    <view class="composer">
      <input
        v-model="draft"
        class="composer-input"
        placeholder="输入消息…"
        confirm-type="send"
        :adjust-position="true"
        @confirm="send"
      />
      <view class="send-btn" :class="{ disabled: !draft.trim() || sending }" @tap="send">发送</view>
    </view>
  </view>
</template>

<script>
import { listMessages, markConversationRead, sendMessage } from '@/api'
import { formatTime } from '@/utils/format'
import { requireLogin } from '@/utils/navigation'
import { errorMessage, toast } from '@/utils/toast'

export default {
  data() {
    return {
      id: 0,
      peerName: '聊天',
      messages: [],
      draft: '',
      loading: false,
      sending: false,
      hasMore: false,
      cursor: '',
      scrollTarget: '',
      pollTimer: null
    }
  },
  onLoad(options) {
    if (!requireLogin()) return
    this.id = Number(options.id)
    this.peerName = options.name ? decodeURIComponent(options.name) : '聊天'
    uni.setNavigationBarTitle({ title: this.peerName })
    this.load()
  },
  onShow() {
    if (!requireLogin()) return
    this.startPolling()
  },
  onHide() {
    this.stopPolling()
  },
  onUnload() {
    this.stopPolling()
  },
  methods: {
    formatTime,
    rowClass(message) {
      return {
        self: message.sender_type === 'user',
        system: message.sender_type === 'system'
      }
    },
    bubbleClass(message) {
      return {
        self: message.sender_type === 'user',
        system: message.sender_type === 'system'
      }
    },
    async load() {
      if (!this.id) return
      this.loading = true
      try {
        const result = await listMessages(this.id, { limit: 30 })
        this.messages = [...(result.list || [])].reverse()
        this.cursor = result.next_cursor || ''
        this.hasMore = Boolean(result.has_more)
        this.markRead()
        this.$nextTick(() => this.scrollToBottom())
      } catch (error) {
        toast(errorMessage(error, '消息加载失败'))
      } finally {
        this.loading = false
      }
    },
    async loadOlder() {
      if (!this.cursor || this.loading) return
      this.loading = true
      try {
        const result = await listMessages(this.id, { cursor: this.cursor, limit: 30 })
        const older = [...(result.list || [])].reverse()
        this.messages = older.concat(this.messages)
        this.cursor = result.next_cursor || ''
        this.hasMore = Boolean(result.has_more)
      } catch (error) {
        toast(errorMessage(error, '加载失败'))
      } finally {
        this.loading = false
      }
    },
    async refreshNew() {
      try {
        const result = await listMessages(this.id, { limit: 30 })
        const rows = [...(result.list || [])].reverse()
        if (rows.length > this.messages.length) {
          this.messages = rows
          this.markRead()
          this.$nextTick(() => this.scrollToBottom())
        }
      } catch (error) {
        // 轮询失败不打扰用户。
      }
    },
    markRead() {
      const last = this.messages[this.messages.length - 1]
      markConversationRead(this.id, last ? { through_message_id: last.id } : {}).catch(() => {})
    },
    scrollToBottom() {
      const last = this.messages[this.messages.length - 1]
      if (last) this.scrollTarget = `msg-${last.id}`
      setTimeout(() => {
        this.scrollTarget = ''
      }, 300)
    },
    async send() {
      const content = this.draft.trim()
      if (!content || this.sending) return
      this.sending = true
      try {
        const message = await sendMessage(this.id, {
          type: 'text',
          content,
          client_msg_id: `mp-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`
        })
        this.draft = ''
        this.messages.push(message)
        this.markRead()
        this.$nextTick(() => this.scrollToBottom())
      } catch (error) {
        toast(errorMessage(error, '发送失败'))
      } finally {
        this.sending = false
      }
    },
    startPolling() {
      this.stopPolling()
      this.pollTimer = setInterval(() => {
        this.refreshNew()
      }, 6000)
    },
    stopPolling() {
      if (this.pollTimer) {
        clearInterval(this.pollTimer)
        this.pollTimer = null
      }
    }
  }
}
</script>

<style scoped>
.chat-page {
  height: 100vh;
  display: flex;
  flex-direction: column;
  background: var(--line-soft);
}

.messages {
  flex: 1;
  padding: 24rpx;
  box-sizing: border-box;
}

.load-more {
  text-align: center;
  font-size: 22rpx;
  color: var(--muted);
  padding: 12rpx 0 26rpx;
}

.message-row {
  display: flex;
  align-items: flex-start;
  margin-bottom: 28rpx;
}

.message-row.self {
  flex-direction: row-reverse;
}

.message-row.system {
  justify-content: center;
}

.mini-avatar {
  width: 64rpx;
  height: 64rpx;
  border-radius: 50%;
  background: var(--primary-tint);
  color: var(--primary);
  font-size: 26rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 16rpx;
  flex-shrink: 0;
}

.bubble-wrap {
  max-width: 72%;
}

.self .bubble-wrap {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
}

.bubble {
  display: inline-block;
  padding: 20rpx 24rpx;
  border-radius: 20rpx;
  background: var(--card);
  color: var(--ink-deep);
  font-size: 28rpx;
  line-height: 1.55;
  word-break: break-all;
}

.bubble.self {
  background: var(--primary);
  color: var(--card);
}

.bubble.system {
  background: rgba(148, 163, 184, 0.18);
  color: var(--placeholder);
  font-size: 22rpx;
  padding: 10rpx 20rpx;
}

.time {
  display: block;
  margin-top: 8rpx;
  font-size: 20rpx;
  color: var(--muted);
}

.bottom-anchor {
  height: 20rpx;
}

.composer {
  display: flex;
  align-items: center;
  padding: 16rpx 20rpx calc(16rpx + env(safe-area-inset-bottom));
  background: var(--card);
  border-top: 2rpx solid var(--line);
}

.composer-input {
  flex: 1;
  height: 76rpx;
  border-radius: 38rpx;
  background: var(--line-soft);
  padding: 0 26rpx;
  font-size: 28rpx;
}

.send-btn {
  margin-left: 16rpx;
  height: 72rpx;
  padding: 0 30rpx;
  border-radius: 36rpx;
  background: var(--primary);
  color: var(--card);
  font-size: 26rpx;
  display: flex;
  align-items: center;
}

.send-btn.disabled {
  opacity: 0.5;
}
</style>
