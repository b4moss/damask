<script lang="ts">
  import { Pause, Play, Volume2, VolumeX } from '@lucide/svelte'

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

  const SKIP_SECONDS = 5

  let rootEl: HTMLDivElement | undefined = $state()
  let audioEl: HTMLAudioElement | undefined = $state()
  let canvasEl: HTMLCanvasElement | undefined = $state()

  let playing = $state(false)
  let currentTime = $state(0)
  let duration = $state(0)
  let volume = $state(1)
  let muted = $state(false)
  let resolvedPeaks = $state<number[] | null>(null)
  let peaksLoading = $state(false)

  let havePeaks = $derived(!!resolvedPeaks && resolvedPeaks.length > 0)

  $effect(() => {
    const incoming = peaks && peaks.length > 0 ? peaks : null
    if (incoming) {
      resolvedPeaks = incoming
      return
    }

    resolvedPeaks = null
    if (!peaksUrl) return

    const url = peaksUrl
    let cancelled = false
    peaksLoading = true
    fetch(url, { credentials: 'include' })
      .then(async (res) => {
        if (!res.ok) return null
        const body = (await res.json()) as { peaks?: number[] }
        return Array.isArray(body.peaks) ? body.peaks : null
      })
      .then((next) => {
        if (!cancelled) resolvedPeaks = next && next.length > 0 ? next : null
      })
      .catch(() => {
        if (!cancelled) resolvedPeaks = null
      })
      .finally(() => {
        if (!cancelled) peaksLoading = false
      })

    return () => {
      cancelled = true
    }
  })

  $effect(() => {
    // Reset transport state when the source changes.
    void src
    playing = false
    currentTime = 0
    duration = 0
  })

  $effect(() => {
    // Prefer keyboard focus on the player so Space/arrows seek instead of
    // navigating the lightbox asset filmstrip.
    if (!rootEl) return
    queueMicrotask(() => rootEl?.focus({ preventScroll: true }))
  })

  $effect(() => {
    if (!canvasEl || !resolvedPeaks || resolvedPeaks.length === 0) return
    const progress = duration > 0 ? currentTime / duration : 0
    const peaksSnapshot = resolvedPeaks
    const canvas = canvasEl
    // Defer drawing so canvas size writes do not re-enter the effect sync.
    queueMicrotask(() => {
      if (canvasEl === canvas) drawWaveform(canvas, peaksSnapshot, progress)
    })
  })

  function drawWaveform(canvas: HTMLCanvasElement, data: number[], progress: number) {
    const dpr = window.devicePixelRatio || 1
    const cssWidth = canvas.clientWidth || 640
    const cssHeight = canvas.clientHeight || 96
    canvas.width = Math.floor(cssWidth * dpr)
    canvas.height = Math.floor(cssHeight * dpr)
    const ctx = canvas.getContext('2d')
    if (!ctx) return
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
    ctx.clearRect(0, 0, cssWidth, cssHeight)

    const mid = cssHeight / 2
    const barWidth = cssWidth / data.length
    const playedUntil = Math.floor(data.length * Math.min(1, Math.max(0, progress)))

    for (let i = 0; i < data.length; i++) {
      const amp = Math.max(0.02, data[i] ?? 0)
      const h = amp * (cssHeight * 0.9)
      const x = i * barWidth
      ctx.fillStyle = i < playedUntil ? 'rgb(37 99 235)' : 'rgb(148 163 184)'
      ctx.fillRect(x, mid - h / 2, Math.max(1, barWidth * 0.75), h)
    }
  }

  function formatTime(sec: number): string {
    if (!Number.isFinite(sec) || sec < 0) return '0:00'
    const m = Math.floor(sec / 60)
    const s = Math.floor(sec % 60)
    return `${m}:${s.toString().padStart(2, '0')}`
  }

  async function togglePlay() {
    if (!audioEl) return
    if (audioEl.paused) {
      await audioEl.play()
    } else {
      audioEl.pause()
    }
  }

  function seekFromClientX(clientX: number, target: HTMLElement) {
    if (!audioEl || !duration) return
    // Browsers report an empty seekable range until enough of the file is buffered.
    if (audioEl.seekable.length === 0) return
    const rect = target.getBoundingClientRect()
    const ratio = Math.min(1, Math.max(0, (clientX - rect.left) / rect.width))
    audioEl.currentTime = ratio * duration
    currentTime = audioEl.currentTime
  }

  function onWaveformClick(e: MouseEvent) {
    const target = e.currentTarget as HTMLElement
    seekFromClientX(e.clientX, target)
  }

  function skip(delta: number) {
    if (!audioEl) return
    const next = Math.min(duration || audioEl.duration || 0, Math.max(0, audioEl.currentTime + delta))
    audioEl.currentTime = next
    currentTime = next
  }

  function isNativeControlTarget(target: EventTarget | null): boolean {
    if (!(target instanceof HTMLElement)) return false
    if (target.isContentEditable) return true
    const tag = target.tagName
    return tag === 'INPUT' || tag === 'SELECT' || tag === 'TEXTAREA'
  }

  function onKeyDown(e: KeyboardEvent) {
    // Let volume sliders and other inputs keep their native arrow/space behaviour.
    // Still stopPropagation so parent window handlers (share gallery, filmstrip)
    // cannot preventDefault and steal the keys.
    if (isNativeControlTarget(e.target)) {
      if (
        e.key === ' ' ||
        e.code === 'Space' ||
        e.key === 'ArrowLeft' ||
        e.key === 'ArrowRight'
      ) {
        e.stopPropagation()
      }
      return
    }

    if (e.key === ' ' || e.code === 'Space') {
      e.preventDefault()
      e.stopPropagation()
      void togglePlay()
      return
    }
    if (e.key === 'ArrowLeft') {
      e.preventDefault()
      e.stopPropagation()
      skip(-SKIP_SECONDS)
      return
    }
    if (e.key === 'ArrowRight') {
      e.preventDefault()
      e.stopPropagation()
      skip(SKIP_SECONDS)
    }
  }

  function onVolumeInput(e: Event) {
    const value = Number((e.currentTarget as HTMLInputElement).value)
    volume = value
    muted = value === 0
    if (audioEl) {
      audioEl.volume = value
      audioEl.muted = muted
    }
  }

  function toggleMute() {
    muted = !muted
    if (audioEl) audioEl.muted = muted
  }
