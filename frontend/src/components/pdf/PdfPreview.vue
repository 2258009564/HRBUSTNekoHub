<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import type {
  PDFDocumentLoadingTask,
  PDFDocumentProxy,
  PDFPageProxy,
  PDFWorker,
  RenderTask,
  TextLayer,
} from 'pdfjs-dist/types/src/pdf'
import pdfWorkerUrl from 'pdfjs-dist/legacy/build/pdf.worker.min.mjs?url'
import {
  MBanner,
  MButton,
  MIconButton,
  MLoadingIndicator,
  MProgressLinear,
  MTooltip,
} from '../../m3'
import { formatBytes } from '../../utils/format'

const props = withDefaults(
  defineProps<{
    previewUrl: string
    fileName?: string
    fileSize?: number
    downloading?: boolean
  }>(),
  { fileName: '', fileSize: 0, downloading: false },
)

const emit = defineEmits<{
  download: []
  retry: []
}>()

interface PageSlot {
  pageNumber: number
  baseWidth: number
  baseHeight: number
  measured: boolean
}

interface PageRuntime {
  page?: PDFPageProxy
  renderTask?: RenderTask
  textLayer?: TextLayer
  renderedScale?: number
  renderedRotation?: number
  renderSeq: number
}

const MIN_SCALE = 0.5
const MAX_SCALE = 3.0
const SCALE_PRESETS = [0.5, 0.67, 0.75, 0.9, 1.0, 1.15, 1.25, 1.5, 1.75, 2.0, 2.5, 3.0]
const RENDER_BUFFER_PAGES = 2
const MAX_ACTIVE_CANVASES = 10
const MAX_DPR = 2.5
const MAX_CANVAS_PIXELS = 12_000_000

const viewportEl = ref<HTMLElement | null>(null)
const pagesStageEl = ref<HTMLElement | null>(null)

const phase = ref<'loading' | 'parsing' | 'ready' | 'error'>('loading')
const errorKind = ref<'password' | 'corrupt' | 'network'>('network')
const errorMessage = ref('')
const loadedBytes = ref(0)
const totalBytes = ref(0)

const totalPages = ref(0)
const currentPage = ref(1)
const pageInput = ref('1')
const pageInputFocused = ref(false)
const fitWidth = ref(true)
const manualScale = ref(1)
const viewportWidth = ref(0)
const userRotation = ref<0 | 90 | 180 | 270>(0)

const pageSlots = ref<PageSlot[]>([])
const activePages = ref<Set<number>>(new Set())
const renderedPages = ref<Set<number>>(new Set())

// 双指捏合缩放临时 CSS 缩放态，松手后提交为真实倍率重绘
const pinchPreviewScale = ref(1)
const pinchOrigin = ref('50% 0%')
const isPinching = ref(false)

let pdfjsModule: typeof import('pdfjs-dist/legacy/build/pdf.mjs') | null = null
let pdfDoc: PDFDocumentProxy | null = null
let pdfWorker: PDFWorker | null = null
let loadingTask: PDFDocumentLoadingTask | null = null
let fetchAbort: AbortController | null = null
let resizeObserver: ResizeObserver | null = null
let intersectionObserver: IntersectionObserver | null = null
let rerenderTimer: number | null = null
let loadSeq = 0
let renderEpoch = 0
let unmounted = false

const slotElements = new Map<number, HTMLElement>()
const canvasElements = new Map<number, HTMLCanvasElement>()
const textLayerElements = new Map<number, HTMLDivElement>()
const pageRuntimes = new Map<number, PageRuntime>()
const visibleRatios = new Map<number, number>()

// 捏合手势追踪状态
let pinchStartDist = 0
let pinchStartScale = 1
let pinchActive = false

function clamp(val: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, val))
}

function pdfAssetBase(dir: string): string {
  const rawBase = import.meta.env.BASE_URL || '/'
  const normalized = rawBase.endsWith('/') ? rawBase : `${rawBase}/`
  return `${normalized}pdfjs/${dir}/`
}

function rotatedBaseDims(slot: PageSlot): { width: number; height: number } {
  return userRotation.value % 180 === 0
    ? { width: slot.baseWidth, height: slot.baseHeight }
    : { width: slot.baseHeight, height: slot.baseWidth }
}

const fitWidthScale = computed(() => {
  const firstSlot = pageSlots.value[0]
  if (!firstSlot || viewportWidth.value <= 0) return 1
  const { width } = rotatedBaseDims(firstSlot)
  const horizontalPadding = viewportWidth.value >= 640 ? 48 : 20
  const usable = Math.max(220, viewportWidth.value - horizontalPadding)
  return clamp(usable / Math.max(1, width), MIN_SCALE, MAX_SCALE)
})

const effectiveScale = computed(() =>
  fitWidth.value ? fitWidthScale.value : manualScale.value,
)

const displayScalePercent = computed(() =>
  Math.round(effectiveScale.value * pinchPreviewScale.value * 100),
)

const progressPercent = computed(() => {
  if (totalBytes.value <= 0) return 0
  return Math.min(100, Math.round((loadedBytes.value / totalBytes.value) * 100))
})

