<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest, resolveApiUrl } from '../api/client'
import CampusVerificationCard from '../components/CampusVerificationCard.vue'
import DeleteMaterialDialog from '../components/DeleteMaterialDialog.vue'
import {
  MAvatar,
  MBanner,
  MButton,
  MCard,
  MEmptyState,
  MIcon,
  MIconButton,
  MList,
  MListItem,
  MSegmentedButton,
  MSelect,
  MSkeleton,
  MStatusPill,
  MTag,
  MTextField,
  useSnackbar,
} from '../m3'
import { useAuthStore } from '../stores/auth'
import { useCatalogStore } from '../stores/catalog'
import type { FavoriteCommentItem, Material, User, UserStats } from '../types'
import {
  ACADEMIC_GRADES,
  filterMajorsByCollege,
  listColleges,
  studentSelectableMajors,
} from '../utils/catalog'
import { downloadMaterialDirect } from '../utils/download'
import { formatBytes, formatDateTime, gradeLabel } from '../utils/format'

const router = useRouter()
const auth = useAuthStore()
const catalog = useCatalogStore()
const snackbar = useSnackbar()

const myMaterials = ref<Material[]>([])
const myFavorites = ref<Material[]>([])
const myLikedComments = ref<FavoriteCommentItem[]>([])
const myStats = ref<UserStats | null>(null)
type ProfileSection = 'overview' | 'verify' | 'profile' | 'security' | 'uploads' | 'favorites' | 'comments'
const activeSection = ref<ProfileSection>('overview')
const loading = ref(false)
const loadError = ref('')
const deleteTarget = ref<Material | null>(null)
const downloadingId = ref<number | null>(null)

const navSections = computed(() => [
  { id: 'overview' as const, label: '账号概览', icon: 'person' },
  {
    id: 'verify' as const,
    label: '校园身份认证',
    icon: 'verified',
    badge: auth.user && !auth.user.is_verified ? '待认证' : undefined,
  },
  { id: 'profile' as const, label: '个人资料设置', icon: 'edit' },
  { id: 'security' as const, label: '账号安全与密码', icon: 'lock' },
  { id: 'uploads' as const, label: '我上传的资料', icon: 'upload_file', count: myMaterials.value.length },
  { id: 'favorites' as const, label: '我收藏的资料', icon: 'bookmark', count: myFavorites.value.length },
  { id: 'comments' as const, label: '点赞评论', icon: 'favorite', count: myLikedComments.value.length },
])

// 个人设置表单状态
const editNickname = ref('')
const selectedCollege = ref('')
const editMajorId = ref<number>(0)
const editGrade = ref<number>(1)
const savingProfile = ref(false)
const profileError = ref('')

// 头像上传状态
const avatarInput = ref<HTMLInputElement | null>(null)
const uploadingAvatar = ref(false)
const removingAvatar = ref(false)

// 安全设置 / 重置密码状态
const passwordMode = ref<'change' | 'reset'>('change')
const passwordModeOptions = [
  { value: 'change', label: '原密码修改' },
  { value: 'reset', label: '邮箱验证码重置' },
]
const currentPassword = ref('')
const newPassword = ref('')
const confirmNewPassword = ref('')
const resetCode = ref('')
const showCurrentPw = ref(false)
const showNewPw = ref(false)
const showConfirmNewPw = ref(false)
const savingPassword = ref(false)
const sendingResetCode = ref(false)
const resetCooldown = ref(0)
const passwordError = ref('')
const passwordInfo = ref('')
let resetTimer: number | undefined

onUnmounted(() => {
  if (resetTimer) clearInterval(resetTimer)
})

function triggerAvatarPicker() {
  avatarInput.value?.click()
}

