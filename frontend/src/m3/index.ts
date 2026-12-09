/**
 * m3 组件库统一出口。
 * 两端（frontend / admin）各自持有一份拷贝，由 scripts/sync-m3.mjs 保持一致。
 */

/* ------------------------------------------------------------------ 组件 */
export { default as MAvatar } from './components/MAvatar.vue'
export { default as MBadge } from './components/MBadge.vue'
export { default as MBanner } from './components/MBanner.vue'
export { default as MBottomSheet } from './components/MBottomSheet.vue'
export { default as MBreadcrumb } from './components/MBreadcrumb.vue'
export { default as MButton } from './components/MButton.vue'
export { default as MButtonGroup } from './components/MButtonGroup.vue'
export { default as MCard } from './components/MCard.vue'
export { default as MCheckbox } from './components/MCheckbox.vue'
export { default as MChip } from './components/MChip.vue'
export { default as MDataTable } from './components/MDataTable.vue'
export { default as MDataTableToolbar } from './components/MDataTableToolbar.vue'
export { default as MDialog } from './components/MDialog.vue'
export { default as MDivider } from './components/MDivider.vue'
export { default as MEmptyState } from './components/MEmptyState.vue'
export { default as MFab } from './components/MFab.vue'
export { default as MFabMenu } from './components/MFabMenu.vue'
export { default as MFileDropzone } from './components/MFileDropzone.vue'
export { default as MFormField } from './components/MFormField.vue'
export { default as MIcon } from './components/MIcon.vue'
export { default as MIconButton } from './components/MIconButton.vue'
export { default as MList } from './components/MList.vue'
export { default as MListItem } from './components/MListItem.vue'
export { default as MLoadingIndicator } from './components/MLoadingIndicator.vue'
export { default as MMenu } from './components/MMenu.vue'
export { default as MMenuItem } from './components/MMenuItem.vue'
export { default as MNavigationBar } from './components/MNavigationBar.vue'
export { default as MNavigationDrawer } from './components/MNavigationDrawer.vue'
export { default as MNavigationRail } from './components/MNavigationRail.vue'
export { default as MPagination } from './components/MPagination.vue'
export { default as MProgressCircular } from './components/MProgressCircular.vue'
export { default as MProgressLinear } from './components/MProgressLinear.vue'
export { default as MRadioGroup } from './components/MRadioGroup.vue'
export { default as MSearchBar } from './components/MSearchBar.vue'
export { default as MSegmentedButton } from './components/MSegmentedButton.vue'
export { default as MSelect } from './components/MSelect.vue'
export { default as MShape } from './components/MShape.vue'
export { default as MSideSheet } from './components/MSideSheet.vue'
export { default as MSkeleton } from './components/MSkeleton.vue'
export { default as MSlider } from './components/MSlider.vue'
export { default as MSnackbar } from './components/MSnackbar.vue'
export { default as MSnackbarHost } from './components/MSnackbarHost.vue'
export { default as MSplitButton } from './components/MSplitButton.vue'
export { default as MStatusPill } from './components/MStatusPill.vue'
export { default as MSwitch } from './components/MSwitch.vue'
export { default as MTabs } from './components/MTabs.vue'
export { default as MTag } from './components/MTag.vue'
export { default as MTextarea } from './components/MTextarea.vue'
export { default as MTextField } from './components/MTextField.vue'
export { default as MThemeToggle } from './components/MThemeToggle.vue'
export { default as MToggleButton } from './components/MToggleButton.vue'
export { default as MTooltip } from './components/MTooltip.vue'
export { default as MTopAppBar } from './components/MTopAppBar.vue'

/* ------------------------------------------------------------ 组合式函数 */
export { useTheme } from './composables/useTheme'
export type { ResolvedTheme, ThemeMode } from './composables/useTheme'
export { useSnackbar } from './composables/useSnackbar'
export type { SnackbarItem, SnackbarOptions, SnackbarVariant } from './composables/useSnackbar'
export { useDebouncedFn } from './composables/useDebouncedFn'
export { isAbortError, useLatestRequest } from './composables/useLatestRequest'
export { useDismiss } from './composables/useDismiss'
export { useBackHandler } from './composables/useBackHandler'

/* ------------------------------------------------------------------ 数据 */
export * from './types'
export * from './nav'
export * from './shapes'
export * from './tones'
export { ICONS, ICON_NAMES, resolveIconPaths } from './icons'
export type { IconDef, IconName } from './icons'
export {
  MATERIAL_STATUS_META,
  REPORT_STATUS_META,
  resolveBadge,
  resolveMaterialStatus,
  resolveReportStatus,
} from './badges'
export type { BadgeKind, BadgeMeta, MaterialStatus, ReportStatus, StatusMeta } from './badges'

/* ------------------------------------------------------------ dev 预览页 */
export { default as M3GalleryView } from './GalleryView.vue'
