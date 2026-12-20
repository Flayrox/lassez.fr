<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

export type MascotMode = 'idle' | 'walk' | 'sprint' | 'alert'

const props = withDefaults(
  defineProps<{
    size?: number
    mode?: MascotMode
    onDark?: boolean
  }>(),
  {
    size: 36,
    mode: 'walk',
    onDark: true,
  }
)

let nextUid = 0
const eyeClipId = `lassez-mascot-eye-${++nextUid}`

const bodyGroupRef = ref<SVGGElement | null>(null)
const backThighRef = ref<SVGGElement | null>(null)
const backShinRef = ref<SVGGElement | null>(null)
const frontThighRef = ref<SVGGElement | null>(null)
const frontShinRef = ref<SVGGElement | null>(null)
const eyeScaleRef = ref<SVGGElement | null>(null)
const pupilRef = ref<SVGGElement | null>(null)
const shadowRef = ref<SVGEllipseElement | null>(null)
const alertMarkRef = ref<SVGGElement | null>(null)
const speedLinesRef = ref<SVGGElement | null>(null)

const legInk = computed(() => (props.onDark ? '#FAF9F6' : '#0B0B0D'))
const shadowFill = computed(() =>
  props.onDark ? 'rgba(250, 249, 246, 0.16)' : 'rgba(11, 11, 13, 0.14)'
)
const viewBox = computed(() => {
  if (props.mode === 'sprint' || props.mode === 'alert') return '0 0 144 132'
  return '0 0 132 132'
})

interface Pose {
  bx: number
  by: number
  br: number
  sx: number
  sy: number
  bt: number
  bs: number
  ft: number
  fs: number
  px: number
  py: number
  sh: number
  ay: number
  ar: number
  sl: number
}

const STATIC_POSES: Record<MascotMode, Pose> = {
  idle: {
    bx: 1, by: 0, br: 2, sx: 1, sy: 1,
    bt: 11, bs: -8, ft: -9, fs: 7,
    px: 0.8, py: 0, sh: 1, ay: 0, ar: 0, sl: 0,
  },
  walk: {
    bx: 3, by: -1, br: 5, sx: 1, sy: 1,
    bt: 21, bs: 14, ft: -32, fs: 6,
    px: 1.5, py: -0.2, sh: 1.02, ay: 0, ar: 0, sl: 0,
  },
  sprint: {
    bx: 18, by: -3, br: 18, sx: 1.02, sy: 0.98,
    bt: 32, bs: 42, ft: -52, fs: 46,
    px: 2.6, py: -0.4, sh: 0.78, ay: 0, ar: 0, sl: 0,
  },
  alert: {
    bx: 26, by: -5, br: -3, sx: 0.98, sy: 1.03,
    bt: 17, bs: 14, ft: -18, fs: 12,
    px: -3.8, py: -0.2, sh: 0.82, ay: 0, ar: -7, sl: 0,
  },
}

const current: Pose = { ...STATIC_POSES[props.mode] }
let phase = 0
let lastTs = 0
let rafId = 0
let blinkStage = 0 // 0=idle, 1=first blink, 2=gap, 3=second blink
let blinkTimer = 0
let nextBlinkAt = 2400
let eyeOpen = 1
let prefersReduced = false
let mediaQuery: MediaQueryList | null = null

function damp(curr: number, target: number, lambda: number, dt: number): number {
  return curr + (target - curr) * (1 - Math.exp(-lambda * dt))
}

function applyPose(p: Pose, open: number) {
  bodyGroupRef.value?.setAttribute(
    'transform',
    `translate(${p.bx.toFixed(2)} ${p.by.toFixed(2)}) rotate(${p.br.toFixed(2)} 60 70) translate(60 70) scale(${p.sx.toFixed(3)} ${p.sy.toFixed(3)}) translate(-60 -70)`
  )
  backThighRef.value?.setAttribute(
    'transform',
    `translate(51 80) rotate(${p.bt.toFixed(2)})`
  )
  backShinRef.value?.setAttribute(
    'transform',
    `translate(0 18) rotate(${p.bs.toFixed(2)})`
  )
  frontThighRef.value?.setAttribute(
    'transform',
    `translate(67 71) rotate(${p.ft.toFixed(2)})`
  )
  frontShinRef.value?.setAttribute(
    'transform',
    `translate(0 22) rotate(${p.fs.toFixed(2)})`
  )
  eyeScaleRef.value?.setAttribute(
    'transform',
    `translate(64 38) scale(1 ${open.toFixed(3)}) translate(-64 -38)`
  )
  pupilRef.value?.setAttribute(
    'transform',
    `translate(${p.px.toFixed(2)} ${p.py.toFixed(2)})`
  )
  if (shadowRef.value) {
    const cx = props.mode === 'alert' ? 86 : props.mode === 'sprint' ? 77 : 64
    const rx = (props.mode === 'sprint' ? 23 : 28) * p.sh
    shadowRef.value.setAttribute('cx', cx.toFixed(1))
    shadowRef.value.setAttribute('rx', rx.toFixed(2))
    shadowRef.value.setAttribute('opacity', (0.55 + p.sh * 0.45).toFixed(2))
  }
  alertMarkRef.value?.setAttribute(
    'transform',
    `translate(27 ${(52 + p.ay).toFixed(2)}) rotate(${p.ar.toFixed(2)})`
  )
  speedLinesRef.value?.setAttribute(
    'transform',
    `translate(${p.sl.toFixed(2)} 0)`
  )
}

