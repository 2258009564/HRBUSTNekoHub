<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  changeMyPassword,
  confirmMyAvatar,
  deleteMyAvatar,
  listMajors,
  presignMyAvatar,
  updateMyAdminProfile,
} from '../api/admin'
import { resolveApiUrl } from '../api/client'
import AvatarCropDialog from '../components/AvatarCropDialog.vue'
import {
  MAvatar,
  MBanner,
  MButton,
  MCard,
  MDivider,
  MIcon,
  MSegmentedButton,
  MSelect,
  MTextField,
  useSnackbar,
} from '../m3'
import { useAdminAuthStore } from '../stores/auth'
import type { Major } from '../types'
import { formatBytes, userGradeLabel } from '../utils/format'
import {
  compressAvatarImage,
  validateAvatarSourceFile,
  type AvatarCropRect,
} from '../utils/imageCompress'

const auth = useAdminAuthStore()
const snackbar = useSnackbar()

const majors = ref<Major[]>([])
const majorsLoading = ref(false)

const nickname = ref('')
const majorMode = ref<'preset' | 'custom'>('preset')
const selectedCollege = ref('')
const selectedMajorId = ref<number | null>(null)
const customCollege = ref('')
const customMajor = ref('')
const grade = ref<number>(0)
const savingProfile = ref(false)

const avatarInput = ref<HTMLInputElement | null>(null)
const pendingAvatarFile = ref<File | null>(null)
const uploadingAvatar = ref(false)
const removingAvatar = ref(false)

const currentPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const savingPassword = ref(false)

const modeItems = [
  { value: 'preset', label: '从预设选择' },
  { value: 'custom', label: '自定义（管理员专属）' },
]

const gradeItems = [
  { value: 0, label: '未设置' },
  { value: 1, label: '大一' },
  { value: 2, label: '大二' },
  { value: 3, label: '大三' },
  { value: 4, label: '大四' },
  { value: 5, label: '已毕业' },
]

const selectableMajors = computed(() => {
  const filtered = majors.value.filter((m) => m.code !== 'GENERAL')
  return filtered.length > 0 ? filtered : majors.value
})

const collegeOptions = computed(() => {
  const set = new Set(selectableMajors.value.map((m) => m.college))
  return Array.from(set).map((college) => ({ value: college, label: college }))
})

const majorOptions = computed(() => {
  const list = selectedCollege.value
    ? selectableMajors.value.filter((m) => m.college === selectedCollege.value)
    : selectableMajors.value
  return list.map((m) => ({
    value: m.id,
    label: m.name,
    hint: selectedCollege.value ? undefined : m.college,
  }))
})

const profileSummary = computed(() => {
  const u = auth.user
  if (!u) return ''
  const parts = [u.college, u.major_name].filter(Boolean)
  if (u.grade && u.grade >= 1 && u.grade <= 5) {
    parts.push(userGradeLabel(u.grade))
  }
  return parts.length > 0 ? parts.join(' · ') : '尚未设置学院、专业与年级'
})

function syncFromUser() {
  const u = auth.user
  if (!u) return
  nickname.value = u.nickname || ''
  grade.value = u.grade && u.grade >= 0 && u.grade <= 5 ? u.grade : 0

  const hasCustom = Boolean(u.custom_college?.trim() || u.custom_major?.trim())
  if (hasCustom) {
    majorMode.value = 'custom'
    customCollege.value = u.custom_college || ''
    customMajor.value = u.custom_major || ''
    selectedCollege.value = ''
    selectedMajorId.value = null
    return
  }

  majorMode.value = 'preset'
  customCollege.value = ''
  customMajor.value = ''
  const matched = u.major_id ? selectableMajors.value.find((m) => m.id === u.major_id) : undefined
  if (matched) {
    selectedCollege.value = matched.college
    selectedMajorId.value = matched.id
  } else {
    selectedCollege.value = u.college || ''
    selectedMajorId.value = u.major_id ?? null
  }
}

function onCollegeSelected(value: string | number) {
  const nextCollege = String(value || '')
  selectedCollege.value = nextCollege
  if (selectedMajorId.value !== null) {
    const cur = selectableMajors.value.find((m) => m.id === selectedMajorId.value)
    if (!cur || (nextCollege && cur.college !== nextCollege)) {
      selectedMajorId.value = null
    }
  }
}

function onMajorSelected(value: string | number) {
  const id = Number(value)
  if (!id) {
    selectedMajorId.value = null
    return
  }
  selectedMajorId.value = id
  const matched = selectableMajors.value.find((m) => m.id === id)
  if (matched && selectedCollege.value !== matched.college) {
    selectedCollege.value = matched.college
  }
}