</script>

<!-- svelte-ignore a11y_no_noninteractive_tabindex -->
<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<div
  class="audio-player flex w-full flex-col gap-3"
  data-testid="audio-player"
  tabindex="0"
  role="group"
  aria-label="Audio player for {filename}"
  bind:this={rootEl}
  onkeydown={onKeyDown}
  onclick={(e) => e.stopPropagation()}
>
  <button
    type="button"
    class="waveform-shell relative w-full overflow-hidden rounded-lg border-0 bg-white p-0 text-left dark:bg-slate-900"
    data-testid={havePeaks ? 'audio-waveform' : 'audio-waveform-fallback'}
    aria-label="Seek in audio waveform"
    onclick={onWaveformClick}
  >
    {#if havePeaks}
      <canvas bind:this={canvasEl} class="pointer-events-none block h-24 w-full"></canvas>
    {:else}
      <!-- Black showwavespic PNG: keep as-is on light backgrounds; invert only in dark mode. -->
      <img
        src={thumbUrl}
        alt=""
        class="asset-splash pointer-events-none h-24 w-full object-cover dark:invert"
        style={`--progress: ${duration ? currentTime / duration : 0}`}
        loading="lazy"
      />
      {#if peaksLoading}
        <div
          class="pointer-events-none absolute inset-0 flex items-center justify-center text-xs text-slate-500 dark:text-slate-400"
        >
          Loading waveform…
        </div>
      {/if}
    {/if}
  </button>

  <!-- Themed surface: lightbox is always dark (bg-black/70) even in light
       theme; share preview can be light. Own background keeps contrast. -->
  <div
    class="flex items-center gap-3 rounded-xl bg-white/95 px-3 py-2 shadow-sm ring-1 ring-black/10 dark:bg-slate-950/90 dark:ring-white/10"
    data-testid="audio-player-controls"
  >
    <button
      type="button"
      class="inline-flex h-9 w-9 items-center justify-center rounded-full bg-slate-900 text-white dark:bg-white dark:text-slate-900"
      aria-label={playing ? 'Pause' : 'Play'}
      onclick={() => void togglePlay()}
    >
      {#if playing}
        <Pause class="h-4 w-4" />
      {:else}
        <Play class="h-4 w-4" />
      {/if}
    </button>

    <div
      class="flex min-w-[5.5rem] items-center gap-1 font-mono text-xs text-slate-800 dark:text-slate-100"
    >
      <span data-testid="audio-current-time">{formatTime(currentTime)}</span>
      <span>/</span>
      <span data-testid="audio-duration">{formatTime(duration)}</span>
    </div>

    <div class="ml-auto flex items-center gap-2">
      <button
        type="button"
        class="inline-flex h-8 w-8 items-center justify-center text-slate-800 dark:text-slate-100"
        aria-label={muted || volume === 0 ? 'Unmute' : 'Mute'}
        onclick={toggleMute}
      >
        {#if muted || volume === 0}
          <VolumeX class="h-4 w-4" />
        {:else}
          <Volume2 class="h-4 w-4" />
        {/if}
      </button>
      <input
        type="range"
        min="0"
        max="1"
        step="0.01"
        value={muted ? 0 : volume}
        aria-label="Volume"
        class="h-1.5 w-24 cursor-pointer accent-blue-600"
        oninput={onVolumeInput}
      />
    </div>
  </div>

  <audio
    class="hidden"
    bind:this={audioEl}
    preload="auto"
    onplay={() => (playing = true)}
    onpause={() => (playing = false)}
    ontimeupdate={() => {
      if (audioEl) currentTime = audioEl.currentTime
    }}
    onloadedmetadata={() => {
      if (audioEl && Number.isFinite(audioEl.duration)) duration = audioEl.duration
    }}
    ondurationchange={() => {
      if (audioEl && Number.isFinite(audioEl.duration)) duration = audioEl.duration
    }}
  >
    <source src={src} type={mimeType} />
  </audio>
</div>

<style>
  .asset-splash {
    mask-image: linear-gradient(
      to right,
      black calc(var(--progress, 0) * 100%),
      rgba(0, 0, 0, 0.3) calc(var(--progress, 0) * 100%)
    );
    mask-mode: alpha;
  }
</style>
