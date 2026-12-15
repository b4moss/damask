import type { Asset, Folder, Project, User, Workspace } from '$lib/api'
import { assetApi } from '$lib/api'
import { authStore } from '$lib/stores/auth.svelte'
import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const assets: Asset[] = [
  {
    id: 'a1',
    workspace_id: 'ws-1',
    project_id: 'proj-1',
    original_filename: 'one.jpg',
    mime_type: 'image/jpeg',
    size: 10,
    tags: [],
    version_count: 1,
    variant_count: 0,
    variants_rebuilding: false,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  },
  {
    id: 'a2',
    workspace_id: 'ws-1',
    project_id: 'proj-1',
    original_filename: 'two.jpg',
    mime_type: 'image/jpeg',
    size: 10,
    tags: [],
    version_count: 1,
    variant_count: 0,
    variants_rebuilding: false,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  },
]

vi.mock('$app/navigation', () => ({
  goto: vi.fn(),
}))

vi.mock('$lib/stores/assets.svelte', () => ({
  assetsStore: {
    get assets() {
      return assets
    },
    patchAsset: vi.fn(),
    invalidate: vi.fn(),
  },
}))

vi.mock('$lib/stores/folders.svelte', async () => {
  const actual = await vi.importActual<
    typeof import('$lib/stores/folders.svelte')
  >('$lib/stores/folders.svelte')
  return {
    foldersStore: {
      ...actual.foldersStore,
      moveAssets: vi.fn().mockResolvedValue(undefined),
      invalidateForProject: vi.fn(),
      loadForProject: vi.fn().mockResolvedValue(undefined),
    },
  }
})

vi.mock('$lib/stores/projects.svelte', () => ({
  projectsStore: {
    projects: [],
    invalidate: vi.fn(),
  },
}))

vi.mock('$lib/stores/stack.svelte', () => ({
  stackStore: { active: false, fromSelection: vi.fn() },
  assetToStack: vi.fn(),
}))

vi.mock('$lib/stores/toast.svelte', () => ({
  toastStore: { show: vi.fn() },
}))

import { foldersStore } from '$lib/stores/folders.svelte'
import AssetBulkActionBar from './AssetBulkActionBar.svelte'

const user = { id: 'u-1', email: 'editor@example.com', name: 'Editor' } as User

function makeWorkspace(): Workspace {
  return {
    id: 'ws-1',
    name: 'Test workspace',
    version_retention_count: 0,
    event_log_retention_days: 365,
    download_log_retention_days: 30,
    exif_keep: false,
    exif_keep_gps: false,
    locked_taxonomy: false,
    auto_tag_enabled: false,
    auto_tag_mode: 'pending',
    duplicate_detection_mode: 'off',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  }
}

const projects: Project[] = [
  {
    id: 'proj-1',
    workspace_id: 'ws-1',
    name: 'Test Project',
    color: '#abcdef',
    asset_count: 2,
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
  },
]

const folders: Folder[] = [
  {
    id: 'fld-inbox',
    workspace_id: 'ws-1',
    project_id: 'proj-1',
    name: 'Inbox',
    position: 0,
    asset_count: 0,
    created_at: '2026-01-01T00:00:00Z',
    children: [],
  },
]

function renderBar(
  props: Partial<{
    selectedIds: Set<string>
    activeProjectId: string | null
    folders: Folder[]
  }> = {}
) {
  return render(AssetBulkActionBar, {
    selectedIds: new Set(['a1', 'a2']),
    projects,
    folders,
    activeProjectId: 'proj-1',
    ondone: vi.fn(),
    onclear: vi.fn(),
    ...props,
  })
}

describe('AssetBulkActionBar — Folder', () => {
  beforeEach(() => {
    authStore.login(user, makeWorkspace(), 'editor')
    vi.mocked(foldersStore.moveAssets).mockClear()
    vi.spyOn(assetApi, 'bulkFolder').mockResolvedValue(undefined)
  })

  afterEach(() => {
    authStore.logout()
    vi.restoreAllMocks()
  })

  it('shows a Folder button for editors when a project is active', () => {
    renderBar()
    expect(screen.getByRole('button', { name: /folder/i })).toBeEnabled()
  })

  it('disables Folder when no project is active', () => {
    renderBar({ activeProjectId: null })
    expect(screen.getByRole('button', { name: /folder/i })).toBeDisabled()
  })

  it('hides Folder for viewers', () => {
    authStore.login(user, makeWorkspace(), 'viewer')
    renderBar()
    expect(
      screen.queryByRole('button', { name: /folder/i })
    ).not.toBeInTheDocument()
  })

  it('moves selected assets through foldersStore.moveAssets once', async () => {
    renderBar()
    await fireEvent.click(screen.getByRole('button', { name: /folder/i }))
    await fireEvent.click(screen.getByRole('button', { name: /^inbox$/i }))

    await waitFor(() => {
      expect(foldersStore.moveAssets).toHaveBeenCalledTimes(1)
      expect(foldersStore.moveAssets).toHaveBeenCalledWith(
        ['a1', 'a2'],
        'fld-inbox',
        'proj-1'
      )
    })
  })

  it('clears the folder with None', async () => {
    renderBar()
    await fireEvent.click(screen.getByRole('button', { name: /folder/i }))
    await fireEvent.click(screen.getByRole('button', { name: /^none$/i }))

    await waitFor(() => {
      expect(foldersStore.moveAssets).toHaveBeenCalledTimes(1)
      expect(foldersStore.moveAssets).toHaveBeenCalledWith(
        ['a1', 'a2'],
        null,
        'proj-1'
      )
    })
  })
})

describe('AssetBulkActionBar — match-all delete confirmation', () => {
  beforeEach(() => {
    authStore.login(user, makeWorkspace(), 'owner')
    vi.spyOn(assetApi, 'bulkDelete').mockResolvedValue(undefined)
  })

  afterEach(() => {
    authStore.logout()
    vi.restoreAllMocks()
  })

  it('shows the matching count in the delete confirmation dialog', async () => {
    render(AssetBulkActionBar, {
      selectedIds: new Set(['a1', 'a2']),
      projects,
      folders,
      activeProjectId: 'proj-1',
      matchAll: true,
      matchingTotal: 42,
      matchFilter: { q: 'promo' },
      ondone: vi.fn(),
      onclear: vi.fn(),
    })

    await fireEvent.click(screen.getByTitle(/bulk delete/i))

    expect(
      await screen.findByRole('heading', { name: /delete 42 assets/i })
    ).toBeInTheDocument()
    expect(screen.getByText(/cannot be undone/i)).toBeInTheDocument()
    expect(assetApi.bulkDelete).not.toHaveBeenCalled()
  })

  it('requires confirmation before deleting all matching assets', async () => {
    const ondone = vi.fn()
    render(AssetBulkActionBar, {
      selectedIds: new Set(['a1', 'a2']),
      projects,
      folders,
      activeProjectId: 'proj-1',
      matchAll: true,
      matchingTotal: 42,
      matchFilter: { q: 'promo', tags: ['summer'] },
      ondone,
      onclear: vi.fn(),
    })

    await fireEvent.click(screen.getByTitle(/bulk delete/i))
    await fireEvent.click(
      await screen.findByRole('button', { name: /delete permanently/i })
    )

    await waitFor(() => {
      expect(assetApi.bulkDelete).toHaveBeenCalledTimes(1)
      expect(assetApi.bulkDelete).toHaveBeenCalledWith({
        match: { q: 'promo', tags: ['summer'] },
      })
      expect(ondone).toHaveBeenCalled()
    })
  })
})