async function loadMajors() {
  majorsLoading.value = true
  try {
    const res = await listMajors()
    majors.value = res.items ?? []
    syncFromUser()
  } catch (err) {
    snackbar.error((err as Error).message || '加载学院专业列表失败')
  } finally {
    majorsLoading.value = false
  }
}

async function handleSaveProfile() {
  const trimmedNick = nickname.value.trim()
  if (trimmedNick.length < 2 || trimmedNick.length > 20) {
    snackbar.error('昵称长度需在 2 到 20 个字符之间')
    return
  }

  let payload: {
    nickname: string
    major_id?: number | null
    custom_college?: string
    custom_major?: string
    grade: number
  }

  if (majorMode.value === 'custom') {
    const cc = customCollege.value.trim()
    const cm = customMajor.value.trim()
    if (!cc && !cm) {
      snackbar.error('请填写自定义学院或专业名称，或切换为从预设选择')
      return
    }
    if (cc.length > 64 || cm.length > 64) {
      snackbar.error('自定义学院或专业名称不能超过 64 个字符')
      return
    }
    payload = {
      nickname: trimmedNick,
      major_id: null,
      custom_college: cc,
      custom_major: cm,
      grade: grade.value,
    }
  } else {
    payload = {
      nickname: trimmedNick,
      major_id: selectedMajorId.value ?? null,
      custom_college: '',
      custom_major: '',
      grade: grade.value,
    }
  }

  savingProfile.value = true
  try {
    const res = await updateMyAdminProfile(payload)
    auth.setUser(res.user)
    syncFromUser()
    snackbar.show(res.message || '账户设置已保存')
  } catch (err) {
    snackbar.error((err as Error).message || '保存账户设置失败')
  } finally {
    savingProfile.value = false
  }
}

function triggerAvatarPicker() {
  avatarInput.value?.click()
}

function handleAvatarSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const rawFile = input.files?.[0]
  input.value = ''
  if (!rawFile) return
  try {
    validateAvatarSourceFile(rawFile)
    pendingAvatarFile.value = rawFile
  } catch (err) {
    snackbar.error((err as Error).message || '不支持该头像文件')
  }
}

async function handleAvatarCropConfirmed(crop: AvatarCropRect) {
  const rawFile = pendingAvatarFile.value
  if (!rawFile) return
  uploadingAvatar.value = true
  try {
    const { file, originalSize, compressedSize, wasCompressed } = await compressAvatarImage(
      rawFile,
      { crop },
    )
    const presign = await presignMyAvatar({
      file_name: file.name,
      file_size: file.size,
      content_type: file.type || 'image/webp',
    })
    const putRes = await fetch(presign.upload_url, {
      method: 'PUT',
      headers: { 'Content-Type': file.type || 'image/webp' },
      body: file,
    })
    if (!putRes.ok) {
      throw new Error(`头像上传失败 (${putRes.status})`)
    }
    const confirmed = await confirmMyAvatar({
      bucket_id: presign.bucket_id,
      storage_key: presign.storage_key,
    })
    auth.setUser(confirmed.user)
    pendingAvatarFile.value = null
    snackbar.show(
      wasCompressed
        ? `头像已更新（已压缩：${formatBytes(originalSize)} → ${formatBytes(compressedSize)}）`
        : '头像已更新',
    )
  } catch (err) {
    snackbar.error((err as Error).message || '头像上传失败')
  } finally {
    uploadingAvatar.value = false
  }
}

async function handleRemoveAvatar() {
  removingAvatar.value = true
  try {
    const res = await deleteMyAvatar()
    auth.setUser(res.user)
    snackbar.show(res.message || '头像已移除')
  } catch (err) {
    snackbar.error((err as Error).message || '移除头像失败')
  } finally {
    removingAvatar.value = false
  }
}

async function handleChangePassword() {
  if (!currentPassword.value || !newPassword.value || !confirmPassword.value) {
    snackbar.error('请填写完整的密码信息')
    return
  }
  if (newPassword.value !== confirmPassword.value) {
    snackbar.error('两次输入的新密码不一致')
    return
  }
  savingPassword.value = true
  try {
    const res = await changeMyPassword({
      current_password: currentPassword.value,
      new_password: newPassword.value,
      confirm_password: confirmPassword.value,
    })
    currentPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    snackbar.show(res.message || '密码已更新')
  } catch (err) {
    snackbar.error((err as Error).message || '修改密码失败')
  } finally {
    savingPassword.value = false
  }
}

watch(
  () => auth.user,
  () => {
    syncFromUser()
  },
)

onMounted(() => {
  syncFromUser()
  loadMajors()
})
</script>