const isIndeterminate = computed(
  () => phase.value === 'parsing' || totalBytes.value <= 0,
)

const errorTitle = computed(() => {
  if (errorKind.value === 'password') return '该 PDF 已加密，暂无法在线预览'
  if (errorKind.value === 'corrupt') return 'PDF 解析失败'
  return '无法加载 PDF 文档'
})

function pageDisplayWidth(slot: PageSlot): number {
  return Math.max(1, Math.round(rotatedBaseDims(slot).width * effectiveScale.value))
}

function pageDisplayHeight(slot: PageSlot): number {
  return Math.max(1, Math.round(rotatedBaseDims(slot).height * effectiveScale.value))
}

function getRuntime(pageNumber: number): PageRuntime {
  let runtime = pageRuntimes.get(pageNumber)
  if (!runtime) {
    runtime = { renderSeq: 0 }
    pageRuntimes.set(pageNumber, runtime)
  }
  return runtime
}

function disposePageRuntime(pageNumber: number) {
  const runtime = pageRuntimes.get(pageNumber)
  if (runtime) {
    runtime.renderSeq += 1
    try {
      runtime.renderTask?.cancel()
    } catch {
      // ignore cancel errors
    }
    runtime.renderTask = undefined
    try {
      runtime.textLayer?.cancel()
    } catch {
      // ignore cancel errors
    }
    runtime.textLayer = undefined
    runtime.renderedScale = undefined
    runtime.renderedRotation = undefined
    try {
      runtime.page?.cleanup()
    } catch {
      // ignore page cleanup errors
    }
    runtime.page = undefined
  }

  const canvas = canvasElements.get(pageNumber)
  if (canvas) {
    // 显式清空位图缓冲区，促使 WebView / 浏览器立即释放离屏显存
    canvas.width = 0
    canvas.height = 0
  }

  const textEl = textLayerElements.get(pageNumber)
  if (textEl) {
    textEl.innerHTML = ''
  }

  if (renderedPages.value.has(pageNumber)) {
    const next = new Set(renderedPages.value)
    next.delete(pageNumber)
    renderedPages.value = next
  }
}

function cancelAllRenders() {
  for (const pageNumber of pageRuntimes.keys()) {
    disposePageRuntime(pageNumber)
  }
  renderedPages.value = new Set()
}

async function cleanupDocument() {
  if (rerenderTimer !== null) {
    window.clearTimeout(rerenderTimer)
    rerenderTimer = null
  }
  if (fetchAbort) {
    fetchAbort.abort()
    fetchAbort = null
  }
  intersectionObserver?.disconnect()
  intersectionObserver = null
  visibleRatios.clear()
  cancelAllRenders()
  pageRuntimes.clear()
  activePages.value = new Set()
  pageSlots.value = []
  totalPages.value = 0
  currentPage.value = 1
  pageInput.value = '1'

  const prevTask = loadingTask
  const prevDoc = pdfDoc
  const prevWorker = pdfWorker
  loadingTask = null
  pdfDoc = null
  pdfWorker = null

  if (prevDoc) {
    try {
      await prevDoc.cleanup(false)
    } catch {
      // ignore cleanup errors
    }
    try {
      await prevDoc.loadingTask.destroy()
    } catch {
      // ignore destroy errors
    }
  }
  if (prevTask && prevTask !== prevDoc?.loadingTask) {
    try {
      await prevTask.destroy()
    } catch {
      // ignore destroy errors
    }
  }
  if (prevWorker) {
    try {
      prevWorker.destroy()
    } catch {
      // ignore worker cleanup errors
    }
  }
}

function bindSlotEl(pageNumber: number, el: HTMLElement | null) {
  const prev = slotElements.get(pageNumber)
  if (prev && prev !== el) {
    intersectionObserver?.unobserve(prev)
  }
  if (el) {
    slotElements.set(pageNumber, el)
    intersectionObserver?.observe(el)
  } else {
    slotElements.delete(pageNumber)
  }
}

function bindCanvasEl(pageNumber: number, el: HTMLCanvasElement | null) {
  if (el) {
    canvasElements.set(pageNumber, el)
  } else {
    const prev = canvasElements.get(pageNumber)
    if (prev) {
      prev.width = 0
      prev.height = 0
    }
    canvasElements.delete(pageNumber)
  }
}

function bindTextLayerEl(pageNumber: number, el: HTMLDivElement | null) {
  if (el) {
    textLayerElements.set(pageNumber, el)
  } else {
    textLayerElements.delete(pageNumber)
  }
}

async function ensurePdfJs() {
  if (!pdfjsModule) {
    const mod = await import('pdfjs-dist/legacy/build/pdf.mjs')
    mod.GlobalWorkerOptions.workerSrc = pdfWorkerUrl
    pdfjsModule = mod
  }
  return pdfjsModule
}

