import { beforeEach, describe, expect, it, vi } from 'vitest'

vi.mock('$lib/api', () => ({
  assetApi: {
    bulkFolder: vi.fn(),
    updateFolder: vi.fn(),
  },
  folderApi: {
    list: vi.fn().mockResolvedValue([]),
  },
}))

import { assetApi, folderApi } from '$lib/api'
import { foldersStore } from './folders.svelte'

const mockBulkFolder = vi.mocked(assetApi.bulkFolder)
const mockUpdateFolder = vi.mocked(assetApi.updateFolder)
const mockList = vi.mocked(folderApi.list)

describe('foldersStore.moveAssets', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockBulkFolder.mockResolvedValue(undefined)
    mockList.mockResolvedValue([])
  })

  it('calls bulkFolder once with all asset ids', async () => {
    await foldersStore.moveAssets(['a1', 'a2', 'a3'], 'fld_1', 'proj_1')

    expect(mockBulkFolder).toHaveBeenCalledTimes(1)
    expect(mockBulkFolder).toHaveBeenCalledWith(['a1', 'a2', 'a3'], 'fld_1')
    expect(mockUpdateFolder).not.toHaveBeenCalled()
    expect(mockList).toHaveBeenCalledWith('proj_1')
  })

  it('passes null folder_id to clear the assignment', async () => {
    await foldersStore.moveAssets(['a1'], null, 'proj_1')

    expect(mockBulkFolder).toHaveBeenCalledTimes(1)
    expect(mockBulkFolder).toHaveBeenCalledWith(['a1'], null)
  })
})
