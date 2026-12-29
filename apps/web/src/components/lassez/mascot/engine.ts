/**
 * LE SIGNE EN MARCHE — Harmonic Spring Motion Engine
 * Pure TypeScript damped harmonic spring solver, smooth mode state blending,
 * tactile impulse system, natural single/double blink & micro-saccade controller,
 * scroll-velocity reactivity, and pooled constructivist shard particle physics.
 */

export type WalkerMode =
  | 'idle'
  | 'walk'
  | 'sprint'
  | 'push'
  | 'kick'
  | 'alert'
  | 'squint'
  | 'celebrate';

export interface SpringState {
  value: number;
  velocity: number;
}

export interface SpringConfig {
  /** Hooke's spring stiffness k (higher = snappier response). */
  stiffness: number;
  /** Damping coefficient c (critical damping ≈ 2 * sqrt(k)). */
  damping: number;
}

/**
 * Semi-implicit Euler damped harmonic spring step with stability sub-stepping.
 * Guarantees convergence with zero blow-up even for stiff springs or frame spikes.
 */
export function stepSpring(
  state: SpringState,
  target: number,
  config: SpringConfig,
  dt: number
): number {
  const clampedDt = Math.min(0.032, Math.max(0, dt));
  if (clampedDt <= 0) return state.value;

  const steps = clampedDt > 0.016 ? 2 : 1;
  const h = clampedDt / steps;
  const { stiffness: k, damping: c } = config;

  for (let i = 0; i < steps; i++) {
    const accel = -k * (state.value - target) - c * state.velocity;
    state.velocity += accel * h;
    state.value += state.velocity * h;
  }

  return state.value;
}

export function createSpring(initial = 0): SpringState {
  return { value: initial, velocity: 0 };
}

export type IdleStoryKind =
  | 'none'
  | 'double_take'
  | 'foot_tap'
  | 'stretch'
  | 'inspect'
  | 'dance'
  | 'stomp'
  | 'flying_kick'
  | 'peek';

export interface IdleStoryState {
  kind: IdleStoryKind;
  elapsed: number;
  duration: number;
  nextAt: number;
  lastTapIdx: number;
  manual: boolean;
}

export interface PoseTarget {
  bodyX: number;
  bodyY: number;
  bodyRot: number;
  bodySkew: number;
  squashX: number;
  squashY: number;
  hipL: number;
  kneeL: number;
  hipR: number;
  kneeR: number;
  pupilX: number;
  pupilY: number;
  pupilScale: number;
  eyelidTop: number;
  eyelidBot: number;
  eyelidTilt: number;
  propTilt: number;
  propShift: number;
  impactEnergy: number;
  speedLines: number;
  alertPulse: number;
  /** Optional one-shot burst requests emitted during procedural keyframe events. */
  emitKickBurst?: boolean;
  emitCelebrateBurst?: boolean;
  emitAlertBurst?: boolean;
}

export type ShardKind = 'tri' | 'slash' | 'diamond';
export type ShardTone = 'red' | 'ink';

export interface BurstShard {
  active: boolean;
  x: number;
  y: number;
  vx: number;
  vy: number;
  rot: number;
  vrot: number;
  scale: number;
  life: number;
  maxLife: number;
  kind: ShardKind;
  tone: ShardTone;
  gravity: number;
}

export const MAX_SHARDS = 12;

export const SPRING_CONFIGS = {
  bodyX: { stiffness: 210, damping: 20 },
  bodyY: { stiffness: 260, damping: 21 },
  bodyRot: { stiffness: 195, damping: 18 },
  bodySkew: { stiffness: 230, damping: 13 }, // Underdamped elastic torso shear (Disney whip)
  squash: { stiffness: 320, damping: 19 },
  hip: { stiffness: 290, damping: 22 },
  knee: { stiffness: 330, damping: 24 },
  pupil: { stiffness: 420, damping: 32 },
  pupilScale: { stiffness: 300, damping: 24 },
  eyelid: { stiffness: 520, damping: 34 },
  eyelidTilt: { stiffness: 340, damping: 24 }, // Expressive brow angle
  propTilt: { stiffness: 380, damping: 14 }, // Underdamped for flexing kick bar
  propShift: { stiffness: 340, damping: 22 },
  impact: { stiffness: 280, damping: 20 },
  speedLines: { stiffness: 200, damping: 24 },
  alertPulse: { stiffness: 320, damping: 20 },
} as const satisfies Record<string, SpringConfig>;

export interface MascotSprings {
  bodyX: SpringState;
  bodyY: SpringState;
  bodyRot: SpringState;
  bodySkew: SpringState;
  squashX: SpringState;
  squashY: SpringState;
  hipL: SpringState;
  kneeL: SpringState;
  hipR: SpringState;
  kneeR: SpringState;
  pupilX: SpringState;
  pupilY: SpringState;
  pupilScale: SpringState;
  eyelidTop: SpringState;
  eyelidBot: SpringState;
  eyelidTilt: SpringState;
  propTilt: SpringState;
  propShift: SpringState;
  impactEnergy: SpringState;
  speedLines: SpringState;
  alertPulse: SpringState;
}