async function fetchPdfBytes(url: string, signal: AbortSignal): Promise<Uint8Array> {
  const response = await fetch(url, { signal })
  if (!response.ok) {
    throw new Error(`获取 PDF 内容失败（HTTP ${response.status}）`)
  }
  const headerLength = Number(response.headers.get('Content-Length'))
  totalBytes.value = Number.isFinite(headerLength) && headerLength > 0 ? headerLength : props.fileSize || 0

  if (!response.body) {
    const buffer = await response.arrayBuffer()
    loadedBytes.value = buffer.byteLength
    return new Uint8Array(buffer)
  }

  const reader = response.body.getReader()
  const chunks: Uint8Array[] = []
  let received = 0

  while (true) {
    const { done, value } = await reader.read()
    if (done) break
    if (value && value.byteLength > 0) {
      chunks.push(value)
      received += value.byteLength
      loadedBytes.value = received
    }
  }

  const merged = new Uint8Array(received)
  let offset = 0
  for (const chunk of chunks) {
    merged.set(chunk, offset)
    offset += chunk.byteLength
  }
  return merged
}

async function loadDocument() {
  const seq = ++loadSeq
  await cleanupDocument()
  if (unmounted || seq !== loadSeq || !props.previewUrl) return

  phase.value = 'loading'
  errorKind.value = 'network'
  errorMessage.value = ''
  loadedBytes.value = 0
  totalBytes.value = props.fileSize || 0
  userRotation.value = 0
  fitWidth.value = true
  manualScale.value = 1

  const controller = new AbortController()
  fetchAbort = controller

  try {
    const [pdfjsLib, bytes] = await Promise.all([
      ensurePdfJs(),
      fetchPdfBytes(props.previewUrl, controller.signal),
    ])

    if (unmounted || seq !== loadSeq || controller.signal.aborted) return

    if (bytes.byteLength === 0) {
      errorKind.value = 'corrupt'
      errorMessage.value = '该 PDF 文件为空，请尝试直接下载原文件查看。'
      phase.value = 'error'
      return
    }

    phase.value = 'parsing'
    const worker = pdfjsLib.PDFWorker.create({ name: 'nekohub-pdf-worker' })
    pdfWorker = worker

    const task = pdfjsLib.getDocument({
      data: bytes,
      worker,
      cMapUrl: pdfAssetBase('cmaps'),
      cMapPacked: true,
      standardFontDataUrl: pdfAssetBase('standard_fonts'),
      wasmUrl: pdfAssetBase('wasm'),
      iccUrl: pdfAssetBase('iccs'),
    })
    loadingTask = task

    const doc = await task.promise
    if (unmounted || seq !== loadSeq) {
      await doc.cleanup(false).catch(() => undefined)
      await doc.loadingTask.destroy().catch(() => undefined)
      worker.destroy()
      return
    }

    loadingTask = null
    pdfDoc = doc
    totalPages.value = doc.numPages
    currentPage.value = 1
    pageInput.value = '1'

    // 仅先读取第 1 页尺寸以快速搭建占位高度，后续页面进入渲染窗时按需校验自身尺寸
    const firstPage = await doc.getPage(1)
    if (unmounted || seq !== loadSeq) return
    const firstViewport = firstPage.getViewport({ scale: 1 })
    const firstRuntime = getRuntime(1)
    firstRuntime.page = firstPage

    const slots: PageSlot[] = Array.from({ length: doc.numPages }, (_, idx) => ({
      pageNumber: idx + 1,
      baseWidth: firstViewport.width,
      baseHeight: firstViewport.height,
      measured: idx === 0,
    }))
    pageSlots.value = slots
    phase.value = 'ready'

    await nextTick()
    if (unmounted || seq !== loadSeq) return
    measureViewportWidth()
    setupIntersectionObserver()
    syncActiveRenderWindow()
  } catch (err) {
    if (controller.signal.aborted || unmounted || seq !== loadSeq) return
    await cleanupDocument()

    const name = (err as { name?: string })?.name ?? ''
    if (name === 'PasswordException') {
      errorKind.value = 'password'
      errorMessage.value =
        '该 PDF 文档已设置打开密码保护，内置阅读器暂不支持解密，请下载原文件后使用本地 PDF 阅读器输入密码打开。'
    } else if (name === 'InvalidPDFException' || name === 'MissingPDFException') {
      errorKind.value = 'corrupt'
      errorMessage.value = '无法解析该 PDF 文件，文件可能已损坏或格式不完整，请尝试下载原文件查看。'
    } else {
      errorKind.value = 'network'
      errorMessage.value = (err as Error)?.message || '加载 PDF 文档失败，请重试或下载原文件查看。'
    }
    phase.value = 'error'
  }
}

function measureViewportWidth() {
  if (viewportEl.value) {
    viewportWidth.value = viewportEl.value.clientWidth
  }
}

