import { Canvas, useFrame } from "@react-three/fiber";
import { useMemo, useRef, useState, useEffect } from "react";
import * as THREE from "three";

const PARTICLE_COUNT = 55000;
const TRAIL_COUNT = 4;
const Y_MIN = -8;
const Y_MAX = 8;
const Y_MID = 0;
const EDGE_RADIUS = 4.2;
const WAIST_RADIUS = 0.35;
const CENTER_X = 4.5;
const RISE_SPEED = 0.12;
const SWIRL_SPEED = 0.18;
const SWIRL_SPEED_VARIANCE = 0.12;
const INWARD_PULL = 0.5;
const WOBBLE_AMPLITUDE = 0.06;
const WOBBLE_SPEED = 0.25;
const MOUSE_INFLUENCE_RADIUS = 2.2;
const MOUSE_SWIRL_BOOST = 0.6;
const WAVE_SPEED = 3.0;
const WAVE_LIFETIME = 2.4;
const WAVE_WIDTH = 1.4;
const WAVE_STRENGTH = 0.22;
const WAVE_TRIGGER_DIST = 0.35;
const MAX_WAVES = 6;

// Color palette — pinks, magentas, crimsons, warm whites
// Stored as [r, g, b] in linear (0–1) space
const COLOR_PALETTE = [
  [1.0, 0.18, 0.44], // #ff2d70 — hot pink (base)
  [1.0, 0.08, 0.3], // #ff1550 — deep crimson-pink
  [1.0, 0.35, 0.6], // #ff5999 — soft rose
  [0.85, 0.05, 0.55], // #d90d8c — magenta
  [1.0, 0.55, 0.75], // #ff8cbf — pastel blush
  [1.0, 0.8, 0.88], // #ffccdf — near white-pink (flare highlight)
  [0.7, 0.02, 0.35], // #b30559 — dark wine
];

function hourglassRadius(y) {
  const t = Math.abs(y - Y_MID) / (Y_MAX - Y_MID);
  const eased = Math.pow(t, 0.8);
  return WAIST_RADIUS + (EDGE_RADIUS - WAIST_RADIUS) * eased;
}

function randomY() {
  return Y_MIN + Math.random() * (Y_MAX - Y_MIN);
}