export interface BlinkState {
  nextBlinkAt: number;
  stage: 'open' | 'closing' | 'opening' | 'gap' | 'closing2' | 'opening2';
  stageStart: number;
  isDouble: boolean;
  eyelidOffset: number;
}

export interface SaccadeState {
  nextAt: number;
  offsetX: number;
  offsetY: number;
}

export interface ImpulseState {
  hopTimer: number;
  hopDuration: number;
  hopLaunchFired: boolean;
  hopLandFired: boolean;
  backflipTimer: number;
  backflipDuration: number;
  backflipApexFired: boolean;
  backflipLandFired: boolean;
  flinchTimer: number;
  flinchDuration: number;
  flinchDir: number;
  kickTimer: number;
  kickDuration: number;
  startleTimer: number;
  startleDuration: number;
  hoverLift: number;
}

export interface EngineState {
  mode: WalkerMode;
  prevMode: WalkerMode;
  modeBlend: number;
  phase: number;
  cycleCount: number;
  lastKickFiredCycle: number;
  lastCelebrateBurstStep: number;
  lastAlertBurstStep: number;
  timeMs: number;
  lastTs: number;
  springs: MascotSprings;
  blink: BlinkState;
  saccade: SaccadeState;
  impulses: ImpulseState;
  idleStory: IdleStoryState;
  shards: BurstShard[];
  shardCursor: number;
  gazeTargetX: number;
  gazeTargetY: number;
  hasPointerGaze: boolean;
  cursorProximity: number;
  cursorLocalX: number;
  lastFlinchAtMs: number;
  lastClickAtMs: number;
  clickStreak: number;
  emoteCycleIdx: number;
  scrollVelocity: number;
  /** Deterministic PRNG seed so blink/shard motion stays crisp without Math.random drift. */
  rngState: number;
}

/** Fast deterministic Xorshift32 PRNG returning [0, 1). */
export function nextRand(engine: EngineState): number {
  let x = engine.rngState | 0;
  x ^= x << 13;
  x ^= x >>> 17;
  x ^= x << 5;
  engine.rngState = x === 0 ? 0x9e3779b9 : x;
  return ((x >>> 0) % 10000) / 10000;
}

export function createShardPool(): BurstShard[] {
  const kinds: ShardKind[] = ['tri', 'slash', 'diamond'];
  const tones: ShardTone[] = ['red', 'ink'];
  return Array.from({ length: MAX_SHARDS }, (_, i) => ({
    active: false,
    x: 0,
    y: 0,
    vx: 0,
    vy: 0,
    rot: 0,
    vrot: 0,
    scale: 1,
    life: 0,
    maxLife: 0.45,
    kind: kinds[i % kinds.length],
    tone: tones[i % tones.length],
    gravity: 220,
  }));
}

export function createEngineState(initialMode: WalkerMode, seed = 1337): EngineState {
  const cleanSeed = seed === 0 ? 0x6d2b79f5 : seed;
  return {
    mode: initialMode,
    prevMode: initialMode,
    modeBlend: 1,
    phase: 0,
    cycleCount: 0,
    lastKickFiredCycle: -1,
    lastCelebrateBurstStep: -1,
    lastAlertBurstStep: -1,
    timeMs: 0,
    lastTs: 0,
    springs: {
      bodyX: createSpring(2),
      bodyY: createSpring(0),
      bodyRot: createSpring(0),
      bodySkew: createSpring(0),
      squashX: createSpring(1),
      squashY: createSpring(1),
      hipL: createSpring(2),
      kneeL: createSpring(6),
      hipR: createSpring(-3),
      kneeR: createSpring(4),
      pupilX: createSpring(0),
      pupilY: createSpring(0),
      pupilScale: createSpring(1),
      eyelidTop: createSpring(0),
      eyelidBot: createSpring(0),
      eyelidTilt: createSpring(0),
      propTilt: createSpring(0),
      propShift: createSpring(0),
      impactEnergy: createSpring(0),
      speedLines: createSpring(0),
      alertPulse: createSpring(0),
    },
    blink: {
      nextBlinkAt: 2100 + (cleanSeed % 900),
      stage: 'open',
      stageStart: 0,
      isDouble: false,
      eyelidOffset: 0,
    },
    saccade: {
      nextAt: 1400,
      offsetX: 0,
      offsetY: 0,
    },
    impulses: {
      hopTimer: 0,
      hopDuration: 0.68,
      hopLaunchFired: false,
      hopLandFired: false,
      backflipTimer: 0,
      backflipDuration: 0.88,
      backflipApexFired: false,
      backflipLandFired: false,
      flinchTimer: 0,
      flinchDuration: 0.38,
      flinchDir: 1,
      kickTimer: 0,
      kickDuration: 0.48,
      startleTimer: 0,
      startleDuration: 0.42,
      hoverLift: 0,
    },
    idleStory: {
      kind: 'none',
      elapsed: 0,
      duration: 0,
      nextAt: 3.2 + (cleanSeed % 20) * 0.1,
      lastTapIdx: -1,
      manual: false,
    },
    shards: createShardPool(),
    shardCursor: 0,
    gazeTargetX: 0,
    gazeTargetY: 0,
    hasPointerGaze: false,
    cursorProximity: 0,
    cursorLocalX: 0,
    lastFlinchAtMs: -2000,
    lastClickAtMs: -2000,
    clickStreak: 0,
    emoteCycleIdx: 0,
    scrollVelocity: 0,
    rngState: cleanSeed,
  };
}

