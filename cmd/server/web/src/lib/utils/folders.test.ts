import type { Folder } from '$lib/api'
import { describe, expect, it } from 'vitest'
import { findFolderById, flattenFolders } from './folders'

function folder(id: string, name: string, children: Folder[] = []): Folder {
  return {
    id,
    name,
    workspace_id: 'ws',
    project_id: 'proj',
    position: 0,
    asset_count: 0,
    created_at: '2026-01-01T00:00:00Z',
    children,
  }
}

describe('flattenFolders', () => {
  it('returns a flat list including nested folders', () => {
    const tree = [
      folder('root', 'Root', [folder('child', 'Child')]),
      folder('other', 'Other'),
    ]
    expect(flattenFolders(tree).map(({ folder: f }) => f.id)).toEqual([
      'root',
      'child',
      'other',
    ])
  })
})

describe('findFolderById', () => {
  it('finds nested folders', () => {
    const tree = [folder('root', 'Root', [folder('child', 'Child')])]
    expect(findFolderById(tree, 'child')?.name).toBe('Child')
  })

  it('returns null when missing', () => {
    expect(findFolderById([folder('root', 'Root')], 'nope')).toBeNull()
  })
})
