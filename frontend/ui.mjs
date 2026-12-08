import ui from '@nuxt/ui/vite'

export default function siteUi() {
  return ui({
    autoImport: false,
    components: false,
    colorMode: false,
    icon: { clientBundle: { scan: true } },
    experimental: { componentDetection: true },
    ui: { colors: { primary: 'emerald', neutral: 'slate' } }
  })
}