function setupIntersectionObserver() {
  intersectionObserver?.disconnect()
  if (!viewportEl.value) return

  intersectionObserver = new IntersectionObserver(
    (entries) => {
      let changed = false
      for (const entry of entries) {
        const pageAttr = (entry.target as HTMLElement).dataset.page
        const pageNum = Number(pageAttr)
        if (!Number.isInteger(pageNum) || pageNum < 1) continue
        if (entry.isIntersecting && entry.intersectionRatio > 0) {
          visibleRatios.set(pageNum, entry.intersectionRatio)
        } else {
          visibleRatios.delete(pageNum)
        }
        changed = true
      }
      if (!changed) return

      updateCurrentPageFromVisible()
      syncActiveRenderWindow()
    },
    {
      root: viewportEl.value,
      rootMargin: '220px 0px',
      threshold: [0, 0.1, 0.25, 0.5, 0.75, 1],
    },
  )

  for (const el of slotElements.values()) {
    intersectionObserver.observe(el)
  }
}

function updateCurrentPageFromVisible() {
  if (visibleRatios.size === 0) return
  let bestPage = currentPage.value
  let bestRatio = -1

  for (const [pageNum, ratio] of visibleRatios.entries()) {
    if (ratio > bestRatio || (Math.abs(ratio - bestRatio) < 0.02 && pageNum < bestPage)) {
      bestRatio = ratio
      bestPage = pageNum
    }
  }

  if (bestPage !== currentPage.value) {
    currentPage.value = bestPage
    if (!pageInputFocused.value) {
      pageInput.value = String(bestPage)
    }
  }
}

function computeActiveRange(): number[] {
  const total = totalPages.value
  if (total <= 0) return []

  let minVis = currentPage.value
  let maxVis = currentPage.value
  if (visibleRatios.size > 0) {
    minVis = total
    maxVis = 1
    for (const pageNum of visibleRatios.keys()) {
      if (pageNum < minVis) minVis = pageNum
      if (pageNum > maxVis) maxVis = pageNum
    }
  }

  let start = Math.max(1, minVis - RENDER_BUFFER_PAGES)
  let end = Math.min(total, maxVis + RENDER_BUFFER_PAGES)

  if (end - start + 1 > MAX_ACTIVE_CANVASES) {
    const half = Math.floor(MAX_ACTIVE_CANVASES / 2)
    start = Math.max(1, currentPage.value - half)
    end = Math.min(total, start + MAX_ACTIVE_CANVASES - 1)
    start = Math.max(1, end - MAX_ACTIVE_CANVASES + 1)
  }

  // 优先调度当前可见页，再调度缓冲页
  const ordered: number[] = []
  for (let p = minVis; p <= maxVis; p++) {
    if (p >= start && p <= end) ordered.push(p)
  }
  for (let p = start; p <= end; p++) {
    if (p < minVis || p > maxVis) ordered.push(p)
  }
  return ordered
}

async function syncActiveRenderWindow() {
  if (phase.value !== 'ready' || !pdfDoc) return

  const targetList = computeActiveRange()
  const targetSet = new Set(targetList)

  // 立即释放窗口外离屏页面资源
  for (const existing of activePages.value) {
    if (!targetSet.has(existing)) {
      disposePageRuntime(existing)
    }
  }
  for (const existing of pageRuntimes.keys()) {
    if (!targetSet.has(existing)) {
      disposePageRuntime(existing)
    }
  }

  activePages.value = targetSet
  await nextTick()
  if (unmounted || phase.value !== 'ready') return

  const epoch = renderEpoch
  const scale = effectiveScale.value
  const rotation = userRotation.value

  for (const pageNum of targetList) {
    void renderPage(pageNum, epoch, scale, rotation)
  }
}