function sampleTarget(mode: MascotMode, ph: number): Pose {
  const s = Math.sin(ph)
  const c = Math.cos(ph)

  if (mode === 'walk') {
    const lift = Math.abs(s)
    const backKnee = Math.max(4, 18 + Math.sin(ph - 0.9) * 20)
    const frontKnee = Math.max(4, 18 + Math.sin(ph + Math.PI - 0.9) * 20)
    return {
      bx: 2.2 + Math.abs(c) * 0.8,
      by: 0.8 - lift * 4.6,
      br: 4.5 + c * 2.1,
      sx: 1 + (1 - lift) * 0.025 - lift * 0.015,
      sy: 1 - (1 - lift) * 0.025 + lift * 0.022,
      bt: s * 24,
      bs: backKnee,
      ft: -s * 24,
      fs: frontKnee,
      px: 1.4 + lift * 0.8,
      py: -lift * 0.35,
      sh: 1.06 - lift * 0.26,
      ay: 0,
      ar: 0,
      sl: 0,
    }
  }

  if (mode === 'sprint') {
    const hover = Math.abs(c)
    const backKnee = 26 + Math.max(0, Math.sin(ph - 0.5)) * 28
    const frontKnee = 26 + Math.max(0, Math.sin(ph + Math.PI - 0.5)) * 28
    return {
      bx: 17 + s * 2.0,
      by: -1.5 - hover * 5.2,
      br: 16.5 + s * 2.8,
      sx: 1.03 - hover * 0.03,
      sy: 0.97 + hover * 0.04,
      bt: s * 38,
      bs: backKnee,
      ft: -s * 38 - 10,
      fs: frontKnee,
      px: 2.6 + hover * 0.5,
      py: -0.4,
      sh: 0.9 - hover * 0.28,
      ay: 0,
      ar: 0,
      sl: ((ph * 5) % 14) - 7,
    }
  }

  if (mode === 'alert') {
    const bounce = Math.abs(s)
    return {
      bx: 26,
      by: -2.2 - bounce * 4.4,
      br: -2.8 + Math.sin(ph * 0.5) * 2.0,
      sx: 1 + (1 - bounce) * 0.03 - bounce * 0.02,
      sy: 1 - (1 - bounce) * 0.03 + bounce * 0.035,
      bt: 15 + bounce * 6,
      bs: 12 + bounce * 10,
      ft: -16 - bounce * 6,
      fs: 10 + bounce * 10,
      px: -3.8 + Math.sin(ph * 0.5) * 0.6,
      py: -0.3 - bounce * 0.4,
      sh: 0.94 - bounce * 0.22,
      ay: -bounce * 4.2,
      ar: -7 + Math.sin(ph * 0.5) * 4.5,
      sl: 0,
    }
  }

  // idle
  const breathe = Math.sin(ph * 0.9)
  return {
    bx: 1,
    by: breathe * 1.1,
    br: 2 + Math.sin(ph * 0.45) * 0.9,
    sx: 1 - breathe * 0.014,
    sy: 1 + breathe * 0.016,
    bt: 11,
    bs: -8,
    ft: -9,
    fs: 7,
    px: 0.8 + Math.sin(ph * 0.35) * 0.9,
    py: breathe * 0.25,
    sh: 1 - Math.abs(breathe) * 0.04,
    ay: 0,
    ar: 0,
    sl: 0,
  }
}

