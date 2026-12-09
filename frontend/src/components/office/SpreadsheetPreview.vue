<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { MBanner, MIcon, MLoadingIndicator } from '../../m3'

const MAX_ROWS = 1000
const MAX_COLS = 50

const props = defineProps<{
  buffer: ArrayBuffer
}>()

interface ParsedCell {
  text: string
  rowSpan: number
  colSpan: number
  hidden: boolean
}

interface ParsedSheet {
  name: string
  rows: ParsedCell[][]
  colCount: number
  totalRows: number
  totalCols: number
  truncatedRows: boolean
  truncatedCols: boolean
}

const loading = ref(true)
const parseError = ref('')
const sheets = ref<ParsedSheet[]>([])
const activeSheetIndex = ref(0)

const activeSheet = computed(() => sheets.value[activeSheetIndex.value] ?? null)

function colLetters(index: number): string {
  let n = index
  let label = ''
  while (n >= 0) {
    label = String.fromCharCode((n % 26) + 65) + label
    n = Math.floor(n / 26) - 1
  }
  return label
}

async function parseWorkbook() {
  loading.value = true
  parseError.value = ''
  sheets.value = []
  activeSheetIndex.value = 0
  try {
    const XLSX = await import('xlsx')
    const wb = XLSX.read(new Uint8Array(props.buffer), { type: 'array' })
    const parsed: ParsedSheet[] = []

    for (const name of wb.SheetNames) {
      const ws = wb.Sheets[name]
      if (!ws) continue
      const rawRows = XLSX.utils.sheet_to_json<unknown[]>(ws, {
        header: 1,
        defval: '',
        raw: false,
      })
      const totalRows = rawRows.length
      let totalCols = 0
      for (const r of rawRows) {
        if (Array.isArray(r) && r.length > totalCols) totalCols = r.length
      }

      const rowLimit = Math.min(totalRows, MAX_ROWS)
      const colLimit = Math.min(Math.max(totalCols, 1), MAX_COLS)
      const grid: ParsedCell[][] = Array.from({ length: rowLimit }, (_, rIdx) => {
        const srcRow = Array.isArray(rawRows[rIdx]) ? rawRows[rIdx] : []
        return Array.from({ length: colLimit }, (__, cIdx) => ({
          text: srcRow[cIdx] === undefined || srcRow[cIdx] === null ? '' : String(srcRow[cIdx]),
          rowSpan: 1,
          colSpan: 1,
          hidden: false,
        }))
      })

      const merges = Array.isArray(ws['!merges']) ? ws['!merges'] : []
      for (const m of merges) {
        const sr = m.s.r
        const sc = m.s.c
        const er = Math.min(m.e.r, rowLimit - 1)
        const ec = Math.min(m.e.c, colLimit - 1)
        if (sr >= rowLimit || sc >= colLimit || sr < 0 || sc < 0) continue
        const anchor = grid[sr]?.[sc]
        if (!anchor) continue
        anchor.rowSpan = Math.max(1, er - sr + 1)
        anchor.colSpan = Math.max(1, ec - sc + 1)
        for (let r = sr; r <= er; r++) {
          for (let c = sc; c <= ec; c++) {
            if (r === sr && c === sc) continue
            const cell = grid[r]?.[c]
            if (cell) cell.hidden = true
          }
        }
      }

      parsed.push({
        name,
        rows: grid,
        colCount: colLimit,
        totalRows,
        totalCols,
        truncatedRows: totalRows > MAX_ROWS,
        truncatedCols: totalCols > MAX_COLS,
      })
    }

    if (parsed.length === 0) {
      parseError.value = '该表格不包含可预览的工作表'
    } else {
      sheets.value = parsed
    }
  } catch (e) {
    parseError.value = (e as Error).message || '解析电子表格失败，请下载后查看'
  } finally {
    loading.value = false
  }
}

watch(
  () => props.buffer,
  () => {
    void parseWorkbook()
  },
)

