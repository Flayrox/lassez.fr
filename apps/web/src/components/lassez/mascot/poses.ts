/**
 * LE SIGNE EN MARCHE — Articulated 2-Segment Procedural Pose Cycles
 * Sign convention (SVG +x right, +y down):
 * - Negative hip angle swings thigh FORWARD (+x).
 * - Positive hip angle swings thigh BACKWARD (-x).
 * - Positive knee angle folds shin BACKWARD naturally behind thigh.
 */

import { EMOTE_DURATIONS, emitShards, nextRand, type EngineState, type IdleStoryKind, type PoseTarget, type WalkerMode } from './engine';

function smoothstep(edge0: number, edge1: number, x: number): number {
  const t = Math.max(0, Math.min(1, (x - edge0) / (edge1 - edge0)));
  return t * t * (3 - 2 * t);
}

function easeOutCubic(x: number): number {
  const t = Math.max(0, Math.min(1, x));
  return 1 - Math.pow(1 - t, 3);
}

function easeInOutQuad(x: number): number {
  const t = Math.max(0, Math.min(1, x));
  return t < 0.5 ? 2 * t * t : 1 - Math.pow(-2 * t + 2, 2) / 2;
}

/** Smooth 1-period normalized wave in [0, 1]. */
function wrap01(rad: number): number {
  const tau = Math.PI * 2;
  return (((rad % tau) + tau) % tau) / tau;
}

/**
 * Returns the scroll-reactive cadence boost multiplier [1.0..1.75].
 */
function getCadenceBoost(engine: EngineState): number {
  return 1 + Math.min(0.75, Math.abs(engine.scrollVelocity) * 0.48);
}

/**
 * Computes the next procedural PoseTarget for the active mode.
 * Advances engine.phase in-place using mode cadence + scroll velocity boost.
 */