async function renderPage(
  pageNumber: number,
  expectedEpoch: number,
  expectedScale: number,
  expectedRotation: 0 | 90 | 180 | 270,
) {
  if (
    unmounted ||
    !pdfDoc ||
    !pdfjsModule ||
    phase.value !== 'ready' ||
    expectedEpoch !== renderEpoch ||
    !activePages.value.has(pageNumber)
  ) {
    return
  }

  const runtime = getRuntime(pageNumber)
  if (
    runtime.renderedScale !== undefined &&
    Math.abs(runtime.renderedScale - expectedScale) <= 0.005 &&
    runtime.renderedRotation === expectedRotation
  ) {
    return
  }

  const mySeq = ++runtime.renderSeq
  try {
    runtime.renderTask?.cancel()
  } catch {
    // ignore
  }
  try {
    runtime.textLayer?.cancel()
  } catch {
    // ignore
  }
  runtime.renderTask = undefined
  runtime.textLayer = undefined

  try {
    const page = runtime.page ?? (await pdfDoc.getPage(pageNumber))
    if (
      unmounted ||
      expectedEpoch !== renderEpoch ||
      mySeq !== runtime.renderSeq ||
      !activePages.value.has(pageNumber)
    ) {
      if (!runtime.page) page.cleanup()
      return
    }
    runtime.page = page

    // 若本页实际尺寸与首页估算不一致（例如混合横竖页），同步修正占位容器尺寸
    const slot = pageSlots.value[pageNumber - 1]
    if (slot && !slot.measured) {
      const unitViewport = page.getViewport({ scale: 1 })
      slot.baseWidth = unitViewport.width
      slot.baseHeight = unitViewport.height
      slot.measured = true
    }

    const canvas = canvasElements.get(pageNumber)
    const textLayerEl = textLayerElements.get(pageNumber)
    if (!canvas) return

    const totalRotation = (page.rotate + expectedRotation) % 360
    const viewport = page.getViewport({ scale: expectedScale, rotation: totalRotation })

    const cssWidth = Math.max(1, Math.floor(viewport.width))
    const cssHeight = Math.max(1, Math.floor(viewport.height))
    const rawDpr = typeof window !== 'undefined' ? Math.min(window.devicePixelRatio || 1, MAX_DPR) : 1
    const maxDprByArea = Math.sqrt(MAX_CANVAS_PIXELS / Math.max(1, cssWidth * cssHeight))
    const outputScale = Math.max(1, Math.min(rawDpr, maxDprByArea))

    canvas.width = Math.max(1, Math.floor(cssWidth * outputScale))
    canvas.height = Math.max(1, Math.floor(cssHeight * outputScale))
    canvas.style.width = `${cssWidth}px`
    canvas.style.height = `${cssHeight}px`

    const renderTask = page.render({
      canvas,
      viewport,
      transform: outputScale !== 1 ? [outputScale, 0, 0, outputScale, 0, 0] : undefined,
    })
    runtime.renderTask = renderTask
    await renderTask.promise

    if (
      unmounted ||
      expectedEpoch !== renderEpoch ||
      mySeq !== runtime.renderSeq ||
      !activePages.value.has(pageNumber)
    ) {
      return
    }

    runtime.renderedScale = expectedScale
    runtime.renderedRotation = expectedRotation
    if (!renderedPages.value.has(pageNumber)) {
      const next = new Set(renderedPages.value)
      next.add(pageNumber)
      renderedPages.value = next
    }

    if (textLayerEl) {
      textLayerEl.innerHTML = ''
      textLayerEl.style.setProperty('--total-scale-factor', String(viewport.scale * viewport.userUnit))
      textLayerEl.style.setProperty('--scale-round-x', '1px')
      textLayerEl.style.setProperty('--scale-round-y', '1px')

      const textLayer = new pdfjsModule.TextLayer({
        textContentSource: page.streamTextContent({
          includeMarkedContent: true,
          disableNormalization: true,
        }),
        container: textLayerEl,
        viewport,
      })
      runtime.textLayer = textLayer
      await textLayer.render()

      // 为不支持 CSS round() 的旧版移动端 WebView 兜底显式像素尺寸
      if (mySeq === runtime.renderSeq && expectedEpoch === renderEpoch) {
        textLayerEl.style.width = `${cssWidth}px`
        textLayerEl.style.height = `${cssHeight}px`
      }
    }
  } catch (err) {
    const name = (err as { name?: string })?.name ?? ''
    if (name === 'RenderingCancelledException' || name === 'AbortException') {
      return
    }
    if (import.meta.env.DEV) {
      console.warn(`[PdfPreview] 第 ${pageNumber} 页渲染异常:`, err)
    }
  }
}

function captureAnchorPosition(): { pageNumber: number; offsetRatio: number } {
  const container = viewportEl.value
  const pageNum = currentPage.value
  const slot = slotElements.get(pageNum)
  if (!container || !slot || slot.offsetHeight <= 0) {
    return { pageNumber: pageNum, offsetRatio: 0 }
  }
  const offsetRatio = Math.max(
    0,
    Math.min(1, (container.scrollTop - slot.offsetTop) / slot.offsetHeight),
  )
  return { pageNumber: pageNum, offsetRatio }
}

async function restoreAnchorPosition(anchor: { pageNumber: number; offsetRatio: number }) {
  await nextTick()
  const container = viewportEl.value
  const slot = slotElements.get(anchor.pageNumber)
  if (!container || !slot) return
  container.scrollTop = Math.max(0, slot.offsetTop + anchor.offsetRatio * slot.offsetHeight)
}

function scheduleRerenderVisible(immediate = false) {
  renderEpoch += 1
  for (const runtime of pageRuntimes.values()) {
    runtime.renderSeq += 1
    try {
      runtime.renderTask?.cancel()
    } catch {
      // ignore
    }
    try {
      runtime.textLayer?.cancel()
    } catch {
      // ignore
    }
    runtime.renderTask = undefined
    runtime.textLayer = undefined
    runtime.renderedScale = undefined
    runtime.renderedRotation = undefined
  }
  renderedPages.value = new Set()

  if (rerenderTimer !== null) {
    window.clearTimeout(rerenderTimer)
    rerenderTimer = null
  }
  if (immediate) {
    void syncActiveRenderWindow()
  } else {
    rerenderTimer = window.setTimeout(() => {
      rerenderTimer = null
      void syncActiveRenderWindow()
    }, 60)
  }
}

async function applyZoomWithAnchor(
  nextScale: number,
  nextFitWidth: boolean,
  immediate = true,
) {
  const anchor = captureAnchorPosition()
  fitWidth.value = nextFitWidth
  if (!nextFitWidth) {
    manualScale.value = clamp(Number(nextScale.toFixed(3)), MIN_SCALE, MAX_SCALE)
  }
  await restoreAnchorPosition(anchor)
  scheduleRerenderVisible(immediate)
}

