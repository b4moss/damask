<script lang="ts">
  import type { Asset } from '$lib/api'

  type Props = {
    asset: Asset
    zoom?: number
    gridMode?: string
    draggedIds?: string[]
    requiresFields?: boolean
    isSelected?: boolean
    onclick?: (e: MouseEvent) => void
    onLongPress?: () => void
  }

  let { asset, onclick }: Props = $props()
</script>

<button type="button" data-testid="asset-card" onclick={onclick}>
  {asset.original_filename}
</button>
