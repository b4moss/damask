<script lang="ts">
  import { type Asset, type Folder } from '$lib/api'
  import { authStore } from '$lib/stores/auth.svelte'
  import { foldersStore } from '$lib/stores/folders.svelte'
  import { m } from '$lib/paraglide/messages'
  import { undoStore } from '$lib/stores/undo.svelte'
  import { MoveAssetToFolder } from '$lib/commands/MoveAssetToFolder'
  import { findFolderById, flattenFolders } from '$lib/utils/folders'
  import { Folder as FolderIcon } from '@lucide/svelte'

  interface Props {
    asset: Asset
    projectFolders: Folder[]
    onUpdated?: (patch: { folder_id?: string; project_id?: string }) => void
  }

  let { asset, projectFolders, onUpdated }: Props = $props()

  let showFolderPicker = $state(false)

  const flatFolders = $derived(flattenFolders(projectFolders))
  const activeFolder = $derived(findFolderById(projectFolders, asset.folder_id))
  const canEdit = $derived(authStore.role !== 'viewer' && !!asset.project_id)

  async function assignFolder(folderId: string | null) {
    if (!asset) return
    if (folderId === (asset.folder_id ?? null)) {
      showFolderPicker = false
      return
    }
    const afterFolder = findFolderById(projectFolders, folderId)
    const afterProjectId = afterFolder?.project_id ?? asset.project_id ?? null
    try {
      await undoStore.execute(
        new MoveAssetToFolder(
          asset.id,
          asset.folder_id ?? null,
          activeFolder?.name ?? null,
          folderId,
          afterFolder?.name ?? null,
          asset.project_id ?? null,
          afterProjectId
        )
      )
      const patch: { folder_id?: string; project_id?: string } = {
        folder_id: folderId ?? undefined,
      }
      if (folderId != null && afterProjectId != null) {
        patch.project_id = afterProjectId
      }
      onUpdated?.(patch)
      showFolderPicker = false
    } catch {
      /* silently ignore */
    }
  }
</script>

<div>
  <div class="mb-3 flex items-center justify-between">
    <p
      class="text-xs font-semibold tracking-widest text-gray-400 uppercase dark:text-gray-500"
    >
      {m.folder()}
    </p>
    {#if canEdit}
      <button
        class="text-sm text-indigo-600 hover:underline dark:text-indigo-400"
        onclick={() => {
          showFolderPicker = !showFolderPicker
        }}
      >
        {activeFolder ? m.change() : m.assign()}
      </button>
    {/if}
  </div>
  <div class="relative">
    {#if activeFolder}
      <span
        class="inline-flex items-center gap-1.5 rounded-full bg-gray-100 px-2.5 py-1 text-sm font-medium text-gray-700 dark:bg-gray-800 dark:text-gray-300"
      >
        <FolderIcon class="h-3.5 w-3.5" />
        {activeFolder.name}
      </span>
    {:else}
      <span class="text-sm text-gray-400 dark:text-gray-500"
        >{m.not_assigned()}</span
      >
    {/if}

    {#if showFolderPicker}
      <div
        class="absolute top-full left-0 z-20 mt-1 max-h-60 min-w-[180px] overflow-y-auto rounded-xl border border-gray-200 bg-white py-1 shadow-lg dark:border-gray-700 dark:bg-gray-900"
      >
        <button
          class="text-md flex w-full items-center gap-2 px-3 py-1.5 text-gray-500 hover:bg-gray-50 dark:text-gray-400 dark:hover:bg-gray-800"
          onclick={() => assignFolder(null)}
        >
          <span class="h-2.5 w-2.5 rounded-full border border-gray-300"></span>
          {m.none()}
        </button>
        {#each flatFolders as { folder }}
          <button
            class="text-md flex w-full items-center gap-2 px-3 py-1.5 text-gray-700 hover:bg-gray-50 dark:text-gray-300 dark:hover:bg-gray-800"
            onclick={() => assignFolder(folder.id)}
          >
            <FolderIcon class="h-3.5 w-3.5 shrink-0 text-gray-400" />
            <span class="truncate">{folder.name}</span>
          </button>
        {/each}
      </div>
    {/if}
  </div>
</div>
