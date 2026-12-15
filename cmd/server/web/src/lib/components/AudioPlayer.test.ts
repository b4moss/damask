import { fireEvent, render, screen } from '@testing-library/svelte'
import { describe, expect, it, vi, beforeEach } from 'vitest'
import AudioPlayer from './AudioPlayer.svelte'

function renderPlayer(
  props: Partial<{
    src: string
    mimeType: string
    thumbUrl: string
    peaks: number[] | null
    peaksUrl: string | null
  }> = {}
) {
  return render(AudioPlayer, {
    src: '/api/v1/assets/a1/file',
    mimeType: 'audio/mpeg',
    thumbUrl: '/api/v1/assets/a1/thumb',
    peaks: [0.2, 0.8, 0.4, 0.9, 0.1],
    peaksUrl: null,
    filename: 'sample.mp3',
    ...props,
  })
}

beforeEach(() => {
  // jsdom's HTMLMediaElement stubs lack play/pause; provide minimal ones.
  Object.defineProperty(HTMLMediaElement.prototype, 'play', {
    configurable: true,
    writable: true,
    value: vi.fn().mockResolvedValue(undefined),
  })
  Object.defineProperty(HTMLMediaElement.prototype, 'pause', {
    configurable: true,
    writable: true,
    value: vi.fn(),
  })
})

describe('AudioPlayer', () => {
  it('renders play/pause control, time display, and volume control', () => {
    renderPlayer()
    expect(screen.getByRole('button', { name: /play/i })).toBeInTheDocument()
    expect(screen.getByTestId('audio-current-time')).toBeInTheDocument()
    expect(screen.getByTestId('audio-duration')).toBeInTheDocument()
    expect(screen.getByLabelText(/volume/i)).toBeInTheDocument()
  })

  it('renders a waveform canvas when peaks are provided', () => {
    renderPlayer()
    expect(screen.getByTestId('audio-waveform')).toBeInTheDocument()
    expect(
      screen.queryByTestId('audio-waveform-fallback')
    ).not.toBeInTheDocument()
  })

  it('falls back to the waveform PNG when peaks are missing', () => {
    renderPlayer({ peaks: null })
    expect(screen.getByTestId('audio-waveform-fallback')).toBeInTheDocument()
  })

  it('makes the fallback PNG theme-visible (no blanket invert)', () => {
    renderPlayer({ peaks: null })
    const img = screen
      .getByTestId('audio-waveform-fallback')
      .querySelector('img') as HTMLImageElement
    expect(img.className.split(/\s+/)).not.toContain('invert')
    expect(img.className).toMatch(/dark:invert/)
  })

  it('shows the full amplitude of the fallback PNG (not cropped by object-cover)', () => {
    renderPlayer({ peaks: null })
    const img = screen
      .getByTestId('audio-waveform-fallback')
      .querySelector('img') as HTMLImageElement
    // 640x480 showwavespic cropped with object-cover in an h-24 strip hides
    // loud/quiet dynamics; object-fill maps the full envelope into the strip.
    expect(img.className.split(/\s+/)).not.toContain('object-cover')
    expect(img.className.split(/\s+/)).toContain('object-fill')
  })

  it('keeps time and mute readable on light pages and dark overlays', () => {
    renderPlayer()
    // Own themed surface so dark text stays readable on the lightbox's
    // always-dark backdrop, and light text stays readable in dark theme.
    const controls = screen.getByTestId('audio-player-controls')
    expect(controls.className).toMatch(/bg-white/)
    expect(controls.className).toMatch(/dark:bg-/)
    const timeRow = screen.getByTestId('audio-current-time').parentElement
    expect(timeRow?.className).toMatch(/text-slate-(700|800)/)
    expect(timeRow?.className).toMatch(/dark:text-slate-(100|200)/)
    const mute = screen.getByRole('button', { name: /mute/i })
    expect(mute.className).toMatch(/text-slate-(700|800)/)
    expect(mute.className).toMatch(/dark:text-slate-(100|200)/)
  })

  it('toggles playback on Space when focused', async () => {
    const { container } = renderPlayer()
    const root = container.querySelector(
      '[data-testid="audio-player"]'
    ) as HTMLElement
    root.focus()
    const audio = container.querySelector('audio') as HTMLAudioElement

    await fireEvent.keyDown(root, { key: ' ' })
    expect(audio.play).toHaveBeenCalled()
  })

  it('seeks backward and forward with arrow keys', async () => {
    const { container } = renderPlayer()
    const root = container.querySelector(
      '[data-testid="audio-player"]'
    ) as HTMLElement
    root.focus()
    const audio = container.querySelector('audio') as HTMLAudioElement
    Object.defineProperty(audio, 'duration', { configurable: true, value: 100 })
    Object.defineProperty(audio, 'seekable', {
      configurable: true,
      value: { length: 1, start: () => 0, end: () => 100 },
    })
    audio.currentTime = 40

    await fireEvent.keyDown(root, { key: 'ArrowLeft' })
    expect(audio.currentTime).toBeLessThan(40)

    audio.currentTime = 40
    await fireEvent.keyDown(root, { key: 'ArrowRight' })
    expect(audio.currentTime).toBeGreaterThan(40)
  })

  it('does not seek with arrows when the volume slider is focused', async () => {
    const { container } = renderPlayer()
    const audio = container.querySelector('audio') as HTMLAudioElement
    Object.defineProperty(audio, 'duration', { configurable: true, value: 100 })
    Object.defineProperty(audio, 'seekable', {
      configurable: true,
      value: { length: 1, start: () => 0, end: () => 100 },
    })
    audio.currentTime = 40

    const volume = screen.getByLabelText(/volume/i) as HTMLInputElement
    volume.focus()
    // Bubble a keydown from the slider (as the browser does) without using
    // fireEvent's range-input value setter path.
    const event = new KeyboardEvent('keydown', {
      key: 'ArrowLeft',
      bubbles: true,
      cancelable: true,
    })
    const stopPropagation = vi.spyOn(event, 'stopPropagation')
    volume.dispatchEvent(event)
    expect(audio.currentTime).toBe(40)
    // Parent pages (share gallery) listen on window and must not see these keys.
    expect(stopPropagation).toHaveBeenCalled()
  })
})