function zoomIn() {
  const cur = effectiveScale.value
  const next = SCALE_PRESETS.find((s) => s > cur + 0.02) ?? MAX_SCALE
  void applyZoomWithAnchor(next, false, true)
}

function zoomOut() {
  const cur = effectiveScale.value
  const reversed = [...SCALE_PRESETS].reverse()
  const next = reversed.find((s) => s < cur - 0.02) ?? MIN_SCALE
  void applyZoomWithAnchor(next, false, true)
}

function toggleFitWidth(selected: boolean) {
  if (selected) {
    void applyZoomWithAnchor(fitWidthScale.value, true, true)
  } else {
    void applyZoomWithAnchor(effectiveScale.value, false, true)
  }
}

async function rotateClockwise() {
  const anchor = captureAnchorPosition()
  userRotation.value = (((userRotation.value + 90) % 360) as 0 | 90 | 180 | 270)
  await restoreAnchorPosition(anchor)
  scheduleRerenderVisible(true)
}

function goToPage(pageNumber: number) {
  if (totalPages.value <= 0) return
  const clampedPage = clamp(Math.trunc(pageNumber), 1, totalPages.value)
  currentPage.value = clampedPage
  pageInput.value = String(clampedPage)

  const container = viewportEl.value
  const slot = slotElements.get(clampedPage)
  if (container && slot) {
    const stageTopOffset = pagesStageEl.value?.offsetTop ?? 0
    const targetTop = Math.max(0, slot.offsetTop - stageTopOffset)
    container.scrollTo({ top: targetTop, behavior: 'smooth' })
  }
}

function commitPageJump() {
  pageInputFocused.value = false
  const parsed = Number.parseInt(pageInput.value.trim(), 10)
  if (!Number.isFinite(parsed)) {
    pageInput.value = String(currentPage.value)
    return
  }
  goToPage(parsed)
}

function touchDistance(t1: Touch, t2: Touch): number {
  const dx = t1.clientX - t2.clientX
  const dy = t1.clientY - t2.clientY
  return Math.hypot(dx, dy)
}

function onTouchStart(e: TouchEvent) {
  if (phase.value !== 'ready' || e.touches.length !== 2) return
  const t1 = e.touches[0]
  const t2 = e.touches[1]
  if (!t1 || !t2) return
  pinchActive = true
  isPinching.value = true
  pinchStartDist = Math.max(10, touchDistance(t1, t2))
  pinchStartScale = effectiveScale.value
  pinchPreviewScale.value = 1

  if (pagesStageEl.value) {
    const rect = pagesStageEl.value.getBoundingClientRect()
    const midX = (t1.clientX + t2.clientX) / 2 - rect.left
    const midY = (t1.clientY + t2.clientY) / 2 - rect.top
    pinchOrigin.value = `${Math.max(0, midX)}px ${Math.max(0, midY)}px`
  }
}

function onTouchMove(e: TouchEvent) {
  if (!pinchActive || e.touches.length !== 2) return
  const t1 = e.touches[0]
  const t2 = e.touches[1]
  if (!t1 || !t2) return
  e.preventDefault()
  const ratio = touchDistance(t1, t2) / pinchStartDist
  const clampedTarget = clamp(pinchStartScale * ratio, MIN_SCALE, MAX_SCALE)
  pinchPreviewScale.value = clampedTarget / Math.max(0.01, pinchStartScale)
}

function onTouchEnd(e: TouchEvent) {
  if (!pinchActive) return
  if (e.touches.length >= 2) return
  pinchActive = false
  const committedScale = clamp(pinchStartScale * pinchPreviewScale.value, MIN_SCALE, MAX_SCALE)
  pinchPreviewScale.value = 1
  isPinching.value = false
  if (Math.abs(committedScale - effectiveScale.value) > 0.02) {
    void applyZoomWithAnchor(committedScale, false)
  }
}

function onWheel(e: WheelEvent) {
  if (phase.value !== 'ready' || !(e.ctrlKey || e.metaKey)) return
  e.preventDefault()
  const factor = e.deltaY < 0 ? 1.1 : 1 / 1.1
  void applyZoomWithAnchor(effectiveScale.value * factor, false, false)
}

function onKeydown(e: KeyboardEvent) {
  if (phase.value !== 'ready') return
  const target = e.target as HTMLElement | null
  if (target && (target.tagName === 'INPUT' || target.tagName === 'TEXTAREA' || target.isContentEditable)) {
    return
  }
  if (e.key === 'ArrowLeft' || e.key === 'PageUp') {
    e.preventDefault()
    goToPage(currentPage.value - 1)
  } else if (e.key === 'ArrowRight' || e.key === 'PageDown') {
    e.preventDefault()
    goToPage(currentPage.value + 1)
  } else if ((e.ctrlKey || e.metaKey) && (e.key === '=' || e.key === '+')) {
    e.preventDefault()
    zoomIn()
  } else if ((e.ctrlKey || e.metaKey) && e.key === '-') {
    e.preventDefault()
    zoomOut()
  } else if ((e.ctrlKey || e.metaKey) && e.key === '0') {
    e.preventDefault()
    toggleFitWidth(true)
  }
}

