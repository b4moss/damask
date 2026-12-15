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
    expect(screen.queryByTestId('audio-waveform-fallback')).not.toBeInTheDocument()
  })

  it('falls back to the waveform PNG when peaks are missing', () => {
    renderPlayer({ peaks: null })
    expect(screen.getByTestId('audio-waveform-fallback')).toBeInTheDocument()
  })

  it('toggles playback on Space when focused', async () => {
    const { container } = renderPlayer()
    const root = container.querySelector('[data-testid="audio-player"]') as HTMLElement
    root.focus()
    const audio = container.querySelector('audio') as HTMLAudioElement

    await fireEvent.keyDown(root, { key: ' ' })
    expect(audio.play).toHaveBeenCalled()
  })

  it('seeks backward and forward with arrow keys', async () => {
    const { container } = renderPlayer()
    const root = container.querySelector('[data-testid="audio-player"]') as HTMLElement
    root.focus()
    const audio = container.querySelector('audio') as HTMLAudioElement
    Object.defineProperty(audio, 'duration', { configurable: true, value: 100 })
    audio.currentTime = 40

    await fireEvent.keyDown(root, { key: 'ArrowLeft' })
    expect(audio.currentTime).toBeLessThan(40)

    audio.currentTime = 40
    await fireEvent.keyDown(root, { key: 'ArrowRight' })
    expect(audio.currentTime).toBeGreaterThan(40)
  })
})
