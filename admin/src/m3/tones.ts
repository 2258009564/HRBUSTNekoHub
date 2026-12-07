/**
 * 语义色调到 M3 角色类的映射，以及通用的状态层（hover / focus / pressed）片段。
 *
 * success / warning 不是 M3 ColorScheme 自带角色：这里复刻 BetterHRBUST desktop 的
 * HarmonizedSuccessColors / HarmonizedWarningColors（HCT 协调后的松烟绿与琥珀），
 * 由 gen-palette.mjs 生成 --md-sys-color-success* / --md-sys-color-warning*。
 */
export type Tone = 'primary' | 'secondary' | 'tertiary' | 'error' | 'success' | 'warning' | 'neutral'

export const TONE_CONTAINER: Record<Tone, string> = {
  primary: 'bg-primary-container text-on-primary-container',
  secondary: 'bg-secondary-container text-on-secondary-container',
  tertiary: 'bg-tertiary-container text-on-tertiary-container',
  error: 'bg-error-container text-on-error-container',
  success: 'bg-success-container text-on-success-container',
  warning: 'bg-warning-container text-on-warning-container',
  neutral: 'bg-surface-container-highest text-on-surface-variant',
}

export const TONE_ACCENT: Record<Tone, string> = {
  primary: 'text-primary',
  secondary: 'text-secondary',
  tertiary: 'text-tertiary',
  error: 'text-error',
  success: 'text-success',
  warning: 'text-warning',
  neutral: 'text-on-surface-variant',
}

export const TONE_OUTLINE: Record<Tone, string> = {
  primary: 'border-primary text-primary',
  secondary: 'border-secondary text-secondary',
  tertiary: 'border-tertiary text-tertiary',
  error: 'border-error text-error',
  success: 'border-success text-success',
  warning: 'border-warning text-warning',
  neutral: 'border-outline text-on-surface-variant',
}

/** M3 状态层：8% hover、12% focus/pressed，用 currentColor 叠加在容器上 */
export const STATE_LAYER =
  'relative overflow-hidden after:pointer-events-none after:absolute after:inset-0 after:bg-current after:opacity-0 hover:after:opacity-8 focus-visible:after:opacity-12 active:after:opacity-12 disabled:after:opacity-0'