watch(
  () => props.previewUrl,
  () => {
    void loadDocument()
  },
  { immediate: true },
)

onMounted(() => {
  if (viewportEl.value) {
    measureViewportWidth()
    resizeObserver = new ResizeObserver((entries) => {
      const nextWidth = entries[0]?.contentRect.width ?? viewportEl.value?.clientWidth ?? 0
      if (Math.abs(nextWidth - viewportWidth.value) > 4) {
        viewportWidth.value = nextWidth
        if (fitWidth.value && phase.value === 'ready') {
          scheduleRerenderVisible()
        }
      }
    })
    resizeObserver.observe(viewportEl.value)

    viewportEl.value.addEventListener('touchstart', onTouchStart, { passive: true })
    viewportEl.value.addEventListener('touchmove', onTouchMove, { passive: false })
    viewportEl.value.addEventListener('touchend', onTouchEnd, { passive: true })
    viewportEl.value.addEventListener('touchcancel', onTouchEnd, { passive: true })
    viewportEl.value.addEventListener('wheel', onWheel, { passive: false })
  }
  window.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  unmounted = true
  resizeObserver?.disconnect()
  resizeObserver = null
  if (viewportEl.value) {
    viewportEl.value.removeEventListener('touchstart', onTouchStart)
    viewportEl.value.removeEventListener('touchmove', onTouchMove)
    viewportEl.value.removeEventListener('touchend', onTouchEnd)
    viewportEl.value.removeEventListener('touchcancel', onTouchEnd)
    viewportEl.value.removeEventListener('wheel', onWheel)
  }
  window.removeEventListener('keydown', onKeydown)
  void cleanupDocument()
})
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl border border-outline-variant bg-surface-container-low">
    <!-- 顶部阅读控制栏（仅在文档就绪时启用交互控件） -->
    <div
      v-if="phase === 'ready'"
      class="flex flex-wrap items-center justify-between gap-2 border-b border-outline-variant/60 bg-surface-container px-2.5 py-2 sm:px-4"
    >
      <div class="flex items-center gap-1">
        <MTooltip text="上一页" placement="bottom">
          <MIconButton
            icon="chevron_left"
            size="xs"
            :disabled="currentPage <= 1"
            aria-label="上一页"
            @click="goToPage(currentPage - 1)"
          />
        </MTooltip>

        <form class="flex items-center gap-1.5" @submit.prevent="commitPageJump">
          <input
            v-model="pageInput"
            type="text"
            inputmode="numeric"
            pattern="[0-9]*"
            aria-label="跳转页码"
            class="h-8 w-12 rounded-lg border border-outline-variant bg-surface px-1.5 text-center typescale-label-md tabular-nums text-on-surface outline-none transition-colors focus:border-primary"
            @focus="pageInputFocused = true; ($event.target as HTMLInputElement).select()"
            @blur="commitPageJump"
          />
          <span class="typescale-label-md tabular-nums text-on-surface-variant">
            / {{ totalPages }}
          </span>
        </form>

        <MTooltip text="下一页" placement="bottom">
          <MIconButton
            icon="chevron_right"
            size="xs"
            :disabled="currentPage >= totalPages"
            aria-label="下一页"
            @click="goToPage(currentPage + 1)"
          />
        </MTooltip>
      </div>

      <div class="flex items-center gap-1">
        <MTooltip text="缩小" placement="bottom">
          <MIconButton
            icon="zoom_out"
            size="xs"
            :disabled="effectiveScale <= MIN_SCALE + 0.01"
            aria-label="缩小"
            @click="zoomOut"
          />
        </MTooltip>

        <span class="min-w-11 text-center typescale-label-md tabular-nums text-on-surface-variant">
          {{ displayScalePercent }}%
        </span>

        <MTooltip text="放大" placement="bottom">
          <MIconButton
            icon="zoom_in"
            size="xs"
            :disabled="effectiveScale >= MAX_SCALE - 0.01"
            aria-label="放大"
            @click="zoomIn"
          />
        </MTooltip>

        <MTooltip text="适应宽度" placement="bottom">
          <MIconButton
            icon="fit_screen"
            size="xs"
            toggle
            :selected="fitWidth"
            aria-label="适应宽度"
            @update:selected="toggleFitWidth"
          />
        </MTooltip>

        <MTooltip text="顺时针旋转 90°" placement="bottom">
          <MIconButton
            icon="rotate_right"
            size="xs"
            aria-label="旋转页面"
            @click="rotateClockwise"
          />
        </MTooltip>
      </div>
    </div>

    <!-- 加载进度 -->
    <div
      v-if="phase === 'loading' || phase === 'parsing'"
      class="flex flex-1 flex-col items-center justify-center gap-4 px-6 py-12"
    >
      <MLoadingIndicator contained :size="48" label="正在加载 PDF 文档..." />
      <MProgressLinear
        :value="progressPercent"
        :indeterminate="isIndeterminate"
        class="w-full max-w-xs"
        aria-label="PDF 加载进度"
      />
      <p class="text-center typescale-body-sm tabular-nums text-on-surface-variant">
        <template v-if="phase === 'parsing'">正在解析 PDF 页面结构...</template>
        <template v-else-if="totalBytes > 0">
          正在下载 PDF · {{ formatBytes(loadedBytes) }} / {{ formatBytes(totalBytes) }}（{{ progressPercent }}%）
        </template>
        <template v-else-if="loadedBytes > 0">
          正在下载 PDF · {{ formatBytes(loadedBytes) }}
        </template>
        <template v-else>正在获取 PDF 文档...</template>
      </p>
    </div>

    <!-- 错误 / 加密兜底 -->
    <div
      v-else-if="phase === 'error'"
      class="flex flex-1 items-center justify-center overflow-y-auto p-6"
    >
      <MBanner
        tone="warning"
        :icon="errorKind === 'password' ? 'lock' : 'warning'"
        :title="errorTitle"
        class="w-full max-w-xl"
      >
        {{ errorMessage }}
        <template #actions>
          <MButton
            v-if="errorKind !== 'password'"
            variant="tonal"
            size="s"
            icon="refresh"
            @click="emit('retry')"
          >
            重试预览
          </MButton>
          <MButton
            variant="filled"
            size="s"
            icon="download"
            :loading="downloading"
            @click="emit('download')"
          >
            直接下载原文件
          </MButton>
        </template>
      </MBanner>
    </div>

    <!-- 连续滚动阅读视口 -->
    <div
      v-else
      ref="viewportEl"
      class="pdf-viewport relative min-h-0 flex-1 overflow-auto overscroll-contain"
      :aria-label="fileName ? `${fileName} PDF 阅读器` : 'PDF 阅读器'"
    >
      <div
        ref="pagesStageEl"
        class="mx-auto flex w-fit min-w-full flex-col items-center gap-4 px-2.5 py-4 sm:px-6"
        :style="
          isPinching
            ? { transform: `scale(${pinchPreviewScale})`, transformOrigin: pinchOrigin }
            : undefined
        "
      >
        <div
          v-for="slot in pageSlots"
          :key="slot.pageNumber"
          :ref="(el) => bindSlotEl(slot.pageNumber, el as HTMLElement | null)"
          :data-page="slot.pageNumber"
          class="pdf-page-slot relative shrink-0 overflow-hidden rounded-lg bg-white shadow-sm ring-1 ring-black/8 dark:ring-white/10"
          :style="{
            width: `${pageDisplayWidth(slot)}px`,
            height: `${pageDisplayHeight(slot)}px`,
          }"
        >
          <span
            v-if="!renderedPages.has(slot.pageNumber)"
            class="pointer-events-none absolute inset-0 flex items-center justify-center typescale-label-md text-neutral-400"
          >
            第 {{ slot.pageNumber }} 页
          </span>
          <canvas
            v-if="activePages.has(slot.pageNumber)"
            :ref="(el) => bindCanvasEl(slot.pageNumber, el as HTMLCanvasElement | null)"
            class="block"
          />
          <div
            v-if="activePages.has(slot.pageNumber)"
            :ref="(el) => bindTextLayerEl(slot.pageNumber, el as HTMLDivElement | null)"
            class="textLayer"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.pdf-viewport {
  touch-action: pan-x pan-y;
}

