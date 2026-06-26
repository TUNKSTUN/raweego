import React, { useEffect, useRef } from "react";

const BLOB_SIZES = [1.0, 0.8, 0.7, 0.5, 0.45, 0.35, 0.2];
const BASE_R = 120;
const SWIRL_SPEED = 0.002; // Slower swirl
const VERTICAL_SPEED = 0.4; // Slower vertical circulation
const EDGE_RADIUS = 300;
const WAIST_RADIUS = 80;

function noise(t) {
  return Math.sin(t) * 0.5 + Math.sin(t * 2.1) * 0.25 + Math.sin(t * 4.3) * 0.125;
}

function drawSmoothPolygon(points) {
  if (!points || points.length === 0) return "";
  let d = `M ${points[0].x.toFixed(2)},${points[0].y.toFixed(2)} `;
  let len = points.length;
  for (let i = 0; i < len; i++) {
    let p0 = points[(i - 1 + len) % len];
    let p1 = points[i];
    let p2 = points[(i + 1) % len];
    let p3 = points[(i + 2) % len];
    
    let cp1x = p1.x + (p2.x - p0.x) / 6;
    let cp1y = p1.y + (p2.y - p0.y) / 6;
    let cp2x = p2.x - (p3.x - p1.x) / 6;
    let cp2y = p2.y - (p3.y - p1.y) / 6;
    
    d += `C ${cp1x.toFixed(2)},${cp1y.toFixed(2)} ${cp2x.toFixed(2)},${cp2y.toFixed(2)} ${p2.x.toFixed(2)},${p2.y.toFixed(2)} `;
  }
  return d + "Z ";
}

