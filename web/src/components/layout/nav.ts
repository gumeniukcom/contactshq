import type { Component } from 'vue'
import {
  ArchiveIcon,
  AvatarIcon,
  CopyIcon,
  DashboardIcon,
  DownloadIcon,
  EnterIcon,
  ExclamationTriangleIcon,
  GlobeIcon,
  GroupIcon,
  LockClosedIcon,
  LockOpen1Icon,
  LoopIcon,
  MobileIcon,
  PersonIcon,
  TimerIcon,
  TokensIcon,
  UploadIcon,
} from '@radix-icons/vue'

/**
 * The sidebar's sixteen destinations (spec 010 FR-008). `group` runs items
 * together under one label; `null` is a standalone item (Dashboard, Backup).
 * Order matters: the sidebar renders runs of consecutive equal groups.
 */
export interface NavDestination {
  to: string
  label: string
  icon: Component
  group: string | null
  adminOnly?: boolean
  badge?: 'duplicates' | 'conflicts'
}

export const NAV_DESTINATIONS: NavDestination[] = [
  { to: '/', label: 'Dashboard', icon: DashboardIcon, group: null },
  { to: '/contacts', label: 'List', icon: PersonIcon, group: 'Contacts' },
  {
    to: '/contacts/duplicates',
    label: 'Duplicates',
    icon: CopyIcon,
    group: 'Contacts',
    badge: 'duplicates',
  },
  { to: '/import', label: 'Import', icon: UploadIcon, group: 'Contacts' },
  { to: '/export', label: 'Export', icon: DownloadIcon, group: 'Contacts' },
  { to: '/sync', label: 'Providers', icon: LoopIcon, group: 'Sync' },
  { to: '/pipelines', label: 'Pipelines', icon: TimerIcon, group: 'Sync' },
  {
    to: '/sync/conflicts',
    label: 'Conflicts',
    icon: ExclamationTriangleIcon,
    group: 'Sync',
    badge: 'conflicts',
  },
  { to: '/credentials', label: 'Credentials', icon: TokensIcon, group: 'Sync' },
  { to: '/backup', label: 'Backup', icon: ArchiveIcon, group: null },
  { to: '/settings/profile', label: 'Profile', icon: AvatarIcon, group: 'Settings' },
  { to: '/settings/password', label: 'Password', icon: LockClosedIcon, group: 'Settings' },
  {
    to: '/settings/app-passwords',
    label: 'App Passwords',
    icon: LockOpen1Icon,
    group: 'Settings',
  },
  { to: '/settings/setup', label: 'Connect Devices', icon: MobileIcon, group: 'Settings' },
  { to: '/settings/google', label: 'Google', icon: GlobeIcon, group: 'Settings' },
  { to: '/settings/sso', label: 'Single Sign-On', icon: EnterIcon, group: 'Settings' },
  { to: '/admin/users', label: 'Users', icon: GroupIcon, group: 'Admin', adminOnly: true },
]

/**
 * The destination whose path is the longest matching prefix owns the route: at
 * /contacts/duplicates/d1/merge both Contacts and Duplicates match, but only
 * Duplicates is the current page — exactly one item carries aria-current="page".
 * Dashboard matches the root path alone ('/' + '/' matches nothing).
 */
export function activeDestinationFor(path: string): NavDestination | undefined {
  let best: NavDestination | undefined
  for (const dest of NAV_DESTINATIONS) {
    if (path !== dest.to && !path.startsWith(dest.to + '/')) continue
    if (!best || dest.to.length > best.to.length) best = dest
  }
  return best
}
