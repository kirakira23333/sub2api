import ui from '@nuxt/ui/vite'

export default function dashboardUi() {
  const plugins = [ui({
    autoImport: false,
    components: false,
    colorMode: false,
    theme: { prefix: 'nu', colors: ['primary'] },
    ui: { colors: { primary: 'emerald', neutral: 'slate' } }
  })].flat()

  // Existing pages compile with Tailwind 3 in PostCSS. Tailwind 4 owns the dashboard stylesheet.
  for (const plugin of plugins) {
    if (!plugin.name.startsWith('@tailwindcss/vite:') || !plugin.transform) continue
    const transform = plugin.transform.handler ?? plugin.transform
    plugin.transform = function (source, id, options) {
      if (id.split('?')[0].endsWith('/nuxt-dashboard.css')) return transform.call(this, source, id, options)
    }
  }
  return plugins
}