function updateBlink(ts: number, dtMs: number): number {
  if (blinkStage === 0 && ts >= nextBlinkAt) {
    blinkStage = 1
    blinkTimer = 0
  }
  if (blinkStage === 1) {
    blinkTimer += dtMs
    const dur = 120
    if (blinkTimer >= dur) {
      const willDouble = ((Math.floor(ts) * 13) % 100) < 24
      blinkStage = willDouble ? 2 : 0
      blinkTimer = 0
      if (!willDouble) {
        nextBlinkAt = ts + 2800 + ((Math.floor(ts) * 17) % 2400)
      }
      return 1
    }
    const u = blinkTimer / dur
    return Math.max(0.1, Math.abs(u - 0.5) * 2)
  }
  if (blinkStage === 2) {
    blinkTimer += dtMs
    if (blinkTimer >= 90) {
      blinkStage = 3
      blinkTimer = 0
    }
    return 1
  }
  if (blinkStage === 3) {
    blinkTimer += dtMs
    const dur = 110
    if (blinkTimer >= dur) {
      blinkStage = 0
      blinkTimer = 0
      nextBlinkAt = ts + 3200 + ((Math.floor(ts) * 19) % 2200)
      return 1
    }
    const u = blinkTimer / dur
    return Math.max(0.1, Math.abs(u - 0.5) * 2)
  }
  return 1
}

function tick(ts: number) {
  if (prefersReduced || document.visibilityState === 'hidden') {
    rafId = 0
    lastTs = 0
    return
  }

  const dtMs = lastTs ? Math.min(34, ts - lastTs) : 16.67
  const dt = dtMs / 1000
  lastTs = ts

  const speed =
    props.mode === 'sprint'
      ? 11.4
      : props.mode === 'walk'
        ? 6.9
        : props.mode === 'alert'
          ? 5.8
          : 2.3
  phase += dt * speed

  const target = sampleTarget(props.mode, phase)
  const k = props.mode === 'sprint' ? 18 : 14

  current.bx = damp(current.bx, target.bx, k, dt)
  current.by = damp(current.by, target.by, k, dt)
  current.br = damp(current.br, target.br, k, dt)
  current.sx = damp(current.sx, target.sx, k, dt)
  current.sy = damp(current.sy, target.sy, k, dt)
  current.bt = damp(current.bt, target.bt, k, dt)
  current.bs = damp(current.bs, target.bs, k, dt)
  current.ft = damp(current.ft, target.ft, k, dt)
  current.fs = damp(current.fs, target.fs, k, dt)
  current.px = damp(current.px, target.px, 12, dt)
  current.py = damp(current.py, target.py, 12, dt)
  current.sh = damp(current.sh, target.sh, k, dt)
  current.ay = damp(current.ay, target.ay, k, dt)
  current.ar = damp(current.ar, target.ar, k, dt)
  current.sl = target.sl

  eyeOpen = updateBlink(ts, dtMs)
  applyPose(current, eyeOpen)
  rafId = requestAnimationFrame(tick)
}

function stopLoop() {
  if (rafId) {
    cancelAnimationFrame(rafId)
    rafId = 0
  }
  lastTs = 0
}

function startLoop() {
  if (prefersReduced || document.visibilityState === 'hidden' || rafId) return
  rafId = requestAnimationFrame(tick)
}

function syncReducedMotion() {
  prefersReduced = Boolean(mediaQuery?.matches)
  if (prefersReduced) {
    stopLoop()
    Object.assign(current, STATIC_POSES[props.mode])
    applyPose(current, 1)
  } else {
    startLoop()
  }
}

function onVisibilityChange() {
  if (document.visibilityState === 'hidden') {
    stopLoop()
  } else {
    startLoop()
  }
}

watch(
  () => props.mode,
  (m) => {
    if (prefersReduced) {
      Object.assign(current, STATIC_POSES[m])
      applyPose(current, 1)
    }
  }
)

onMounted(() => {
  if (typeof window !== 'undefined' && typeof window.matchMedia === 'function') {
    mediaQuery = window.matchMedia('(prefers-reduced-motion: reduce)')
    prefersReduced = mediaQuery.matches
    mediaQuery.addEventListener?.('change', syncReducedMotion)
  }
  document.addEventListener('visibilitychange', onVisibilityChange)

  Object.assign(current, STATIC_POSES[props.mode])
  applyPose(current, 1)
  if (!prefersReduced) {
    startLoop()
  }
})

