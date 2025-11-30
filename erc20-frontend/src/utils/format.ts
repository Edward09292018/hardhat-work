// 格式化以太坊地址（显示前6位和后4位）
export const formatAddress = (address: string): string => {
  if (!address || address.length < 10) return address
  return `${address.slice(0, 6)}...${address.slice(-4)}`
}

// 格式化大数（Wei 转 Ether）
export const formatWeiToEther = (wei: string | number): string => {
  const weiStr = typeof wei === 'number' ? wei.toString() : wei
  const weiBigInt = BigInt(weiStr)
  const ether = Number(weiBigInt) / 1e18
  return ether.toFixed(4)
}

// 格式化数字（添加千分位）
export const formatNumber = (num: string | number): string => {
  const numStr = typeof num === 'number' ? num.toString() : num
  const numValue = parseFloat(numStr)
  if (isNaN(numValue)) return numStr
  return numValue.toLocaleString('en-US', {
    minimumFractionDigits: 0,
    maximumFractionDigits: 4,
  })
}

// 格式化日期时间
export const formatDateTime = (dateStr: string): string => {
  const date = new Date(dateStr)
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  })
}

// 格式化操作类型
export const formatOperationType = (type: string): string => {
  const typeMap: Record<string, string> = {
    mint: '铸造',
    burn: '销毁',
    transfer: '转账',
  }
  return typeMap[type] || type
}

// 获取操作类型颜色
export const getOperationTypeColor = (type: string): string => {
  const colorMap: Record<string, string> = {
    mint: '#42b983',    // 绿色 - 铸造
    burn: '#f56c6c',    // 红色 - 销毁
    transfer: '#409eff', // 蓝色 - 转账
  }
  return colorMap[type] || '#666'
}

