export function toast(title, icon = 'none') {
  uni.showToast({ title: String(title || ''), icon, duration: 2000 })
}

export function success(title) {
  uni.showToast({ title: String(title || '操作成功'), icon: 'success', duration: 1500 })
}

export function loading(title = '加载中') {
  uni.showLoading({ title, mask: true })
}

export function hideLoading() {
  uni.hideLoading()
}

export function confirm(content, title = '提示') {
  return new Promise((resolve) => {
    uni.showModal({
      title,
      content,
      success: (res) => resolve(Boolean(res.confirm)),
      fail: () => resolve(false)
    })
  })
}

export function actionSheet(itemList) {
  return new Promise((resolve) => {
    uni.showActionSheet({
      itemList,
      success: (res) => resolve(res.tapIndex),
      fail: () => resolve(-1)
    })
  })
}

export function errorMessage(error, fallback = '操作失败') {
  if (!error) return fallback
  return error.message || error.msg || fallback
}
