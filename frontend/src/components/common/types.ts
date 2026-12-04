/**
 * Common component types
 */

export interface Column {
  key: string
  label: string
  sortable?: boolean
  stickyRight?: boolean
  class?: string
  formatter?: (value: any, row: any) => string
}