export function sampleModePose(
  engine: EngineState,
  dt: number
): PoseTarget {
  const mode = engine.mode;
  const boost = getCadenceBoost(engine);

  switch (mode) {
    case 'walk': {
      engine.phase += dt * 7.2 * boost;
      const p = engine.phase;
      const swing = Math.sin(p);
      const liftR = Math.max(0, Math.cos(p));
      const liftL = Math.max(0, -Math.cos(p));
      const bounce = Math.abs(Math.sin(p));

      // Contact squash when feet cross ground (bounce near 0), subtle stretch at passing peak
      const contact = 1 - bounce;
      const squashX = 1 + contact * 0.045 - bounce * 0.025;
      const squashY = 1 / squashX;

      return {
        bodyX: 2.5 + Math.sin(p * 0.5) * 1.4,
        bodyY: -bounce * 4.4 + contact * 1.1,
        bodyRot: 3.4 + Math.cos(p * 2) * 1.3 + Math.sin(p) * 1.1,
        bodySkew: Math.cos(p) * 3.2,
        squashX,
        squashY,
        // Positive hip = back, negative hip = forward; knees fold cleanly on swing lift
        hipL: swing * 24 + 2,
        kneeL: 4 + liftL * 42 + Math.max(0, swing) * 12,
        hipR: -swing * 24 - 2,
        kneeR: 4 + liftR * 44 + Math.max(0, -swing) * 12,
        pupilX: 1.2 + Math.sin(p * 0.5) * 0.5,
        pupilY: -0.2,
        pupilScale: 1,
        eyelidTop: 0.06,
        eyelidBot: 0.02,
        eyelidTilt: -2,
        propTilt: 0,
        propShift: 0,
        impactEnergy: 0,
        speedLines: 0,
        alertPulse: 0,
      };
    }

    case 'sprint': {
      engine.phase += dt * 11.4 * boost;
      const p = engine.phase;
      const swing = Math.sin(p);
      const flight = Math.abs(Math.cos(p));
      const driveR = Math.max(0, Math.cos(p));
      const driveL = Math.max(0, -Math.cos(p));

      const stretch = flight * 0.065;
      const contactSquash = (1 - flight) * 0.06;
      const squashY = 1 + stretch - contactSquash;
      const squashX = 1 / squashY;

      return {
        bodyX: -3.5 + Math.sin(p * 0.5) * 2.2,
        bodyY: -3.2 - flight * 6.8 + (1 - flight) * 1.4,
        bodyRot: 14.5 + Math.sin(p) * 3.0,
        bodySkew: 8.5 + Math.sin(p) * 3.5,
        squashX,
        squashY,
        // High-knee athletic sprint stride with crisp deep rear heel recovery
        hipL: swing * 40 + 4,
        kneeL: 10 + driveL * 62 + Math.max(0, swing) * 32,
        hipR: -swing * 40 - 4,
        kneeR: 10 + driveR * 66 + Math.max(0, -swing) * 30,
        pupilX: 2.8,
        pupilY: -0.35,
        pupilScale: 0.96,
        eyelidTop: 0.22,
        eyelidBot: 0.08,
        eyelidTilt: -8.5,
        propTilt: 0,
        propShift: Math.sin(p * 2) * 1.2,
        impactEnergy: 0.25 + flight * 0.35,
        speedLines: 0.72 + flight * 0.28,
        alertPulse: 0,
      };
    }

    case 'push': {
      engine.phase += dt * 4.8 * boost;
      const p = engine.phase;
      const surgeWave = Math.sin(p);
      const surge = Math.pow(Math.max(0, surgeWave), 1.35);
      // High-frequency strain jitter when peaking against the vertical ink wall
      const jitter = surge > 0.45 ? Math.sin(engine.timeMs * 0.075) * (surge * 0.85) : 0;

      const squashX = 1 + surge * 0.055;
      const squashY = 1 / squashX;

      return {
        bodyX: -6.2 + surge * 3.6 + jitter,
        bodyY: 1.8 - surge * 1.2 + Math.sin(p * 2) * 0.6,
        bodyRot: 10.5 + surge * 4.8 + jitter * 0.45,
        bodySkew: 7 + surge * 5.5 + jitter * 0.5,
        squashX,
        squashY,
        // Braced back push leg drives hard; front knee locks down and strains
        hipL: 24 + surge * 11,
        kneeL: 16 - surge * 9,
        hipR: -22 - surge * 8,
        kneeR: 28 + surge * 10,
        pupilX: 2.9,
        pupilY: 0.45,
        pupilScale: 0.92,
        eyelidTop: 0.24 + surge * 0.06,
        eyelidBot: 0.1 + surge * 0.05,
        eyelidTilt: -10,
        propTilt: surge * 1.3,
        propShift: surge * 2.8 + jitter * 0.75,
        impactEnergy: surge * 0.85,
        speedLines: surge * 0.35,
        alertPulse: 0,
      };
    }

    case 'kick': {
      // 3-act martial cycle (~1.6s period)
      engine.phase += dt * 3.9;
      const tau = Math.PI * 2;
      const currentCycle = Math.floor(engine.phase / tau);
      const u = wrap01(engine.phase);

      let bodyX = -10;
      let bodyY = 0;
      let bodyRot = -3;
      let squashX = 1;
      let squashY = 1;
      let hipL = 16;
      let kneeL = 14;
      let hipR = -18;
      let kneeR = 32;
      let propTilt = 0;
      let impactEnergy = 0;
      let eyelidTop = 0.24;
      let eyelidBot = 0.1;
      let emitKickBurst = false;

      if (u < 0.34) {
        // Act 1: Anticipation coil & chambered high knee
        const t = easeInOutQuad(u / 0.34);
        bodyX = -9 - t * 6.5;
        bodyY = t * 2.4;
        bodyRot = -2 + t * 5;
        squashX = 1 + t * 0.065;
        squashY = 1 / squashX;
        hipL = 14 + t * 6;
        kneeL = 14 + t * 14;
        hipR = -16 - t * 22;
        kneeR = 26 + t * 58; // Deep chamber fold
        eyelidTop = 0.22 + t * 0.14;
      } else if (u < 0.48) {
        // Act 2: Explosive whip kick straight into the vertical ink barrier
        const t = easeOutCubic((u - 0.34) / 0.14);
        bodyX = -15.5 + t * 5.2;
        bodyY = 2.4 - t * 5.2;
        bodyRot = 3 - t * 16.5;
        squashX = 1.06 - t * 0.11;
        squashY = 1 / squashX;
        hipL = 20 + t * 9;
        kneeL = 28 - t * 18;
        hipR = -38 - t * 42; // Whip to -80° horizontal!
        kneeR = 84 - t * 84; // Full razor-straight snap lock
        propTilt = t * 11.5;
        impactEnergy = t;
        eyelidTop = 0.18;
        eyelidBot = 0.16;

        if (u >= 0.41 && currentCycle !== engine.lastKickFiredCycle) {
          engine.lastKickFiredCycle = currentCycle;
          emitKickBurst = true;
        }
      } else if (u < 0.72) {
        // Act 3: Recoil hold & elastic snap-back
        const t = smoothstep(0.48, 0.72, u);
        bodyX = -10.3 - Math.sin(t * Math.PI) * 1.4;
        bodyY = -2.8 + t * 2.8;
        bodyRot = -13.5 + t * 10.5;
        squashX = 0.95 + t * 0.08;
        squashY = 1 / squashX;
        hipL = 29 - t * 13;
        kneeL = 10 + t * 6;
        hipR = -80 + t * 46;
        kneeR = t * 52;
        propTilt = (1 - t) * 8;
        impactEnergy = 1 - t;
        eyelidTop = 0.28 - t * 0.08;
      } else {
        // Recovery back to coiled ready guard
        const t = easeInOutQuad((u - 0.72) / 0.28);
        bodyX = -10.3 + t * 1.3;
        bodyY = 0;
        bodyRot = -3 + t * 1;
        squashX = 1.03 - t * 0.03;
        squashY = 1 / squashX;
        hipL = 16 - t * 2;
        kneeL = 16 - t * 2;
        hipR = -34 + t * 18;
        kneeR = 52 - t * 26;
        propTilt = 0;
        impactEnergy = 0;
      }

      return {
        bodyX,
        bodyY,
        bodyRot,
        bodySkew:
          u < 0.34
            ? 6 * easeInOutQuad(u / 0.34)
            : u < 0.48
              ? 6 - 18 * easeOutCubic((u - 0.34) / 0.14)
              : u < 0.72
                ? -12 * (1 - smoothstep(0.48, 0.72, u))
                : 0,
        squashX,
        squashY,
        hipL,
        kneeL,
        hipR,
        kneeR,
        pupilX: 3.1,
        pupilY: -0.25,
        pupilScale: 0.95,
        eyelidTop,
        eyelidBot,
        eyelidTilt: -11,
        propTilt,
        propShift: 0,
        impactEnergy,
        speedLines: u > 0.34 && u < 0.56 ? 0.65 : 0,
        alertPulse: 0,
        emitKickBurst,
      };
    }

    case 'alert': {
      engine.phase += dt * 5.0;
      const u = wrap01(engine.phase);
      const step = Math.floor(engine.phase / (Math.PI * 2));
      const pop = Math.sin(Math.min(1, u * 2.2) * Math.PI);
      const quickBounce = Math.abs(Math.sin(engine.phase));
      const emitAlertBurst = u > 0.04 && u < 0.14 && step !== engine.lastAlertBurstStep;
      if (emitAlertBurst) {
        engine.lastAlertBurstStep = step;
      }

      const stretch = pop * 0.06;
      const squashY = 1 + stretch;
      const squashX = 1 / squashY;

      return {
        bodyX: 7.5,
        bodyY: -pop * 7.2 - quickBounce * 1.4,
        bodyRot: -2.2 + Math.sin(engine.phase * 0.5) * 2.4,
        bodySkew: Math.sin(engine.phase) * 3,
        squashX,
        squashY,
        hipL: 12 + pop * 8,
        kneeL: 8 + pop * 18,
        hipR: -14 - pop * 8,
        kneeR: 10 + pop * 20,
        pupilX: 0.6 + Math.sin(engine.phase * 1.5) * 0.9,
        pupilY: -0.6,
        pupilScale: 0.82, // Wide startled sclera around tight focused black pupil!
        eyelidTop: -0.06,
        eyelidBot: 0,
        eyelidTilt: 9.5,
        propTilt: Math.sin(engine.phase * 2) * 5.5,
        propShift: pop * 3.8 + quickBounce * 1.8,
        impactEnergy: pop * 0.8,
        speedLines: 0,
        alertPulse: 0.6 + pop * 0.4,
        emitAlertBurst,
      };
    }

    case 'squint': {
      engine.phase += dt * 1.85;
      const p = engine.phase;
      const scan = Math.sin(p);
      // Pause briefly at left and right scan extremes for skeptical editorial read
      const shapedScan = Math.sign(scan) * Math.pow(Math.abs(scan), 0.72);

      return {
        bodyX: 3.5 + shapedScan * 1.6,
        bodyY: 1.6 + Math.sin(p * 2) * 0.65,
        bodyRot: 2.2 + shapedScan * 2.6,
        bodySkew: shapedScan * 3.5,
        squashX: 1.03,
        squashY: 0.97,
        hipL: -4 + shapedScan * 2.5,
        kneeL: 14,
        hipR: 4 - shapedScan * 2.5,
        kneeR: 12,
        pupilX: shapedScan * 4.8,
        pupilY: 0.15,
        pupilScale: 0.86,
        eyelidTop: 0.31, // Razor-sharp asymmetric skeptical slit
        eyelidBot: 0.22,
        eyelidTilt: -9.5,
        propTilt: shapedScan * 2.5,
        propShift: 0,
        impactEnergy: 0,
        speedLines: 0,
        alertPulse: 0,
      };
    }

    case 'celebrate': {
      engine.phase += dt * 4.4;
      const u = wrap01(engine.phase);
      const cycle = Math.floor(engine.phase / (Math.PI * 2));

      // Double-hop choreography inside each cycle
      let bodyY = 0;
      let bodyRot = 0;
      let squashX = 1;
      let squashY = 1;
      let hipL = 8;
      let kneeL = 12;
      let hipR = -8;
      let kneeR = 12;
      let emitCelebrateBurst = false;

      if (u < 0.14) {
        // Anticipation crouch 1
        const t = easeInOutQuad(u / 0.14);
        bodyY = t * 4.2;
        squashX = 1 + t * 0.11;
        squashY = 1 / squashX;
        hipL = 10 + t * 10;
        kneeL = 12 + t * 28;
        hipR = -10 - t * 10;
        kneeR = 12 + t * 28;
        bodyRot = -2 * t;
      } else if (u < 0.44) {
        // Hop 1 (right-tilted joyful jump)
        const t = (u - 0.14) / 0.3;
        const arc = Math.sin(t * Math.PI);
        bodyY = -arc * 16.5;
        bodyRot = 5.5 * arc;
        squashY = 1 + arc * 0.095 - (1 - arc) * 0.05;
        squashX = 1 / squashY;
        hipL = 22 * arc;
        kneeL = 44 * arc;
        hipR = -28 * arc;
        kneeR = 52 * arc;
      } else if (u < 0.56) {
        // Cushioned landing crouch -> anticipation 2
        const t = Math.sin(((u - 0.44) / 0.12) * Math.PI);
        bodyY = t * 4.8;
        squashX = 1 + t * 0.13;
        squashY = 1 / squashX;
        hipL = 14 * t;
        kneeL = 34 * t;
        hipR = -14 * t;
        kneeR = 34 * t;
      } else if (u < 0.9) {
        // Hop 2 (higher exuberant hop + shard confetti burst!)
        const t = (u - 0.56) / 0.34;
        const arc = Math.sin(t * Math.PI);
        bodyY = -arc * 20.5;
        bodyRot = -7 * arc;
        squashY = 1 + arc * 0.11;
        squashX = 1 / squashY;
        hipL = -16 * arc;
        kneeL = 56 * arc;
        hipR = 22 * arc;
        kneeR = 48 * arc;
        if (t > 0.25 && cycle !== engine.lastCelebrateBurstStep) {
          engine.lastCelebrateBurstStep = cycle;
          emitCelebrateBurst = true;
        }
      } else {
        // Elastic landing recovery
        const t = 1 - (u - 0.9) / 0.1;
        bodyY = t * 3.0;
        squashX = 1 + t * 0.08;
        squashY = 1 / squashX;
        hipL = 10 * t;
        kneeL = 20 * t;
        hipR = -10 * t;
        kneeR = 20 * t;
      }

      return {
        bodyX: Math.sin(engine.phase) * 2.2,
        bodyY,
        bodyRot,
        bodySkew: bodyRot * 0.85,
        squashX,
        squashY,
        hipL,
        kneeL,
        hipR,
        kneeR,
        pupilX: Math.sin(engine.phase) * 1.4,
        pupilY: -0.9,
        pupilScale: 1.05,
        eyelidTop: -0.02,
        eyelidBot: 0.24, // Happy sharp raised lower lid!
        eyelidTilt: 4.5,
        propTilt: 0,
        propShift: 0,
        impactEnergy: 0,
        speedLines: 0,
        alertPulse: 0,
        emitCelebrateBurst,
      };
    }

    default: {
      // 'idle' — autonomous Pixar micro-story director (double-take, foot-tap, stretch, inspect)
      engine.phase += dt * 2.1 * Math.min(1.3, boost);
      const p = engine.phase;
      const breath = Math.sin(p);
      const sway = Math.sin(p * 0.5);
      const timeSec = engine.timeMs / 1000;
      const st = engine.idleStory;

      let bodyX = 2.5 + sway * 1.15;
      let bodyY = breath * 1.1;
      let bodyRot = sway * 1.15;
      let bodySkew = sway * 1.4;
      let squashX = 1 - breath * 0.012;
      let squashY = 1 + breath * 0.012;
      let hipL = 2 + sway * 1.2;
      let kneeL = 6 + Math.max(0, breath) * 2.5;
      let hipR = -3 - sway * 1.2;
      let kneeR = 4 + Math.max(0, breath) * 2.5;
      let pupilX = 0.5;
      let pupilY = 0;
      let pupilScale = 1;
      let eyelidTop = 0;
      let eyelidBot = 0;
      let eyelidTilt = 0;

      const blockedAuto =
        engine.impulses.hoverLift > 0.2 ||
        engine.impulses.hopTimer > 0 ||
        engine.impulses.backflipTimer > 0 ||
        engine.impulses.flinchTimer > 0;

      if (st.kind === 'none') {
        if (!blockedAuto && timeSec >= st.nextAt) {
          const choices: Array<Exclude<IdleStoryKind, 'none'>> = [
            'double_take',
            'foot_tap',
            'stretch',
            'inspect',
            'dance',
            'peek',
            'stomp',
          ];
          const picked = choices[Math.floor(nextRand(engine) * choices.length)];
          st.kind = picked;
          st.elapsed = 0;
          st.duration = EMOTE_DURATIONS[picked];
          st.lastTapIdx = -1;
          st.manual = false;
        }
      } else {
        st.elapsed += dt;
        const u = Math.min(1, st.elapsed / Math.max(0.1, st.duration));

        if (st.kind === 'double_take') {
          if (u < 0.34) {
            const t = easeInOutQuad(u / 0.34);
            bodyX -= t * 3.5;
            bodyRot -= t * 6.5;
            bodySkew -= t * 4.5;
            pupilX = 0.5 - t * 4.5;
            eyelidTilt = t * 4;
          } else if (u < 0.48) {
            // Sudden comedic snap-back double-take!
            const t = easeOutCubic((u - 0.34) / 0.14);
            bodyX += -3.5 + t * 8.5;
            bodyY -= Math.sin(t * Math.PI) * 5.2;
            bodyRot += -6.5 + t * 17.5;
            bodySkew += -4.5 + t * 12.5;
            squashY = 1 + Math.sin(t * Math.PI) * 0.08;
            squashX = 1 / squashY;
            pupilX = -4 + t * 7.8;
            pupilY = -0.8;
            pupilScale = 0.8;
            eyelidTop = -0.07;
            eyelidTilt = 10.5;
          } else if (u < 0.78) {
            // Hold comedic beat
            bodyX += 5;
            bodyRot += 11;
            bodySkew += 8;
            pupilX = 3.8;
            pupilY = -0.7;
            pupilScale = 0.84;
            eyelidTop = -0.05;
            eyelidTilt = 9.5;
          } else {
            const t = 1 - easeInOutQuad((u - 0.78) / 0.22);
            bodyX += 5 * t;
            bodyRot += 11 * t;
            bodySkew += 8 * t;
            pupilX = 0.5 + 3.3 * t;
            eyelidTilt = 9.5 * t;
          }
        } else if (st.kind === 'foot_tap') {
          const env = u < 0.15 ? u / 0.15 : u > 0.85 ? (1 - u) / 0.15 : 1;
          bodyX -= env * 2.5;
          bodyRot -= env * 4.5;
          bodySkew -= env * 3;
          hipL += env * 4;
          eyelidTop = 0.24 * env;
          eyelidBot = 0.08 * env;
          eyelidTilt = -6.5 * env;
          pupilX = 2.2 * env;

          if (u >= 0.18 && u <= 0.82) {
            const tapPhase = ((u - 0.18) / 0.64) * 3; // 3 crisp impatient taps
            const tapIdx = Math.floor(tapPhase);
            const tapLocal = tapPhase - tapIdx;
            const lift = Math.sin(tapLocal * Math.PI);
            hipR = -8 - lift * 14;
            kneeR = 10 + lift * 24;
            bodyY += (1 - lift) * 1.1;
            if (tapLocal > 0.82 && tapIdx !== st.lastTapIdx) {
              st.lastTapIdx = tapIdx;
              emitShards(engine, 72, 118, 2, {
                angleMin: -Math.PI * 0.85,
                angleMax: -Math.PI * 0.15,
                speedMin: 26,
                speedMax: 52,
                gravity: 210,
                maxLife: 0.28,
                scaleMin: 0.45,
                scaleMax: 0.72,
              });
            }
          }
        } else if (st.kind === 'stretch') {
          if (u < 0.24) {
            const t = easeInOutQuad(u / 0.24);
            bodyY += t * 4.2;
            squashX = 1 + t * 0.12;
            squashY = 1 / squashX;
            hipL += t * 12;
            kneeL += t * 24;
            hipR -= t * 12;
            kneeR += t * 24;
            eyelidTop = t * 0.35;
          } else if (u < 0.66) {
            const t = Math.sin(((u - 0.24) / 0.42) * Math.PI);
            bodyY -= t * 6.5;
            squashY = 1 + t * 0.13;
            squashX = 1 / squashY;
            bodyRot -= t * 4.5;
            bodySkew -= t * 3;
            eyelidTop = 0.75 * t;
            eyelidBot = 0.24 * t;
            eyelidTilt = 5 * t;
            hipL += -t * 6;
            kneeL = 2;
            hipR += t * 4;
            kneeR = 2;
          } else {
            const t = Math.sin(((u - 0.66) / 0.34) * Math.PI);
            bodyY += t * 2.2;
            squashX = 1 + t * 0.08;
            squashY = 1 / squashX;
          }
        } else if (st.kind === 'inspect') {
          const env = u < 0.2 ? easeInOutQuad(u / 0.2) : u > 0.8 ? 1 - easeInOutQuad((u - 0.8) / 0.2) : 1;
          const scan = Math.sin(((u - 0.2) / 0.6) * Math.PI * 2);
          bodyRot += env * 8.5;
          bodySkew += env * 6.5;
          bodyX += env * 4;
          bodyY += env * 2;
          pupilScale = 1 + env * 0.14;
          pupilX = u > 0.2 && u < 0.8 ? scan * 4.2 : 1.5 * env;
          pupilY = env * 1.4;
          eyelidTop = env * 0.18;
          eyelidTilt = -8 * env;
          hipL += env * 8;
          kneeL += env * 12;
        } else if (st.kind === 'dance') {
          // 4-beat joyful groove with alternating high kicks & sparkles!
          const beatPhase = u * 4;
          const beatIdx = Math.floor(beatPhase);
          const beatLocal = beatPhase - beatIdx;
          const bounce = Math.sin(beatLocal * Math.PI);
          const side = beatIdx % 2 === 0 ? 1 : -1;
          const env = u < 0.08 ? u / 0.08 : u > 0.9 ? (1 - u) / 0.1 : 1;
          bodyX += side * bounce * 5 * env;
          bodyY -= bounce * 8.5 * env;
          bodyRot += side * bounce * 9 * env;
          bodySkew += side * bounce * 9 * env;
          squashY = 1 + (bounce * 0.1 - 0.04) * env;
          squashX = 1 / squashY;
          if (side > 0) {
            hipL = 12 * bounce;
            kneeL = 18 * bounce;
            hipR = -44 * bounce;
            kneeR = 32 * bounce;
          } else {
            hipL = -44 * bounce;
            kneeL = 32 * bounce;
            hipR = 12 * bounce;
            kneeR = 18 * bounce;
          }
          pupilX = side * 2.5 * env;
          pupilY = -0.8 * env;
          pupilScale = 1 + 0.08 * env;
          eyelidBot = 0.28 * env;
          eyelidTilt = 5 * env;
          if ((beatIdx === 1 || beatIdx === 3) && beatLocal > 0.45 && beatIdx !== st.lastTapIdx) {
            st.lastTapIdx = beatIdx;
            emitShards(engine, 60, 22, 4, {
              angleMin: -Math.PI * 0.9,
              angleMax: -Math.PI * 0.1,
              speedMin: 48,
              speedMax: 105,
              gravity: 165,
              maxLife: 0.42,
              scaleMin: 0.62,
              scaleMax: 1.05,
              preferRed: true,
            });
          }
        } else if (st.kind === 'stomp') {
          // Militant double ground-stomp ("L'Assez !")
          eyelidTop = 0.22;
          eyelidBot = 0.12;
          eyelidTilt = -14;
          pupilX = 2.4;
          pupilScale = 0.92;
          if (u < 0.78) {
            const stompPhase = (u / 0.78) * 2;
            const stompIdx = Math.floor(stompPhase);
            const local = stompPhase - stompIdx;
            if (local < 0.55) {
              // High angry leg wind-up
              const t = easeInOutQuad(local / 0.55);
              bodyY -= t * 4.5;
              bodyRot -= t * 6;
              bodySkew -= t * 4;
              hipR = -t * 58;
              kneeR = t * 64;
              hipL = t * 10;
              kneeL = t * 8;
              squashY = 1 + t * 0.07;
              squashX = 1 / squashY;
            } else {
              // SLAM DOWN!
              const slamT = (local - 0.55) / 0.45;
              const impact = Math.sin(slamT * Math.PI);
              bodyY += impact * 5.2;
              bodyRot += impact * 7;
              bodySkew += impact * 6;
              squashX = 1 + impact * 0.22;
              squashY = Math.max(0.8, 1 - impact * 0.2);
              hipR = -58 * (1 - slamT);
              kneeR = 64 * (1 - slamT);
              if (slamT > 0.25 && stompIdx !== st.lastTapIdx) {
                st.lastTapIdx = stompIdx;
                emitShards(engine, 68, 118, 6, {
                  angleMin: -Math.PI * 0.96,
                  angleMax: -Math.PI * 0.04,
                  speedMin: 60,
                  speedMax: 132,
                  gravity: 240,
                  maxLife: 0.36,
                  scaleMin: 0.65,
                  scaleMax: 1.15,
                  preferRed: true,
                });
              }
            }
          } else {
            // Defiant chest-out hold
            const hold = Math.sin(((u - 0.78) / 0.22) * Math.PI);
            bodyRot = -4 * hold;
            bodySkew = -3 * hold;
            squashY = 1 + 0.06 * hold;
            squashX = 1 / squashY;
          }
        } else if (st.kind === 'flying_kick') {
          // Explosive leaping horizontal side-kick
          eyelidTilt = -12;
          pupilX = 3.4;
          if (u < 0.22) {
            const t = easeInOutQuad(u / 0.22);
            bodyY += t * 6;
            bodyX -= t * 4;
            squashX = 1 + t * 0.18;
            squashY = 1 / squashX;
            hipL = t * 18;
            kneeL = t * 38;
            hipR = -t * 28;
            kneeR = t * 58;
          } else if (u < 0.72) {
            const t = (u - 0.22) / 0.5;
            const arc = Math.sin(t * Math.PI);
            const snap = easeOutCubic(Math.min(1, t * 2.2));
            bodyY -= arc * 22;
            bodyX += snap * 9 * arc;
            bodyRot = -20 * snap * arc;
            bodySkew = -12 * snap * arc;
            squashX = 1 - arc * 0.08;
            squashY = 1 / squashX;
            hipR = -84 * snap * arc;
            kneeR = 4;
            hipL = 28 * arc;
            kneeL = 62 * arc;
            if (t >= 0.38 && st.lastTapIdx !== 99) {
              st.lastTapIdx = 99;
              emitShards(engine, 102, 54, 7, {
                angleMin: -Math.PI * 0.45,
                angleMax: Math.PI * 0.32,
                speedMin: 86,
                speedMax: 185,
                gravity: 165,
                maxLife: 0.4,
                scaleMin: 0.7,
                scaleMax: 1.28,
                preferRed: true,
              });
            }
          } else {
            const t = (u - 0.72) / 0.28;
            const impact = Math.sin(t * Math.PI);
            bodyY += impact * 4.5;
            squashX = 1 + impact * 0.18;
            squashY = 1 / squashX;
            hipL = impact * 12;
            kneeL = impact * 28;
            hipR = -impact * 12;
            kneeR = impact * 28;
          }
        } else if (st.kind === 'peek') {
          // Sneaky investigative crouch, scan left/right, then startled pop-up!
          if (u < 0.78) {
            const env = u < 0.18 ? easeInOutQuad(u / 0.18) : 1;
            const scan = Math.sin(((u - 0.18) / 0.6) * Math.PI * 2);
            bodyY += 6.5 * env;
            bodyX += scan * 4.5 * env;
            bodyRot = scan * 6 * env;
            bodySkew = scan * 5 * env;
            squashX = 1 + 0.18 * env;
            squashY = Math.max(0.82, 1 - 0.18 * env);
            hipL = 22 * env;
            kneeL = 42 * env;
            hipR = -22 * env;
            kneeR = 42 * env;
            eyelidTop = 0.34 * env;
            eyelidBot = 0.18 * env;
            eyelidTilt = -10 * env;
            pupilX = scan * 5.2 * env;
            pupilScale = 0.86;
          } else {
            const t = (u - 0.78) / 0.22;
            const pop = Math.sin(t * Math.PI);
            bodyY -= pop * 7.5;
            squashY = 1 + pop * 0.12;
            squashX = 1 / squashY;
            eyelidTop = -0.06;
            eyelidTilt = 9 * pop;
            pupilScale = 0.8;
            if (st.lastTapIdx !== 77) {
              st.lastTapIdx = 77;
              emitShards(engine, 60, 24, 3, {
                angleMin: -Math.PI * 0.9,
                angleMax: -Math.PI * 0.1,
                speedMin: 40,
                speedMax: 84,
                gravity: 130,
                maxLife: 0.32,
                scaleMin: 0.55,
                scaleMax: 0.9,
                preferRed: true,
              });
            }
          }
        }

        if (u >= 1) {
          st.kind = 'none';
          st.elapsed = 0;
          st.manual = false;
          st.nextAt = timeSec + 3.8 + nextRand(engine) * 3.4;
        }
      }

      return {
        bodyX,
        bodyY,
        bodyRot,
        bodySkew,
        squashX,
        squashY,
        hipL,
        kneeL,
        hipR,
        kneeR,
        pupilX,
        pupilY,
        pupilScale,
        eyelidTop,
        eyelidBot,
        eyelidTilt,
        propTilt: 0,
        propShift: 0,
        impactEnergy: 0,
        speedLines: 0,
        alertPulse: 0,
      };
    }
  }
}

