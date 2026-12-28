import { ref } from 'vue'

export function useAction() {
  const busy = ref(false)
  const error = ref('')
  async function run<T>(action: () => Promise<T>) {
    if (busy.value) return
    busy.value = true
    error.value = ''
    try {
      return await action()
    } catch (cause) {
      error.value = (cause as {message?: string})?.message || '操作没有完成，请重试。'
    } finally {
      busy.value = false
    }
  }
  return { busy, error, run }
}