/**
 * Transitions the state machine smoothly without snapping or clearing momentum.
 * Spring velocities are preserved so e.g. `idle` -> `sprint` -> `kick` flows continuously.
 */
export function setEngineMode(engine: EngineState, nextMode: WalkerMode): void {
  if (engine.mode === nextMode) return;
  engine.prevMode = engine.mode;
  engine.mode = nextMode;
  engine.modeBlend = 0;

  // Immediate subtle velocity accents for crisp editorial anticipation on mode transitions
  if (nextMode === 'alert') {
    triggerStartle(engine);
  } else if (nextMode === 'kick') {
    engine.phase = 0;
    engine.cycleCount = 0;
    engine.lastKickFiredCycle = -1;
    engine.springs.bodyX.velocity -= 60;
    engine.springs.bodyRot.velocity += 25;
  } else if (nextMode === 'celebrate') {
    engine.phase = 0;
    engine.lastCelebrateBurstStep = -1;
    engine.springs.squashY.velocity -= 2.4;
    engine.springs.squashX.velocity += 2.2;
  } else if (nextMode === 'sprint') {
    engine.springs.bodyRot.velocity += 110;
    engine.springs.bodyX.velocity -= 35;
  } else if (nextMode === 'squint') {
    engine.springs.eyelidTop.velocity += 2.6;
    engine.springs.eyelidBot.velocity += 1.6;
  }
}

/**
 * Spawns a razor-sharp constructivist shard burst into the fixed pool.
 */
export function emitShards(
  engine: EngineState,
  originX: number,
  originY: number,
  count: number,
  opts: {
    angleMin: number;
    angleMax: number;
    speedMin: number;
    speedMax: number;
    gravity?: number;
    maxLife?: number;
    scaleMin?: number;
    scaleMax?: number;
    preferRed?: boolean;
  }
): void {
  const {
    angleMin,
    angleMax,
    speedMin,
    speedMax,
    gravity = 240,
    maxLife = 0.44,
    scaleMin = 0.75,
    scaleMax = 1.25,
    preferRed = false,
  } = opts;

  for (let i = 0; i < count; i++) {
    const idx = engine.shardCursor % MAX_SHARDS;
    engine.shardCursor = (engine.shardCursor + 1) % MAX_SHARDS;
    const shard = engine.shards[idx];

    const u = count > 1 ? i / (count - 1) : 0.5;
    const jitter = (nextRand(engine) - 0.5) * 0.25;
    const angle = angleMin + (angleMax - angleMin) * Math.min(1, Math.max(0, u + jitter));
    const speed = speedMin + nextRand(engine) * (speedMax - speedMin);

    shard.active = true;
    shard.x = originX + (nextRand(engine) - 0.5) * 4;
    shard.y = originY + (nextRand(engine) - 0.5) * 4;
    shard.vx = Math.cos(angle) * speed;
    shard.vy = Math.sin(angle) * speed;
    shard.rot = (angle * 180) / Math.PI;
    shard.vrot = (nextRand(engine) - 0.5) * 560;
    shard.scale = scaleMin + nextRand(engine) * (scaleMax - scaleMin);
    shard.life = 0;
    shard.maxLife = maxLife * (0.82 + nextRand(engine) * 0.36);
    shard.gravity = gravity;
    shard.tone = preferRed
      ? nextRand(engine) < 0.72
        ? 'red'
        : 'ink'
      : i % 2 === 0
        ? 'red'
        : 'ink';
    const kPick = nextRand(engine);
    shard.kind = kPick < 0.42 ? 'tri' : kPick < 0.76 ? 'slash' : 'diamond';
  }
}

export function triggerHop(engine: EngineState): void {
  engine.impulses.hopTimer = engine.impulses.hopDuration;
  engine.impulses.hopLaunchFired = false;
  engine.impulses.hopLandFired = false;
  // Cancel any active idle story for crisp interruption
  engine.idleStory.kind = 'none';
  // True Disney anticipation impulse: downward coil before explosive takeoff
  engine.springs.squashY.velocity -= 2.8;
  engine.springs.squashX.velocity += 2.6;
  engine.springs.bodySkew.velocity -= 22;
}

export function triggerBackflip(engine: EngineState): void {
  engine.impulses.hopTimer = 0;
  engine.impulses.backflipTimer = engine.impulses.backflipDuration;
  engine.impulses.backflipApexFired = false;
  engine.impulses.backflipLandFired = false;
  engine.idleStory.kind = 'none';
  // Deep coil anticipation before 360° somersault
  engine.springs.squashY.velocity -= 3.6;
  engine.springs.squashX.velocity += 3.2;
  engine.springs.bodyRot.velocity += 95;
  engine.springs.bodySkew.velocity += 38;
  engine.springs.eyelidTilt.velocity -= 45;
}