onBeforeUnmount(() => {
  stopLoop()
  mediaQuery?.removeEventListener?.('change', syncReducedMotion)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<template>
  <svg
    :width="size"
    :height="size"
    :viewBox="viewBox"
    fill="none"
    aria-hidden="true"
    focusable="false"
    class="block shrink-0 select-none overflow-visible"
  >
    <defs>
      <clipPath :id="eyeClipId">
        <path d="M 48 27 L 78 36 L 77 48 L 54 48 Z" />
      </clipPath>
    </defs>

    <!-- Sprint speed slashes -->
    <g v-if="mode === 'sprint'" ref="speedLinesRef">
      <path d="M 10 31 L 49 31 L 44 37 L 6 37 Z" fill="#FF1E00" />
      <path d="M 17 48 L 44 48 L 40 53 L 13 53 Z" :fill="legInk" />
      <path d="M 8 65 L 38 65 L 34 70 L 4 70 Z" fill="#FF1E00" />
    </g>

    <!-- Ground rule for sprint / alert -->
    <path
      v-if="mode === 'sprint'"
      d="M 18 119 L 130 119 L 127 123 L 15 123 Z"
      :fill="legInk"
    />
    <path
      v-if="mode === 'alert'"
      d="M 14 120 L 126 120 L 124 123 L 16 123 Z"
      :fill="legInk"
    />

    <!-- Ground shadow -->
    <ellipse
      ref="shadowRef"
      :cx="mode === 'alert' ? 86 : mode === 'sprint' ? 77 : 64"
      :cy="mode === 'sprint' || mode === 'alert' ? 115.5 : 121.5"
      :rx="mode === 'sprint' ? 22 : 28"
      :ry="mode === 'sprint' || mode === 'alert' ? 2.8 : 3.5"
      :fill="shadowFill"
    />

    <!-- Alert kinetic exclamation mark (!) -->
    <g v-if="mode === 'alert'" ref="alertMarkRef" transform="translate(27 52) rotate(-7)">
      <path d="M -8 -36 L 8 -36 L 5.5 14 L -5.5 14 Z" fill="#FF1E00" />
      <path d="M 10 -31 L 15 -31 L 12.8 11 L 7.8 11 Z" :fill="legInk" />
      <rect x="-6.5" y="21" width="13" height="13" fill="#FF1E00" />
      <rect x="6.5" y="24" width="4.5" height="10" :fill="legInk" />
    </g>

    <!-- Articulated mascot body -->
    <g ref="bodyGroupRef">
      <!-- Back articulated leg (thigh + shin/shoe) -->
      <g ref="backThighRef" transform="translate(51 80) rotate(21)">
        <path
          d="M -6.5 -6 L 7.5 -4 L 5.2 18 A 5.2 5.2 0 0 1 -5.2 18 Z"
          :fill="legInk"
        />
        <g ref="backShinRef" transform="translate(0 18) rotate(14)">
          <path
            d="M -5.2 0 A 5.2 5.2 0 0 1 5.2 0 L 4.2 13.5 L 14.2 15.5 L 12.5 19.5 L -6.8 19.5 L -4.4 15.5 Z"
            :fill="legInk"
          />
        </g>
      </g>

      <!-- Front articulated leg (thigh + shin/shoe) -->
      <g ref="frontThighRef" transform="translate(67 71) rotate(-32)">
        <path
          d="M -7.5 -6 L 8.5 -5 L 5.6 22 A 5.6 5.6 0 0 1 -5.6 22 Z"
          :fill="legInk"
        />
        <g ref="frontShinRef" transform="translate(0 22) rotate(6)">
          <path
            d="M -5.6 0 A 5.6 5.6 0 0 1 5.6 0 L 4.6 17.5 L 15.5 20.2 L 13.8 25 L -7.2 25 L -4.8 19 Z"
            :fill="legInk"
          />
        </g>
      </g>

      <!-- Under-body saddle/cuff -->
      <path d="M 39 88 L 73 61 L 78 70 L 45 91 Z" :fill="legInk" />

      <!-- Canonical apostrophe torso (#FF1E00) -->
      <path
        d="M 38 15 L 82 15 L 82 59 L 38 93 L 51 64 L 38 64 Z"
        fill="#FF1E00"
      />

      <!-- Slanted paper eye cut-out with BLACK pupil (#0B0B0D) -->
      <g ref="eyeScaleRef">
        <path d="M 48 27 L 78 36 L 77 48 L 54 48 Z" fill="#FAF9F6" />
        <g :clip-path="`url(#${eyeClipId})`">
          <g ref="pupilRef">
            <circle cx="67.5" cy="39" r="6.3" fill="#0B0B0D" />
            <circle cx="65.6" cy="36.8" r="1.45" fill="#FAF9F6" />
          </g>
        </g>
      </g>
    </g>
  </svg>
</template>
