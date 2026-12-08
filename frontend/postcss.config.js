import autoprefixer from 'autoprefixer'
import postcss from 'postcss'
import tailwind from 'tailwindcss-legacy'

const legacy = postcss([tailwind()])

export default {
  plugins: [
    {
      postcssPlugin: 'existing-site-styles',
      async Once(root, { result }) {
        if (result.opts.from?.endsWith('nuxt-dashboard.css')) return
        const output = await legacy.process(root, result.opts)
        result.messages.push(...output.messages)
      }
    },
    autoprefixer()
  ]
}
