<template>
  <view class="page">
    <view class="summary-card">
      <view class="summary-title">活动中心</view>
      <view class="summary-sub">招聘会 · 直播带岗 · 求职红包</view>
    </view>

    <view class="section-title">求职红包</view>
    <view v-if="packets.length" class="packets">
      <view v-for="packet in packets" :key="packet.id" class="packet">
        <view class="packet-main">
          <text class="packet-title">{{ packet.title }}</text>
          <text class="packet-amount">{{ formatMoney(packet.amount_remaining_cent) }} 元</text>
          <text class="packet-time">{{ formatDate(packet.start_at) }} 至 {{ formatDate(packet.end_at) }}</text>
        </view>
        <view
          class="claim-btn"
          :class="{ claimed: packet.my_claimed_amount_cent }"
          @tap="claim(packet)"
        >
          {{ packet.my_claimed_amount_cent ? `已领 ${formatMoney(packet.my_claimed_amount_cent)}元` : '领取' }}
        </view>
      </view>
    </view>
    <EmptyState v-else-if="!loading" text="暂无进行中的红包" />

    <view class="section-title">近期招聘会</view>
    <view v-for="fair in fairs" :key="fair.id" class="card fair" @tap="openFair(fair)">
      <view class="row-between">
        <text class="fair-title ellipsis">{{ fair.title }}</text>
        <text class="status status-info">{{ fairStatus(fair) }}</text>
      </view>
      <view class="tags fair-tags">
        <text class="tag">{{ fair.type === 'online' ? '线上' : '线下' }}</text>
        <text v-if="fair.venue" class="tag">{{ fair.venue }}</text>
        <text v-if="fair.company_count" class="tag">{{ fair.company_count }} 家企业</text>
      </view>
      <text class="fair-time">{{ formatDateTime(fair.start_at) }}</text>
    </view>
    <EmptyState v-if="!loading && !fairs.length" text="暂无招聘会" />

    <view class="section-title">直播带岗</view>
    <view v-for="room in liveRooms" :key="room.id" class="card live">
      <view class="row-between">
        <text class="live-title ellipsis">{{ room.title }}</text>
        <text class="status" :class="room.status === 'live' ? 'status-danger' : 'status-info'">
          {{ liveStatus(room.status) }}
        </text>
      </view>
      <text class="live-time">{{ formatDateTime(room.start_at) }} · {{ room.host_name || '企业HR' }}</text>
      <button class="btn btn-sm btn-line reserve" @tap="reserve(room)">
        {{ room.reserved ? '已预约' : '预约提醒' }}
      </button>
    </view>
    <EmptyState v-if="!loading && !liveRooms.length" text="暂无直播安排" />

    <view v-if="loading" class="spinner">加载中…</view>
  </view>
</template>

<script>
import {
  claimRedPacket,
  getActivitiesSummary,
  reserveLiveRoom
} from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import { formatDate, formatDateTime, formatMoney } from '@/utils/format'
import { requireLogin } from '@/utils/navigation'
import { errorMessage, success, toast } from '@/utils/toast'

export default {
  components: { EmptyState },
  data() {
    return {
      packets: [],
      fairs: [],
      liveRooms: [],
      loading: false
    }
  },
  onShow() {
    this.load()
  },
  onPullDownRefresh() {
    this.load().finally(() => uni.stopPullDownRefresh())
  },
  methods: {
    formatDate,
    formatDateTime,
    formatMoney,
    liveStatus(status) {
      return status === 'live' ? '直播中' : status === 'ended' ? '已结束' : '预告'
    },
    fairStatus(fair) {
      if (fair.status === 'ended') return '已结束'
      if (fair.status === 'cancelled') return '已取消'
      if (fair.status === 'draft') return '筹备中'
      if (fair.signup_deadline && new Date(fair.signup_deadline).getTime() < Date.now()) return '报名已截止'
      return '报名中'
    },
    async load() {
      this.loading = true
      try {
        const summary = await getActivitiesSummary()
        this.packets = summary.red_packets || []
        this.fairs = summary.job_fairs || []
        this.liveRooms = summary.live_rooms || []
      } catch (error) {
        toast(errorMessage(error, '活动加载失败'))
      } finally {
        this.loading = false
      }
    },
    async claim(packet) {
      if (packet.my_claimed_amount_cent) return
      if (!requireLogin()) return
      try {
        const result = await claimRedPacket(packet.id)
        packet.my_claimed_amount_cent = result.amount_cent
        success(`领取成功 ${formatMoney(result.amount_cent)} 元`)
      } catch (error) {
        toast(errorMessage(error, '领取失败'))
      }
    },
    openFair(fair) {
      uni.navigateTo({ url: `/pages/sub/activities/jobfair?id=${fair.id}` })
    },
    async reserve(room) {
      if (!requireLogin()) return
      if (room.reserved) {
        toast('已预约该直播')
        return
      }
      try {
        await reserveLiveRoom(room.id)
        room.reserved = true
        success('预约成功')
      } catch (error) {
        toast(errorMessage(error, '预约失败'))
      }
    }
  }
}
</script>

<style scoped>
.summary-card {
  padding: 36rpx 32rpx;
  border-radius: 24rpx;
  background: linear-gradient(135deg, var(--accent-deep), var(--accent-strong) 60%, var(--accent-glow));
  color: var(--card);
}

.summary-title {
  font-size: 40rpx;
  font-weight: 700;
}

.summary-sub {
  margin-top: 10rpx;
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.82);
}

.section-title {
  margin: 32rpx 4rpx 16rpx;
  font-size: 30rpx;
  font-weight: 600;
}

.packets {
  display: flex;
  flex-direction: column;
  gap: 16rpx;
}

.packet {
  display: flex;
  align-items: center;
  padding: 28rpx;
  border-radius: 24rpx;
  background: linear-gradient(120deg, var(--accent-soft), var(--accent-soft-2));
}

.packet-main {
  flex: 1;
  min-width: 0;
}

.packet-title {
  display: block;
  font-size: 28rpx;
  font-weight: 600;
  color: var(--accent-strong);
}

.packet-amount {
  display: block;
  margin-top: 8rpx;
  font-size: 34rpx;
  font-weight: 700;
  color: var(--accent-strong);
}

.packet-time {
  display: block;
  margin-top: 8rpx;
  font-size: 20rpx;
  color: var(--accent-strong);
}

.claim-btn {
  height: 64rpx;
  padding: 0 28rpx;
  border-radius: 32rpx;
  background: var(--accent-strong);
  color: var(--card);
  font-size: 24rpx;
  display: flex;
  align-items: center;
  flex-shrink: 0;
}

.claim-btn.claimed {
  background: rgba(234, 88, 12, 0.12);
  color: var(--accent-strong);
}

.fair,
.live {
  margin-bottom: 16rpx;
}

.fair-title,
.live-title {
  font-size: 29rpx;
  font-weight: 600;
  flex: 1;
  margin-right: 14rpx;
}

.fair-tags {
  margin-top: 16rpx;
}

.fair-time,
.live-time {
  display: block;
  margin-top: 14rpx;
  font-size: 23rpx;
  color: var(--placeholder);
}

.reserve {
  margin-top: 20rpx;
  align-self: flex-start;
  display: inline-flex;
  width: 180rpx;
}
</style>
