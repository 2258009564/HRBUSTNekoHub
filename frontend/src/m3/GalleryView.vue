<script setup lang="ts">
/**
 * dev-only 组件预览页：逐个检查 m3 组件在明暗两套主题下的表现。
 * 路由仅在 import.meta.env.DEV 下注册（见 router/index.ts）。
 */
import { ref } from 'vue'
import MAvatar from './components/MAvatar.vue'
import MBadge from './components/MBadge.vue'
import MBanner from './components/MBanner.vue'
import MBottomSheet from './components/MBottomSheet.vue'
import MBreadcrumb from './components/MBreadcrumb.vue'
import MButton from './components/MButton.vue'
import MButtonGroup from './components/MButtonGroup.vue'
import MCard from './components/MCard.vue'
import MCheckbox from './components/MCheckbox.vue'
import MChip from './components/MChip.vue'
import MDataTable from './components/MDataTable.vue'
import MDialog from './components/MDialog.vue'
import MDivider from './components/MDivider.vue'
import MEmptyState from './components/MEmptyState.vue'
import MFab from './components/MFab.vue'
import MFabMenu from './components/MFabMenu.vue'
import MFileDropzone from './components/MFileDropzone.vue'
import MIcon from './components/MIcon.vue'
import MIconButton from './components/MIconButton.vue'
import MList from './components/MList.vue'
import MListItem from './components/MListItem.vue'
import MLoadingIndicator from './components/MLoadingIndicator.vue'
import MMenu from './components/MMenu.vue'
import MMenuItem from './components/MMenuItem.vue'
import MNavigationBar from './components/MNavigationBar.vue'
import MNavigationDrawer from './components/MNavigationDrawer.vue'
import MNavigationRail from './components/MNavigationRail.vue'
import MPagination from './components/MPagination.vue'
import MProgressCircular from './components/MProgressCircular.vue'
import MProgressLinear from './components/MProgressLinear.vue'
import MRadioGroup from './components/MRadioGroup.vue'
import MSearchBar from './components/MSearchBar.vue'
import MSegmentedButton from './components/MSegmentedButton.vue'
import MSelect from './components/MSelect.vue'
import MShape from './components/MShape.vue'
import MSideSheet from './components/MSideSheet.vue'
import MSkeleton from './components/MSkeleton.vue'
import MSlider from './components/MSlider.vue'
import MSplitButton from './components/MSplitButton.vue'
import MStatusPill from './components/MStatusPill.vue'
import MSwitch from './components/MSwitch.vue'
import MTabs from './components/MTabs.vue'
import MTag from './components/MTag.vue'
import MTextarea from './components/MTextarea.vue'
import MTextField from './components/MTextField.vue'
import MThemeToggle from './components/MThemeToggle.vue'
import MToggleButton from './components/MToggleButton.vue'
import MTooltip from './components/MTooltip.vue'
import { useSnackbar } from './composables/useSnackbar'
import { ICON_NAMES, type IconName } from './icons'
import type { MNavItem } from './nav'
import { SHAPES, type MShapeName } from './shapes'
import type { MDataTableColumn } from './types'

const snackbar = useSnackbar()

async function copyIconName(name: IconName) {
  try {
    await navigator.clipboard.writeText(name)
    snackbar.show(`已复制图标名：${name}`)
  } catch {
    snackbar.show(`图标名：${name}`)
  }
}

const text = ref('')
const email = ref('')
const password = ref('')
const note = ref('')
const selectValue = ref<string | number>('a')
const checked = ref(false)
const switched = ref(true)
const slider = ref(40)
const radio = ref('one')
const chipSelected = ref(false)
const toggleSelected = ref(false)
const iconToggle = ref(false)
const tab = ref('one')
const segment = ref('day')
const rail = ref('home')
const bar = ref('home')
const page = ref(2)
const search = ref('')
const file = ref<File | null>(null)
const dialogOpen = ref(false)
const sheetOpen = ref(false)
const sideSheetOpen = ref(false)
const drawerOpen = ref(false)
const menuOpen = ref(false)
const progress = ref(60)

const navItems: MNavItem[] = [
  { value: 'home', label: '首页', icon: 'home', activeIcon: 'home' },
  { value: 'search', label: '搜索', icon: 'search' },
  { value: 'profile', label: '我的', icon: 'person', badge: 3 },
]

const columns: MDataTableColumn[] = [
  { key: 'title', label: '标题', sortable: true },
  { key: 'major', label: '专业' },
  { key: 'size', label: '大小', align: 'end', sortable: true },
]

