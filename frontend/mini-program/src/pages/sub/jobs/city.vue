<template>
  <view class="page">
    <view class="toolbar">
      <text v-if="step === 'city'" class="back" @tap="backToProvince">‹ 返回</text>
      <text class="toolbar-title">{{ step === 'province' ? '选择省份' : province.name }}</text>
    </view>

    <view class="card">
      <view v-if="step === 'province'" class="option current" @tap="selectNationwide">
        <text>全国</text>
        <text v-if="!currentCode" class="check">✓</text>
      </view>
      <view
        v-for="item in options"
        :key="item.code"
        class="option"
        @tap="select(item)"
      >
        <text>{{ item.name }}</text>
        <text v-if="currentCode === item.code" class="check">✓</text>
        <text v-else-if="step === 'province'" class="nav-arrow">›</text>
      </view>
      <view v-if="loading" class="spinner">加载中…</view>
      <view v-if="!loading && !options.length" class="spinner">暂无可选城市</view>
    </view>
  </view>
</template>

<script>
import { listRegions } from '@/api'
import { errorMessage, toast } from '@/utils/toast'

export default {
  data() {
    return {
      step: 'province',
      loading: false,
      province: null,
      provinces: [],
      cities: [],
      currentCode: ''
    }
  },
  computed: {
    options() {
      return this.step === 'province' ? this.provinces : this.cities
    }
  },
  onLoad() {
    const saved = uni.getStorageSync('recruit_city')
    if (saved && saved.code) this.currentCode = saved.code
    this.loadProvinces()
  },
  methods: {
    async loadProvinces() {
      this.loading = true
      try {
        const result = await listRegions({ level: 'province' })
        this.provinces = result.list || []
      } catch (error) {
        toast(errorMessage(error, '城市加载失败'))
      } finally {
        this.loading = false
      }
    },
    async select(item) {
      if (this.step === 'province') {
        this.province = item
        this.step = 'city'
        this.loading = true
        try {
          const result = await listRegions({ parent_code: item.code, level: 'city' })
          this.cities = result.list || []
        } catch (error) {
          toast(errorMessage(error, '城市加载失败'))
        } finally {
          this.loading = false
        }
        return
      }
      this.commit({ code: item.code, name: item.name, province_code: this.province.code })
    },
    selectNationwide() {
      this.commit({ code: '', name: '全国' })
    },
    commit(city) {
      uni.setStorageSync('recruit_city', city)
      uni.$emit('city:change', city)
      uni.navigateBack()
    },
    backToProvince() {
      this.step = 'province'
      this.cities = []
    }
  }
}
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  padding: 4rpx 0 24rpx;
}

.back {
  color: var(--primary);
  font-size: 28rpx;
  margin-right: 20rpx;
}

.toolbar-title {
  font-size: 32rpx;
  font-weight: 600;
}

.option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 30rpx 4rpx;
  border-bottom: 2rpx solid var(--line-soft);
  font-size: 28rpx;
}

.option:last-child {
  border-bottom: none;
}

.current {
  color: var(--primary);
}

.check {
  color: var(--primary);
  font-weight: 600;
}
</style>
