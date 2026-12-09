export function readQuery(options) {
  return options || {}
}

export function toNumber(value, fallback = 0) {
  const number = Number(value)
  return Number.isFinite(number) ? number : fallback
}

export function pick(obj, keys) {
  const result = {}
  keys.forEach((key) => {
    if (obj && obj[key] !== undefined && obj[key] !== null) result[key] = obj[key]
  })
  return result
}