<template>
  <div class="mx-auto max-w-4xl space-y-6">
    <MBanner tone="info" icon="shield_person">
      管理员账号支持自定义学院与专业名称（不会影响普通用户端可选的预设专业目录）；普通账号仅可从预设列表选择。
    </MBanner>

    <MCard variant="outlined" padding="lg">
      <div class="space-y-6">
        <div class="flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex items-center gap-4">
            <MAvatar
              :src="resolveApiUrl(auth.user?.avatar_url)"
              :name="auth.user?.nickname || '管理员'"
              size="l"
            />
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="truncate typescale-title-lg text-on-surface">
                  {{ auth.user?.nickname || '管理员' }}
                </h2>
                <span class="inline-flex items-center gap-1 rounded-full bg-primary-container px-2.5 py-0.5 typescale-label-sm text-on-primary-container">
                  <MIcon name="verified_user" :size="14" />
                  管理员
                </span>
              </div>
              <p class="truncate typescale-body-sm text-on-surface-variant">
                {{ auth.user?.email }}
              </p>
              <p class="truncate typescale-body-sm text-on-surface-variant">
                {{ profileSummary }}
              </p>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2">
            <input
              ref="avatarInput"
              type="file"
              accept="image/png,image/jpeg,image/webp"
              class="hidden"
              @change="handleAvatarSelected"
            />
            <MButton
              variant="tonal"
              size="s"
              :loading="uploadingAvatar"
              @click="triggerAvatarPicker"
            >
              <MIcon name="upload" :size="18" />
              {{ auth.user?.avatar_url ? '更换头像' : '上传头像' }}
            </MButton>
            <MButton
              v-if="auth.user?.avatar_url"
              variant="text"
              size="s"
              :loading="removingAvatar"
              @click="handleRemoveAvatar"
            >
              移除头像
            </MButton>
          </div>
        </div>

        <MDivider />

        <div class="space-y-5">
          <h3 class="typescale-title-md text-on-surface">基本资料与学籍信息</h3>

          <MTextField
            v-model="nickname"
            label="昵称"
            placeholder="请输入 2–20 个字符的昵称"
            :maxlength="20"
            supporting-text="展示在管理端右上角及平台公开互动中"
          />

          <div class="space-y-2">
            <div class="typescale-label-md text-on-surface-variant">学院与专业设置方式</div>
            <MSegmentedButton v-model="majorMode" :items="modeItems" density="compact" />
          </div>

          <div v-if="majorMode === 'preset'" class="grid gap-4 sm:grid-cols-2">
            <MSelect
              :model-value="selectedCollege"
              label="所属学院（预设）"
              placeholder="选择学院"
              :options="collegeOptions"
              :empty-text="majorsLoading ? '加载学院中...' : '暂无学院数据'"
              @update:model-value="onCollegeSelected"
            />
            <MSelect
              :model-value="selectedMajorId"
              label="所属专业（预设）"
              placeholder="选择专业"
              :options="majorOptions"
              :empty-text="majorsLoading ? '加载专业中...' : '暂无专业数据'"
              @update:model-value="onMajorSelected"
            />
          </div>

          <div v-else class="grid gap-4 sm:grid-cols-2">
            <MTextField
              v-model="customCollege"
              label="自定义学院（管理员专属）"
              placeholder="例如：校平台管理委员会 / 猫猫学院"
              :maxlength="64"
            />
            <MTextField
              v-model="customMajor"
              label="自定义专业 / 头衔（管理员专属）"
              placeholder="例如：平台运维 / 系统管理员"
              :maxlength="64"
            />
          </div>

          <div class="space-y-2">
            <div class="typescale-label-md text-on-surface-variant">年级</div>
            <MSegmentedButton v-model="grade" :items="gradeItems" density="compact" />
          </div>

          <div class="flex justify-end pt-2">
            <MButton :loading="savingProfile" @click="handleSaveProfile">
              保存账户设置
            </MButton>
          </div>
        </div>
      </div>
    </MCard>

    <MCard variant="outlined" padding="lg">
      <div class="space-y-4">
        <h3 class="typescale-title-md text-on-surface">账号安全 · 修改密码</h3>
        <div class="grid gap-4 sm:grid-cols-3">
          <MTextField
            v-model="currentPassword"
            type="password"
            label="当前密码"
            placeholder="请输入当前密码"
          />
          <MTextField
            v-model="newPassword"
            type="password"
            label="新密码"
            placeholder="请输入新密码"
          />
          <MTextField
            v-model="confirmPassword"
            type="password"
            label="确认新密码"
            placeholder="请再次输入新密码"
          />
        </div>
        <div class="flex justify-end">
          <MButton variant="tonal" :loading="savingPassword" @click="handleChangePassword">
            更新密码
          </MButton>
        </div>
      </div>
    </MCard>

    <AvatarCropDialog
      :open="!!pendingAvatarFile"
      :file="pendingAvatarFile"
      :uploading="uploadingAvatar"
      @update:open="(open) => { if (!open && !uploadingAvatar) pendingAvatarFile = null }"
      @confirm="handleAvatarCropConfirmed"
    />
  </div>
</template>
