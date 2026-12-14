import type { Folder } from '$lib/api'

/** Flatten a folder tree into a depth-annotated list for pickers. */
export function flattenFolders(
  list: readonly Folder[],
  depth = 0
): { folder: Folder; depth: number }[] {
  return list.flatMap((f) => [
    { folder: f, depth },
    ...flattenFolders(f.children ?? [], depth + 1),
  ])
}

/** Find a folder by id anywhere in a folder tree. */
export function findFolderById(
  list: readonly Folder[],
  id: string | null | undefined
): Folder | null {
  if (!id) return null
  for (const f of list) {
    if (f.id === id) return f
    const child = findFolderById(f.children ?? [], id)
    if (child) return child
  }
  return null
}