async function handleAvatarSelected(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return

  const allowedTypes = ['image/png', 'image/jpeg', 'image/webp']
  if (!allowedTypes.includes(file.type)) {
    snackbar.error('仅支持 PNG、JPG 或 WebP 格式图片')
    return
  }
  if (file.size <= 0 || file.size > 5 * 1024 * 1024) {
    snackbar.error('头像文件大小需在 5MB 以内')
    return
  }

  uploadingAvatar.value = true
  try {
    const presign = await apiRequest<{
      upload_url: string
      bucket_id: string
      storage_key: string
    }>('/api/auth/avatar/presign', {
      method: 'POST',
      body: JSON.stringify({
        file_name: file.name,
        file_size: file.size,
        content_type: file.type,
      }),
    })

    const putRes = await fetch(presign.upload_url, {
      method: 'PUT',
      headers: { 'Content-Type': file.type },
      body: file,
    })
    if (!putRes.ok) {
      throw new Error(`上传头像至存储失败 (${putRes.status})`)
    }

    const confirmed = await apiRequest<{ message: string; user: User }>('/api/auth/avatar/confirm', {
      method: 'POST',
      body: JSON.stringify({
        bucket_id: presign.bucket_id,
        storage_key: presign.storage_key,
      }),
    })
    auth.setUser(confirmed.user)
    snackbar.show(confirmed.message || '头像已更新')
  } catch (e) {
    snackbar.error((e as Error).message || '头像上传失败')
  } finally {
    uploadingAvatar.value = false
  }
}

async function removeAvatar() {
  removingAvatar.value = true
  try {
    const res = await apiRequest<{ message: string; user: User }>('/api/auth/avatar', {
      method: 'DELETE',
    })
    auth.setUser(res.user)
    snackbar.show(res.message || '已移除头像')
  } catch (e) {
    snackbar.error((e as Error).message || '移除头像失败')
  } finally {
    removingAvatar.value = false
  }
}

function startResetCooldown() {
  resetCooldown.value = 60
  if (resetTimer) clearInterval(resetTimer)
  resetTimer = window.setInterval(() => {
    resetCooldown.value -= 1
    if (resetCooldown.value <= 0) {
      clearInterval(resetTimer)
      resetTimer = undefined
    }
  }, 1000)
}

async function sendProfileResetCode() {
  if (!auth.user?.email) return
  sendingResetCode.value = true
  passwordError.value = ''
  passwordInfo.value = ''
  try {
    const res = await apiRequest<{ message: string }>('/api/auth/password/send-reset-code', {
      method: 'POST',
      body: JSON.stringify({ email: auth.user.email }),
    })
    passwordInfo.value = res.message
    startResetCooldown()
  } catch (e) {
    passwordError.value = (e as Error).message || '发送验证码失败'
  } finally {
    sendingResetCode.value = false
  }
}

async function submitPasswordUpdate() {
  if (newPassword.value.length < 6 || newPassword.value.length > 72) {
    passwordError.value = '新密码长度需在 6 到 72 位之间'
    return
  }
  if (newPassword.value !== confirmNewPassword.value) {
    passwordError.value = '两次输入的新密码不一致'
    return
  }

  savingPassword.value = true
  passwordError.value = ''
  passwordInfo.value = ''
  try {
    if (passwordMode.value === 'change') {
      const res = await apiRequest<{ message: string }>('/api/auth/password/change', {
        method: 'POST',
        body: JSON.stringify({
          current_password: currentPassword.value,
          new_password: newPassword.value,
          confirm_password: confirmNewPassword.value,
        }),
      })
      snackbar.show(res.message || '密码已更新')
    } else {
      if (!auth.user?.email) return
      const res = await apiRequest<{ message: string }>('/api/auth/password/reset', {
        method: 'POST',
        body: JSON.stringify({
          email: auth.user.email,
          code: resetCode.value.trim(),
          new_password: newPassword.value,
          confirm_password: confirmNewPassword.value,
        }),
      })
      snackbar.show(res.message || '密码已重置')
    }
    currentPassword.value = ''
    newPassword.value = ''
    confirmNewPassword.value = ''
    resetCode.value = ''
  } catch (e) {
    passwordError.value = (e as Error).message || '更新密码失败'
  } finally {
    savingPassword.value = false
  }
}

const selectableMajors = computed(() => studentSelectableMajors(catalog.majors))
const colleges = computed(() => listColleges(selectableMajors.value))
const collegeOptions = computed(() => colleges.value.map((college) => ({ value: college, label: college })))
const filteredMajors = computed(() => filterMajorsByCollege(selectableMajors.value, selectedCollege.value))
const majorOptions = computed(() =>
  filteredMajors.value.map((major) => ({ value: major.id, label: major.name })),
)

