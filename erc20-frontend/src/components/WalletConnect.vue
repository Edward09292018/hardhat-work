<template>
  <div class="wallet-connect">
    <button
      v-if="!wallet.isConnected"
      @click="handleConnect"
      :disabled="connecting || !hasMetaMask"
      class="btn-connect"
    >
      <span v-if="!hasMetaMask">请安装 MetaMask</span>
      <span v-else-if="connecting">连接中...</span>
      <span v-else>连接钱包</span>
    </button>
    <div v-else class="wallet-info">
      <div class="wallet-address">
        <span class="address-label">已连接:</span>
        <span class="address-value">{{ wallet.shortAddress }}</span>
        <button @click="copyAddress" class="btn-copy" title="复制地址">
          📋
        </button>
      </div>
      <button @click="handleDisconnect" class="btn-disconnect">断开</button>
    </div>
    <div v-if="error" class="error-message">{{ error }}</div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useWalletStore } from '../stores/wallet'

const wallet = useWalletStore()
const connecting = ref(false)
const error = ref('')

const hasMetaMask = wallet.checkMetaMask()

const handleConnect = async () => {
  connecting.value = true
  error.value = ''
  try {
    await wallet.connect()
  } catch (err: any) {
    error.value = err.message || '连接失败'
    console.error('连接钱包错误:', err)
  } finally {
    connecting.value = false
  }
}

const handleDisconnect = () => {
  wallet.disconnect()
  error.value = ''
}

const copyAddress = () => {
  if (wallet.address) {
    navigator.clipboard.writeText(wallet.address)
    // 可以添加一个提示
    alert('地址已复制到剪贴板')
  }
}

onMounted(() => {
  // 初始化时检查是否已连接
  wallet.init()
})
</script>

<style scoped>
.wallet-connect {
  display: flex;
  align-items: center;
  gap: 10px;
}

.btn-connect {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
  padding: 10px 20px;
  border-radius: 8px;
  cursor: pointer;
  font-size: 14px;
  font-weight: 500;
  transition: all 0.3s;
}

.btn-connect:hover:not(:disabled) {
  transform: translateY(-2px);
  box-shadow: 0 4px 8px rgba(102, 126, 234, 0.3);
}

.btn-connect:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.wallet-info {
  display: flex;
  align-items: center;
  gap: 10px;
  background: rgba(255, 255, 255, 0.1);
  padding: 8px 16px;
  border-radius: 8px;
}

.wallet-address {
  display: flex;
  align-items: center;
  gap: 8px;
}

.address-label {
  font-size: 12px;
  opacity: 0.8;
}

.address-value {
  font-family: monospace;
  font-size: 14px;
  font-weight: 500;
}

.btn-copy {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  padding: 4px 8px;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
  transition: background 0.2s;
}

.btn-copy:hover {
  background: rgba(255, 255, 255, 0.3);
}

.btn-disconnect {
  background: rgba(255, 255, 255, 0.2);
  color: white;
  border: none;
  padding: 6px 12px;
  border-radius: 6px;
  cursor: pointer;
  font-size: 12px;
  transition: background 0.2s;
}

.btn-disconnect:hover {
  background: rgba(255, 255, 255, 0.3);
}

.error-message {
  color: #ff6b6b;
  font-size: 12px;
  margin-top: 5px;
}
</style>