export default function FluidHourglass() {
  const containerRef = useRef(null);
  const pathRef = useRef(null);
  const rafRef = useRef(null);
  const blobsRef = useRef([]);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    let width = container.clientWidth;
    let height = container.clientHeight;

    function hourglassRadius(y) {
      let yMax = height / 2;
      let t = Math.abs(y) / (yMax || 1);
      let eased = Math.pow(Math.min(1, t), 0.8);
      return WAIST_RADIUS + (EDGE_RADIUS - WAIST_RADIUS) * eased;
    }

    const setupBlobs = () => {
      let blobs = [];
      for (let i = 0; i < BLOB_SIZES.length; i++) {
        blobs.push({
          id: i,
          x: (Math.random() - 0.5) * EDGE_RADIUS * 1.5,
          y: (Math.random() - 0.5) * height,
          z: (Math.random() - 0.5) * EDGE_RADIUS * 1.5,
          vx: 0, vy: 0, vz: 0,
          baseR: BASE_R * BLOB_SIZES[i],
          r: BASE_R * BLOB_SIZES[i],
          targetR: BASE_R * BLOB_SIZES[i],
          phase: Math.random() * Math.PI * 2,
          seed: Math.random() * 1000,
          direction: Math.random() > 0.5 ? 1 : -1
        });
      }
      blobsRef.current = blobs;
    };
    setupBlobs();

    const resizeObserver = new ResizeObserver((entries) => {
      width = entries[0].contentRect.width;
      height = entries[0].contentRect.height;
    });
    resizeObserver.observe(container);

    let time = 0;
    const tick = () => {
      time += 0.0015; // Even slower time evolution
      let blobs = blobsRef.current;

      // 1. Swirl & Vertical Circulation
      for (let b of blobs) {
        // Slow Swirl around Y axis
        b.vx += -b.z * SWIRL_SPEED;
        b.vz += b.x * SWIRL_SPEED;
        
        // Flow towards the waist
        let yMax = height / 2;
        let distFromWaist = Math.abs(b.y) / (yMax || 1);
        let speedup = 0.6 + 0.8 * (1 - distFromWaist);
        b.vy += b.direction * speedup * VERTICAL_SPEED;
        
        // 3D Hourglass Constraint
        let allowedR = hourglassRadius(b.y);
        let distXZ = Math.hypot(b.x, b.z) || 1;
        if (distXZ > allowedR) {
          let inwardPull = (distXZ - allowedR) * 0.02; // soft constraint
          b.vx -= (b.x / distXZ) * inwardPull;
          b.vz -= (b.z / distXZ) * inwardPull;
        }
      }

      // 2. 3D Volumetric Physics (Repulsion & Pressure Exchange)
      for (let i = 0; i < blobs.length; i++) {
        for (let j = i + 1; j < blobs.length; j++) {
          let b1 = blobs[i]; 
          let b2 = blobs[j];
          let dx = b1.x - b2.x; 
          let dy = b1.y - b2.y; 
          let dz = b1.z - b2.z;
          let d2 = dx * dx + dy * dy + dz * dz;
          let dist = Math.sqrt(d2) || 1;
          
          // Pressure Exchange
          let influence = Math.exp(-d2 / (180 * 180));
          let pressure = (b1.r - b2.r) * influence * 0.003;
          b1.targetR -= pressure; 
          b2.targetR += pressure;

          // Soft Repulsion (prevents 3D center overlap)
          let gap = 12;
          let targetDist = b1.targetR + b2.targetR + gap;
          if (dist < targetDist) {
            let overlap = targetDist - dist;
            let force = overlap * 0.015;
            b1.vx += (dx / dist) * force; 
            b1.vy += (dy / dist) * force; 
            b1.vz += (dz / dist) * force;
            
            b2.vx -= (dx / dist) * force; 
            b2.vy -= (dy / dist) * force; 
            b2.vz -= (dz / dist) * force;
          }
        }
      }

      // 3. Integrate & Recycle
      for (let b of blobs) {
        b.vx *= 0.92; 
        b.vy *= 0.92; 
        b.vz *= 0.92;
        b.x += b.vx; 
        b.y += b.vy; 
        b.z += b.vz;
        
        // Restore target radius towards base volume (slower)
        b.targetR += (b.baseR - b.targetR) * 0.002;
        b.r += (b.targetR - b.r) * 0.02;
        
        let yMax = height / 2;
        if (b.direction > 0 && b.y > yMax + b.r) {
          b.y = -yMax - b.r;
          b.x = (Math.random() - 0.5) * EDGE_RADIUS;
          b.z = (Math.random() - 0.5) * EDGE_RADIUS;
        } else if (b.direction < 0 && b.y < -yMax - b.r) {
          b.y = yMax + b.r;
          b.x = (Math.random() - 0.5) * EDGE_RADIUS;
          b.z = (Math.random() - 0.5) * EDGE_RADIUS;
        }
      }

      // 4. SVG Rendering (Screen-Space Projection + SDF Denting)
      let svgPath = "";
      
      // Sort back-to-front (smaller Z is deeper in screen)
      let sortedBlobs = [...blobs].sort((a, b) => a.z - b.z);

      for (let b of sortedBlobs) {
        // Project 3D to 2D
        // Shift center to the right side (75% of screen width)
        let cx = (width * 0.75) + b.x;
        let cy = height / 2 - b.y; // screen Y is inverted
        
        // Depth-based scaling (faux perspective)
        let depthScale = 1.0 + (b.z / 800); 
        let screenR = b.r * Math.max(0.5, depthScale);

        let pts = [];
        for (let i = 0; i < 24; i++) {
          let angle = (i / 24) * Math.PI * 2;
          let n = noise(time * 0.4 + angle + b.seed);
          let rLocal = screenR * (1 + n * 0.08);
          
          let px = cx + Math.cos(angle) * rLocal;
          let py = cy + Math.sin(angle) * rLocal;

          // SDF Deformation (dent inward when passing near other blobs)
          for (let other of blobs) {
            if (other.id === b.id) continue;
            let ox = (width * 0.75) + other.x;
            let oy = height / 2 - other.y;
            
            let dx2 = px - ox; 
            let dy2 = py - oy;
            let dist2 = Math.hypot(dx2, dy2) || 1;
            
            // Influence falls off exponentially based on the other blob's size
            let otherScreenR = other.r * Math.max(0.5, 1.0 + (other.z / 800));
            let sigma = otherScreenR * 1.6;
            let influence = Math.exp(-(dist2 * dist2) / (sigma * sigma));
            let strength = otherScreenR * 0.5;
            
            // Push vertex AWAY from the other blob's center (creating a dent)
            px += (dx2 / dist2) * influence * strength;
            py += (dy2 / dist2) * influence * strength;
          }

          pts.push({ x: px, y: py });
        }
        
        svgPath += drawSmoothPolygon(pts);
      }

      if (pathRef.current) {
        pathRef.current.setAttribute("d", svgPath);
      }

      rafRef.current = requestAnimationFrame(tick);
    };

    rafRef.current = requestAnimationFrame(tick);

    return () => {
      cancelAnimationFrame(rafRef.current);
      resizeObserver.disconnect();
    };
  }, []);

  return (
    <div
      ref={containerRef}
      style={{
        position: "absolute",
        inset: 0,
        overflow: "hidden",
        pointerEvents: "none",
        zIndex: 0
      }}
    >
      <svg
        style={{ width: "100%", height: "100%", display: "block", filter: "drop-shadow(0px 10px 30px rgba(255, 51, 102, 0.3))" }}
      >
        <path ref={pathRef} fill="#FF3366" />
      </svg>
    </div>
  );
}