const isProfileDirty = computed(() => {
  const user = auth.user
  if (!user) return false
  return (
    editNickname.value.trim() !== user.nickname ||
    editMajorId.value !== (user.major_id ?? 0) ||
    editGrade.value !== (user.grade || 0)
  )
})

function syncAcademicFromUser() {
  const user = auth.user
  if (!user) return
  const list = selectableMajors.value
  const userMajor = user.major_id ? catalog.majors.find((m) => m.id === user.major_id) : undefined
  if (userMajor) {
    selectedCollege.value = userMajor.college
    editMajorId.value = userMajor.id
  } else if (list.length > 0) {
    if (!selectedCollege.value || !colleges.value.includes(selectedCollege.value)) {
      selectedCollege.value = list[0]!.college
    }
    const matching = filterMajorsByCollege(list, selectedCollege.value)
    editMajorId.value = matching[0]?.id ?? 0
  }
  editGrade.value = user.grade && user.grade >= 1 && user.grade <= 4 ? user.grade : 1
}

function syncSettingsFromUser() {
  const user = auth.user
  if (!user) return
  editNickname.value = user.nickname
  profileError.value = ''
  syncAcademicFromUser()
}

watch(
  () => auth.user,
  () => {
    syncSettingsFromUser()
  },
  { immediate: true },
)

watch(selectableMajors, () => {
  if (!editMajorId.value) {
    syncAcademicFromUser()
  }
})

watch(selectedCollege, () => {
  const first = filteredMajors.value[0]
  if (first && !filteredMajors.value.some((major) => major.id === editMajorId.value)) {
    editMajorId.value = first.id
  }
})

const totalDownloads = computed(() =>
  myMaterials.value.reduce((sum, item) => sum + item.download_count, 0),
)

const statusLabel = computed(() => {
  if (!auth.user) return '未登录'
  if (auth.user.badge_label) return auth.user.badge_label
  return auth.user.is_verified ? '已认证' : '未认证'
})

const userAcademicSummary = computed(() => {
  const user = auth.user
  if (!user) return ''
  if (!user.major_id || !user.major_name) return '尚未设置学院、专业与年级'
  const gradeText = user.grade && user.grade >= 1 && user.grade <= 4 ? gradeLabel(user.grade) : '未设置年级'
  return `${user.college} · ${user.major_name} · ${gradeText}`
})

async function loadMyMaterials() {
  if (!auth.isLoggedIn) {
    myMaterials.value = []
    myFavorites.value = []
    myLikedComments.value = []
    myStats.value = null
    loading.value = false
    loadError.value = ''
    return
  }
  loading.value = true
  loadError.value = ''
  try {
    const [matsRes, favsRes, cmtLikesRes, statsRes] = await Promise.all([
      apiRequest<{ items: Material[] }>('/api/my/materials'),
      apiRequest<{ items: Material[] }>('/api/my/favorites'),
      apiRequest<{ items: FavoriteCommentItem[] }>('/api/my/liked-comments'),
      apiRequest<UserStats>('/api/my/stats'),
    ])
    myMaterials.value = matsRes.items
    myFavorites.value = favsRes.items
    myLikedComments.value = cmtLikesRes.items
    myStats.value = statsRes
  } catch (error) {
    loadError.value = (error as Error).message || '加载个人数据失败'
  } finally {
    loading.value = false
  }
}

async function saveProfile() {
  if (!editMajorId.value) {
    profileError.value = '请选择所在学院与专业'
    return
  }
  savingProfile.value = true
  profileError.value = ''
  try {
    const res = await apiRequest<{ message: string; user: User }>('/api/auth/profile', {
      method: 'PATCH',
      body: JSON.stringify({
        nickname: editNickname.value.trim(),
        major_id: editMajorId.value,
        grade: editGrade.value,
      }),
    })
    auth.setUser(res.user)
    catalog.syncUserCollege(res.user.college)
    snackbar.show(res.message || '个人设置已保存')
  } catch (e) {
    profileError.value = (e as Error).message || '保存个人设置失败'
  } finally {
    savingProfile.value = false
  }
}

