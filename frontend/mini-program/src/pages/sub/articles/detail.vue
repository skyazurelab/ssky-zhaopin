<template>
  <view class="page article-page">
    <view v-if="article">
      <view class="title">{{ article.title }}</view>
      <view class="meta">
        <text class="tag tag-primary">{{ articleCategoryText(article.category) }}</text>
        <text class="tiny muted">{{ article.author || '' }}</text>
        <text class="tiny muted">{{ formatDate(article.published_at) }}</text>
        <text v-if="article.view_count !== undefined" class="tiny muted">{{ article.view_count }} 阅读</text>
      </view>
      <image v-if="article.cover_url" :src="article.cover_url" class="cover" mode="widthFix" />
      <rich-text class="rich-text content" :nodes="content" />
    </view>
    <view v-if="loading" class="spinner">加载中…</view>
    <EmptyState v-if="!loading && !article" text="文章不存在或已下线" />
  </view>
</template>

<script>
import { getArticle } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import { articleCategoryText, formatDate } from '@/utils/format'
import { errorMessage, toast } from '@/utils/toast'

function toHtml(value) {
  const text = String(value || '')
  if (!text) return '<p>暂无内容</p>'
  if (/<[a-z][\s\S]*>/i.test(text)) return text
  return text
    .split(/\n+/)
    .filter(Boolean)
    .map((line) => `<p>${line}</p>`)
    .join('')
}

export default {
  components: { EmptyState },
  data() {
    return {
      id: 0,
      article: null,
      loading: false
    }
  },
  computed: {
    content() {
      return toHtml(this.article && this.article.content)
    }
  },
  onLoad(options) {
    this.id = Number(options.id)
    this.load()
  },
  methods: {
    articleCategoryText,
    formatDate,
    async load() {
      this.loading = true
      try {
        this.article = await getArticle(this.id)
      } catch (error) {
        toast(errorMessage(error, '文章加载失败'))
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style scoped>
.article-page {
  background: var(--card);
  padding: 32rpx;
  min-height: 100vh;
}

.title {
  font-size: 40rpx;
  font-weight: 700;
  line-height: 1.45;
}

.meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 16rpx;
  margin-top: 22rpx;
}

.cover {
  width: 100%;
  border-radius: 16rpx;
  margin-top: 28rpx;
}

.content {
  display: block;
  margin-top: 32rpx;
  line-height: 1.9;
  font-size: 29rpx;
}
</style>
