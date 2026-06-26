import React, { useEffect, useRef } from "react";

const BLOB_SIZES = [1.0, 0.85, 0.7, 0.6, 0.5, 0.45, 0.35, 0.25];
const BASE_R = 120; // Significantly larger blobs
const SPEED = 0.5; // Heavier movement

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

export default function BackgroundBlob() {
  const containerRef = useRef(null);
  const pathRef = useRef(null);
  const rafRef = useRef(null);
  const blobsRef = useRef([]);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    let width = container.clientWidth;
    let height = container.clientHeight;

    const setupBlobs = () => {
      let blobs = [];
      for (let i = 0; i < BLOB_SIZES.length; i++) {
        let r = BASE_R * BLOB_SIZES[i];
        let angle = Math.random() * Math.PI * 2;
        blobs.push({
          id: i,
          x: width/2 + (Math.random() - 0.5) * 100,
          y: height/2 + (Math.random() - 0.5) * 100,
          vx: Math.cos(angle) * SPEED,
          vy: Math.sin(angle) * SPEED,
          baseR: r,
          r: r,
          targetR: r,
          seed: Math.random() * 1000,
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
      time += 0.016;
      let blobs = blobsRef.current;
      let minDim = Math.min(width, height);

      // 1. Container Bounding & Locomotion
      for (let b of blobs) {
        b.x += b.vx;
        b.y += b.vy;

        // Absolute minimal padding to allow blobs to kiss the edges without clipping
        const margin = b.r * 1.15; 
        if (b.x < margin) {
          b.x = margin;
          b.vx *= -1;
        } else if (b.x > width - margin) {
          b.x = width - margin;
          b.vx *= -1;
        }

        if (b.y < margin) {
          b.y = margin;
          b.vy *= -1;
        } else if (b.y > height - margin) {
          b.y = height - margin;
          b.vy *= -1;
        }
      }

      // 2. Volumetric Physics (Repulsion & Pressure Exchange)
      for (let i = 0; i < blobs.length; i++) {
        for (let j = i + 1; j < blobs.length; j++) {
          let b1 = blobs[i]; 
          let b2 = blobs[j];
          let dx = b1.x - b2.x; 
          let dy = b1.y - b2.y; 
          let d2 = dx * dx + dy * dy;
          let dist = Math.sqrt(d2) || 1;
          
          // Pressure Exchange
          let influence = Math.exp(-d2 / (180 * 180));
          let pressure = (b1.r - b2.r) * influence * 0.01;
          b1.targetR -= pressure; 
          b2.targetR += pressure;

          // Soft Repulsion (prevents 2D center overlap)
          let gap = 12;
          let targetDist = b1.targetR + b2.targetR + gap;
          if (dist < targetDist) {
            let overlap = targetDist - dist;
            let force = overlap * 0.05;
            b1.vx += (dx / dist) * force; 
            b1.vy += (dy / dist) * force; 
            
            b2.vx -= (dx / dist) * force; 
            b2.vy -= (dy / dist) * force; 
          }
        }
      }

      // 3. Integrate & Velocity Damping
      for (let b of blobs) {
        // Enforce max speed limits to prevent explosive repulsion
        let currentSpeed = Math.hypot(b.vx, b.vy);
        if (currentSpeed > SPEED * 1.5) {
          b.vx = (b.vx / currentSpeed) * SPEED * 1.5;
          b.vy = (b.vy / currentSpeed) * SPEED * 1.5;
        }

        // Restore target radius towards base volume
        b.targetR += (b.baseR - b.targetR) * 0.02;
        b.r += (b.targetR - b.r) * 0.05;
      }

      // 4. SVG Rendering (SDF Denting)
      let svgPath = "";
      
      // Sort back-to-front based on size (largest in back)
      let sortedBlobs = [...blobs].sort((a, b) => b.baseR - a.baseR);

      for (let b of sortedBlobs) {
        let cx = b.x;
        let cy = b.y;

        let pts = [];
        for (let i = 0; i < 24; i++) {
          let angle = (i / 24) * Math.PI * 2;
          let n = noise(time * 0.4 + angle + b.seed);
          let rLocal = b.r * (1 + n * 0.08);
          
          let px = cx + Math.cos(angle) * rLocal;
          let py = cy + Math.sin(angle) * rLocal;

          // SDF Deformation (Heavy Fluid Inward Denting)
          for (let other of blobs) {
            if (other.id === b.id) continue;
            let ox = other.x;
            let oy = other.y;
            
            let dx2 = px - ox; 
            let dy2 = py - oy;
            let dist2 = Math.hypot(dx2, dy2) || 1;
            
            // Influence falls off based on the other blob's size
            let sigma = other.r * 2.8;
            let influence = Math.exp(-(dist2 * dist2) / (sigma * sigma));
            
            // INWARD DENTING: The vertex is pulled towards its OWN center `cx, cy`
            // This guarantees the blob only ever shrinks/dents, preventing edge stretching!
            let dentX = cx - px;
            let dentY = cy - py;
            let dentFactor = influence * 0.95; // Max 95% dent depth
            
            px += dentX * dentFactor;
            py += dentY * dentFactor;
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
        width: "100%",
        height: "100%",
        position: "relative",
        overflow: "hidden"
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