async function handleDownload(item: Material) {
  downloadingId.value = item.id
  try {
    await downloadMaterialDirect(item.id)
    item.download_count += 1
  } catch (error) {
    snackbar.error((error as Error).message || '获取下载链接失败')
  } finally {
    downloadingId.value = null
  }
}

function onMaterialDeleted(deletedId: number) {
  myMaterials.value = myMaterials.value.filter((item) => item.id !== deletedId)
}

watch(
  () => auth.isLoggedIn,
  () => {
    loadMyMaterials()
  },
)

watch(
  () => catalog.uploadSeq,
  () => {
    loadMyMaterials()
  },
)

onMounted(async () => {
  await Promise.all([catalog.loadMajors(), loadMyMaterials()])
  syncSettingsFromUser()
})
</script>

<template>
  <div class="w-full px-4 py-5 sm:px-6 lg:px-8">
    <MCard v-if="!auth.isLoggedIn" variant="outlined" padding="lg">
      <MEmptyState
        icon="person"
        title="登录后查看个人资料"
        description="登录或注册账号后，即可查看你的账号认证状态、个人设置与上传记录"
      >
        <template #actions>
          <MButton
            variant="filled"
            icon="login"
            @click="router.push({ path: '/auth', query: { redirect: '/profile' } })"
          >
            前往登录 / 注册
          </MButton>
        </template>
      </MEmptyState>
    </MCard>

    <div
      v-else-if="auth.user"
      class="grid grid-cols-1 gap-5 md:grid-cols-[240px_minmax(0,1fr)] lg:grid-cols-[280px_minmax(0,1fr)] md:items-start"
    >
      <!-- 左侧：用户摘要 + 分栏导航列表 -->
      <aside aria-label="个人资料导航" class="space-y-4 md:sticky md:top-20">
        <MCard variant="elevated" padding="md">
          <div class="flex items-center gap-3.5">
            <MAvatar
              :src="resolveApiUrl(auth.user.avatar_url)"
              :name="auth.user.nickname"
              size="l"
            />

            <div class="min-w-0 flex-1 space-y-1">
              <h2 class="truncate typescale-title-md font-semibold text-on-surface">
                {{ auth.user.nickname }}
              </h2>
              <div class="flex flex-wrap items-center gap-1.5">
                <MStatusPill
                  :badge="auth.user.badge"
                  :label="auth.user.badge_label"
                  :role="auth.user.role"
                />
              </div>
              <p class="truncate typescale-body-sm text-on-surface-variant">
                {{ auth.user.email }}
              </p>
            </div>
          </div>
        </MCard>

        <nav aria-label="设置与记录分类">
          <MCard variant="outlined" padding="sm">
            <div class="flex gap-1 overflow-x-auto pb-1 md:flex-col md:overflow-visible md:pb-0">
              <button
                v-for="item in navSections"
                :key="item.id"
                type="button"
                :aria-current="activeSection === item.id ? 'page' : undefined"
                :class="[
                  'flex shrink-0 cursor-pointer items-center gap-2.5 rounded-2xl px-3 py-2.5 text-left transition-colors spring-effects-fast',
                  activeSection === item.id
                    ? 'bg-secondary-container font-medium text-on-secondary-container'
                    : 'text-on-surface-variant hover:bg-on-surface/8 hover:text-on-surface',
                ]"
                @click="activeSection = item.id"
              >
                <MIcon
                  :name="item.icon"
                  :size="18"
                  :filled="activeSection === item.id"
                  class="shrink-0"
                />
                <span class="whitespace-nowrap typescale-label-lg md:min-w-0 md:flex-1 md:truncate">
                  {{ item.label }}
                </span>
                <span
                  v-if="item.badge"
                  class="shrink-0 rounded-full bg-warning-container px-2 py-0.5 typescale-label-sm text-on-warning-container"
                >
                  {{ item.badge }}
                </span>
                <span
                  v-else-if="item.count !== undefined"
                  class="shrink-0 rounded-full bg-surface-container-highest px-2 py-0.5 typescale-label-sm tabular-nums text-on-surface-variant"
                >
                  {{ item.count }}
                </span>
              </button>
            </div>
          </MCard>
        </nav>
      </aside>

      <!-- 右侧：当前选中的具体设置或记录面板 -->
      <section class="min-w-0 space-y-4">
        <!-- 1. 账号概览 -->
        <template v-if="activeSection === 'overview'">
          <MCard variant="outlined" padding="lg">
            <div class="space-y-1">
              <h2 class="typescale-title-lg text-on-surface">账号概览</h2>
              <p class="typescale-body-sm text-on-surface-variant">
                {{ userAcademicSummary }} · 注册于 {{ formatDateTime(auth.user.created_at) }}
              </p>
            </div>

            <div class="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-3">
              <div class="rounded-2xl bg-surface-container-low px-4 py-3">
                <p class="typescale-body-sm text-on-surface-variant">已上传资料</p>
                <p class="mt-1 typescale-title-lg tabular-nums text-on-surface">
                  {{ myMaterials.length }} 份
                </p>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-4 py-3">
                <p class="typescale-body-sm text-on-surface-variant">累计被下载</p>
                <p class="mt-1 typescale-title-lg tabular-nums text-on-surface">
                  {{ totalDownloads }} 次
                </p>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-4 py-3">
                <p class="typescale-body-sm text-on-surface-variant">当前状态</p>
                <p class="mt-1 typescale-title-lg text-on-surface">
                  {{ statusLabel }}
                </p>
              </div>
            </div>

            <MBanner
              v-if="auth.user.is_banned"
              tone="error"
              class="mt-4"
              title="账号处于禁言状态"
            >
              无法上传新资料或新增专业/课程，但仍可正常下载资料，历史上传记录亦会保留。
            </MBanner>

            <MBanner
              v-else-if="!auth.user.is_verified"
              tone="warning"
              class="mt-4"
              title="账号尚未完成校园认证"
            >
              <div class="flex flex-wrap items-center justify-between gap-2">
                <span>你可以正常下载全站资料；完成校园身份认证后即可上传分享资料。</span>
                <MButton variant="tonal" size="xs" @click="activeSection = 'verify'">
                  去认证
                </MButton>
              </div>
            </MBanner>
          </MCard>

          <MCard v-if="myStats" variant="outlined" padding="lg">
            <div class="flex flex-wrap items-center justify-between gap-3">
              <div>
                <div class="flex items-center gap-2">
                  <h3 class="typescale-title-md text-on-surface">个人贡献与激励徽章</h3>
                  <MTag :label="myStats.badge.label" tone="primary" />
                </div>
                <p class="mt-1 typescale-body-sm text-on-surface-variant">{{ myStats.badge.hint }}</p>
              </div>
            </div>

            <div class="mt-4 grid grid-cols-2 gap-3 sm:grid-cols-4 text-center">
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.upload_count }}</div>
                <div class="typescale-label-sm text-on-surface-variant">累计上传</div>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.total_downloads }}</div>
                <div class="typescale-label-sm text-on-surface-variant">总下载量</div>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.total_likes }}</div>
                <div class="typescale-label-sm text-on-surface-variant">累计获赞</div>
              </div>
              <div class="rounded-2xl bg-surface-container-low px-3 py-2.5">
                <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.total_favorites }}</div>
                <div class="typescale-label-sm text-on-surface-variant">被收藏数</div>
              </div>
            </div>
          </MCard>
        </template>

        <!-- 2. 校园身份认证 -->
        <CampusVerificationCard v-else-if="activeSection === 'verify'" />

        <!-- 3. 个人资料设置 -->
        <MCard v-else-if="activeSection === 'profile'" variant="outlined" padding="lg">
          <div class="space-y-1">
            <h2 id="profile-settings-heading" class="typescale-title-lg text-on-surface">个人设置</h2>
            <p class="typescale-body-sm text-on-surface-variant">
              设置的学院、专业与年级将自动用于上传表单默认值，并在首页侧栏目录自动展开对应专业。
            </p>
          </div>

          <MBanner
            v-if="!auth.user.major_id"
            tone="warning"
            class="mt-4"
            title="尚未绑定专业与年级"
          >
            请补充你所在的学院、专业和年级，方便快速上传与浏览资料。
          </MBanner>

          <div class="mt-5 flex flex-wrap items-center gap-4 rounded-2xl bg-surface-container-low p-4">
            <MAvatar
              :src="resolveApiUrl(auth.user.avatar_url)"
              :name="auth.user.nickname"
              size="l"
            />
            <div class="min-w-0 flex-1 space-y-1">
              <p class="typescale-label-lg text-on-surface">个人头像</p>
              <p class="typescale-body-sm text-on-surface-variant">
                支持 PNG、JPG 或 WebP 格式，文件大小 5MB 以内
              </p>
            </div>
            <input
              ref="avatarInput"
              type="file"
              accept="image/png,image/jpeg,image/webp"
              class="hidden"
              @change="handleAvatarSelected"
            />
            <div class="flex items-center gap-2">
              <MButton
                variant="tonal"
                size="s"
                :loading="uploadingAvatar"
                @click="triggerAvatarPicker"
              >
                {{ auth.user.avatar_url ? '更换头像' : '上传头像' }}
              </MButton>
              <MButton
                v-if="auth.user.avatar_url"
                variant="text"
                size="s"
                tone="error"
                :loading="removingAvatar"
                @click="removeAvatar"
              >
                移除
              </MButton>
            </div>
          </div>

          <form aria-labelledby="profile-settings-heading" class="mt-5 space-y-4" @submit.prevent="saveProfile">
            <MTextField
              v-model="editNickname"
              label="展示昵称"
              name="nickname"
              autocomplete="name"
              required
              :minlength="2"
              :maxlength="24"
              placeholder="2 到 24 个字符"
            />

            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <MSelect
                v-model="selectedCollege"
                label="所在学院"
                name="college"
                required
                :options="collegeOptions"
                :empty-text="catalog.majorsLoading ? '加载学院中...' : '暂无学院数据'"
              />
              <MSelect
                v-model="editMajorId"
                label="所属专业"
                name="major_id"
                required
                :options="majorOptions"
                :empty-text="catalog.majorsLoading ? '加载专业中...' : '暂无专业数据'"
              />
            </div>

            <div class="space-y-2">
              <span class="typescale-label-lg text-on-surface">
                当前年级<span class="ml-0.5 text-error" aria-hidden="true">*</span>
              </span>
              <MSegmentedButton
                v-model="editGrade"
                :items="[...ACADEMIC_GRADES]"
                density="compact"
                aria-label="当前年级"
              />
            </div>

            <MBanner v-if="profileError" tone="error">{{ profileError }}</MBanner>

            <div class="flex flex-wrap items-center justify-end gap-2 pt-1">
              <MButton
                v-if="isProfileDirty"
                variant="text"
                :disabled="savingProfile"
                @click="syncSettingsFromUser"
              >
                还原修改
              </MButton>
              <MButton
                type="submit"
                variant="filled"
                icon="save"
                :loading="savingProfile"
              >
                保存个人设置
              </MButton>
            </div>
          </form>
        </MCard>

        <!-- 4. 账号安全与密码 -->
        <MCard v-else-if="activeSection === 'security'" variant="outlined" padding="lg">
          <div class="flex flex-wrap items-center justify-between gap-3">
            <div class="space-y-1">
              <h2 id="password-settings-heading" class="typescale-title-lg text-on-surface">账号安全 · 修改密码</h2>
              <p class="typescale-body-sm text-on-surface-variant">
                支持通过原密码修改，或使用当前绑定邮箱验证码直接重置密码。
              </p>
            </div>
            <MSegmentedButton
              v-model="passwordMode"
              :items="passwordModeOptions"
              density="compact"
              aria-label="修改密码方式"
            />
          </div>

          <form aria-labelledby="password-settings-heading" class="mt-5 space-y-4" @submit.prevent="submitPasswordUpdate">
            <MTextField
              v-if="passwordMode === 'change'"
              v-model="currentPassword"
              label="当前密码"
              :type="showCurrentPw ? 'text' : 'password'"
              name="current-password"
              autocomplete="current-password"
              required
            >
              <template #trailing>
                <MIconButton
                  :icon="showCurrentPw ? 'visibility_off' : 'visibility'"
                  size="s"
                  :aria-label="showCurrentPw ? '隐藏密码' : '显示密码'"
                  @click="showCurrentPw = !showCurrentPw"
                />
              </template>
            </MTextField>

            <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <MTextField
                :model-value="auth.user.email"
                label="绑定邮箱"
                type="email"
                disabled
              >
                <template #trailing>
                  <MButton
                    variant="tonal"
                    size="s"
                    :disabled="sendingResetCode || resetCooldown > 0"
                    @click="sendProfileResetCode"
                  >
                    {{ resetCooldown > 0 ? `${resetCooldown}s` : sendingResetCode ? '发送中' : '发验证码' }}
                  </MButton>
                </template>
              </MTextField>

              <MTextField
                v-model="resetCode"
                label="邮箱验证码"
                name="profile-reset-code"
                inputmode="numeric"
                autocomplete="one-time-code"
                required
                :maxlength="6"
                placeholder="6 位数字验证码"
              />
            </div>

            <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
              <MTextField
                v-model="newPassword"
                label="新密码"
                :type="showNewPw ? 'text' : 'password'"
                name="profile-new-password"
                autocomplete="new-password"
                required
                :minlength="6"
                supporting-text="至少 6 位"
              >
                <template #trailing>
                  <MIconButton
                    :icon="showNewPw ? 'visibility_off' : 'visibility'"
                    size="s"
                    :aria-label="showNewPw ? '隐藏密码' : '显示密码'"
                    @click="showNewPw = !showNewPw"
                  />
                </template>
              </MTextField>

              <MTextField
                v-model="confirmNewPassword"
                label="确认新密码"
                :type="showConfirmNewPw ? 'text' : 'password'"
                name="profile-confirm-new-password"
                autocomplete="new-password"
                required
                :minlength="6"
                placeholder="请再次输入新密码"
              >
                <template #trailing>
                  <MIconButton
                    :icon="showConfirmNewPw ? 'visibility_off' : 'visibility'"
                    size="s"
                    :aria-label="showConfirmNewPw ? '隐藏密码' : '显示密码'"
                    @click="showConfirmNewPw = !showConfirmNewPw"
                  />
                </template>
              </MTextField>
            </div>

            <MBanner v-if="passwordInfo" tone="success">{{ passwordInfo }}</MBanner>
            <MBanner v-if="passwordError" tone="error">{{ passwordError }}</MBanner>

            <div class="flex justify-end">
              <MButton
                type="submit"
                variant="filled"
                icon="lock_reset"
                :loading="savingPassword"
              >
                {{ passwordMode === 'change' ? '更新密码' : '重置密码' }}
              </MButton>
            </div>
          </form>
        </MCard>

        <!-- 5/6/7. 上传与收藏记录 -->
        <MCard v-else variant="outlined" padding="none">
          <div class="border-b border-outline-variant/50 px-5 py-3.5">
            <h2 class="typescale-title-md font-medium text-on-surface">
              {{ navSections.find((s) => s.id === activeSection)?.label }}
            </h2>
          </div>

          <div v-if="loading" class="space-y-3 p-5">
            <MSkeleton variant="text" :lines="2" />
            <MSkeleton variant="text" :lines="2" />
          </div>

          <div v-else-if="loadError" class="p-5">
            <MBanner tone="error" title="加载失败">
              <div class="flex flex-wrap items-center justify-between gap-3">
                <span>{{ loadError }}</span>
                <MButton variant="tonal" size="xs" @click="loadMyMaterials">重新加载</MButton>
              </div>
            </MBanner>
          </div>

          <div v-else-if="activeSection === 'uploads'" class="max-h-[65dvh] overflow-y-auto overscroll-contain">
            <MEmptyState
              v-if="myMaterials.length === 0"
              icon="upload_file"
              title="暂无上传记录"
              description="返回资料目录后点击顶栏「上传资料」即可分享你的学习资料"
            />

            <MList v-else divided>
              <MListItem
                v-for="item in myMaterials"
                :key="item.id"
                :lines="2"
                leading-icon="description"
              >
                <span class="inline-flex max-w-full items-center gap-2">
                  <span class="truncate">{{ item.title }}</span>
                  <MTag v-if="item.status === 'pending'" label="未完成上传" tone="warning" />
                </span>

                <template #supporting>
                  {{ item.major_name }} · {{ gradeLabel(item.grade) }} · {{ item.course_name }} ·
                  {{ formatBytes(item.file_size) }} · {{ item.download_count }} 次下载 ·
                  {{ item.like_count }} 赞 · {{ formatDateTime(item.created_at) }}
                </template>

                <template #trailing>
                  <div class="flex shrink-0 items-center gap-1.5">
                    <MButton
                      v-if="item.status !== 'pending'"
                      variant="tonal"
                      size="xs"
                      icon="download"
                      :loading="downloadingId === item.id"
                      @click="handleDownload(item)"
                    >
                      下载
                    </MButton>
                    <MButton
                      variant="text"
                      size="xs"
                      tone="error"
                      icon="delete"
                      @click="deleteTarget = item"
                    >
                      删除
                    </MButton>
                  </div>
                </template>
              </MListItem>
            </MList>
          </div>

          <div v-else-if="activeSection === 'favorites'" class="max-h-[65dvh] overflow-y-auto overscroll-contain">
            <MEmptyState
              v-if="myFavorites.length === 0"
              icon="bookmark_border"
              title="暂无收藏的资料"
              description="在资料目录中点击收藏按钮，即可将常用资料保存到这里"
            />

            <MList v-else divided>
              <MListItem
                v-for="item in myFavorites"
                :key="item.id"
                :lines="2"
                leading-icon="bookmark"
              >
                <span class="truncate">{{ item.title }}</span>

                <template #supporting>
                  {{ item.major_name }} · {{ gradeLabel(item.grade) }} · {{ item.course_name }} ·
                  {{ formatBytes(item.file_size) }} · {{ item.download_count }} 次下载
                </template>

                <template #trailing>
                  <div class="flex shrink-0 items-center gap-1.5">
                    <MButton
                      variant="text"
                      size="xs"
                      icon="open_in_new"
                      @click="router.push({ path: '/', query: { material: String(item.id) } })"
                    >
                      查看评论
                    </MButton>
                    <MButton
                      variant="tonal"
                      size="xs"
                      icon="download"
                      :loading="downloadingId === item.id"
                      @click="handleDownload(item)"
                    >
                      下载
                    </MButton>
                  </div>
                </template>
              </MListItem>
            </MList>
          </div>

          <div v-else class="max-h-[65dvh] overflow-y-auto overscroll-contain">
            <MEmptyState
              v-if="myLikedComments.length === 0"
              icon="favorite"
              title="暂无点赞的评论"
              description="在资料评论区点击点赞图标，即可在这里查看你赞过的评论"
            />

            <MList v-else divided>
              <MListItem
                v-for="cmt in myLikedComments"
                :key="cmt.id"
                :lines="3"
                leading-icon="chat_bubble_outline"
              >
                <span class="truncate">{{ cmt.content }}</span>

                <template #supporting>
                  来自《{{ cmt.material_title }}》 · {{ cmt.user_nickname }} · {{ cmt.like_count }} 赞 · {{ formatDateTime(cmt.created_at) }}
                </template>

                <template #trailing>
                  <MButton
                    variant="tonal"
                    size="xs"
                    icon="open_in_new"
                    @click="router.push({ path: '/', query: { material: String(cmt.material_id), comment: String(cmt.id) } })"
                  >
                    跳转定位
                  </MButton>
                </template>
              </MListItem>
            </MList>
          </div>
        </MCard>
      </section>
    </div>

    <DeleteMaterialDialog
      :material="deleteTarget"
      @close="deleteTarget = null"
      @deleted="onMaterialDeleted"
    />
  </div>
</template>
