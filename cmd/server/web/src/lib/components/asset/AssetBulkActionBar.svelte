<script lang="ts">
  import {
    assetApi,
    type AssetMatchFilter,
    type Folder,
    type Project,
  } from '$lib/api'
  import { goto } from '$app/navigation'
  import { undoStore } from '$lib/stores/undo.svelte'
  import { BulkTagAsset } from '$lib/commands/BulkTagAsset'
  import { BulkAssignAssetToProject } from '$lib/commands/BulkAssignAssetToProject'
  import { BulkAssignAssetToFolder } from '$lib/commands/BulkAssignAssetToFolder'
  import {
    Folder as FolderIcon,
    Layers,
    Settings2,
    SquareArrowRightExit,
    Tag,
    Workflow,
  } from '@lucide/svelte'
  import Button from '$lib/components/ui/Button.svelte'
  import { authStore } from '$lib/stores/auth.svelte'
  import ButtonDelete from '$lib/components/ui/ButtonDelete.svelte'
  import ConfirmModal from '$lib/components/ui/ConfirmModal.svelte'
  import BulkMetadataModal from '$lib/components/BulkMetadataModal.svelte'
  import ApplyWorkflowModal from '$lib/components/workflows/ApplyWorkflowModal.svelte'
  import { m } from '$lib/paraglide/messages'
  import { stackStore, assetToStack } from '$lib/stores/stack.svelte'
  import { assetsStore } from '$lib/stores/assets.svelte'
  import { toastStore } from '$lib/stores/toast.svelte'
  import { findFolderById, flattenFolders } from '$lib/utils/folders'
  import { foldersStore } from '$lib/stores/folders.svelte'
  import { tagApi } from '$lib/api'
  import { tagsManagementStore } from '$lib/stores/tagsManagement.svelte'
  import { projectsStore } from '$lib/stores/projects.svelte'

  interface Props {
    selectedIds: Set<string>
    projects: Project[]
    folders: Folder[]
    activeProjectId: string | null
    matchAll?: boolean
    matchingTotal?: number | null
    matchFilter?: AssetMatchFilter | null
    ondone: () => void
    onclear: () => void
  }

  let {
    selectedIds,
    projects,
    folders,
    activeProjectId,
    matchAll = false,
    matchingTotal = null,
    matchFilter = null,
    ondone,
    onclear,
  }: Props = $props()

  const selectedCount = $derived(
    matchAll && matchingTotal != null ? matchingTotal : selectedIds.size
  )

  const bulkTarget = $derived(
    matchAll && matchFilter ? { match: matchFilter } : [...selectedIds]
  )

  async function promoteToStack() {
    if (matchAll && matchFilter) {
      busy = true
      try {
        const loaded: Array<
          Awaited<ReturnType<typeof assetApi.list>>['assets'][number]
        > = []
        let cursor: string | undefined
        for (;;) {
          const page = await assetApi.list({
            cursor,
            q: matchFilter.q,
            tags: matchFilter.tags,
            project_id: matchFilter.project_id,
            folder_id: matchFilter.folder_id,
            collection_id: matchFilter.collection_id,
            similar_to: matchFilter.similar_to,
            fieldFilters: matchFilter.fields?.map((f) => ({
              key: f.key,
              op: f.op as
                | 'eq'
                | 'lt'
                | 'lte'
                | 'gt'
                | 'gte'
                | 'contains'
                | 'starts_with',
              value: f.value,
            })),
            limit: 100,
          })
          loaded.push(...page.assets)
          if (!page.next_cursor) break
          cursor = page.next_cursor
        }
        const stackAssets = loaded.map((a) =>
          assetToStack(a, assetApi.thumbUrl(a.id))
        )
        stackStore.fromSelection(stackAssets)
        onclear()
      } finally {
        busy = false
      }
      return
    }

    const resolved = [...selectedIds].map((id) =>
      assetsStore.assets.find((a) => a.id === id)
    )
    const missing = resolved.filter((a) => a == null).length
    if (missing > 0)
      console.warn(
        `promoteToStack: ${missing} selected asset(s) not in loaded list — skipped`
      )
    const stackAssets = resolved
      .filter((a) => a != null)
      .map((a) => assetToStack(a, assetApi.thumbUrl(a.id)))
    stackStore.fromSelection(stackAssets)
    onclear()
  }

  let tagInput = $state('')
  let busy = $state(false)
  let activePanel = $state<'tags' | 'projects' | 'folders' | null>(null)
  let showDeleteConfirm = $state(false)
  let showBulkMetadata = $state(false)
  let showApplyWorkflow = $state(false)

  const flatFolders = $derived(flattenFolders(folders))
  const canAssignFolder = $derived(
    authStore.role !== 'viewer' && !!activeProjectId
  )

  async function bulkTag() {
    const name = tagInput.trim().toLowerCase()
    if (!name || selectedCount === 0) return
    busy = true
    try {
      if (matchAll && matchFilter) {
        await tagApi.bulkTag({ match: matchFilter }, name)
        tagsManagementStore.invalidate()
        assetsStore.invalidate()
      } else {
        await undoStore.execute(new BulkTagAsset([...selectedIds], name))
      }
      tagInput = ''
      ondone()
    } finally {
      activePanel = null
      busy = false
    }
  }

  async function bulkProject(projectId: string | null) {
    if (selectedCount === 0) return
    busy = true
    try {
      if (matchAll && matchFilter) {
        await assetApi.bulkProject({ match: matchFilter }, projectId)
        assetsStore.invalidate()
        projectsStore.invalidate()
      } else {
        const ids = [...selectedIds]
        const beforeProjectIds = new Map(
          ids.map((id) => [
            id,
            assetsStore.assets.find((a) => a.id === id)?.project_id ?? null,
          ])
        )
        const afterProject = projects.find((p) => p.id === projectId) ?? null
        await undoStore.execute(
          new BulkAssignAssetToProject(
            ids,
            beforeProjectIds,
            projectId ?? '',
            afterProject?.name ?? null
          )
        )
      }
      ondone()
    } finally {
      activePanel = null
      busy = false
    }
  }

  async function bulkFolder(folderId: string | null) {
    if (selectedCount === 0 || !activeProjectId) return
    busy = true
    try {
      if (matchAll && matchFilter) {
        await foldersStore.moveAssets(
          { match: matchFilter },
          folderId,
          activeProjectId
        )
        assetsStore.invalidate()
        projectsStore.invalidate()
      } else {
        const assets = [...selectedIds]
          .map((id) => assetsStore.assets.find((a) => a.id === id))
          .filter((a): a is NonNullable<typeof a> => a != null)
        if (assets.length === 0) return
        const afterFolder = findFolderById(folders, folderId)
        await undoStore.execute(
          new BulkAssignAssetToFolder(
            assets,
            folderId,
            afterFolder?.name ?? null,
            activeProjectId
          )
        )
      }
      ondone()
    } finally {
      activePanel = null
      busy = false
    }
  }

  const selectedAssetNames = $derived(
    matchAll
      ? []
      : [...selectedIds].map(
          (id) =>
            assetsStore.assets.find((a) => a.id === id)?.original_filename ?? id
        )
  )

  async function bulkDelete() {
    if (selectedCount === 0) return
    showDeleteConfirm = true
  }

  async function confirmBulkDelete() {
    busy = true
    try {
      await assetApi.bulkDelete(bulkTarget)
      ondone()
    } finally {
      busy = false
    }
  }

  function handleWorkflowsApplied(
    results: Array<{
      workflowId: string
      workflowName: string
      runIds: string[]
    }>
  ) {
    for (const { workflowName, runIds } of results) {
      toastStore.show(
        m.workflows_library_run_started({
          name: workflowName,
          count: runIds.length,
        }),
        'success',
        {
          label: m.workflows_library_view_runs(),
          onClick: () => void goto(`/library/settings/workflows/runs`),
        }
      )
    }
  }