function Particles() {
  const points = useRef(null);
  const material = useRef(null);
  const trailPointsRefs = useRef([]);
  const trailMaterialRefs = useRef([]);
  const elapsed = useRef(0);

  const lastMouseWorld = useRef({ x: CENTER_X, y: 0 });
  const waves = useRef([]);

  const {
    positions,
    colors,
    radiusOffset,
    angularSpeed,
    seed,
    direction,
    currentRadii,
    currentAngles,
    flickerSeed,
    flickerSpeed,
    colorIndex,
  } = useMemo(() => {
    const positions = new Float32Array(PARTICLE_COUNT * 5);
    const colors = new Float32Array(PARTICLE_COUNT * 3); // live vertex colors
    const radiusOffset = new Float32Array(PARTICLE_COUNT);
    const angularSpeed = new Float32Array(PARTICLE_COUNT);
    const seed = new Float32Array(PARTICLE_COUNT);
    const direction = new Float32Array(PARTICLE_COUNT);
    const currentRadii = new Float32Array(PARTICLE_COUNT);
    const currentAngles = new Float32Array(PARTICLE_COUNT);
    // Per-particle flicker params
    const flickerSeed = new Float32Array(PARTICLE_COUNT); // phase offset
    const flickerSpeed = new Float32Array(PARTICLE_COUNT); // Hz
    const colorIndex = new Uint8Array(PARTICLE_COUNT); // which palette entry

    for (let i = 0; i < PARTICLE_COUNT; i++) {
      const y = randomY();
      const a = Math.random() * Math.PI * 2;
      const rTarget = hourglassRadius(y);
      const rJitter = (Math.random() - 0.5) * 1.0;
      const r = Math.max(0.03, rTarget + rJitter);

      positions[i * 3] = CENTER_X + Math.cos(a) * r;
      positions[i * 3 + 1] = y;
      positions[i * 3 + 2] = Math.sin(a) * r;

      // Assign a random palette color with slight per-particle hue nudge
      const ci = Math.floor(Math.random() * COLOR_PALETTE.length);
      colorIndex[i] = ci;
      const [pr, pg, pb] = COLOR_PALETTE[ci];
      // tiny jitter so particles of the same "slot" still look varied
      const jitter = () => (Math.random() - 0.5) * 0.08;
      colors[i * 3] = Math.min(1, Math.max(0, pr + jitter()));
      colors[i * 3 + 1] = Math.min(1, Math.max(0, pg + jitter()));
      colors[i * 3 + 2] = Math.min(1, Math.max(0, pb + jitter()));

      flickerSeed[i] = Math.random() * Math.PI * 2;
      // most particles flicker slowly; a fraction flicker fast (spark-like)
      flickerSpeed[i] =
        Math.random() < 0.15
          ? 4.0 + Math.random() * 8.0 // fast sparks
          : 0.4 + Math.random() * 1.2; // slow breathe

      radiusOffset[i] = rJitter;
      angularSpeed[i] =
        (SWIRL_SPEED + Math.random() * SWIRL_SPEED_VARIANCE) *
        (1.8 - Math.min(1.4, r / EDGE_RADIUS));
      seed[i] = Math.random() * Math.PI * 2;
      direction[i] = y < Y_MID ? 1 : -1;
      currentRadii[i] = r;
      currentAngles[i] = a;
    }

    return {
      positions,
      colors,
      radiusOffset,
      angularSpeed,
      seed,
      direction,
      currentRadii,
      currentAngles,
      flickerSeed,
      flickerSpeed,
      colorIndex,
    };
  }, []);

  const trailBuffers = useMemo(() => {
    return new Array(TRAIL_COUNT).fill(null).map(() => positions.slice());
  }, [positions]);

  // Separate color buffers for trails (static snapshot — trails don't need live flicker)
  const trailColorBuffers = useMemo(() => {
    return new Array(TRAIL_COUNT).fill(null).map(() => colors.slice());
  }, [colors]);

  const trailWriteIndex = useRef(0);
  const trailUpdateAccum = useRef(0);

  useFrame((state, delta) => {
    const pos = points.current?.geometry.attributes.position;
    const col = points.current?.geometry.attributes.color;
    if (!pos || !col) return;

    const dt = Math.min(delta, 0.03);
    elapsed.current += dt;
    const t = elapsed.current;

    const mouseX = (state.pointer.x * state.viewport.width) / 2;
    const mouseY = (state.pointer.y * state.viewport.height) / 2;

    const dMouseX = mouseX - lastMouseWorld.current.x;
    const dMouseY = mouseY - lastMouseWorld.current.y;
    if (
      dMouseX * dMouseX + dMouseY * dMouseY >
      WAVE_TRIGGER_DIST * WAVE_TRIGGER_DIST
    ) {
      waves.current.push({ x: mouseX, y: mouseY, born: t });
      if (waves.current.length > MAX_WAVES) waves.current.shift();
      lastMouseWorld.current.x = mouseX;
      lastMouseWorld.current.y = mouseY;
    }
    if (waves.current.length > 0) {
      waves.current = waves.current.filter((w) => t - w.born < WAVE_LIFETIME);
    }
    const activeWaves = waves.current;

    for (let i = 0; i < PARTICLE_COUNT; i++) {
      const idx = i * 3;
      let y = pos.array[idx + 1];

      const distFromWaist = Math.abs(y - Y_MID) / (Y_MAX - Y_MID);
      const speedup = 0.6 + 0.8 * (1 - distFromWaist);
      y += direction[i] * RISE_SPEED * dt * speedup;
      pos.array[idx + 1] = y;

      const targetRadius = Math.max(0.03, hourglassRadius(y) + radiusOffset[i]);

      let r = currentRadii[i];
      let a = currentAngles[i];

      r += (targetRadius - r) * Math.min(1, INWARD_PULL * dt);
      r += Math.sin(t * WOBBLE_SPEED + seed[i]) * WOBBLE_AMPLITUDE * dt;
      r = Math.max(0.02, r);
      a += angularSpeed[i] * dt;

      const worldX = CENTER_X + Math.cos(a) * r;
      const dx = worldX - mouseX;
      const dy = y - mouseY;
      const distSq = dx * dx + dy * dy;
      if (
        distSq < MOUSE_INFLUENCE_RADIUS * MOUSE_INFLUENCE_RADIUS &&
        distSq > 1e-6
      ) {
        const dist = Math.sqrt(distSq);
        const falloff = 1 - dist / MOUSE_INFLUENCE_RADIUS;
        a += falloff * falloff * MOUSE_SWIRL_BOOST * dt;
      }

      if (activeWaves.length > 0) {
        for (let w = 0; w < activeWaves.length; w++) {
          const wave = activeWaves[w];
          const age = t - wave.born;
          const waveFront = age * WAVE_SPEED;
          const wdx = worldX - wave.x;
          const wdy = y - wave.y;
          const particleDist = Math.sqrt(wdx * wdx + wdy * wdy + 1e-6);
          const band = particleDist - waveFront;
          if (Math.abs(band) < WAVE_WIDTH) {
            const lifeFade = 1 - age / WAVE_LIFETIME;
            const bandFade = 1 - Math.abs(band) / WAVE_WIDTH;
            const pulse = Math.sin((band / WAVE_WIDTH) * Math.PI * 0.5);
            const push = pulse * bandFade * lifeFade * lifeFade * WAVE_STRENGTH;
            r += push;
            a += push * 0.15;
          }
        }
        r = Math.max(0.02, r);
      }

      currentRadii[i] = r;
      currentAngles[i] = a;

      pos.array[idx] = CENTER_X + Math.cos(a) * r;
      pos.array[idx + 2] = Math.sin(a) * r;

      // ── Per-particle flicker ──────────────────────────────────
      // Sinusoidal brightness modulation. Fast-flicker particles
      // occasionally dip near zero (spark out then relight).
      const flickerRaw = Math.sin(t * flickerSpeed[i] + flickerSeed[i]);
      // remap [-1,1] → [0,1], bias toward bright so field stays vivid
      const flickerAmt = 0.55 + 0.45 * flickerRaw;

      const [pr, pg, pb] = COLOR_PALETTE[colorIndex[i]];
      // Shift hue slightly over time per particle (very slow drift)
      const hueDrift = Math.sin(t * 0.08 + flickerSeed[i]) * 0.12;
      col.array[idx] = Math.min(1, Math.max(0, (pr + hueDrift) * flickerAmt));
      col.array[idx + 1] = Math.min(1, Math.max(0, pg * flickerAmt));
      col.array[idx + 2] = Math.min(
        1,
        Math.max(0, (pb + hueDrift * 0.5) * flickerAmt),
      );

      // Recycle
      if (direction[i] > 0 && y > Y_MID + 0.15) {
        const newY = Y_MIN + Math.random() * 0.6;
        const newAngle = Math.random() * Math.PI * 2;
        const newR = Math.max(0.03, hourglassRadius(newY) + radiusOffset[i]);
        currentAngles[i] = newAngle;
        currentRadii[i] = newR;
        pos.array[idx] = CENTER_X + Math.cos(newAngle) * newR;
        pos.array[idx + 1] = newY;
        pos.array[idx + 2] = Math.sin(newAngle) * newR;
      } else if (direction[i] < 0 && y < Y_MID - 0.15) {
        const newY = Y_MAX - Math.random() * 0.6;
        const newAngle = Math.random() * Math.PI * 2;
        const newR = Math.max(0.03, hourglassRadius(newY) + radiusOffset[i]);
        currentAngles[i] = newAngle;
        currentRadii[i] = newR;
        pos.array[idx] = CENTER_X + Math.cos(newAngle) * newR;
        pos.array[idx + 1] = newY;
        pos.array[idx + 2] = Math.sin(newAngle) * newR;
      }
    }

    pos.needsUpdate = true;
    col.needsUpdate = true;

    // Trail updates
    trailUpdateAccum.current += dt;
    if (trailUpdateAccum.current > 0.045 && TRAIL_COUNT > 0) {
      trailUpdateAccum.current = 0;
      const writeIdx = trailWriteIndex.current % TRAIL_COUNT;
      trailBuffers[writeIdx].set(pos.array);
      trailColorBuffers[writeIdx].set(col.array);
      trailWriteIndex.current += 1;

      for (let layer = 0; layer < TRAIL_COUNT; layer++) {
        const trailPos =
          trailPointsRefs.current[layer]?.geometry?.attributes?.position;
        const trailCol =
          trailPointsRefs.current[layer]?.geometry?.attributes?.color;
        if (trailPos && trailCol) {
          const bufIdx =
            (trailWriteIndex.current - 1 - layer + TRAIL_COUNT * 4) %
            TRAIL_COUNT;
          trailPos.array.set(trailBuffers[bufIdx]);
          trailCol.array.set(trailColorBuffers[bufIdx]);
          trailPos.needsUpdate = true;
          trailCol.needsUpdate = true;
        }
      }
    }

    // Reveal animation
    const revealFactor = Math.min(1, t / 2.0);
    const easeReveal = 1 - Math.pow(1 - revealFactor, 3);

    if (points.current) {
      const s = 0.95 + easeReveal * 0.05;
      points.current.scale.set(s, s, s);
      points.current.rotation.y = (1 - easeReveal) * 0.4;
    }
    if (material.current) {
      const targetOpacity = 0.55 + Math.sin(t * 0.3) * 0.05;
      material.current.opacity = targetOpacity * easeReveal;
    }

    for (let layer = 0; layer < TRAIL_COUNT; layer++) {
      const mat = trailMaterialRefs.current[layer];
      if (mat) {
        const layerFade = 1 - layer / (TRAIL_COUNT + 1);
        mat.opacity = 0.16 * layerFade * easeReveal;
        if (points.current && trailPointsRefs.current[layer]) {
          const s = points.current.scale.x;
          trailPointsRefs.current[layer].scale.set(s, s, s);
          trailPointsRefs.current[layer].rotation.y = points.current.rotation.y;
        }
      }
    }
  });

  return (
    <>
      {new Array(TRAIL_COUNT).fill(null).map((_, layer) => (
        <points
          key={`trail-${layer}`}
          ref={(el) => (trailPointsRefs.current[layer] = el)}
        >
          <bufferGeometry>
            <bufferAttribute
              attach="attributes-position"
              count={trailBuffers[layer].length / 3}
              array={trailBuffers[layer]}
              itemSize={3}
            />
            <bufferAttribute
              attach="attributes-color"
              count={trailColorBuffers[layer].length / 3}
              array={trailColorBuffers[layer]}
              itemSize={3}
            />
          </bufferGeometry>
          <pointsMaterial
            ref={(el) => (trailMaterialRefs.current[layer] = el)}
            size={0.012}
            sizeAttenuation
            transparent
            opacity={0}
            vertexColors
            blending={THREE.AdditiveBlending}
            depthWrite={false}
          />
        </points>
      ))}

      <points ref={points}>
        <bufferGeometry>
          <bufferAttribute
            attach="attributes-position"
            count={positions.length / 3}
            array={positions}
            itemSize={3}
          />
          <bufferAttribute
            attach="attributes-color"
            count={colors.length / 3}
            array={colors}
            itemSize={3}
          />
        </bufferGeometry>
        <pointsMaterial
          ref={material}
          size={0.012}
          sizeAttenuation
          transparent
          opacity={0.55}
          vertexColors
          blending={THREE.AdditiveBlending}
          depthWrite={false}
        />
      </points>
    </>
  );
}

export default function ParticleField() {
  const [mounted, setMounted] = useState(false);
  useEffect(() => {
    setMounted(true);
  }, []);
  if (!mounted) return null;

  return (
    <Canvas
      camera={{ position: [0, 0, 12], fov: 60 }}
      style={{ width: "100%", height: "100%" }}
      dpr={[1, 2]}
      gl={{ antialias: false, alpha: true }}
    >
      <Particles />
    </Canvas>
  );
}