const rows = [
  { id: 1, title: '高等数学 A 期末真题', major: '计算机科学与技术', size: '2.4 MB' },
  { id: 2, title: '数据结构笔记', major: '软件工程', size: '1.1 MB' },
  { id: 3, title: '编译原理实验报告', major: '计算机科学与技术', size: '860 KB' },
]

const selected = ref<(string | number)[]>([])
const shapeNames = Object.keys(SHAPES) as MShapeName[]
</script>

<template>
  <div class="mx-auto max-w-6xl space-y-10 px-4 py-10 sm:px-6">
    <header class="flex items-center justify-between">
      <div>
        <h1 class="typescale-headline-md text-on-surface">M3E 组件预览</h1>
        <p class="typescale-body-md text-on-surface-variant">仅开发环境可见，用于逐个检查明暗两套主题</p>
      </div>
      <MThemeToggle />
    </header>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">色调与徽章</h2>
      <div class="flex flex-wrap items-center gap-2">
        <MTag label="primary" tone="primary" />
        <MTag label="secondary" tone="secondary" />
        <MTag label="tertiary" tone="tertiary" />
        <MTag label="error" tone="error" />
        <MTag label="neutral" tone="neutral" />
      </div>
      <div class="flex flex-wrap items-center gap-2">
        <MStatusPill badge="verified" label="已认证" />
        <MStatusPill badge="featured_author" label="精选作者" />
        <MStatusPill badge="verified_banned" label="已认证 · 禁言" />
        <MStatusPill badge="banned" label="已禁言" />
        <MStatusPill badge="none" label="未认证" />
      </div>
    </section>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">按钮</h2>
      <div class="flex flex-wrap items-center gap-3">
        <MButton variant="filled" icon="download">Filled</MButton>
        <MButton variant="tonal" icon="upload">Tonal</MButton>
        <MButton variant="elevated">Elevated</MButton>
        <MButton variant="outlined">Outlined</MButton>
        <MButton variant="text">Text</MButton>
        <MButton variant="filled" tone="error" icon="delete">删除</MButton>
        <MButton variant="filled" loading>加载中</MButton>
        <MButton variant="filled" disabled>禁用</MButton>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <MButton size="xs" variant="tonal">XS</MButton>
        <MButton size="s" variant="tonal">S</MButton>
        <MButton size="m" variant="tonal">M</MButton>
        <MButton size="l" variant="tonal">L</MButton>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <MIconButton icon="favorite" aria-label="收藏" />
        <MIconButton icon="favorite" variant="filled" aria-label="收藏" />
        <MIconButton icon="favorite" variant="tonal" aria-label="收藏" />
        <MIconButton icon="favorite" variant="outlined" aria-label="收藏" />
        <MIconButton icon="bookmark" toggle v-model:selected="iconToggle" aria-label="书签" />
        <MToggleButton v-model:selected="toggleSelected" icon="star">关注</MToggleButton>
        <MTooltip text="这是一个提示">
          <MIconButton icon="info" aria-label="说明" />
        </MTooltip>
      </div>
      <div class="flex flex-wrap items-center gap-6">
        <MButtonGroup>
          <MButton variant="outlined">左</MButton>
          <MButton variant="outlined">中</MButton>
          <MButton variant="outlined">右</MButton>
        </MButtonGroup>

        <MSplitButton
          icon="send"
          :items="[
            { value: 'draft', label: '存为草稿', icon: 'save' },
            { value: 'delete', label: '删除', icon: 'delete', destructive: true },
          ]"
        >
          发送
        </MSplitButton>

        <MMenu v-model:open="menuOpen" aria-label="示例菜单">
          <template #trigger="{ toggle }">
            <MButton variant="tonal" trailing-icon="arrow_drop_down" @click="toggle">菜单</MButton>
          </template>
          <MMenuItem label="编辑" icon="edit" />
          <MMenuItem label="复制" icon="content_copy" />
          <MMenuItem label="删除" icon="delete" destructive />
        </MMenu>
      </div>
      <div class="flex flex-wrap items-end gap-6">
        <MFab icon="add" aria-label="新建" size="small" />
        <MFab icon="add" aria-label="新建" />
        <MFab icon="add" label="上传资料" />
        <MFabMenu
          :items="[
            { value: 'file', label: '上传文件', icon: 'upload_file' },
            { value: 'link', label: '添加链接', icon: 'link' },
          ]"
          @select="snackbar.show(`选择了 ${$event}`)"
        />
      </div>
    </section>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">选择与输入</h2>
      <div class="flex flex-wrap items-center gap-3">
        <MChip label="Assist" icon="event" />
        <MChip label="Filter" variant="filter" v-model:selected="chipSelected" />
        <MChip label="Suggestion" variant="suggestion" />
        <MChip label="Input" variant="input" removable />
      </div>
      <div class="flex flex-wrap items-center gap-6">
        <MCheckbox v-model="checked" label="复选框" supporting-text="支持半选态" />
        <MCheckbox :model-value="true" indeterminate label="半选" />
        <MSwitch v-model="switched" label="开关" />
      </div>
      <MRadioGroup
        v-model="radio"
        name="demo"
        :options="[
          { value: 'one', label: '选项一', supportingText: '说明文字' },
          { value: 'two', label: '选项二' },
          { value: 'three', label: '选项三（禁用）', disabled: true },
        ]"
      />
      <MSlider v-model="slider" label="滑块" :max="100" />
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <MTextField v-model="text" label="Outlined 文本框" placeholder="请输入内容" supporting-text="支持辅助说明文案" />
        <MTextField v-model="email" variant="filled" label="Filled 文本框" leading-icon="mail" />
        <MTextField
          v-model="password"
          type="password"
          label="密码"
          error
          error-text="密码长度不足"
          trailing-icon="visibility"
        />
        <MTextField model-value="" label="禁用" disabled />
        <MSelect
          v-model="selectValue"
          label="下拉选择"
          :options="[
            { value: 'a', label: '选项 A' },
            { value: 'b', label: '选项 B' },
            { value: 'c', label: '选项 C（禁用）', disabled: true },
          ]"
        />
        <MTextarea v-model="note" label="多行文本" supporting-text="最多 200 字" :maxlength="200" />
      </div>
      <MFileDropzone
        v-model="file"
        :accept="['.pdf', '.docx', '.zip']"
        :max-size="100 * 1024 * 1024"
        hint="支持 PDF / Office / 压缩包，最大 100MB"
      />
    </section>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">容器与展示</h2>
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <MCard variant="elevated">
          <p class="typescale-title-md text-on-surface">Elevated</p>
          <p class="mt-1 typescale-body-md text-on-surface-variant">surface-container-low + 阴影</p>
        </MCard>
        <MCard variant="filled">
          <p class="typescale-title-md text-on-surface">Filled</p>
          <p class="mt-1 typescale-body-md text-on-surface-variant">surface-container-highest</p>
        </MCard>
        <MCard variant="outlined">
          <p class="typescale-title-md text-on-surface">Outlined</p>
          <p class="mt-1 typescale-body-md text-on-surface-variant">描边卡片</p>
        </MCard>
      </div>

      <MCard variant="outlined" padding="none">
        <MList divided>
          <MListItem :lines="2" leading-icon="folder" trailing-icon="chevron_right">
            学院目录
            <template #supporting>计算机科学与技术学院</template>
          </MListItem>
          <MListItem :lines="2" leading-icon="description" trailing-text="2.4 MB" selected>
            高等数学 A 期末真题
            <template #supporting>已选中</template>
          </MListItem>
        </MList>
      </MCard>

      <div class="flex flex-wrap items-center gap-4">
        <MAvatar name="张三" />
        <MAvatar icon="school" size="l" />
        <MBadge :value="12"><MIcon name="mail" :size="24" /></MBadge>
        <MBadge dot><MIcon name="notifications" :size="24" /></MBadge>
      </div>

      <MDivider />
      <MDivider inset />

      <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
        <MSkeleton variant="text" :lines="3" />
        <MSkeleton variant="rect" height="96px" />
      </div>

      <MEmptyState
        icon="folder_open"
        title="当前筛选条件下暂无资料"
        description="试试切换专业或年级"
      >
        <template #actions>
          <MButton variant="filled">上传第一份资料</MButton>
        </template>
      </MEmptyState>

      <div class="space-y-2">
        <MBanner tone="info">信息提示</MBanner>
        <MBanner tone="warning">警示提示</MBanner>
        <MBanner tone="error" title="出错了">错误提示</MBanner>
        <MBanner tone="success">成功提示</MBanner>
      </div>

      <div class="flex flex-wrap items-center gap-4">
        <MShape v-for="name in shapeNames" :key="name" :shape="name" :size="72" />
      </div>
    </section>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">导航</h2>
      <MSearchBar v-model="search" placeholder="搜索资料标题、课程..." @submit="snackbar.show(`搜索：${$event}`)" />
      <MTabs
        v-model="tab"
        :items="[
          { value: 'one', label: '标签一', icon: 'description' },
          { value: 'two', label: '标签二', icon: 'folder' },
          { value: 'three', label: '标签三', badge: 5 },
        ]"
      />
      <MSegmentedButton
        v-model="segment"
        :items="[
          { value: 'day', label: '日', icon: 'today' },
          { value: 'week', label: '周', icon: 'date_range' },
          { value: 'month', label: '月', icon: 'calendar_month' },
        ]"
      />
      <MBreadcrumb :items="[{ label: '管理控制台', to: '/' }, { label: '资料管理' }]" />
      <MPagination v-model:page="page" :page-count="8" />

      <div class="flex flex-wrap gap-6">
        <div class="h-96 overflow-hidden rounded-xl border border-outline-variant">
          <MNavigationRail v-model="rail" :items="navItems" />
        </div>
        <div class="h-96 overflow-hidden rounded-xl border border-outline-variant">
          <MNavigationRail v-model="rail" :items="navItems" expanded />
        </div>
        <div class="flex-1">
          <MButton variant="tonal" @click="drawerOpen = true">打开抽屉</MButton>
        </div>
      </div>
    </section>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">反馈与浮层</h2>
      <div class="space-y-3">
        <MProgressLinear :value="progress" aria-label="线性进度" />
        <MProgressLinear variant="wavy" :value="progress" aria-label="波浪进度" />
        <MProgressLinear variant="wavy" indeterminate aria-label="不确定进度" />
        <MProgressLinear indeterminate aria-label="不确定进度" />
      </div>
      <div class="flex flex-wrap items-center gap-6">
        <MProgressCircular :value="progress" />
        <MProgressCircular variant="wavy" :value="progress" />
        <MLoadingIndicator :size="48" />
        <MLoadingIndicator :size="48" contained />
        <MLoadingIndicator :size="48" :value="progress" label="确定进度形变" />
        <MSlider v-model="progress" label="进度" />
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <MButton variant="tonal" @click="snackbar.show('已保存')">Snackbar</MButton>
        <MButton variant="tonal" @click="snackbar.error('操作失败，请重试')">错误 Snackbar</MButton>
        <MButton variant="tonal" @click="dialogOpen = true">Dialog</MButton>
        <MButton variant="tonal" @click="sheetOpen = true">Bottom sheet</MButton>
        <MButton variant="tonal" @click="sideSheetOpen = true">Side sheet</MButton>
      </div>

      <MDialog v-model:open="dialogOpen" title="确认删除" icon="delete">
        删除后无法恢复，确定继续吗？
        <template #actions="{ close }">
          <MButton variant="text" @click="close">取消</MButton>
          <MButton variant="filled" tone="error" @click="close">删除</MButton>
        </template>
      </MDialog>

      <MBottomSheet v-model:open="sheetOpen" title="底部面板">
        <p class="typescale-body-md text-on-surface-variant">移动端常用的补充操作区。</p>
      </MBottomSheet>

      <MSideSheet v-model:open="sideSheetOpen" title="侧边面板">
        <p class="typescale-body-md text-on-surface-variant">用于详情与编辑。</p>
      </MSideSheet>

      <MNavigationDrawer v-model:open="drawerOpen" :items="navItems" v-model="rail" title="导航抽屉" />
    </section>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">数据表</h2>
      <MDataTable
        v-model:selected="selected"
        :rows="rows"
        :columns="columns"
        selectable
        sort-by="title"
        sort-order="asc"
      >
        <template #row-actions="{ row }">
          <MButton variant="text" size="s" tone="error" @click="snackbar.show(`删除 ${row.title}`)">删除</MButton>
        </template>
      </MDataTable>
    </section>

    <section class="space-y-4">
      <div class="flex items-baseline justify-between gap-4">
        <h2 class="typescale-title-lg text-on-surface">内置 SVG 图标（{{ ICON_NAMES.length }}）</h2>
        <span class="typescale-body-sm text-on-surface-variant">点击图标卡片可复制 IconName</span>
      </div>
      <div class="grid grid-cols-3 gap-2 sm:grid-cols-6 md:grid-cols-8">
        <button
          v-for="name in ICON_NAMES"
          :key="name"
          type="button"
          class="flex flex-col items-center gap-2 rounded-lg border border-outline-variant bg-surface-container-low p-3 text-on-surface transition-colors hover:bg-surface-container"
          @click="copyIconName(name)"
        >
          <MIcon :name="name" :size="24" />
          <span class="w-full truncate text-center font-mono text-[11px] text-on-surface-variant">
            {{ name }}
          </span>
        </button>
      </div>
    </section>

    <section class="space-y-4">
      <h2 class="typescale-title-lg text-on-surface">底部导航（固定在视口底部）</h2>
      <MNavigationBar v-model="bar" :items="navItems" />
    </section>
  </div>
</template>
