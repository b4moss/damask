import { assetApi } from '$lib/api'
import { m } from '$lib/paraglide/messages'
import { assetsStore } from '$lib/stores/assets.svelte'
import { foldersStore } from '$lib/stores/folders.svelte'
import { projectsStore } from '$lib/stores/projects.svelte'
import type { Command } from './types'

export class MoveAssetToFolder implements Command {
  constructor(
    private assetId: string,
    private beforeFolderId: string | null,
    private beforeFolderName: string | null,
    private afterFolderId: string | null,
    private afterFolderName: string | null,
    private beforeProjectId: string | null = null,
    private afterProjectId: string | null = null
  ) {}

  label() {
    return m.cmd_move_folder({ to: this.afterFolderName ?? '—' })
  }

  async apply() {
    await assetApi.bulkFolder([this.assetId], this.afterFolderId)
    const patch: { folder_id: string | null; project_id?: string | null } = {
      folder_id: this.afterFolderId,
    }
    // Server derives project from the folder when assigning; keep local state in sync.
    if (this.afterFolderId != null && this.afterProjectId != null) {
      patch.project_id = this.afterProjectId
    }
    assetsStore.patchAsset(this.assetId, patch)
    if (this.afterProjectId)
      foldersStore.invalidateForProject(this.afterProjectId)
    if (this.beforeProjectId && this.beforeProjectId !== this.afterProjectId) {
      foldersStore.invalidateForProject(this.beforeProjectId)
    }
    if (this.afterFolderId != null) projectsStore.invalidate()
  }

  async revert() {
    await assetApi.bulkFolder([this.assetId], this.beforeFolderId)
    assetsStore.patchAsset(this.assetId, {
      folder_id: this.beforeFolderId,
      project_id: this.beforeProjectId,
    })
    if (this.afterProjectId)
      foldersStore.invalidateForProject(this.afterProjectId)
    if (this.beforeProjectId)
      foldersStore.invalidateForProject(this.beforeProjectId)
    projectsStore.invalidate()
  }

  rollback() {
    assetsStore.patchAsset(this.assetId, {
      folder_id: this.beforeFolderId,
      project_id: this.beforeProjectId,
    })
  }
}
