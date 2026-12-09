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
  background: #f8fafc;
}
</style>