</script>

{#if selectedIds.size > 0 || matchAll}
  <div class="fixed bottom-10 left-1/2 z-30 -translate-x-1/2">
    <div
      class="flex items-center gap-3 rounded-xl border border-gray-200 bg-white px-4 py-2.5 shadow-xl dark:border-gray-700 dark:bg-gray-900"
    >
      <span class="text-md font-medium text-gray-700 dark:text-gray-300"
        >{selectedCount} selected</span
      >
      <div class="h-5 w-px bg-gray-200 dark:bg-gray-700"></div>

      <!-- Tag -->
      <div class="relative">
        <Button
          variant="ghost"
          size="sm"
          disabled={busy}
          onclick={() => {
            activePanel = activePanel === 'tags' ? null : 'tags'
          }}
        >
          {#snippet icon()}<Tag class="h-4 w-4" />{/snippet}
          {m.tag()}
        </Button>
        {#if activePanel === 'tags'}
          <form
            class="absolute bottom-full mb-2 flex gap-1"
            onsubmit={(e) => {
              e.preventDefault()
              bulkTag()
            }}
          >
            <input
              bind:value={tagInput}
              placeholder={m.tag_name()}
              class="text-md rounded-lg border border-gray-300 bg-white px-2.5 py-1.5 shadow-lg focus:border-blue-500 focus:outline-none dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100"
            />
            <Button type="submit" variant="primary" size="sm" disabled={busy}
              >{m.add()}</Button
            >
          </form>
        {/if}
      </div>

      <!-- Edit fields (editor+) -->
      {#if authStore.role !== 'viewer'}
        <Button
          variant="ghost"
          size="sm"
          disabled={busy}
          onclick={() => {
            activePanel = null
            showBulkMetadata = true
          }}
        >
          {#snippet icon()}<Settings2 class="h-4 w-4" />{/snippet}
          {m.bulk_action_edit_fields()}
        </Button>

        <Button
          variant="ghost"
          size="sm"
          disabled={busy}
          onclick={() => {
            activePanel = null
            showApplyWorkflow = true
          }}
        >
          {#snippet icon()}<Workflow class="h-4 w-4" />{/snippet}
          {m.workflows_library_apply_workflow()}
        </Button>
      {/if}

      <!-- Assign project -->
      <div class="relative">
        <Button
          variant="ghost"
          size="sm"
          disabled={busy}
          onclick={() => {
            activePanel = activePanel === 'projects' ? null : 'projects'
          }}
        >
          {#snippet icon()}<SquareArrowRightExit class="h-4 w-4" />{/snippet}
          {m.project()}
        </Button>
        {#if activePanel === 'projects'}
          <div
            class="absolute bottom-full mb-2 min-w-[160px] rounded-xl border border-gray-200 bg-white py-1 shadow-lg dark:border-gray-700 dark:bg-gray-900"
          >
            <button
              class="text-md flex w-full items-center gap-2 px-3 py-1.5 text-gray-500 hover:bg-gray-50 dark:text-gray-400 dark:hover:bg-gray-800"
              onclick={() => bulkProject(null)}
            >
              <span class="h-2.5 w-2.5 rounded-full border border-gray-300"
              ></span>
              {m.none()}
            </button>
            {#each projects as p}
              <button
                class="text-md flex w-full items-center gap-2 px-3 py-1.5 text-gray-700 hover:bg-gray-50 dark:text-gray-300 dark:hover:bg-gray-800"
                onclick={() => bulkProject(p.id)}
              >
                <span
                  class="h-2.5 w-2.5 shrink-0 rounded-full"
                  style="background-color: {p.color ?? '#9ca3af'}"
                ></span>
                <span class="truncate">{p.name}</span>
              </button>
            {/each}
          </div>
        {/if}
      </div>

      <!-- Assign folder (editor+, requires active project) -->
      {#if authStore.role !== 'viewer'}
        <div class="relative">
          <Button
            variant="ghost"
            size="sm"
            disabled={busy || !canAssignFolder}
            title={!activeProjectId ? m.select_a_project() : undefined}
            onclick={() => {
              if (!canAssignFolder) return
              activePanel = activePanel === 'folders' ? null : 'folders'
            }}
          >
            {#snippet icon()}<FolderIcon class="h-4 w-4" />{/snippet}
            {m.folder()}
          </Button>
          {#if activePanel === 'folders'}
            <div
              class="absolute bottom-full mb-2 max-h-60 min-w-[160px] overflow-y-auto rounded-xl border border-gray-200 bg-white py-1 shadow-lg dark:border-gray-700 dark:bg-gray-900"
            >
              <button
                class="text-md flex w-full items-center gap-2 px-3 py-1.5 text-gray-500 hover:bg-gray-50 dark:text-gray-400 dark:hover:bg-gray-800"
                onclick={() => bulkFolder(null)}
              >
                <span class="h-2.5 w-2.5 rounded-full border border-gray-300"
                ></span>
                {m.none()}
              </button>
              {#each flatFolders as { folder }}
                <button
                  class="text-md flex w-full items-center gap-2 px-3 py-1.5 text-gray-700 hover:bg-gray-50 dark:text-gray-300 dark:hover:bg-gray-800"
                  onclick={() => bulkFolder(folder.id)}
                >
                  <FolderIcon class="h-3.5 w-3.5 shrink-0 text-gray-400" />
                  <span class="truncate">{folder.name}</span>
                </button>
              {/each}
            </div>
          {/if}
        </div>
      {/if}

      <div class="h-5 w-px bg-gray-200 dark:bg-gray-700"></div>

      <!-- Delete (owner only) -->
      {#if authStore.role === 'owner'}
        <ButtonDelete title={m.bulk_delete_variants()} onclick={bulkDelete} />
      {/if}

      <div class="h-5 w-px bg-gray-200 dark:bg-gray-700"></div>

      <Button
        variant="ghost"
        size="sm"
        disabled={busy || stackStore.active}
        onclick={promoteToStack}
      >
        {#snippet icon()}<Layers class="h-4 w-4" />{/snippet}
        {m.stack_create()} ({selectedCount}) →
      </Button>

      <div class="h-5 w-px bg-gray-200 dark:bg-gray-700"></div>

      <Button variant="ghost" size="sm" onclick={onclear}>{m.cancel()}</Button>
    </div>
  </div>
{/if}

{#if showBulkMetadata}
  <BulkMetadataModal
    assetIds={matchAll ? [] : [...selectedIds]}
    matchFilter={matchAll ? matchFilter : null}
    onClose={() => (showBulkMetadata = false)}
    onCommit={() => {
      showBulkMetadata = false
      ondone()
    }}
  />
{/if}

{#if showApplyWorkflow}
  <ApplyWorkflowModal
    assetIds={matchAll ? [] : [...selectedIds]}
    matchFilter={matchAll ? matchFilter : null}
    onClose={() => (showApplyWorkflow = false)}
    onApplied={handleWorkflowsApplied}
  />
{/if}

<ConfirmModal
  bind:open={showDeleteConfirm}
  title={m.delete_n_assets({ count: selectedCount })}
  items={selectedAssetNames}
  message={matchAll
    ? m.bulk_match_all_delete_message({ count: selectedCount })
    : undefined}
  onConfirm={confirmBulkDelete}
  onCancel={() => {
    showDeleteConfirm = false
  }}
/>