export function triggerFlinch(engine: EngineState, dirX: number): void {
  if (engine.impulses.backflipTimer > 0) return;
  engine.lastFlinchAtMs = engine.timeMs;
  engine.impulses.flinchTimer = engine.impulses.flinchDuration;
  engine.impulses.flinchDir = dirX >= 0 ? 1 : -1;
  engine.idleStory.kind = 'none';
  engine.springs.squashY.velocity -= 2.4;
  engine.springs.squashX.velocity += 2.2;
  engine.springs.bodySkew.velocity += engine.impulses.flinchDir * 52;
  engine.springs.eyelidTop.velocity -= 5.2;
  engine.springs.eyelidTilt.velocity += 55;
  engine.springs.pupilScale.velocity -= 3.2;
  emitShards(engine, 60, 26, 3, {
    angleMin: -Math.PI * 0.85,
    angleMax: -Math.PI * 0.15,
    speedMin: 44,
    speedMax: 92,
    gravity: 160,
    maxLife: 0.3,
    scaleMin: 0.55,
    scaleMax: 0.9,
    preferRed: true,
  });
}

export const EMOTE_DURATIONS: Record<Exclude<IdleStoryKind, 'none'>, number> = {
  double_take: 2.1,
  foot_tap: 2.3,
  stretch: 2.0,
  inspect: 2.4,
  dance: 2.2,
  stomp: 1.9,
  flying_kick: 1.4,
  peek: 2.3,
};

export function triggerEmote(
  engine: EngineState,
  kind: Exclude<IdleStoryKind, 'none'>
): void {
  engine.impulses.hopTimer = 0;
  engine.impulses.flinchTimer = 0;
  engine.idleStory.kind = kind;
  engine.idleStory.elapsed = 0;
  engine.idleStory.duration = EMOTE_DURATIONS[kind];
  engine.idleStory.lastTapIdx = -1;
  engine.idleStory.manual = true;

  if (kind === 'flying_kick') {
    engine.springs.squashY.velocity -= 2.8;
    engine.springs.squashX.velocity += 2.6;
    engine.springs.eyelidTilt.velocity -= 42;
  } else if (kind === 'stomp') {
    engine.springs.eyelidTilt.velocity -= 55;
    engine.springs.bodyY.velocity -= 45;
  } else if (kind === 'dance') {
    engine.springs.bodySkew.velocity += 36;
    engine.springs.squashY.velocity -= 1.8;
  } else if (kind === 'peek') {
    engine.springs.squashY.velocity -= 2.2;
    engine.springs.eyelidTilt.velocity -= 38;
  } else {
    engine.springs.bodyY.velocity -= 60;
  }
}

export function triggerInteractiveClick(engine: EngineState): void {
  const now = engine.timeMs;
  if (now - engine.lastClickAtMs < 450) {
    engine.clickStreak += 1;
  } else {
    engine.clickStreak = 1;
  }
  engine.lastClickAtMs = now;

  // Double-click (<450ms) escalates straight into a 360° Pixar backflip!
  if (engine.clickStreak >= 2 && engine.impulses.backflipTimer <= 0) {
    engine.clickStreak = 0;
    triggerBackflip(engine);
    return;
  }

  if (engine.mode === 'kick') {
    triggerKickBurst(engine);
    return;
  }
  if (engine.mode === 'alert') {
    triggerStartle(engine);
    return;
  }

  // Single clicks cycle through a varied repertoire of expressive emotes
  const cycle: Array<Exclude<IdleStoryKind, 'none'> | 'backflip'> = [
    'dance',
    'flying_kick',
    'stomp',
    'peek',
    'double_take',
    'backflip',
  ];
  const next = cycle[engine.emoteCycleIdx % cycle.length];
  engine.emoteCycleIdx = (engine.emoteCycleIdx + 1) % cycle.length;

  if (next === 'backflip') {
    triggerBackflip(engine);
  } else if (engine.mode === 'idle') {
    triggerEmote(engine, next);
  } else {
    triggerHop(engine);
  }
}

export function triggerKickBurst(engine: EngineState): void {
  engine.impulses.kickTimer = engine.impulses.kickDuration;
  engine.springs.hipR.velocity -= 620;
  engine.springs.kneeR.velocity += 240;
  engine.springs.bodyRot.velocity -= 190;
  engine.springs.bodyX.velocity -= 85;
  engine.springs.propTilt.velocity += 290;
  engine.springs.impactEnergy.value = 1;
  engine.springs.squashX.velocity += 2.6;
  engine.springs.squashY.velocity -= 2.2;
  emitShards(engine, 105, 66, 7, {
    angleMin: -Math.PI * 0.44,
    angleMax: Math.PI * 0.36,
    speedMin: 82,
    speedMax: 185,
    gravity: 190,
    maxLife: 0.38,
    scaleMin: 0.7,
    scaleMax: 1.25,
    preferRed: true,
  });
}

