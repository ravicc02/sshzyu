import DefaultTheme from 'vitepress/theme'
import { h } from 'vue'
import DocMeta from './DocMeta.vue'
import './custom.css'

export default {
  extends: DefaultTheme,
  Layout() {
    return h(DefaultTheme.Layout, null, {
      'doc-before': () => h(DocMeta)
    })
  }
}
