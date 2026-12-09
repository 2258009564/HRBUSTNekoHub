import { onScopeDispose, toValue, watch, type MaybeRefOrGetter } from 'vue'

interface BackEntry {
  token: number
  position: number
  initialHref: string
  latestHref: string
  dismissible: MaybeRefOrGetter<boolean>
  onBack: () => void
}

interface PendingBack {
  token: number
  position: number
  latestHref: string
  initialHref: string
}

const BACK_TOKEN_KEY = '__nekoBackToken'

let installed = false
let nextToken = 0
let ignoreNextPopCount = 0
let pendingRestoreHref: string | null = null
let microtaskScheduled = false

const stack: BackEntry[] = []
const pendingBacks: PendingBack[] = []
const staleTokens = new Set<number>()

let origPushState: History['pushState'] | null = null
let origReplaceState: History['replaceState'] | null = null

function getStateToken(state: unknown): number | null {
  if (!state || typeof state !== 'object') return null
  const val = (state as Record<string, unknown>)[BACK_TOKEN_KEY]
  return typeof val === 'number' ? val : null
}

function getStatePosition(state: unknown): number {
  if (!state || typeof state !== 'object') return -1
  const val = (state as Record<string, unknown>).position
  return typeof val === 'number' ? val : -1
}

function rememberStale(token: number) {
  staleTokens.add(token)
  if (staleTokens.size > 64) {
    const first = staleTokens.values().next().value
    if (first !== undefined) staleTokens.delete(first)
  }
}

function writePushState(state: Record<string, unknown>, url: string) {
  if (origPushState) {
    origPushState.call(window.history, state, '', url)
  } else {
    window.history.pushState(state, '', url)
  }
}

function writeReplaceState(state: unknown, url: string) {
  if (origReplaceState) {
    origReplaceState.call(window.history, state, '', url)
  } else {
    window.history.replaceState(state, '', url)
  }
}

function flushPendingBacks() {
  microtaskScheduled = false
  if (pendingBacks.length === 0) return

  const items = pendingBacks.splice(0, pendingBacks.length)
  const currentPos = getStatePosition(window.history.state)

  // 从最新的 pendingBack 开始统计连续可回退的深度
  let delta = 0
  let expectedPos = currentPos
  let latestHrefToRestore: string | null = null

  for (let i = items.length - 1; i >= 0; i--) {
    const item = items[i]!
    if (item.position === expectedPos && expectedPos >= 0) {
      if (delta === 0 && item.latestHref !== item.initialHref) {
        latestHrefToRestore = item.latestHref
      }
      delta += 1
      expectedPos -= 1
    } else {
      rememberStale(item.token)
    }
  }

  if (delta > 0) {
    ignoreNextPopCount += 1
    pendingRestoreHref = latestHrefToRestore
    if (delta === 1) {
      window.history.back()
    } else {
      window.history.go(-delta)
    }
  }
}

function scheduleFlush() {
  if (microtaskScheduled) return
  microtaskScheduled = true
  queueMicrotask(flushPendingBacks)
}

function onPopState(event: PopStateEvent) {
  if (ignoreNextPopCount > 0) {
    ignoreNextPopCount -= 1
    event.stopImmediatePropagation()
    if (pendingRestoreHref) {
      const href = pendingRestoreHref
      pendingRestoreHref = null
      if (href !== window.location.href) {
        writeReplaceState(window.history.state, href)
      }
    }
    return
  }

  const landedPos = getStatePosition(window.history.state)
  const landedToken = getStateToken(window.history.state)

  if (stack.length > 0) {
    const top = stack[stack.length - 1]!
    if (top.position > landedPos) {
      event.stopImmediatePropagation()

      if (!toValue(top.dismissible)) {
        // 不可取消的阻塞式浮层（如隐私协议弹窗）：重新推入历史记录以阻止返回绕过
        const base =
          window.history.state && typeof window.history.state === 'object'
            ? { ...(window.history.state as Record<string, unknown>) }
            : {}
        writePushState(
          {
            ...base,
            position: top.position,
            [BACK_TOKEN_KEY]: top.token,
          },
          top.latestHref || window.location.href,
        )
        return
      }

      stack.pop()
      // 若浮层打开期间通过 router.replace 修改过 URL（如筛选/选专业），关闭后保留最新 URL
      if (top.latestHref && top.latestHref !== window.location.href) {
        writeReplaceState(window.history.state, top.latestHref)
      }
      top.onBack()
      return
    }
  }

  // 若跨路由跳转后返回时落在了已关闭浮层的陈旧历史条目上，自动折叠跳过避免“按两次返回”
  if (landedToken !== null && staleTokens.has(landedToken)) {
    staleTokens.delete(landedToken)
    window.setTimeout(() => {
      if (getStateToken(window.history.state) === landedToken) {
        ignoreNextPopCount += 1
        window.history.back()
      }
    }, 0)
  }
}