export function triggerStartle(engine: EngineState): void {
  engine.impulses.startleTimer = engine.impulses.startleDuration;
  engine.springs.bodyY.velocity -= 160;
  engine.springs.squashX.velocity -= 2.8;
  engine.springs.squashY.velocity += 3.1;
  engine.springs.eyelidTop.velocity -= 5.0;
  engine.springs.pupilScale.velocity -= 2.8;
  engine.springs.alertPulse.value = 1;
  emitShards(engine, 28, 22, 4, {
    angleMin: -Math.PI * 0.92,
    angleMax: -Math.PI * 0.35,
    speedMin: 46,
    speedMax: 96,
    gravity: 110,
    maxLife: 0.36,
    scaleMin: 0.65,
    scaleMax: 1.05,
    preferRed: true,
  });
}

export function setHoverActive(engine: EngineState, hovered: boolean): void {
  engine.impulses.hoverLift = hovered ? 1 : 0;
  if (hovered) {
    engine.springs.bodyY.velocity -= 48;
    engine.springs.eyelidTop.velocity -= 1.6;
  }
}

/**
 * Updates irregular single and double blink state machine.
 * Returns extra eyelid closure offset [0..1.05].
 */
export function updateBlink(engine: EngineState, dt: number, mode: WalkerMode): number {
  const b = engine.blink;
  const now = engine.timeMs;

  if (mode === 'squint') {
    b.stage = 'open';
    b.eyelidOffset = 0;
    return 0;
  }

  const closeDur = 58;
  const openDur = 82;
  const gapDur = 92;

  if (b.stage === 'open') {
    b.eyelidOffset = 0;
    if (now >= b.nextBlinkAt) {
      b.stage = 'closing';
      b.stageStart = now;
      b.isDouble = nextRand(engine) < 0.28; // ~28% natural double-blinks
    }
    return 0;
  }

  const elapsed = now - b.stageStart;

  if (b.stage === 'closing' || b.stage === 'closing2') {
    const t = Math.min(1, elapsed / closeDur);
    b.eyelidOffset = t * t * 1.05;
    if (t >= 1) {
      b.stage = b.stage === 'closing' ? 'opening' : 'opening2';
      b.stageStart = now;
    }
  } else if (b.stage === 'opening' || b.stage === 'opening2') {
    const t = Math.min(1, elapsed / openDur);
    b.eyelidOffset = (1 - t) * (1 - t) * 1.05;
    if (t >= 1) {
      if (b.stage === 'opening' && b.isDouble) {
        b.stage = 'gap';
        b.stageStart = now;
        b.eyelidOffset = 0;
      } else {
        b.stage = 'open';
        b.eyelidOffset = 0;
        b.nextBlinkAt = now + 2400 + nextRand(engine) * 3200;
      }
    }
  } else if (b.stage === 'gap') {
    b.eyelidOffset = 0;
    if (elapsed >= gapDur) {
      b.stage = 'closing2';
      b.stageStart = now;
    }
  }

  void dt;
  return b.eyelidOffset;
}

/**
 * Updates subtle idle micro-saccades (quick darts + natural fixation holds).
 */
export function updateSaccades(engine: EngineState, mode: WalkerMode): void {
  const s = engine.saccade;
  const now = engine.timeMs;

  if (mode !== 'idle' && mode !== 'alert' && mode !== 'celebrate') {
    s.offsetX *= 0.85;
    s.offsetY *= 0.85;
    return;
  }

  if (now >= s.nextAt) {
    const isMicro = nextRand(engine) < 0.65;
    if (isMicro) {
      s.offsetX = (nextRand(engine) - 0.5) * 2.2;
      s.offsetY = (nextRand(engine) - 0.5) * 1.3;
      s.nextAt = now + 650 + nextRand(engine) * 1100;
    } else {
      s.offsetX = (nextRand(engine) - 0.42) * 5.2;
      s.offsetY = (nextRand(engine) - 0.5) * 2.6;
      s.nextAt = now + 1400 + nextRand(engine) * 1800;
    }
  }
}

/**
 * Clamps gaze coordinates inside the slanted constructivist eye sclera polygon
 * so the black pupil always sits authentically inside the cut-out.
 */
export function clampPupilGaze(x: number, y: number): { x: number; y: number } {
  const cx = Math.max(-6.2, Math.min(3.8, x));
  // Top edge slopes downward slightly from left to right
  const topLimit = -2.8 + (cx + 6.2) * 0.14;
  const botLimit = 2.4;
  const cy = Math.max(topLimit, Math.min(botLimit, y));
  return { x: cx, y: cy };
}

/**
 * Advances active burst shards with ballistic gravity and linear drag.
 */
export function updateShards(engine: EngineState, dt: number): void {
  const drag = Math.exp(-3.4 * dt);
  for (let i = 0; i < MAX_SHARDS; i++) {
    const s = engine.shards[i];
    if (!s.active) continue;
    s.life += dt;
    if (s.life >= s.maxLife) {
      s.active = false;
      continue;
    }
    s.vy += s.gravity * dt;
    s.vx *= drag;
    s.x += s.vx * dt;
    s.y += s.vy * dt;
    s.rot += s.vrot * dt;
  }
}

/**
 * Integrates one full physics frame across all DOFs.
 * Returns the solved spring values for direct DOM SVG transform updates.
 */
