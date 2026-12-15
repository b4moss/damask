<script lang="ts">
  // Stub component for the red TDD commit — replaced by the real player next.
  type Props = {
    src: string
    mimeType: string
    thumbUrl?: string
    peaks?: number[] | null
    peaksUrl?: string | null
    filename?: string
  }

  let {
    src,
    mimeType,
    thumbUrl = '',
    peaks = null,
    peaksUrl = null,
    filename = 'audio',
  }: Props = $props()

  void src
  void mimeType
  void thumbUrl
  void peaks
  void peaksUrl
  void filename
</script>

<div data-testid="audio-player" tabindex="-1">
  <p>Audio player stub</p>
</div>
