export interface SidebarMenuOption {
  path: string
  label: string
}

export const LOCKED_ADMIN_SIDEBAR_PATHS: readonly string[] = ['/admin/settings']
export const LOCKED_USER_SIDEBAR_PATHS: readonly string[] = ['/dashboard', '/login']

export const ADMIN_SIDEBAR_MENU_ITEMS: readonly SidebarMenuOption[] = [
  { path: '/admin/dashboard', label: 'nav.dashboard' },
  { path: '/admin/ops', label: 'nav.ops' },
  { path: '/admin/users', label: 'nav.users' },
  { path: '/admin/groups', label: 'nav.groups' },
  { path: '/admin/channels', label: 'nav.channelManagement' },
  { path: '/admin/subscriptions', label: 'nav.subscriptions' },
  { path: '/admin/accounts', label: 'nav.accounts' },
  { path: '/admin/image-studio', label: 'nav.imageStudio' },
  { path: '/admin/media-generation', label: 'mediaGeneration.title' },
  { path: '/admin/smart-ops', label: 'accountOps.smartTitle' },
  { path: '/admin/plugins', label: 'nav.plugins' },
  { path: '/admin/announcements', label: 'nav.announcements' },
  { path: '/admin/support-tickets', label: 'nav.supportTickets' },
  { path: '/admin/proxies', label: 'nav.proxies' },
  { path: '/admin/security-audit', label: 'nav.securityAudit' },
  { path: '/admin/redeem', label: 'nav.redeemCodes' },
  { path: '/admin/promo-codes', label: 'nav.promoCodes' },
  { path: '/admin/affiliates', label: 'nav.affiliateManagement' },
  { path: '/admin/orders', label: 'nav.orderManagement' },
  { path: '/admin/usage', label: 'nav.usage' },
  { path: '/admin/audit-logs', label: 'nav.auditLogs' },
]

export const USER_SIDEBAR_MENU_ITEMS: readonly SidebarMenuOption[] = [
  { path: '/keys', label: 'nav.apiKeys' },
  { path: '/usage', label: 'nav.usage' },
  { path: '/available-channels', label: 'nav.availableChannels' },
  { path: '/monitor', label: 'nav.channelStatus' },
  { path: '/connect', label: 'nav.customerConnect' },
  { path: '/video-tasks', label: 'videoTasks.title' },
  { path: '/batch-image', label: 'nav.batchImage' },
  { path: '/pelican-showcase', label: 'nav.pelicanShowcase' },
  { path: '/settings/app-grants', label: 'apps.grants' },
  { path: '/settings/mcp', label: 'mcp.title' },
  { path: '/billing', label: 'nav.customerBilling' },
  { path: '/catfk', label: 'billing.catfk.title' },
  { path: '/subscriptions', label: 'nav.mySubscriptions' },
  { path: '/purchase', label: 'admin.settings.features.sidebarVisibility.purchaseLabel' },
  { path: '/orders', label: 'nav.myOrders' },
  { path: '/lottery', label: 'lottery.title' },
  { path: '/affiliate', label: 'nav.affiliate' },
  { path: '/my-sites', label: 'companySites.title' },
  { path: '/teams', label: 'teams.title' },
  { path: '/security-records', label: 'securityRecords.title' },
  { path: '/profile', label: 'nav.profile' },
  { path: '/support-tickets', label: 'nav.supportTickets' },
]

export const PERSONAL_PRESET_HIDDEN_ADMIN_ITEMS: readonly string[] = [
  '/admin/ops',
  '/admin/subscriptions',
  '/admin/media-generation',
  '/admin/smart-ops',
  '/admin/plugins',
  '/admin/announcements',
  '/admin/support-tickets',
  '/admin/security-audit',
  '/admin/redeem',
  '/admin/promo-codes',
  '/admin/affiliates',
  '/admin/orders',
  '/admin/audit-logs',
]

export const PERSONAL_PRESET_HIDDEN_USER_ITEMS: readonly string[] = [
  '/my-sites',
  '/teams',
  '/available-channels',
  '/monitor',
  '/video-tasks',
  '/batch-image',
  '/pelican-showcase',
  '/settings/app-grants',
  '/settings/mcp',
  '/billing',
  '/catfk',
  '/subscriptions',
  '/purchase',
  '/orders',
  '/lottery',
  '/affiliate',
  '/security-records',
  '/support-tickets',
]

export function filterHiddenSidebarItems<T extends { path: string; children?: T[] }>(
  items: readonly T[],
  hiddenPaths: readonly string[] | undefined,
  lockedPaths: readonly string[] = []
): T[] {
  if (!hiddenPaths || hiddenPaths.length === 0) return [...items]
  const hidden = new Set(hiddenPaths.filter((p) => p && !lockedPaths.includes(p)))
  if (hidden.size === 0) return [...items]
  return items.flatMap((item) => {
    if (hidden.has(item.path)) return []
    if (!item.children) return [item]
    const children = filterHiddenSidebarItems(item.children, hiddenPaths, lockedPaths)
    return children.length ? [{ ...item, children }] : []
  })
}

export function isHiddenUserRoute(
  path: string,
  hiddenPaths: readonly string[] | undefined
): boolean {
  if (!path || !hiddenPaths || hiddenPaths.length === 0) return false
  if (path.startsWith('/admin') || LOCKED_USER_SIDEBAR_PATHS.includes(path)) return false
  return hiddenPaths.some((raw) => {
    const entry = raw.trim()
    if (!entry || LOCKED_USER_SIDEBAR_PATHS.includes(entry)) return false
    return path === entry || path.startsWith(entry + '/')
  })
}
