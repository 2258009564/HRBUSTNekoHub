<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { importCourses, listMajors } from '../api/admin'
import {
  MBanner,
  MButton,
  MCard,
  MDataTable,
  MTextarea,
  useSnackbar,
  type MDataTableColumn,
} from '../m3'
import type { CourseImportItem, Major } from '../types'
import { gradeLabel } from '../utils/format'

const snackbar = useSnackbar()

const majors = ref<Major[]>([])
const json = ref('')
const parsed = ref<CourseImportItem[]>([])
const errors = ref<string[]>([])
const submitting = ref(false)
const inserted = ref<number | null>(null)

const SAMPLE = JSON.stringify(
  [
    { major_code: '', grade: 0, name: '大学生心理健康' },
    { major_code: '', grade: 1, name: '程序设计基础' },
  ],
  null,
  2,
)

const majorNames = computed(() => new Map(majors.value.map((major) => [major.code, major.name])))

const columns: MDataTableColumn[] = [
  { key: 'name', label: '课程名称' },
  { key: 'major_code', label: '专业（major_code）' },
  { key: 'grade', label: '年级', align: 'end' },
]

function parse() {
  errors.value = []
  parsed.value = []
  inserted.value = null

  let data: unknown
  try {
    data = JSON.parse(json.value)
  } catch (error) {
    errors.value = [`JSON 解析失败：${(error as Error).message}`]
    return
  }

  if (!Array.isArray(data)) {
    errors.value = ['需要传入 JSON 数组，例如 [{ "major_code": "", "grade": 1, "name": "编译原理" }]']
    return
  }

  const items: CourseImportItem[] = []
  const problems: string[] = []

  data.forEach((raw, index) => {
    const row = index + 1
    if (!raw || typeof raw !== 'object') {
      problems.push(`第 ${row} 项不是对象`)
      return
    }
    const record = raw as Record<string, unknown>
    const name = typeof record.name === 'string' ? record.name.trim() : ''
    if (!name) {
      problems.push(`第 ${row} 项缺少 name`)
      return
    }
    const grade = Number(record.grade ?? 0)
    if (!Number.isInteger(grade) || grade < 0 || grade > 4) {
      problems.push(`第 ${row} 项 grade 需为 0（通用）或 1~4`)
      return
    }
    const code = typeof record.major_code === 'string' ? record.major_code.trim() : ''
    if (code && !majorNames.value.has(code)) {
      problems.push(`第 ${row} 项 major_code「${code}」不存在于专业列表`)
      return
    }
    items.push({ major_code: code || undefined, grade, name })
  })

  if (problems.length > 0) {
    errors.value = problems
    return
  }

  parsed.value = items
}

async function submit() {
  if (parsed.value.length === 0) return
  submitting.value = true
  try {
    const res = await importCourses(parsed.value)
    inserted.value = res.inserted
    snackbar.show(`导入完成，新增 ${res.inserted} 门课程`)
  } catch (error) {
    snackbar.error((error as Error).message || '导入失败')
  } finally {
    submitting.value = false
  }
}

onMounted(async () => {
  try {
    const res = await listMajors()
    majors.value = res.items
  } catch (error) {
    snackbar.error((error as Error).message || '加载专业列表失败')
  }
})
</script>

<template>
  <div class="space-y-4">
    <div class="max-w-3xl">
      <h2 class="typescale-title-lg text-on-surface">课程批量导入</h2>
      <p class="mt-1 typescale-body-md text-on-surface-variant">
        传入 JSON 数组，每项包含 <code>name</code>（必填）、<code>grade</code>（0 通用 / 1~4 大一至大四）与
        <code>major_code</code>（留空表示公共课）。已存在的课程会自动跳过。
      </p>
    </div>

    <MCard variant="outlined" class="space-y-3">
      <MTextarea
        v-model="json"
        label="课程 JSON"
        :rows="10"
        placeholder='[{"major_code": "", "grade": 1, "name": "编译原理"}]'
      />

      <div class="flex flex-wrap items-center gap-2">
        <MButton variant="tonal" size="s" icon="data_object" @click="json = SAMPLE">
          填入示例
        </MButton>
        <MButton variant="filled" size="s" icon="rule" @click="parse">解析并校验</MButton>
        <MButton
          variant="filled"
          size="s"
          icon="upload"
          :disabled="parsed.length === 0"
          :loading="submitting"
          @click="submit"
        >
          导入 {{ parsed.length }} 门课程
        </MButton>
      </div>

      <MBanner v-if="errors.length > 0" tone="error" title="校验未通过">
        <ul class="list-inside list-disc">
          <li v-for="message in errors" :key="message">{{ message }}</li>
        </ul>
      </MBanner>

      <MBanner v-if="inserted !== null" tone="success" title="导入完成">
        新增 {{ inserted }} 门课程（重复项已自动跳过）。
      </MBanner>
    </MCard>

    <MCard v-if="parsed.length > 0" variant="outlined" padding="none">
      <div class="px-5 pt-5">
        <h3 class="typescale-title-md text-on-surface">待导入预览（{{ parsed.length }}）</h3>
      </div>
      <MDataTable :rows="parsed" :columns="columns" row-key="name" aria-label="待导入课程">
        <template #cell-major_code="{ row }">
          <span v-if="row.major_code">
            {{ row.major_code }}
            <span class="typescale-body-sm text-on-surface-variant">
              （{{ majorNames.get(row.major_code) }}）
            </span>
          </span>
          <span v-else class="text-on-surface-variant">公共课</span>
        </template>
        <template #cell-grade="{ row }">{{ gradeLabel(row.grade) }}</template>
      </MDataTable>
    </MCard>

    <details class="rounded-xl bg-surface-container-low p-4">
      <summary class="cursor-pointer typescale-title-sm text-on-surface">
        可用的 major_code（{{ majors.length }} 个专业）
      </summary>
      <div class="mt-3 grid grid-cols-1 gap-1 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="major in majors"
          :key="major.id"
          class="truncate typescale-body-sm text-on-surface-variant"
        >
          <code class="text-on-surface">{{ major.code }}</code> · {{ major.name }}
        </div>
      </div>
    </details>
  </div>
</template>