export function stepEngine(
  engine: EngineState,
  target: PoseTarget,
  dt: number
): MascotSprings {
  engine.timeMs += dt * 1000;
  engine.modeBlend = Math.min(1, engine.modeBlend + dt * 4.5);

  // Exponential decay on scroll velocity
  engine.scrollVelocity *= Math.exp(-6.5 * dt);
  if (Math.abs(engine.scrollVelocity) < 0.01) engine.scrollVelocity = 0;

  // Decay impulse timers
  if (engine.impulses.hopTimer > 0) {
    engine.impulses.hopTimer = Math.max(0, engine.impulses.hopTimer - dt);
  }
  if (engine.impulses.backflipTimer > 0) {
    engine.impulses.backflipTimer = Math.max(0, engine.impulses.backflipTimer - dt);
  }
  if (engine.impulses.flinchTimer > 0) {
    engine.impulses.flinchTimer = Math.max(0, engine.impulses.flinchTimer - dt);
  }
  if (engine.impulses.kickTimer > 0) {
    engine.impulses.kickTimer = Math.max(0, engine.impulses.kickTimer - dt);
  }
  if (engine.impulses.startleTimer > 0) {
    engine.impulses.startleTimer = Math.max(0, engine.impulses.startleTimer - dt);
  }

  // Trigger procedural one-shot shard bursts if requested by current pose keyframe
  if (target.emitKickBurst) {
    engine.springs.propTilt.velocity += 310;
    engine.springs.impactEnergy.value = 1;
    emitShards(engine, 105, 66, 6, {
      angleMin: -Math.PI * 0.42,
      angleMax: Math.PI * 0.34,
      speedMin: 78,
      speedMax: 175,
      gravity: 195,
      maxLife: 0.38,
      scaleMin: 0.65,
      scaleMax: 1.2,
      preferRed: true,
    });
  }
  if (target.emitCelebrateBurst) {
    emitShards(engine, 60, 28, 7, {
      angleMin: -Math.PI * 0.92,
      angleMax: -Math.PI * 0.08,
      speedMin: 68,
      speedMax: 148,
      gravity: 190,
      maxLife: 0.58,
      scaleMin: 0.72,
      scaleMax: 1.18,
    });
  }
  if (target.emitAlertBurst) {
    emitShards(engine, 28, 22, 3, {
      angleMin: -Math.PI * 0.9,
      angleMax: -Math.PI * 0.4,
      speedMin: 40,
      speedMax: 84,
      gravity: 90,
      maxLife: 0.34,
      scaleMin: 0.6,
      scaleMax: 0.95,
      preferRed: true,
    });
  }

  // Eye behavior layers: blink shutters + micro-saccades + pointer gaze
  const blinkClose = updateBlink(engine, dt, engine.mode);
  updateSaccades(engine, engine.mode);

  const hoverOffset = engine.impulses.hoverLift * -1.4;
  const scrollBiasRot = Math.max(-4, Math.min(7, engine.scrollVelocity * 3.8));

  const rawPupilX = engine.hasPointerGaze
    ? engine.gazeTargetX
    : target.pupilX + engine.saccade.offsetX;
  const rawPupilY = engine.hasPointerGaze
    ? engine.gazeTargetY
    : target.pupilY + engine.saccade.offsetY;
  const gaze = clampPupilGaze(rawPupilX, rawPupilY);

  // Combine mode eyelid posture with natural blink closure
  let finalLidTop = Math.min(1.05, Math.max(-0.08, target.eyelidTop + blinkClose));
  let finalLidBot = Math.min(0.6, Math.max(0, target.eyelidBot + blinkClose * 0.16));
  let finalPupilScale = target.pupilScale;
  let finalLidTilt = target.eyelidTilt;
  let finalSkew = target.bodySkew;

  // Add Pixar 4-phase anticipation -> stretch launch -> floaty apex -> heavy squash landing
  let impulseY = hoverOffset;
  let impulseSqX = 1;
  let impulseSqY = 1;
  let impulseHipL = 0;
  let impulseKneeL = 0;
  let impulseHipR = 0;
  let impulseKneeR = 0;
  let impulseBodyRot = scrollBiasRot;

  // Cursor proximity acting (curious lean, dilated pupil, lifted brow)
  if (
    engine.cursorProximity > 0.05 &&
    engine.impulses.backflipTimer <= 0 &&
    engine.impulses.flinchTimer <= 0
  ) {
    const prox = engine.cursorProximity;
    finalPupilScale += prox * 0.13;
    impulseBodyRot += engine.cursorLocalX * 5.5 * prox;
    finalSkew += engine.cursorLocalX * 4.5 * prox;
    finalLidTilt += 5.5 * prox;
  }

  if (engine.impulses.hopTimer > 0) {
    const p = 1 - engine.impulses.hopTimer / engine.impulses.hopDuration;
    if (p < 0.17) {
      // Phase 1: Deep anticipation crouch
      const t = Math.sin((p / 0.17) * Math.PI * 0.5);
      impulseY += t * 5.2;
      impulseSqX = 1 + t * 0.15;
      impulseSqY = 1 / impulseSqX;
      impulseHipL = t * 14;
      impulseKneeL = t * 32;
      impulseHipR = -t * 14;
      impulseKneeR = t * 32;
      finalLidTilt -= t * 5;
    } else if (p < 0.52) {
      // Phase 2: Explosive stretched launch
      if (!engine.impulses.hopLaunchFired) {
        engine.impulses.hopLaunchFired = true;
        emitShards(engine, 62, 117, 5, {
          angleMin: -Math.PI * 0.9,
          angleMax: -Math.PI * 0.1,
          speedMin: 56,
          speedMax: 118,
          gravity: 270,
          maxLife: 0.4,
          scaleMin: 0.6,
          scaleMax: 1.0,
        });
      }
      const t = (p - 0.17) / 0.35;
      const lift = Math.sin(t * Math.PI * 0.5);
      impulseY -= lift * 21;
      impulseSqY = 1 + (1 - t) * 0.13;
      impulseSqX = 1 / impulseSqY;
      impulseBodyRot += (1 - t) * -6;
      finalSkew += (1 - t) * -4.5;
      impulseHipL = 22 * lift;
      impulseKneeL = 44 * lift;
      impulseHipR = -24 * lift;
      impulseKneeR = 52 * lift;
      finalLidTilt += 5;
    } else if (p < 0.78) {
      // Phase 3: Floaty apex hang & tucked drop
      const t = (p - 0.52) / 0.26;
      const drop = t * t;
      impulseY -= (1 - drop) * 21;
      impulseSqY = 1 + drop * 0.08;
      impulseSqX = 1 / impulseSqY;
      impulseBodyRot += t * 5;
      finalSkew += t * 3.5;
      impulseHipL = 22 * (1 - t * 0.6);
      impulseKneeL = 44 * (1 - t * 0.5);
      impulseHipR = -24 * (1 - t * 0.6);
      impulseKneeR = 52 * (1 - t * 0.5);
    } else {
      // Phase 4: Heavy touchdown squash & elastic settle
      if (!engine.impulses.hopLandFired) {
        engine.impulses.hopLandFired = true;
        emitShards(engine, 60, 118, 4, {
          angleMin: -Math.PI * 0.96,
          angleMax: -Math.PI * 0.04,
          speedMin: 44,
          speedMax: 92,
          gravity: 220,
          maxLife: 0.34,
          scaleMin: 0.55,
          scaleMax: 0.95,
        });
      }
      const t = (p - 0.78) / 0.22;
      const impact = Math.sin(t * Math.PI);
      impulseY += impact * 4.4;
      impulseSqX = 1 + impact * 0.17;
      impulseSqY = 1 / impulseSqX;
      impulseHipL = impact * 10;
      impulseKneeL = impact * 24;
      impulseHipR = -impact * 10;
      impulseKneeR = impact * 24;
    }
  }

  // Full 360° Pixar aerial backflip combo!
  if (engine.impulses.backflipTimer > 0) {
    const p = 1 - engine.impulses.backflipTimer / engine.impulses.backflipDuration;
    if (p < 0.18) {
      // Coiled anticipation crouch + forward lean
      const t = Math.sin((p / 0.18) * Math.PI * 0.5);
      impulseY += t * 6.5;
      impulseSqX = 1 + t * 0.2;
      impulseSqY = 1 / impulseSqX;
      impulseBodyRot += t * 14;
      finalSkew += t * 8;
      impulseHipL = t * 18;
      impulseKneeL = t * 44;
      impulseHipR = -t * 18;
      impulseKneeR = t * 44;
      finalLidTilt -= t * 9;
    } else if (p < 0.74) {
      // Full -360° tucked aerial somersault!
      const t = (p - 0.18) / 0.56;
      const arc = Math.sin(t * Math.PI);
      const easeFlip = t < 0.5 ? 2 * t * t : 1 - Math.pow(-2 * t + 2, 2) / 2;
      impulseY -= arc * 28;
      impulseBodyRot += 14 - easeFlip * 374;
      impulseSqY = 1 + arc * 0.08;
      impulseSqX = 1 / impulseSqY;
      finalSkew += Math.sin(t * Math.PI * 2) * 8;
      // Tight mid-air tuck
      impulseHipL = -26 * arc;
      impulseKneeL = 78 * arc;
      impulseHipR = -32 * arc;
      impulseKneeR = 82 * arc;
      finalLidTop = Math.max(finalLidTop, 0.22);
      finalLidBot = Math.max(finalLidBot, 0.26);
      finalLidTilt += 6;
      if (t >= 0.48 && !engine.impulses.backflipApexFired) {
        engine.impulses.backflipApexFired = true;
        emitShards(engine, 60, 44, 9, {
          angleMin: -Math.PI,
          angleMax: Math.PI,
          speedMin: 74,
          speedMax: 162,
          gravity: 160,
          maxLife: 0.52,
          scaleMin: 0.68,
          scaleMax: 1.22,
          preferRed: true,
        });
      }
    } else if (p < 0.9) {
      // Heroic squash landing
      if (!engine.impulses.backflipLandFired) {
        engine.impulses.backflipLandFired = true;
        emitShards(engine, 60, 118, 6, {
          angleMin: -Math.PI * 0.95,
          angleMax: -Math.PI * 0.05,
          speedMin: 58,
          speedMax: 122,
          gravity: 230,
          maxLife: 0.4,
          scaleMin: 0.65,
          scaleMax: 1.1,
        });
      }
      const t = (p - 0.74) / 0.16;
      const impact = Math.sin(t * Math.PI);
      impulseY += impact * 5.8;
      impulseSqX = 1 + impact * 0.26;
      impulseSqY = Math.max(0.76, 1 - impact * 0.22);
      impulseBodyRot += impact * -8;
      finalSkew += impact * -6;
      impulseHipL = impact * 16;
      impulseKneeL = impact * 36;
      impulseHipR = -impact * 16;
      impulseKneeR = impact * 36;
    } else {
      // Smug proud settle
      const t = 1 - (p - 0.9) / 0.1;
      finalLidTop = Math.max(finalLidTop, 0.24 * t);
      finalLidBot = Math.max(finalLidBot, 0.28 * t);
      finalLidTilt -= 5 * t;
      impulseSqY = 1 + t * 0.04;
      impulseSqX = 1 / impulseSqY;
    }
  }

  // Fast cursor-swipe flinch / duck
  if (engine.impulses.flinchTimer > 0) {
    const p = 1 - engine.impulses.flinchTimer / engine.impulses.flinchDuration;
    const env = Math.sin(p * Math.PI);
    impulseY += env * 4.5;
    impulseSqX = 1 + env * 0.14;
    impulseSqY = 1 / impulseSqX;
    impulseBodyRot += engine.impulses.flinchDir * 12 * env;
    finalSkew += engine.impulses.flinchDir * 10 * env;
    finalLidTop = p < 0.35 ? Math.max(finalLidTop, 0.65 * env) : Math.min(finalLidTop, -0.04);
    finalLidTilt += 8 * env;
    finalPupilScale *= 1 - 0.16 * env;
  }

  let impulseKickHipR = 0;
  let impulseKickKneeR = 0;
  if (engine.impulses.kickTimer > 0) {
    const p = 1 - engine.impulses.kickTimer / engine.impulses.kickDuration;
    const env = Math.sin(p * Math.PI);
    impulseKickHipR = -76 * env;
    impulseKickKneeR = 0;
    impulseBodyRot -= 12 * env;
    finalSkew -= 10 * env;
  }

  const sp = engine.springs;
  stepSpring(sp.bodyX, target.bodyX, SPRING_CONFIGS.bodyX, dt);
  stepSpring(sp.bodyY, target.bodyY + impulseY, SPRING_CONFIGS.bodyY, dt);
  stepSpring(sp.bodyRot, target.bodyRot + impulseBodyRot, SPRING_CONFIGS.bodyRot, dt);
  stepSpring(sp.bodySkew, finalSkew, SPRING_CONFIGS.bodySkew, dt);
  stepSpring(sp.squashX, target.squashX * impulseSqX, SPRING_CONFIGS.squash, dt);
  stepSpring(sp.squashY, target.squashY * impulseSqY, SPRING_CONFIGS.squash, dt);
  stepSpring(sp.hipL, target.hipL + impulseHipL, SPRING_CONFIGS.hip, dt);
  stepSpring(sp.kneeL, target.kneeL + impulseKneeL, SPRING_CONFIGS.knee, dt);
  stepSpring(
    sp.hipR,
    engine.impulses.kickTimer > 0 ? impulseKickHipR : target.hipR + impulseHipR,
    SPRING_CONFIGS.hip,
    dt
  );
  stepSpring(
    sp.kneeR,
    engine.impulses.kickTimer > 0 ? impulseKickKneeR : target.kneeR + impulseKneeR,
    SPRING_CONFIGS.knee,
    dt
  );
  stepSpring(sp.pupilX, gaze.x, SPRING_CONFIGS.pupil, dt);
  stepSpring(sp.pupilY, gaze.y, SPRING_CONFIGS.pupil, dt);
  stepSpring(sp.pupilScale, finalPupilScale, SPRING_CONFIGS.pupilScale, dt);
  stepSpring(sp.eyelidTop, finalLidTop, SPRING_CONFIGS.eyelid, dt);
  stepSpring(sp.eyelidBot, finalLidBot, SPRING_CONFIGS.eyelid, dt);
  stepSpring(sp.eyelidTilt, finalLidTilt, SPRING_CONFIGS.eyelidTilt, dt);
  stepSpring(sp.propTilt, target.propTilt, SPRING_CONFIGS.propTilt, dt);
  stepSpring(sp.propShift, target.propShift, SPRING_CONFIGS.propShift, dt);
  stepSpring(sp.impactEnergy, target.impactEnergy, SPRING_CONFIGS.impact, dt);
  stepSpring(sp.speedLines, target.speedLines, SPRING_CONFIGS.speedLines, dt);
  stepSpring(sp.alertPulse, target.alertPulse, SPRING_CONFIGS.alertPulse, dt);

  updateShards(engine, dt);

  return sp;
}
