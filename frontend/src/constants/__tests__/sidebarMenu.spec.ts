import { describe, expect, it } from 'vitest'
import {
  filterHiddenSidebarItems,
  isHiddenUserRoute,
  LOCKED_ADMIN_SIDEBAR_PATHS,
  PERSONAL_PRESET_HIDDEN_ADMIN_ITEMS,
  PERSONAL_PRESET_HIDDEN_USER_ITEMS,
} from '../sidebarMenu'

describe('sidebarMenu helpers', () => {
  it('filters hidden entries while preserving locked admin settings', () => {
    const items = [
      { path: '/admin/dashboard' },
      { path: '/admin/ops' },
      { path: '/admin/channels', children: [{ path: '/admin/channels/pricing' }] },
      { path: '/admin/settings' },
    ]
    const visible = filterHiddenSidebarItems(
      items,
      ['/admin/ops', '/admin/settings', '/admin/channels/pricing'],
      LOCKED_ADMIN_SIDEBAR_PATHS
    )
    expect(visible.map((i) => i.path)).toEqual(['/admin/dashboard', '/admin/settings'])
  })

  it('blocks hidden user routes and subpaths without blocking dashboard or admin', () => {
    const hidden = ['/purchase', '/support-tickets', '/dashboard']
    expect(isHiddenUserRoute('/purchase', hidden)).toBe(true)
    expect(isHiddenUserRoute('/support-tickets/42', hidden)).toBe(true)
    expect(isHiddenUserRoute('/keys', hidden)).toBe(false)
    expect(isHiddenUserRoute('/dashboard', hidden)).toBe(false)
    expect(isHiddenUserRoute('/admin/settings', ['/admin/settings'])).toBe(false)
  })

  it('keeps presets non-empty and never hides locked paths', () => {
    expect(PERSONAL_PRESET_HIDDEN_ADMIN_ITEMS.length).toBeGreaterThan(5)
    expect(PERSONAL_PRESET_HIDDEN_ADMIN_ITEMS).not.toContain('/admin/settings')
    expect(PERSONAL_PRESET_HIDDEN_USER_ITEMS.length).toBeGreaterThan(5)
    expect(PERSONAL_PRESET_HIDDEN_USER_ITEMS).not.toContain('/dashboard')
  })
})
