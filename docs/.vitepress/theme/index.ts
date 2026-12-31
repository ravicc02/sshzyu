import DefaultTheme from 'vitepress/theme'
import { h } from 'vue'
import DocMeta from './DocMeta.vue'
import ConnectPage from './ConnectPage.vue'
import './custom.css'

export default {
  extends: DefaultTheme,
  enhanceApp({ app }) { app.component('ConnectPage', ConnectPage) },
  Layout() {
    return h(DefaultTheme.Layout, null, {
      'doc-before': () => h(DocMeta)
    })
  }
}