.pdf-page-slot :deep(.textLayer) {
  color-scheme: only light;
  position: absolute;
  inset: 0;
  overflow: clip;
  opacity: 1;
  line-height: 1;
  letter-spacing: normal;
  word-spacing: normal;
  text-align: initial;
  text-size-adjust: none;
  forced-color-adjust: none;
  transform-origin: 0 0;
  caret-color: CanvasText;
  z-index: 1;
  --min-font-size: 1;
  --text-scale-factor: calc(var(--total-scale-factor) * var(--min-font-size));
  --min-font-size-inv: calc(1 / var(--min-font-size));
}

.pdf-page-slot :deep(.textLayer :is(span, br)) {
  color: transparent;
  position: absolute;
  white-space: pre;
  cursor: text;
  transform-origin: 0% 0%;
  user-select: text;
}

.pdf-page-slot :deep(.textLayer > :not(.markedContent)),
.pdf-page-slot :deep(.textLayer .markedContent span:not(.markedContent)) {
  z-index: 1;
  --font-height: 0;
  font-size: calc(var(--text-scale-factor) * var(--font-height));
  --scale-x: 1;
  --rotate: 0deg;
  transform: rotate(var(--rotate)) scaleX(var(--scale-x)) scale(var(--min-font-size-inv));
}

.pdf-page-slot :deep(.textLayer .markedContent) {
  display: contents;
}

.pdf-page-slot :deep(.textLayer ::selection) {
  background: color-mix(in srgb, var(--md-sys-color-primary, #6750a4) 28%, transparent);
  color: transparent;
}

.pdf-page-slot :deep(.textLayer br::selection) {
  background: transparent;
}

.pdf-page-slot :deep(.textLayer .endOfContent) {
  display: block;
  position: absolute;
  inset: 100% 0 0;
  z-index: 0;
  cursor: default;
  user-select: none;
}
</style>
