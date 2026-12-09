<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { MBanner, MButton, MLoadingIndicator } from '../../m3'

const props = defineProps<{
  buffer: ArrayBuffer
  ext: 'doc' | 'ppt'
  downloading?: boolean
}>()

const emit = defineEmits<{
  download: []
}>()

const loading = ref(true)
const extractedText = ref('')
const extractError = ref('')

function isPrintableChar(code: number): boolean {
  if (code === 9 || code === 10 || code === 13) return true
  if (code >= 0x20 && code <= 0x7e) return true
  if (code >= 0x4e00 && code <= 0x9fff) return true
  if (code >= 0x3000 && code <= 0x303f) return true
  if (code >= 0xff00 && code <= 0xffef) return true
  return false
}

function extractReadableRunsFromBytes(bytes: Uint8Array): string {
  const paragraphs: string[] = []
  // 1. Scan UTF-16LE sequences (widely used inside WordDocument/PowerPoint Document streams for CJK & Unicode text)
  let current = ''
  for (let i = 0; i + 1 < bytes.length; i += 2) {
    const code = bytes[i]! | (bytes[i + 1]! << 8)
    if (isPrintableChar(code)) {
      current += code === 13 ? '\n' : String.fromCharCode(code)
    } else {
      const cleaned = current.trim()
      if (cleaned.length >= 6 && /[\u4e00-\u9fffA-Za-z0-9]/.test(cleaned)) {
        paragraphs.push(cleaned)
      }
      current = ''
    }
  }
  if (current.trim().length >= 6) {
    paragraphs.push(current.trim())
  }

  // 2. Fallback ASCII runs if UTF-16LE yielded very little (e.g. legacy single-byte .doc/.ppt)
  if (paragraphs.length === 0) {
    let ascii = ''
    for (let i = 0; i < bytes.length; i++) {
      const b = bytes[i]!
      if (b === 10 || b === 13 || b === 9 || (b >= 0x20 && b <= 0x7e)) {
        ascii += b === 13 ? '\n' : String.fromCharCode(b)
      } else {
        const cleaned = ascii.trim()
        if (cleaned.length >= 8 && /[A-Za-z0-9]/.test(cleaned)) {
          paragraphs.push(cleaned)
        }
        ascii = ''
      }
    }
  }

  const deduped: string[] = []
  const seen = new Set<string>()
  for (const p of paragraphs) {
    const norm = p.replace(/\s+/g, ' ').trim()
    if (!norm || seen.has(norm)) continue
    if (norm.includes('Root Entry') || norm.includes('SummaryInformation') || norm.includes('Microsoft')) continue
    seen.add(norm)
    deduped.push(p)
    if (deduped.join('\n').length > 40000) break
  }
  return deduped.join('\n\n')
}

async function parseLegacyBinary() {
  loading.value = true
  extractError.value = ''
  extractedText.value = ''
  try {
    const CFB = await import('cfb')
    const container = CFB.read(new Uint8Array(props.buffer), { type: 'array' })
    const preferred =
      props.ext === 'doc'
        ? ['WordDocument', '1Table', '0Table']
        : ['PowerPoint Document', 'Current User']

    const chunks: string[] = []
    for (const name of preferred) {
      const entry = CFB.find(container, name)
      if (entry && entry.content) {
        const text = extractReadableRunsFromBytes(new Uint8Array(entry.content))
        if (text) chunks.push(text)
      }
    }
    if (chunks.length === 0) {
      for (const entry of container.FileIndex || []) {
        if (entry && entry.type === 2 && entry.content) {
          const text = extractReadableRunsFromBytes(new Uint8Array(entry.content))
          if (text) chunks.push(text)
        }
      }
    }

    extractedText.value = chunks.join('\n\n').trim()
    if (!extractedText.value) {
      extractError.value = '该旧版二进制文件可能已加密或仅包含图片/矢量内容，暂无法提取文本。'
    }
  } catch (e) {
    extractError.value = (e as Error).message || '无法在浏览器中解析该旧版二进制文档，请下载原文件查看。'
  } finally {
    loading.value = false
  }
}

watch(
  () => [props.buffer, props.ext],
  () => {
    void parseLegacyBinary()
  },
)

onMounted(() => {
  void parseLegacyBinary()
})
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3">
    <MBanner tone="warning" title="旧版二进制 Office 格式（纯前端文本降级预览）">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <span>
          当前文件为旧版二进制 .{{ ext }} 格式，浏览器端仅可尽力提取文档中的可读文本供快速检索；如需查看完整排版、公式与图片，请下载原文件打开。
        </span>
        <MButton
          variant="tonal"
          size="xs"
          icon="download"
          :loading="downloading"
          @click="emit('download')"
        >
          下载原文件
        </MButton>
      </div>
    </MBanner>

    <div v-if="loading" class="flex flex-1 flex-col items-center justify-center gap-3 py-12">
      <MLoadingIndicator contained :size="48" label="正在提取旧版文档文本..." />
      <p class="typescale-body-sm text-on-surface-variant">正在解析复合文档流中的文本内容...</p>
    </div>

    <div v-else-if="extractError" class="flex flex-1 items-center justify-center py-8">
      <MBanner tone="info" title="未提取到可读文本" class="w-full max-w-xl">
        {{ extractError }}
      </MBanner>
    </div>

    <pre
      v-else
      class="min-h-0 flex-1 overflow-auto whitespace-pre-wrap break-words rounded-2xl border border-outline-variant bg-surface-container-low p-4 typescale-body-md leading-relaxed text-on-surface"
    >{{ extractedText }}</pre>
  </div>
</template>