/**
 * Crisp static signature pose for `prefers-reduced-motion: reduce`.
 * Every mode reads unmistakably even frozen in a single printed frame.
 */
export function getStaticSignaturePose(mode: WalkerMode): PoseTarget {
  const base: PoseTarget = {
    bodyX: 2.5,
    bodyY: 0,
    bodyRot: 0,
    bodySkew: 0,
    squashX: 1,
    squashY: 1,
    hipL: 2,
    kneeL: 6,
    hipR: -3,
    kneeR: 4,
    pupilX: 0.5,
    pupilY: 0,
    pupilScale: 1,
    eyelidTop: 0,
    eyelidBot: 0,
    eyelidTilt: 0,
    propTilt: 0,
    propShift: 0,
    impactEnergy: 0,
    speedLines: 0,
    alertPulse: 0,
  };

  switch (mode) {
    case 'walk':
      return {
        ...base,
        bodyY: -1.8,
        bodyRot: 3.5,
        hipL: 18,
        kneeL: 18,
        hipR: -20,
        kneeR: 8,
        pupilX: 1.5,
      };
    case 'sprint':
      return {
        ...base,
        bodyX: -3.5,
        bodyY: -5.5,
        bodyRot: 15,
        hipL: 34,
        kneeL: 48,
        hipR: -38,
        kneeR: 28,
        pupilX: 2.8,
        eyelidTop: 0.22,
        speedLines: 0.85,
      };
    case 'push':
      return {
        ...base,
        bodyX: -5,
        bodyY: 1.2,
        bodyRot: 13.5,
        hipL: 29,
        kneeL: 12,
        hipR: -25,
        kneeR: 32,
        pupilX: 2.9,
        pupilY: 0.4,
        eyelidTop: 0.25,
        eyelidBot: 0.12,
        propShift: 1.5,
      };
    case 'kick':
      return {
        ...base,
        bodyX: -10.5,
        bodyY: -2.2,
        bodyRot: -12.5,
        hipL: 26,
        kneeL: 12,
        hipR: -78,
        kneeR: 0,
        pupilX: 3.1,
        eyelidTop: 0.2,
        eyelidBot: 0.14,
        propTilt: 8,
        impactEnergy: 0.8,
      };
    case 'alert':
      return {
        ...base,
        bodyX: 7.5,
        bodyY: -2.5,
        bodyRot: -1.5,
        hipL: 14,
        kneeL: 14,
        hipR: -15,
        kneeR: 16,
        pupilScale: 0.82,
        eyelidTop: -0.05,
        alertPulse: 1,
        propShift: 1.8,
      };
    case 'squint':
      return {
        ...base,
        bodyX: 3.5,
        bodyY: 1.4,
        bodyRot: 2.2,
        hipL: -4,
        kneeL: 14,
        hipR: 4,
        kneeR: 12,
        pupilX: -1.2,
        pupilScale: 0.86,
        eyelidTop: 0.31,
        eyelidBot: 0.22,
      };
    case 'celebrate':
      return {
        ...base,
        bodyY: -10,
        bodyRot: -4.5,
        squashX: 0.96,
        squashY: 1.04,
        hipL: -14,
        kneeL: 46,
        hipR: 18,
        kneeR: 42,
        pupilY: -0.8,
        eyelidBot: 0.24,
      };
    default:
      return base;
  }
}
