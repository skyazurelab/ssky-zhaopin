<script>
import { refreshSession } from '@/auth/session'

export default {
  onLaunch() {
    refreshSession().catch(() => {})
  },
  onShow() {},
  onHide() {}
}
</script>

<style>
page {
  background: var(--bg);
}
</style>
