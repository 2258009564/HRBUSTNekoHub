<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiRequest } from '../api/client'
import CampusVerificationCard from '../components/CampusVerificationCard.vue'
import DeleteMaterialDialog from '../components/DeleteMaterialDialog.vue'
import {
  MAvatar,
  MBanner,
  MButton,
  MCard,
  MEmptyState,
  MList,
  MListItem,
  MSegmentedButton,
  MSelect,
  MSkeleton,
  MStatusPill,
  MTabs,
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
const myFavoriteComments = ref<FavoriteCommentItem[]>([])
const myStats = ref<UserStats | null>(null)
const activeTab = ref<'uploads' | 'favorites' | 'comments'>('uploads')
const loading = ref(false)
const loadError = ref('')
const deleteTarget = ref<Material | null>(null)
const downloadingId = ref<number | null>(null)

const profileTabs = [
  { value: 'uploads', label: '我上传的资料', icon: 'upload_file' },
  { value: 'favorites', label: '我收藏的资料', icon: 'bookmark' },
  { value: 'comments', label: '收藏的评论', icon: 'forum' },
]

// 个人设置表单状态
const editNickname = ref('')
const selectedCollege = ref('')
const editMajorId = ref<number>(0)
const editGrade = ref<number>(1)
const savingProfile = ref(false)
const profileError = ref('')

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
    myFavoriteComments.value = []
    myStats.value = null
    loading.value = false
    loadError.value = ''
    return
  }
  loading.value = true
  loadError.value = ''
  try {
    const [matsRes, favsRes, cmtFavsRes, statsRes] = await Promise.all([
      apiRequest<{ items: Material[] }>('/api/my/materials'),
      apiRequest<{ items: Material[] }>('/api/my/favorites'),
      apiRequest<{ items: FavoriteCommentItem[] }>('/api/my/favorite-comments'),
      apiRequest<UserStats>('/api/my/stats'),
    ])
    myMaterials.value = matsRes.items
    myFavorites.value = favsRes.items
    myFavoriteComments.value = cmtFavsRes.items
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

function handleLogout() {
  auth.logout()
  snackbar.show('已退出登录')
  router.push('/')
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
  <div class="mx-auto w-full max-w-5xl space-y-6 px-4 py-6 sm:px-6 lg:px-8">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <div class="flex items-center gap-3">
        <MButton
          variant="tonal"
          size="s"
          icon="arrow_back"
          @click="router.push('/')"
        >
          返回资料目录
        </MButton>
        <h1 class="typescale-headline-sm text-on-surface">个人资料</h1>
      </div>

      <MButton
        v-if="auth.isLoggedIn"
        variant="outlined"
        size="s"
        tone="error"
        icon="logout"
        @click="handleLogout"
      >
        退出登录
      </MButton>
    </div>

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

    <template v-else-if="auth.user">
      <MCard variant="elevated" padding="lg">
        <div class="flex flex-col gap-5 sm:flex-row sm:items-center sm:justify-between">
          <div class="flex min-w-0 items-center gap-4">
            <MAvatar :name="auth.user.nickname" size="l" />
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <h2 class="truncate typescale-headline-sm text-on-surface">
                  {{ auth.user.nickname }}
                </h2>
                <MStatusPill :badge="auth.user.badge" :label="auth.user.badge_label" />
                <MTag v-if="auth.isAdmin" label="管理员" tone="tertiary" />
              </div>
              <p class="truncate typescale-body-md text-on-surface-variant">
                {{ auth.user.email }}
              </p>
              <p class="typescale-body-sm text-on-surface-variant">
                {{ userAcademicSummary }} · 注册于 {{ formatDateTime(auth.user.created_at) }}
              </p>
            </div>
          </div>

          <MButton
            variant="filled"
            size="s"
            icon="upload"
            class="self-start sm:self-center"
            @click="catalog.requestUpload()"
          >
            上传资料
          </MButton>
        </div>

        <div class="mt-6 grid grid-cols-1 gap-3 sm:grid-cols-3">
          <div class="rounded-xl bg-surface-container px-4 py-3">
            <p class="typescale-body-sm text-on-surface-variant">已上传资料</p>
            <p class="mt-1 typescale-title-lg tabular-nums text-on-surface">
              {{ myMaterials.length }} 份
            </p>
          </div>
          <div class="rounded-xl bg-surface-container px-4 py-3">
            <p class="typescale-body-sm text-on-surface-variant">累计被下载</p>
            <p class="mt-1 typescale-title-lg tabular-nums text-on-surface">
              {{ totalDownloads }} 次
            </p>
          </div>
          <div class="rounded-xl bg-surface-container px-4 py-3">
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
          你可以正常下载全站资料；完成下方「校园身份认证」或联系管理员核验后即可上传分享资料。
        </MBanner>
      </MCard>

      <CampusVerificationCard />

      <MCard variant="outlined" padding="lg">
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

      <MCard v-if="myStats" variant="outlined">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <div>
            <div class="flex items-center gap-2">
              <h2 class="typescale-title-lg text-on-surface">个人贡献与激励徽章</h2>
              <MTag :label="myStats.badge.label" tone="primary" />
            </div>
            <p class="mt-1 typescale-body-sm text-on-surface-variant">{{ myStats.badge.hint }}</p>
          </div>
          <div class="grid grid-cols-2 gap-4 sm:grid-cols-4 text-center">
            <div class="rounded-xl bg-surface-container-low px-3 py-2">
              <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.upload_count }}</div>
              <div class="typescale-label-sm text-on-surface-variant">累计上传</div>
            </div>
            <div class="rounded-xl bg-surface-container-low px-3 py-2">
              <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.total_downloads }}</div>
              <div class="typescale-label-sm text-on-surface-variant">总下载量</div>
            </div>
            <div class="rounded-xl bg-surface-container-low px-3 py-2">
              <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.total_likes }}</div>
              <div class="typescale-label-sm text-on-surface-variant">累计获赞</div>
            </div>
            <div class="rounded-xl bg-surface-container-low px-3 py-2">
              <div class="typescale-title-lg tabular-nums text-on-surface">{{ myStats.total_favorites }}</div>
              <div class="typescale-label-sm text-on-surface-variant">被收藏数</div>
            </div>
          </div>
        </div>
      </MCard>

      <MCard variant="outlined" padding="none">
        <div class="border-b border-outline-variant px-4 pt-3">
          <MTabs v-model="activeTab" :items="profileTabs" />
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

        <template v-else-if="activeTab === 'uploads'">
          <MEmptyState
            v-if="myMaterials.length === 0"
            icon="upload_file"
            title="暂无上传记录"
            description="点击顶栏「上传资料」即可分享你的学习资料"
          >
            <template #actions>
              <MButton variant="filled" icon="upload" @click="catalog.requestUpload()">
                上传资料
              </MButton>
            </template>
          </MEmptyState>

          <MList v-else divided class="mt-2">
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
        </template>

        <template v-else-if="activeTab === 'favorites'">
          <MEmptyState
            v-if="myFavorites.length === 0"
            icon="bookmark_border"
            title="暂无收藏的资料"
            description="在资料目录中点击收藏按钮，即可将常用资料保存到这里"
          />

          <MList v-else divided class="mt-2">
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
        </template>

        <template v-else>
          <MEmptyState
            v-if="myFavoriteComments.length === 0"
            icon="forum"
            title="暂无收藏的评论"
            description="在资料评论区点击收藏图标，即可保存高价值经验或勘误评论"
          />

          <MList v-else divided class="mt-2">
            <MListItem
              v-for="cmt in myFavoriteComments"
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
        </template>
      </MCard>
    </template>

    <DeleteMaterialDialog
      :material="deleteTarget"
      @close="deleteTarget = null"
      @deleted="onMaterialDeleted"
    />
  </div>
</template>