onMounted(() => {
  void parseWorkbook()
})
</script>

<template>
  <div class="flex min-h-0 flex-1 flex-col gap-3 overflow-hidden rounded-2xl border border-outline-variant bg-surface p-3 sm:p-4">
    <div v-if="loading" class="flex flex-1 flex-col items-center justify-center gap-3 py-12">
      <MLoadingIndicator contained :size="48" label="正在解析电子表格..." />
      <p class="typescale-body-sm text-on-surface-variant">正在读取工作表数据...</p>
    </div>

    <div v-else-if="parseError" class="flex flex-1 items-center justify-center p-4">
      <MBanner tone="warning" title="表格预览失败" class="w-full max-w-xl">
        {{ parseError }}
      </MBanner>
    </div>

    <template v-else-if="activeSheet">
      <div class="flex flex-wrap items-center justify-between gap-2 border-b border-outline-variant/50 pb-2.5">
        <div class="flex flex-wrap items-center gap-1.5">
          <button
            v-for="(sheet, idx) in sheets"
            :key="sheet.name + idx"
            type="button"
            :class="[
              'inline-flex cursor-pointer items-center gap-1.5 rounded-full px-3 py-1.5 typescale-label-md transition-colors spring-effects-fast',
              activeSheetIndex === idx
                ? 'bg-secondary-container font-medium text-on-secondary-container'
                : 'bg-surface-container text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
            ]"
            @click="activeSheetIndex = idx"
          >
            <MIcon name="table_chart" :size="15" />
            <span>{{ sheet.name }}</span>
          </button>
        </div>

        <span class="typescale-label-sm tabular-nums text-on-surface-variant">
          共 {{ activeSheet.totalRows }} 行 × {{ activeSheet.totalCols }} 列
        </span>
      </div>

      <MBanner
        v-if="activeSheet.truncatedRows || activeSheet.truncatedCols"
        tone="info"
        title="部分大型表格已截断展示"
      >
        为保证浏览器流畅渲染，仅预览前 {{ MAX_ROWS }} 行 × {{ MAX_COLS }} 列数据，完整内容请点击右上角「下载」。
      </MBanner>

      <div v-if="activeSheet.rows.length === 0" class="flex flex-1 items-center justify-center py-12 typescale-body-md text-on-surface-variant">
        当前工作表为空
      </div>

      <div v-else class="min-h-0 flex-1 overflow-auto rounded-xl border border-outline-variant/70 bg-surface-container-lowest">
        <table class="min-w-full border-collapse text-left typescale-body-sm">
          <thead class="sticky top-0 z-10 bg-surface-container-high text-on-surface-variant">
            <tr>
              <th class="w-12 border-r border-b border-outline-variant/70 px-2.5 py-2 text-center typescale-label-sm font-medium">
                #
              </th>
              <th
                v-for="cIdx in activeSheet.colCount"
                :key="cIdx"
                class="min-w-24 border-r border-b border-outline-variant/70 px-3 py-2 text-center typescale-label-sm font-medium"
              >
                {{ colLetters(cIdx - 1) }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="(row, rIdx) in activeSheet.rows"
              :key="rIdx"
              class="hover:bg-on-surface/4"
            >
              <td class="border-r border-b border-outline-variant/50 bg-surface-container-low px-2.5 py-1.5 text-center typescale-label-sm tabular-nums text-on-surface-variant">
                {{ rIdx + 1 }}
              </td>
              <template v-for="(cell, cIdx) in row" :key="cIdx">
                <td
                  v-if="!cell.hidden"
                  :rowspan="cell.rowSpan > 1 ? cell.rowSpan : undefined"
                  :colspan="cell.colSpan > 1 ? cell.colSpan : undefined"
                  class="max-w-72 border-r border-b border-outline-variant/50 px-3 py-1.5 align-top break-words whitespace-pre-wrap text-on-surface"
                >
                  {{ cell.text }}
                </td>
              </template>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>