function ensureInstalled() {
  if (installed || typeof window === 'undefined') return
  installed = true

  origPushState = window.history.pushState.bind(window.history)
  origReplaceState = window.history.replaceState.bind(window.history)

  window.history.replaceState = function patchedReplaceState(
    data: unknown,
    unused: string,
    url?: string | URL | null,
  ) {
    origReplaceState!(data, unused, url)
    if (stack.length > 0) {
      const top = stack[stack.length - 1]!
      if (getStatePosition(window.history.state) === top.position) {
        top.latestHref = window.location.href
      }
    }
  }

  window.addEventListener('popstate', onPopState, true)
}

/**
 * 为浮层/抽屉/预览等临时视图接入 Android 系统返回键（popstate）支持。
 * - 打开时向浏览器历史栈推入一条保留 Vue Router state 的记录；
 * - 用户按系统返回键时优先关闭栈顶浮层并阻止路由回退；
 * - 浮层通过 UI 主动关闭时自动清理历史记录，同 tick 切换多个浮层会自动合并防抖。
 */
export function useBackHandler(options: {
  active: MaybeRefOrGetter<boolean>
  dismissible?: MaybeRefOrGetter<boolean>
  onBack: () => void
}) {
  let currentToken: number | null = null

  function push() {
    if (typeof window === 'undefined' || currentToken !== null) return
    ensureInstalled()

    const token = ++nextToken
    const href = window.location.href
    const currentPos = getStatePosition(window.history.state)

    // 若同 tick 刚关闭了另一个浮层且尚未执行 history.back()，直接复用其历史槽位
    const lastPending = pendingBacks[pendingBacks.length - 1]
    if (lastPending && lastPending.position === currentPos && currentPos >= 0) {
      pendingBacks.pop()
      const base =
        window.history.state && typeof window.history.state === 'object'
          ? { ...(window.history.state as Record<string, unknown>) }
          : {}
      writeReplaceState(
        {
          ...base,
          position: currentPos,
          [BACK_TOKEN_KEY]: token,
        },
        href,
      )
      stack.push({
        token,
        position: currentPos,
        initialHref: href,
        latestHref: href,
        dismissible: options.dismissible ?? true,
        onBack: options.onBack,
      })
      currentToken = token
      return
    }

    const base =
      window.history.state && typeof window.history.state === 'object'
        ? { ...(window.history.state as Record<string, unknown>) }
        : {}
    const nextPos = currentPos >= 0 ? currentPos + 1 : 1
    writePushState(
      {
        ...base,
        position: nextPos,
        [BACK_TOKEN_KEY]: token,
      },
      href,
    )
    stack.push({
      token,
      position: nextPos,
      initialHref: href,
      latestHref: href,
      dismissible: options.dismissible ?? true,
      onBack: options.onBack,
    })
    currentToken = token
  }

  function remove() {
    if (typeof window === 'undefined' || currentToken === null) return
    const token = currentToken
    currentToken = null

    const idx = stack.findIndex((item) => item.token === token)
    if (idx === -1) {
      // 已被 onPopState 弹出关闭，无需再次回退历史
      return
    }

    const [entry] = stack.splice(idx, 1)
    if (!entry) return

    const currentPos = getStatePosition(window.history.state)
    if (entry.position === currentPos && idx === stack.length) {
      pendingBacks.push({
        token: entry.token,
        position: entry.position,
        initialHref: entry.initialHref,
        latestHref: window.location.href,
      })
      scheduleFlush()
    } else {
      rememberStale(entry.token)
    }
  }

  watch(
    () => toValue(options.active),
    (isActive) => {
      if (isActive) push()
      else remove()
    },
    { immediate: true, flush: 'sync' },
  )

  onScopeDispose(() => {
    remove()
  })
}
