import { Canvas, useFrame } from "@react-three/fiber";
import { useMemo, useRef, useState, useEffect } from "react";
import * as THREE from "three";

const PARTICLE_COUNT = 2000;
const X_RANGE = 16;
const Y_MIN = -4;
const Y_MAX = 4;
const Z_RANGE = 8;
const DRIFT_SPEED = 0.8;
const NOISE_SCALE = 0.2;
const NOISE_SPEED = 0.2;
const NOISE_AMPLITUDE = 0.6;

// Cheap 3D-ish pseudo-noise
function noise3(x, y, z, t) {
  return (
    Math.sin(x * 1.3 + t * 1.1) * Math.cos(y * 0.9 - t * 0.7) +
    Math.sin(y * 1.7 - t * 0.5 + x * 0.3) * Math.cos(z * 1.1 + t * 0.9) +
    Math.sin(z * 1.5 + t * 0.6) * Math.cos(x * 0.7 - t * 1.2)
  ) / 3;
}

function Particles() {
  const points = useRef(null);
  const material = useRef(null);
  const elapsed = useRef(0);

  const { positions, seeds, baseSizes } = useMemo(() => {
    const positions = new Float32Array(PARTICLE_COUNT * 3);
    const seeds = new Float32Array(PARTICLE_COUNT);
    const baseSizes = new Float32Array(PARTICLE_COUNT);

    for (let i = 0; i < PARTICLE_COUNT; i++) {
      positions[i * 3] = (Math.random() - 0.5) * X_RANGE;
      
      // Dense at bottom
      const t = Math.pow(Math.random(), 3);
      positions[i * 3 + 1] = Y_MIN + t * (Y_MAX - Y_MIN);
      
      positions[i * 3 + 2] = (Math.random() - 0.5) * Z_RANGE;
      seeds[i] = Math.random() * Math.PI * 2;
      
      // Smaller particles for embers
      baseSizes[i] = 0.2 + Math.random() * 0.4;
    }

    return { positions, seeds, baseSizes };
  }, []);

  const sizes = useMemo(() => baseSizes.slice(), [baseSizes]);

  useFrame((state, delta) => {
    const pos = points.current?.geometry.attributes.position;
    const sizeAttr = points.current?.geometry.attributes.size;
    if (!pos) return;

    elapsed.current += delta;
    const t = elapsed.current;
    const dt = Math.min(delta, 0.05);

    // Subtle repel from mouse (parallax)
    const mouseX = (state.pointer.x * state.viewport.width) / 2;
    const mouseY = (state.pointer.y * state.viewport.height) / 2;

    for (let i = 0; i < PARTICLE_COUNT; i++) {
      const idx = i * 3;
      const x = pos.array[idx];
      const y = pos.array[idx + 1];
      const z = pos.array[idx + 2];
      const seed = seeds[i];

      // Base upward drift
      pos.array[idx + 1] += DRIFT_SPEED * dt;

      // Swirling ember motion
      const n1 = noise3(x * NOISE_SCALE, y * NOISE_SCALE, z * NOISE_SCALE, t * NOISE_SPEED + seed);
      const n2 = noise3(y * NOISE_SCALE, z * NOISE_SCALE, x * NOISE_SCALE, t * NOISE_SPEED + seed + 1.7);
      
      pos.array[idx] += n1 * NOISE_AMPLITUDE * dt;
      pos.array[idx + 2] += n2 * NOISE_AMPLITUDE * dt;

      // Subtle mouse interaction
      const dx = x - mouseX;
      const dy = y - mouseY;
      const distSq = dx * dx + dy * dy;
      
      if (distSq < 4.0 && distSq > 1e-6) {
        const dist = Math.sqrt(distSq);
        const falloff = 1 - dist / 2.0;
        const eased = falloff * falloff;
        
        // push away
        pos.array[idx] += (dx / dist) * eased * 0.8 * dt;
        pos.array[idx + 1] += (dy / dist) * eased * 0.8 * dt;
        
        if (sizeAttr) sizeAttr.array[i] = baseSizes[i] * (1 + eased * 1.5);
      } else if (sizeAttr) {
        sizeAttr.array[i] += (baseSizes[i] - sizeAttr.array[i]) * Math.min(1, dt * 4);
      }

      // Recycle at bottom when they reach the top
      if (pos.array[idx + 1] > Y_MAX) {
        pos.array[idx] = (Math.random() - 0.5) * X_RANGE;
        pos.array[idx + 1] = Y_MIN - Math.random() * 0.5;
        pos.array[idx + 2] = (Math.random() - 0.5) * Z_RANGE;
        if (sizeAttr) sizeAttr.array[i] = baseSizes[i];
      }
    }

    pos.needsUpdate = true;
    if (sizeAttr) sizeAttr.needsUpdate = true;
  });

  return (
    <points ref={points}>
      <bufferGeometry>
        <bufferAttribute
          attach="attributes-position"
          count={positions.length / 3}
          array={positions}
          itemSize={3}
        />
        <bufferAttribute
          attach="attributes-size"
          count={sizes.length}
          array={sizes}
          itemSize={1}
        />
      </bufferGeometry>

      <pointsMaterial
        ref={material}
        color="#ff2d6f" 
        size={0.012}
        sizeAttenuation
        transparent
        opacity={0.4}
        blending={THREE.AdditiveBlending}
        depthWrite={false}
      />
    </points>
  );
}

export default function FooterParticles() {
  const [mounted, setMounted] = useState(false);

  useEffect(() => {
    setMounted(true);
  }, []);

  if (!mounted) return null;

  return (
    <Canvas
      camera={{ position: [0, 0, 5], fov: 75 }}
      style={{ width: "100%", height: "100%" }}
      dpr={[1, 2]}
      gl={{ antialias: false, alpha: true }}
    >
      <Particles />
    </Canvas>
  );
}
