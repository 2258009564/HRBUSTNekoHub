/**
 * Node ESM 解析钩子：@material/material-color-utilities@0.4.0 的部分产物在内部
 * 使用了不带扩展名的相对 import（如 `./dynamic_color`），Node 的 ESM 解析器会直接报错。
 * 这里在解析失败时补上 `.js` 重试，仅供 scripts/gen-palette.mjs 使用。
 */
export async function resolve(specifier, context, nextResolve) {
  try {
    return await nextResolve(specifier, context)
  } catch (error) {
    const isRelative = specifier.startsWith('.') || specifier.startsWith('/')
    const hasExtension = /\.[cm]?js$/.test(specifier)
    if (isRelative && !hasExtension) {
      return nextResolve(`${specifier}.js`, context)
    }
    throw error
  }
}
