// Slingo Professional 3D Battlefield Architecture
// Modular procedural PBR textures, sculpted geometries, multi-biome terrain,
// fortified proving-ground perimeter, distant mountain horizon, animated pools,
// instanced biome ecology, live wind motes, and tactical energy core beacons.
(function (global) {
  'use strict';

  function mulberry32(seed) {
    let a = seed >>> 0;
    return function () {
      a |= 0;
      a = (a + 0x6d2b79f5) | 0;
      let t = Math.imul(a ^ (a >>> 15), 1 | a);
      t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
      return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
    };
  }

  function hash2D(ix, iy, seed) {
    let h = Math.imul(ix, 374761393) + Math.imul(iy, 668265263) + Math.imul(seed, 1442695041);
    h = (h ^ (h >>> 13)) | 0;
    h = Math.imul(h, 1274126177);
    return ((h ^ (h >>> 16)) >>> 0) / 4294967296;
  }

  // Tileable value noise on a periodic grid of size `period`
  function tileNoise2D(x, y, period, seed) {
    const px = ((x % period) + period) % period;
    const py = ((y % period) + period) % period;
    const ix = Math.floor(px);
    const iy = Math.floor(py);
    const fx = px - ix;
    const fy = py - iy;
    const ux = fx * fx * (3 - 2 * fx);
    const uy = fy * fy * (3 - 2 * fy);
    const ix1 = (ix + 1) % period;
    const iy1 = (iy + 1) % period;
    const n00 = hash2D(ix, iy, seed);
    const n10 = hash2D(ix1, iy, seed);
    const n01 = hash2D(ix, iy1, seed);
    const n11 = hash2D(ix1, iy1, seed);
    const nx0 = n00 + (n10 - n00) * ux;
    const nx1 = n01 + (n11 - n01) * ux;
    return nx0 + (nx1 - nx0) * uy;
  }

  function tileFbm(u, v, basePeriod, octaves, seed) {
    let sum = 0;
    let amp = 0.5;
    let norm = 0;
    let period = basePeriod;
    for (let o = 0; o < octaves; o++) {
      sum += amp * tileNoise2D(u * period, v * period, period, seed + o * 97);
      norm += amp;
      amp *= 0.5;
      period *= 2;
    }
    return sum / norm;
  }

  function heightFieldToNormalTexture(THREE, heights, size, strength) {
    const data = new Uint8Array(size * size * 4);
    const at = (x, y) => heights[((y + size) % size) * size + ((x + size) % size)];
    for (let y = 0; y < size; y++) {
      for (let x = 0; x < size; x++) {
        const tl = at(x - 1, y - 1);
        const t = at(x, y - 1);
        const tr = at(x + 1, y - 1);
        const l = at(x - 1, y);
        const r = at(x + 1, y);
        const bl = at(x - 1, y + 1);
        const b = at(x, y + 1);
        const br = at(x + 1, y + 1);

        const dx = (tr + 2 * r + br) - (tl + 2 * l + bl);
        const dy = (bl + 2 * b + br) - (tl + 2 * t + tr);
        let nx = -dx * strength;
        let ny = -dy * strength;
        let nz = 1.0;
        const inv = 1.0 / Math.hypot(nx, ny, nz);
        nx *= inv;
        ny *= inv;
        nz *= inv;

        const idx = (y * size + x) * 4;
        data[idx] = Math.round((nx * 0.5 + 0.5) * 255);
        data[idx + 1] = Math.round((ny * 0.5 + 0.5) * 255);
        data[idx + 2] = Math.round((nz * 0.5 + 0.5) * 255);
        data[idx + 3] = 255;
      }
    }
    const tex = new THREE.DataTexture(data, size, size, THREE.RGBAFormat);
    tex.wrapS = THREE.RepeatWrapping;
    tex.wrapT = THREE.RepeatWrapping;
    tex.generateMipmaps = true;
    tex.minFilter = THREE.LinearMipmapLinearFilter;
    tex.magFilter = THREE.LinearFilter;
    tex.needsUpdate = true;
    return tex;
  }

  // =========================================================================
  // 1. BATTLEFIELD_TEXTURES — Procedural PBR Texture Suite
  // =========================================================================
  function createBattlefieldTextures(THREE, maxAniso) {
    const aniso = Math.min(8, Math.max(1, maxAniso || 4));

    // --- 1A. Terrain Albedo Detail, Normal & Roughness (512x512 seamless) ---
    const tSize = 256;
    const tHeights = new Float32Array(tSize * tSize);
    const tAlbedoCanvas = document.createElement('canvas');
    tAlbedoCanvas.width = tSize;
    tAlbedoCanvas.height = tSize;
    const tAg = tAlbedoCanvas.getContext('2d');
    const tAlbedoImg = tAg.createImageData(tSize, tSize);

    const tRoughCanvas = document.createElement('canvas');
    tRoughCanvas.width = tSize;
    tRoughCanvas.height = tSize;
    const tRg = tRoughCanvas.getContext('2d');
    const tRoughImg = tRg.createImageData(tSize, tSize);

    for (let y = 0; y < tSize; y++) {
      const v = y / tSize;
      for (let x = 0; x < tSize; x++) {
        const u = x / tSize;
        const macro = tileFbm(u, v, 4, 4, 101);
        const micro = tileFbm(u, v, 16, 3, 307);
        const strata = Math.sin((v * 6.0 + macro * 2.4) * Math.PI * 2) * 0.5 + 0.5;
        const pebble = Math.pow(tileNoise2D(u * 32, v * 32, 32, 719), 3.0);

        const hVal = macro * 0.52 + micro * 0.30 + strata * 0.08 + pebble * 0.16;
        tHeights[y * tSize + x] = hVal;

        // Neutral-high albedo modulation so vertex biome colors remain vibrant & crisp
        const lum = Math.max(185, Math.min(255, Math.round(205 + (hVal - 0.5) * 78 + (pebble > 0.65 ? 14 : 0))));
        const warmShift = Math.round((strata - 0.5) * 10);
        const idx = (y * tSize + x) * 4;
        tAlbedoImg.data[idx] = Math.min(255, Math.max(0, lum + warmShift));
        tAlbedoImg.data[idx + 1] = lum;
        tAlbedoImg.data[idx + 2] = Math.min(255, Math.max(0, lum - warmShift));
        tAlbedoImg.data[idx + 3] = 255;

        // Roughness: organic soil/grass matte (~0.88-0.96), mineral pebbles slightly smoother (~0.68)
        const rough = Math.max(168, Math.min(248, Math.round(232 - pebble * 52 + (micro - 0.5) * 24)));
        tRoughImg.data[idx] = rough;
        tRoughImg.data[idx + 1] = rough;
        tRoughImg.data[idx + 2] = rough;
        tRoughImg.data[idx + 3] = 255;
      }
    }
    tAg.putImageData(tAlbedoImg, 0, 0);
    tRg.putImageData(tRoughImg, 0, 0);

    const terrainDetailMap = new THREE.CanvasTexture(tAlbedoCanvas);
    terrainDetailMap.wrapS = terrainDetailMap.wrapT = THREE.RepeatWrapping;
    terrainDetailMap.colorSpace = THREE.SRGBColorSpace;
    terrainDetailMap.anisotropy = aniso;

    const terrainRoughnessMap = new THREE.CanvasTexture(tRoughCanvas);
    terrainRoughnessMap.wrapS = terrainRoughnessMap.wrapT = THREE.RepeatWrapping;
    terrainRoughnessMap.anisotropy = aniso;

    const terrainNormalMap = heightFieldToNormalTexture(THREE, tHeights, tSize, 2.6);
    terrainNormalMap.anisotropy = aniso;

    // --- 1B. Stratified Rock Albedo & Normal (256x256 seamless) ---
    const rSize = 256;
    const rHeights = new Float32Array(rSize * rSize);
    const rCanvas = document.createElement('canvas');
    rCanvas.width = rSize;
    rCanvas.height = rSize;
    const rg = rCanvas.getContext('2d');
    const rImg = rg.createImageData(rSize, rSize);

    for (let y = 0; y < rSize; y++) {
      const v = y / rSize;
      for (let x = 0; x < rSize; x++) {
        const u = x / rSize;
        const f1 = tileFbm(u, v, 6, 4, 411);
        const ridge = 1.0 - Math.abs(tileFbm(u * 1.0, v * 1.0, 8, 3, 613) * 2.0 - 1.0);
        const crack = Math.pow(ridge, 3.0);
        const strata = Math.sin((v * 9.0 + f1 * 2.8) * Math.PI * 2) * 0.5 + 0.5;
        const hVal = f1 * 0.45 + strata * 0.25 + crack * 0.30;
        rHeights[y * rSize + x] = hVal;

        const lum = Math.max(96, Math.min(240, Math.round(142 + (hVal - 0.5) * 115 - (crack < 0.08 ? 38 : 0))));
        const idx = (y * rSize + x) * 4;
        rImg.data[idx] = lum + 4;
        rImg.data[idx + 1] = lum + 1;
        rImg.data[idx + 2] = Math.max(0, lum - 4);
        rImg.data[idx + 3] = 255;
      }
    }
    rg.putImageData(rImg, 0, 0);
    const rockMap = new THREE.CanvasTexture(rCanvas);
    rockMap.wrapS = rockMap.wrapT = THREE.RepeatWrapping;
    rockMap.colorSpace = THREE.SRGBColorSpace;
    rockMap.anisotropy = aniso;

    const rockNormalMap = heightFieldToNormalTexture(THREE, rHeights, rSize, 3.8);
    rockNormalMap.anisotropy = aniso;

    // --- 1C. Military Reinforced Concrete (256x256 seamless) ---
    const cCanvas = document.createElement('canvas');
    cCanvas.width = 256;
    cCanvas.height = 256;
    const cg = cCanvas.getContext('2d');
    cg.fillStyle = '#9aa3ad';
    cg.fillRect(0, 0, 256, 256);
    const cRng = mulberry32(90210);
    for (let i = 0; i < 3200; i++) {
      const x = cRng() * 256;
      const y = cRng() * 256;
      const v = 128 + Math.floor(cRng() * 52);
      cg.fillStyle = `rgba(${v},${v},${v - 3},0.22)`;
      cg.fillRect(x, y, 2 + cRng() * 4, 1 + cRng() * 2);
    }
    // Weathering vertical rain streaks
    for (let i = 0; i < 42; i++) {
      const x = cRng() * 256;
      const w = 1.5 + cRng() * 4;
      const h = 40 + cRng() * 140;
      const grd = cg.createLinearGradient(0, 0, 0, h);
      grd.addColorStop(0, 'rgba(35, 42, 48, 0.24)');
      grd.addColorStop(1, 'rgba(35, 42, 48, 0.0)');
      cg.fillStyle = grd;
      cg.fillRect(x, 0, w, h);
    }
    // Formwork panel seams
    cg.strokeStyle = 'rgba(30, 38, 46, 0.48)';
    cg.lineWidth = 2;
    cg.strokeRect(1, 1, 254, 254);
    cg.beginPath();
    cg.moveTo(0, 128); cg.lineTo(256, 128);
    cg.moveTo(128, 0); cg.lineTo(128, 256);
    cg.stroke();
    // Formwork tie-rod recesses
    for (const tx of [32, 96, 160, 224]) {
      for (const ty of [32, 96, 160, 224]) {
        cg.fillStyle = 'rgba(24, 30, 38, 0.58)';
        cg.beginPath(); cg.arc(tx, ty, 3.2, 0, Math.PI * 2); cg.fill();
        cg.fillStyle = 'rgba(220, 226, 232, 0.28)';
        cg.beginPath(); cg.arc(tx - 0.8, ty - 0.8, 1.4, 0, Math.PI * 2); cg.fill();
      }
    }
    const concreteMap = new THREE.CanvasTexture(cCanvas);
    concreteMap.wrapS = concreteMap.wrapT = THREE.RepeatWrapping;
    concreteMap.colorSpace = THREE.SRGBColorSpace;
    concreteMap.anisotropy = aniso;

    const concreteBump = new THREE.CanvasTexture(cCanvas);
    concreteBump.wrapS = concreteBump.wrapT = THREE.RepeatWrapping;

    // --- 1D. Industrial Caution Hazard Stripes (256x128) ---
    const hCanvas = document.createElement('canvas');
    hCanvas.width = 256;
    hCanvas.height = 128;
    const hg = hCanvas.getContext('2d');
    hg.fillStyle = '#d99b18';
    hg.fillRect(0, 0, 256, 128);
    hg.fillStyle = '#1b2028';
    for (let x = -128; x < 384; x += 48) {
      hg.beginPath();
      hg.moveTo(x, 0);
      hg.lineTo(x + 24, 0);
      hg.lineTo(x + 88, 128);
      hg.lineTo(x + 64, 128);
      hg.closePath();
      hg.fill();
    }
    // Subtle metallic edge wear
    for (let i = 0; i < 450; i++) {
      const x = cRng() * 256;
      const y = cRng() * 128;
      hg.fillStyle = cRng() > 0.5 ? 'rgba(255,255,255,0.14)' : 'rgba(15,20,25,0.20)';
      hg.fillRect(x, y, 2 + cRng() * 5, 1.5);
    }
    const hazardStripeMap = new THREE.CanvasTexture(hCanvas);
    hazardStripeMap.wrapS = hazardStripeMap.wrapT = THREE.RepeatWrapping;
    hazardStripeMap.colorSpace = THREE.SRGBColorSpace;
    hazardStripeMap.anisotropy = aniso;

    // --- 1E. Procedural Grass Tuft Cutout Card (256x256) ---
    const gCanvas = document.createElement('canvas');
    gCanvas.width = 256;
    gCanvas.height = 256;
    const gg = gCanvas.getContext('2d');
    gg.clearRect(0, 0, 256, 256);
    const gRng = mulberry32(4411);
    for (let i = 0; i < 34; i++) {
      const bx = 26 + gRng() * 204;
      const h = 110 + gRng() * 126;
      const lean = (gRng() - 0.5) * 76 + (bx - 128) * 0.28;
      const w = 7 + gRng() * 8;
      const grd = gg.createLinearGradient(bx, 256, bx + lean, 256 - h);
      grd.addColorStop(0.0, '#5a7838');
      grd.addColorStop(0.45, '#8cb054');
      grd.addColorStop(1.0, '#d6e28e');
      gg.fillStyle = grd;
      gg.beginPath();
      gg.moveTo(bx - w * 0.5, 256);
      gg.quadraticCurveTo(bx + lean * 0.35 - w * 0.2, 256 - h * 0.55, bx + lean, 256 - h);
      gg.quadraticCurveTo(bx + lean * 0.35 + w * 0.35, 256 - h * 0.55, bx + w * 0.5, 256);
      gg.closePath();
      gg.fill();
    }
    const grassCardMap = new THREE.CanvasTexture(gCanvas);
    grassCardMap.colorSpace = THREE.SRGBColorSpace;
    grassCardMap.anisotropy = aniso;

    // --- 1F. Procedural Lakeside Reed / Cattail Card (256x256) ---
    const rdCanvas = document.createElement('canvas');
    rdCanvas.width = 256;
    rdCanvas.height = 256;
    const rdg = rdCanvas.getContext('2d');
    rdg.clearRect(0, 0, 256, 256);
    const rdRng = mulberry32(8831);
    for (let i = 0; i < 20; i++) {
      const bx = 42 + rdRng() * 172;
      const h = 145 + rdRng() * 98;
      const lean = (rdRng() - 0.5) * 44;
      const w = 5 + rdRng() * 4.5;
      const grd = rdg.createLinearGradient(bx, 256, bx + lean, 256 - h);
      grd.addColorStop(0.0, '#274224');
      grd.addColorStop(0.55, '#527a3e');
      grd.addColorStop(1.0, '#a3b86c');
      rdg.fillStyle = grd;
      rdg.beginPath();
      rdg.moveTo(bx - w * 0.5, 256);
      rdg.quadraticCurveTo(bx + lean * 0.4, 256 - h * 0.5, bx + lean, 256 - h);
      rdg.quadraticCurveTo(bx + lean * 0.4 + w * 0.45, 256 - h * 0.5, bx + w * 0.5, 256);
      rdg.closePath();
      rdg.fill();

      // Cattail head on taller stalks
      if (i % 4 === 0 && h > 190) {
        const tx = bx + lean * 0.84;
        const ty = 256 - h * 0.84;
        rdg.fillStyle = '#5c3a21';
        rdg.beginPath();
        rdg.ellipse(tx, ty, 5.5, 16, lean * 0.004, 0, Math.PI * 2);
        rdg.fill();
      }
    }
    const reedCardMap = new THREE.CanvasTexture(rdCanvas);
    reedCardMap.colorSpace = THREE.SRGBColorSpace;
    reedCardMap.anisotropy = aniso;

    // --- 1G. Artillery Crater / Scorch Decal (256x256 alpha) ---
    const crCanvas = document.createElement('canvas');
    crCanvas.width = 256;
    crCanvas.height = 256;
    const crg = crCanvas.getContext('2d');
    const crGrad = crg.createRadialGradient(128, 128, 6, 128, 128, 122);
    crGrad.addColorStop(0.0, 'rgba(22, 18, 15, 0.82)');
    crGrad.addColorStop(0.32, 'rgba(42, 34, 28, 0.68)');
    crGrad.addColorStop(0.55, 'rgba(84, 72, 58, 0.42)');
    crGrad.addColorStop(0.76, 'rgba(116, 102, 82, 0.24)');
    crGrad.addColorStop(1.0, 'rgba(90, 80, 65, 0.0)');
    crg.fillStyle = crGrad;
    crg.fillRect(0, 0, 256, 256);
    // Radial blast rays
    const crRng = mulberry32(31415);
    for (let i = 0; i < 28; i++) {
      const a = crRng() * Math.PI * 2;
      const len = 62 + crRng() * 58;
      crg.strokeStyle = 'rgba(28, 22, 18, 0.24)';
      crg.lineWidth = 2 + crRng() * 5;
      crg.beginPath();
      crg.moveTo(128 + Math.cos(a) * 18, 128 + Math.sin(a) * 18);
      crg.lineTo(128 + Math.cos(a) * len, 128 + Math.sin(a) * len);
      crg.stroke();
    }
    const craterDecalMap = new THREE.CanvasTexture(crCanvas);
    craterDecalMap.colorSpace = THREE.SRGBColorSpace;

    // --- 1H. Soft Glow / Ember Sprite (128x128) ---
    const emCanvas = document.createElement('canvas');
    emCanvas.width = 128;
    emCanvas.height = 128;
    const emg = emCanvas.getContext('2d');
    const emGrad = emg.createRadialGradient(64, 64, 2, 64, 64, 64);
    emGrad.addColorStop(0.0, 'rgba(255, 252, 224, 1.0)');
    emGrad.addColorStop(0.28, 'rgba(255, 168, 64, 0.85)');
    emGrad.addColorStop(0.65, 'rgba(255, 84, 18, 0.25)');
    emGrad.addColorStop(1.0, 'rgba(255, 48, 0, 0.0)');
    emg.fillStyle = emGrad;
    emg.fillRect(0, 0, 128, 128);
    const emberGlowMap = new THREE.CanvasTexture(emCanvas);
    emberGlowMap.colorSpace = THREE.SRGBColorSpace;

    // --- 1I. Sun Corona Glow (256x256) ---
    const scCanvas = document.createElement('canvas');
    scCanvas.width = 256;
    scCanvas.height = 256;
    const scg = scCanvas.getContext('2d');
    const scGrad = scg.createRadialGradient(128, 128, 8, 128, 128, 128);
    scGrad.addColorStop(0.0, 'rgba(255, 253, 232, 1.0)');
    scGrad.addColorStop(0.22, 'rgba(255, 232, 168, 0.78)');
    scGrad.addColorStop(0.55, 'rgba(255, 198, 108, 0.25)');
    scGrad.addColorStop(1.0, 'rgba(255, 180, 90, 0.0)');
    scg.fillStyle = scGrad;
    scg.fillRect(0, 0, 256, 256);
    const sunCoronaMap = new THREE.CanvasTexture(scCanvas);
    sunCoronaMap.colorSpace = THREE.SRGBColorSpace;

    return {
      terrainDetailMap,
      terrainNormalMap,
      terrainRoughnessMap,
      rockMap,
      rockNormalMap,
      concreteMap,
      concreteBump,
      hazardStripeMap,
      grassCardMap,
      reedCardMap,
      craterDecalMap,
      emberGlowMap,
      sunCoronaMap,
    };
  }

  // =========================================================================
  // 2. BATTLEFIELD_GEO — Shared Sculpted Geometries
  // =========================================================================
  function createSculptedRockGeo(THREE, detail, seed, flattenY, jaggedness) {
    const geo = new THREE.IcosahedronGeometry(1.0, detail);
    const pos = geo.attributes.position;
    for (let i = 0; i < pos.count; i++) {
      const x = pos.getX(i);
      const y = pos.getY(i);
      const z = pos.getZ(i);
      // Deterministic directional displacement using unit vertex coords (seam-free!)
      const n1 = Math.sin(x * 3.7 + seed) * Math.cos(y * 4.1 - seed * 0.7) * Math.sin(z * 3.3 + seed * 1.3);
      const n2 = Math.cos((x + z) * 6.3 + seed * 2.1) * Math.sin((y - x) * 5.7);
      const disp = 1.0 + n1 * jaggedness + n2 * (jaggedness * 0.45);
      // Flatten underside slightly so rocks sit naturally in soil
      const yScale = y < 0 ? flattenY * 0.65 : flattenY;
      pos.setXYZ(i, x * disp, y * disp * yScale, z * disp);
    }
    geo.computeVertexNormals();
    return geo;
  }

  function createCrossedFoliageGeo(THREE, width, height) {
    // 3 intersecting planes at 0°, 60°, 120° with upward-biased normals for soft terrain blending
    const planes = 3;
    const positions = [];
    const normals = [];
    const uvs = [];
    const indices = [];
    const hw = width * 0.5;
    for (let p = 0; p < planes; p++) {
      const a = (p / planes) * Math.PI;
      const ca = Math.cos(a);
      const sa = Math.sin(a);
      const base = p * 4;
      positions.push(
        -hw * ca, 0, -hw * sa,
         hw * ca, 0,  hw * sa,
         hw * ca, height,  hw * sa,
        -hw * ca, height, -hw * sa
      );
      for (let k = 0; k < 4; k++) {
        normals.push(0, 1, 0);
      }
      uvs.push(0, 0, 1, 0, 1, 1, 0, 1);
      indices.push(base, base + 1, base + 2, base, base + 2, base + 3);
    }
    const geo = new THREE.BufferGeometry();
    geo.setAttribute('position', new THREE.Float32BufferAttribute(positions, 3));
    geo.setAttribute('normal', new THREE.Float32BufferAttribute(normals, 3));
    geo.setAttribute('uv', new THREE.Float32BufferAttribute(uvs, 2));
    geo.setIndex(indices);
    return geo;
  }

  function createBattlefieldGeometries(THREE) {
    // Sculpted reinforced-concrete anti-tank Jersey barrier / blast wall (extruded along X)
    const wallShape = new THREE.Shape();
    wallShape.moveTo(-1.35, -1.6); // buried anchor footing
    wallShape.lineTo(1.35, -1.6);
    wallShape.lineTo(1.22, 0.35);
    wallShape.lineTo(0.76, 1.45);
    wallShape.lineTo(0.55, 2.35);
    wallShape.lineTo(-0.55, 2.35);
    wallShape.lineTo(-0.76, 1.45);
    wallShape.lineTo(-1.22, 0.35);
    wallShape.closePath();
    const bastionWall = new THREE.ExtrudeGeometry(wallShape, {
      depth: 10.6,
      bevelEnabled: true,
      bevelThickness: 0.14,
      bevelSize: 0.12,
      bevelSegments: 2,
    });
    bastionWall.translate(0, 0, -5.3);
    bastionWall.rotateY(Math.PI / 2); // length along X, cross-section in YZ
    bastionWall.computeVertexNormals();

    // Tactical perimeter bollard / boundary pylon
    const bollardPts = [
      new THREE.Vector2(0.0, -1.4),
      new THREE.Vector2(0.85, -1.4),
      new THREE.Vector2(0.85, 0.4),
      new THREE.Vector2(0.62, 0.65),
      new THREE.Vector2(0.52, 2.75),
      new THREE.Vector2(0.64, 2.95),
      new THREE.Vector2(0.48, 3.35),
      new THREE.Vector2(0.0, 3.35),
    ];
    const bollard = new THREE.LatheGeometry(bollardPts, 8);
    bollard.computeVertexNormals();

    const bollardGlowRing = new THREE.CylinderGeometry(0.56, 0.56, 0.32, 8);

    // Corner command/radar bastion plinth
    const towerBase = new THREE.CylinderGeometry(4.2, 5.4, 7.5, 8);
    const towerCollar = new THREE.CylinderGeometry(4.42, 4.55, 0.95, 8);
    const towerDeck = new THREE.CylinderGeometry(4.5, 4.2, 0.75, 8);
    const towerMastPts = [
      new THREE.Vector2(1.05, 0.0),
      new THREE.Vector2(0.85, 3.5),
      new THREE.Vector2(0.52, 8.2),
      new THREE.Vector2(0.62, 8.8),
      new THREE.Vector2(0.32, 10.2),
      new THREE.Vector2(0.0, 10.2),
    ];
    const towerMast = new THREE.LatheGeometry(towerMastPts, 10);
    towerMast.computeVertexNormals();

    // Sweeping parabolic radar dish
    const dishPts = [];
    for (let i = 0; i <= 8; i++) {
      const t = i / 8;
      dishPts.push(new THREE.Vector2(t * 2.55, t * t * 0.85));
    }
    const radarDish = new THREE.LatheGeometry(dishPts, 16);
    radarDish.rotateX(Math.PI * 0.42);
    radarDish.computeVertexNormals();

    const radarHub = new THREE.CylinderGeometry(0.35, 0.45, 0.9, 8);
    const beaconBulb = new THREE.SphereGeometry(0.42, 10, 10);

    // Sculpted natural rocks
    const volcanicRock = createSculptedRockGeo(THREE, 1, 1.7, 0.82, 0.34);
    const riverRock = createSculptedRockGeo(THREE, 1, 4.3, 0.52, 0.18);
    const cliffOutcrop = createSculptedRockGeo(THREE, 1, 9.1, 0.72, 0.28);

    // Foliage cards
    const grassTuft = createCrossedFoliageGeo(THREE, 2.35, 1.35);
    const reedCluster = createCrossedFoliageGeo(THREE, 2.45, 2.85);

    // Ground crater decal disc
    const craterDecal = new THREE.PlaneGeometry(1, 1);
    craterDecal.rotateX(-Math.PI / 2);

    // Wind dust streak quad
    const windStreak = new THREE.PlaneGeometry(3.4, 0.18);

    // Tactical Energy Core Beacon (upgraded energy pack)
    const energyBase = new THREE.CylinderGeometry(1.15, 1.42, 0.48, 6);
    const energyCollar = new THREE.CylinderGeometry(0.86, 0.96, 0.24, 6);
    const energyCore = new THREE.OctahedronGeometry(0.92, 0);
    const energyRing = new THREE.TorusGeometry(1.22, 0.08, 8, 24);

    // Tactical Ammo Supply Crate Beacon (auto-refill ammo pack)
    const ammoCore = new THREE.BoxGeometry(1.32, 1.05, 1.32);
    const ammoRing = new THREE.TorusGeometry(1.26, 0.08, 8, 24);

    return {
      bastionWall,
      bollard,
      bollardGlowRing,
      towerBase,
      towerCollar,
      towerDeck,
      towerMast,
      radarDish,
      radarHub,
      beaconBulb,
      volcanicRock,
      riverRock,
      cliffOutcrop,
      grassTuft,
      reedCluster,
      craterDecal,
      windStreak,
      energyBase,
      energyCollar,
      energyCore,
      energyRing,
      ammoCore,
      ammoRing,
    };
  }

  // =========================================================================
  // 3. BATTLEFIELD_SHARED_MAT — Calibrated PBR Materials
  // =========================================================================
  function createBattlefieldMaterials(THREE, tex) {
    return {
      concrete: new THREE.MeshStandardMaterial({
        color: 0xb6bec6,
        map: tex.concreteMap,
        bumpMap: tex.concreteBump,
        bumpScale: 0.08,
        roughness: 0.88,
        metalness: 0.06,
      }),
      darkArmorSteel: new THREE.MeshStandardMaterial({
        color: 0x3b4758,
        roughness: 0.42,
        metalness: 0.68,
      }),
      hazardStripe: new THREE.MeshStandardMaterial({
        color: 0xffffff,
        map: tex.hazardStripeMap,
        roughness: 0.56,
        metalness: 0.22,
      }),
      radarDish: new THREE.MeshStandardMaterial({
        color: 0xdbe4ee,
        roughness: 0.34,
        metalness: 0.58,
        side: THREE.DoubleSide,
      }),
      beaconRed: new THREE.MeshStandardMaterial({
        color: 0xff5252,
        emissive: 0xff2222,
        emissiveIntensity: 1.8,
        roughness: 0.2,
      }),
      bollardGlow: new THREE.MeshStandardMaterial({
        color: 0x7dd3fc,
        emissive: 0x38bdf8,
        emissiveIntensity: 1.35,
        roughness: 0.2,
      }),
      volcanicRock: new THREE.MeshStandardMaterial({
        color: 0x3a2e2b,
        map: tex.rockMap,
        normalMap: tex.rockNormalMap,
        normalScale: new THREE.Vector2(1.15, 1.15),
        roughness: 0.94,
        metalness: 0.06,
      }),
      volcanicEmberRock: new THREE.MeshStandardMaterial({
        color: 0x38201b,
        map: tex.rockMap,
        normalMap: tex.rockNormalMap,
        normalScale: new THREE.Vector2(1.0, 1.0),
        emissive: 0xd9380a,
        emissiveIntensity: 0.42,
        roughness: 0.88,
        metalness: 0.08,
      }),
      riverRock: new THREE.MeshStandardMaterial({
        color: 0x8f8b80,
        map: tex.rockMap,
        normalMap: tex.rockNormalMap,
        normalScale: new THREE.Vector2(0.85, 0.85),
        roughness: 0.64,
        metalness: 0.05,
      }),
      cliffRock: new THREE.MeshStandardMaterial({
        color: 0x8a8378,
        map: tex.rockMap,
        normalMap: tex.rockNormalMap,
        normalScale: new THREE.Vector2(1.25, 1.25),
        roughness: 0.90,
        metalness: 0.04,
      }),
      grassTuft: new THREE.MeshStandardMaterial({
        color: 0xeef5d8,
        map: tex.grassCardMap,
        alphaTest: 0.42,
        side: THREE.DoubleSide,
        roughness: 0.92,
        metalness: 0.0,
      }),
      reedCluster: new THREE.MeshStandardMaterial({
        color: 0xdce6c4,
        map: tex.reedCardMap,
        alphaTest: 0.42,
        side: THREE.DoubleSide,
        roughness: 0.88,
        metalness: 0.0,
      }),
      craterDecal: new THREE.MeshStandardMaterial({
        color: 0xffffff,
        map: tex.craterDecalMap,
        transparent: true,
        depthWrite: false,
        roughness: 0.98,
        metalness: 0.0,
        polygonOffset: true,
        polygonOffsetFactor: -2,
        polygonOffsetUnits: -2,
      }),
      energyBase: new THREE.MeshStandardMaterial({
        color: 0x2a3647,
        roughness: 0.42,
        metalness: 0.72,
      }),
      energyCore: new THREE.MeshStandardMaterial({
        color: 0x10b981,
        emissive: 0x34d399,
        emissiveIntensity: 1.05,
        roughness: 0.16,
        metalness: 0.32,
      }),
      energyRing: new THREE.MeshStandardMaterial({
        color: 0x6ee7b7,
        emissive: 0x10b981,
        emissiveIntensity: 1.2,
        roughness: 0.2,
        metalness: 0.5,
      }),
      ammoCore: new THREE.MeshStandardMaterial({
        color: 0xf59e0b,
        emissive: 0xfbbf24,
        emissiveIntensity: 0.95,
        roughness: 0.24,
        metalness: 0.42,
      }),
      ammoRing: new THREE.MeshStandardMaterial({
        color: 0xfde68a,
        emissive: 0xf59e0b,
        emissiveIntensity: 1.15,
        roughness: 0.22,
        metalness: 0.55,
      }),
    };
  }

  // =========================================================================
  // 4. Atmospheric Sky Dome with Live Wind-Driven Drifting Cloud Deck
  // =========================================================================
  function createSkyDome(THREE, sunDir) {
    const skyGeo = new THREE.SphereGeometry(5200, 40, 24);
    const skyUniforms = {
      uTime: { value: 0 },
      uWindOffset: { value: new THREE.Vector2(0, 0) },
      uSunDir: { value: sunDir.clone() },
      uZenithColor: { value: new THREE.Color(0x1a4f8c) },
      uMidSkyColor: { value: new THREE.Color(0x63addd) },
      uHorizonColor: { value: new THREE.Color(0xdbeaf5) },
      uGroundHazeColor: { value: new THREE.Color(0x9cb1bf) },
      uSunColor: { value: new THREE.Color(0xfff5d6) },
    };
    const skyMat = new THREE.ShaderMaterial({
      side: THREE.BackSide,
      depthWrite: false,
      fog: false,
      uniforms: skyUniforms,
      vertexShader: `
        varying vec3 vWorldDir;
        void main() {
          vec4 wp = modelMatrix * vec4(position, 1.0);
          vWorldDir = normalize(position);
          gl_Position = projectionMatrix * viewMatrix * wp;
        }
      `,
      fragmentShader: `
        uniform float uTime;
        uniform vec2 uWindOffset;
        uniform vec3 uSunDir;
        uniform vec3 uZenithColor;
        uniform vec3 uMidSkyColor;
        uniform vec3 uHorizonColor;
        uniform vec3 uGroundHazeColor;
        uniform vec3 uSunColor;
        varying vec3 vWorldDir;

        float hash(vec2 p) {
          return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453123);
        }
        float noise(vec2 p) {
          vec2 i = floor(p);
          vec2 f = fract(p);
          vec2 u = f * f * (3.0 - 2.0 * f);
          return mix(
            mix(hash(i + vec2(0.0, 0.0)), hash(i + vec2(1.0, 0.0)), u.x),
            mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), u.x),
            u.y
          );
        }
        float fbm(vec2 p) {
          float v = 0.0;
          float a = 0.5;
          mat2 rot = mat2(0.80, -0.60, 0.60, 0.80);
          for (int i = 0; i < 4; i++) {
            v += a * noise(p);
            p = rot * p * 2.03 + vec2(3.1, 5.7);
            a *= 0.5;
          }
          return v;
        }

        void main() {
          vec3 dir = normalize(vWorldDir);
          float h = dir.y;
          vec3 col;
          if (h >= 0.0) {
            float t1 = pow(clamp(h, 0.0, 1.0), 0.46);
            float t2 = pow(clamp(h, 0.0, 1.0), 1.32);
            col = mix(uHorizonColor, uMidSkyColor, t1);
            col = mix(col, uZenithColor, t2);
          } else {
            col = mix(uHorizonColor, uGroundHazeColor, clamp(-h * 4.2, 0.0, 1.0));
          }

          // Mie scattering halo + solar disc
          vec3 sDir = normalize(uSunDir);
          float sunCos = max(dot(dir, sDir), 0.0);
          float haloWide = pow(sunCos, 5.5) * 0.28;
          float haloTight = pow(sunCos, 64.0) * 0.65;
          float disc = smoothstep(0.9982, 0.9994, sunCos) * 2.2;
          col += vec3(1.0, 0.87, 0.64) * haloWide;
          col += uSunColor * (haloTight + disc);

          // Procedural drifting high-altitude cloud deck (upper hemisphere)
          if (h > 0.025) {
            vec2 cloudUv = dir.xz / (h + 0.24) * 1.45 + uWindOffset;
            float c1 = fbm(cloudUv * 1.15);
            float c2 = fbm(cloudUv * 2.35 - uWindOffset * 0.55 + vec2(4.2, 1.9));
            float density = smoothstep(0.46, 0.78, c1 * 0.72 + c2 * 0.34);
            // Fade softly near horizon so clouds merge into haze
            float horizonFade = smoothstep(0.025, 0.22, h);
            float alpha = density * horizonFade * 0.72;

            // Sunlit silver lining & warm underside shading
            float silver = pow(sunCos, 5.0) * 0.45 + 0.55;
            vec3 cloudLit = mix(vec3(0.86, 0.91, 0.96), vec3(1.0, 0.97, 0.90), clamp(silver, 0.0, 1.0));
            vec3 cloudShade = vec3(0.56, 0.66, 0.78);
            vec3 cloudCol = mix(cloudShade, cloudLit, smoothstep(0.32, 0.72, c1 + sunCos * 0.22));
            col = mix(col, cloudCol, alpha);
          }

          gl_FragColor = vec4(col, 1.0);
        }
      `,
    });
    const mesh = new THREE.Mesh(skyGeo, skyMat);
    return { mesh, uniforms: skyUniforms };
  }

  function createSunVisual(THREE, sunDir, coronaTex) {
    const g = new THREE.Group();
    g.position.copy(sunDir).multiplyScalar(1550);
    const core = new THREE.Mesh(
      new THREE.SphereGeometry(46, 24, 24),
      new THREE.MeshBasicMaterial({ color: 0xfffbe6, fog: false })
    );
    g.add(core);
    const corona = new THREE.Sprite(
      new THREE.SpriteMaterial({
        map: coronaTex,
        transparent: true,
        blending: THREE.AdditiveBlending,
        depthWrite: false,
        fog: false,
      })
    );
    corona.scale.set(390, 390, 1);
    g.add(corona);
    return g;
  }

  // =========================================================================
  // 5. Upgraded Volcanic Lava & Caustic Water Pool Shaders
  // =========================================================================
  function createLavaPoolMesh(THREE, ob, poolUniforms) {
    const uniforms = {
      uTime: { value: 0 },
      uSeed: { value: ob.id * 1.73 },
    };
    poolUniforms.push(uniforms);

    const mat = new THREE.ShaderMaterial({
      uniforms,
      vertexShader: `
        varying vec2 vUv;
        varying vec3 vWorldPos;
        void main() {
          vUv = uv;
          vec4 wp = modelMatrix * vec4(position, 1.0);
          vWorldPos = wp.xyz;
          gl_Position = projectionMatrix * viewMatrix * wp;
        }
      `,
      fragmentShader: `
        uniform float uTime;
        uniform float uSeed;
        varying vec2 vUv;
        varying vec3 vWorldPos;

        float hash(vec2 p) {
          return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453123);
        }
        float noise(vec2 p) {
          vec2 i = floor(p);
          vec2 f = fract(p);
          vec2 u = f * f * (3.0 - 2.0 * f);
          return mix(
            mix(hash(i + vec2(0.0, 0.0)), hash(i + vec2(1.0, 0.0)), u.x),
            mix(hash(i + vec2(0.0, 1.0)), hash(i + vec2(1.0, 1.0)), u.x),
            u.y
          );
        }
        float fbm(vec2 p) {
          float v = 0.0;
          float a = 0.5;
          for (int i = 0; i < 4; i++) {
            v += a * noise(p);
            p = p * 2.04 + vec2(1.7, 9.2);
            a *= 0.5;
          }
          return v;
        }

        void main() {
          vec2 centered = (vUv - 0.5) * 2.0;
          float r = length(centered);
          float t = uTime * 0.36 + uSeed;

          vec2 p = centered * 3.8;
          float q = fbm(p + vec2(t * 0.32, -t * 0.24));
          float n = fbm(p + vec2(q * 2.2 - t * 0.18, q * 1.9 + t * 0.26));
          float fissure = 1.0 - abs(fbm(p * 1.6 - vec2(t * 0.22, t * 0.15)) * 2.0 - 1.0);
          float crackGlow = pow(fissure, 3.6);

          // Cooling dark basalt plates floating over molten convection veins
          float crust = smoothstep(0.44, 0.72, n + r * 0.24 - crackGlow * 0.22);
          float pulse = 0.90 + 0.10 * sin(uTime * 2.6 + n * 9.0 + uSeed);

          vec3 whiteHot = vec3(1.0, 0.97, 0.72) * 1.50;
          vec3 magma = vec3(1.0, 0.38, 0.04) * 1.25;
          vec3 deepRed = vec3(0.55, 0.08, 0.02);
          vec3 darkBasalt = vec3(0.13, 0.05, 0.04);

          vec3 col = mix(whiteHot, magma, smoothstep(0.18, 0.52, n));
          col = mix(col, deepRed, smoothstep(0.42, 0.68, n));
          col += vec3(1.0, 0.65, 0.16) * crackGlow * 0.85;
          col = mix(col, darkBasalt, crust * 0.90);
          col *= pulse;

          // Scorched outer caldera edge blend
          float edgeCool = smoothstep(0.84, 1.0, r);
          col = mix(col, vec3(0.18, 0.06, 0.04), edgeCool * 0.80);

          gl_FragColor = vec4(col, 1.0);
        }
      `,
    });

    const geo = new THREE.CircleGeometry(ob.radius * 1.05, 56);
    geo.rotateX(-Math.PI / 2);
    const mesh = new THREE.Mesh(geo, mat);
    mesh.position.set(ob.x, ob.z, -ob.y);
    mesh.receiveShadow = true;
    return mesh;
  }

  function createWaterPoolMesh(THREE, ob, sunDir, poolUniforms) {
    const uniforms = {
      uTime: { value: 0 },
      uSeed: { value: ob.id * 2.31 },
      uSunDir: { value: sunDir.clone() },
    };
    poolUniforms.push(uniforms);

    const mat = new THREE.ShaderMaterial({
      uniforms,
      transparent: true,
      vertexShader: `
        varying vec2 vUv;
        varying vec3 vWorldPos;
        void main() {
          vUv = uv;
          vec4 wp = modelMatrix * vec4(position, 1.0);
          vWorldPos = wp.xyz;
          gl_Position = projectionMatrix * viewMatrix * wp;
        }
      `,
      fragmentShader: `
        uniform float uTime;
        uniform float uSeed;
        uniform vec3 uSunDir;
        varying vec2 vUv;
        varying vec3 vWorldPos;

        void main() {
          vec2 c = (vUv - 0.5) * 2.0;
          float r = length(c);
          float t = uTime * 1.25 + uSeed;

          // Multi-directional ripples & caustic interference
          float w1 = sin(vWorldPos.x * 0.52 + t * 1.15) * cos(vWorldPos.z * 0.48 - t * 0.85);
          float w2 = sin((vWorldPos.x * 0.82 - vWorldPos.z * 0.72) + t * 1.65);
          float w3 = cos(r * 18.0 - t * 2.1) * (1.0 - r * 0.45);
          float caustic = pow(max(0.0, sin(vWorldPos.x * 0.95 + w2 + t) * cos(vWorldPos.z * 0.92 - w1 - t * 0.8)), 3.0);

          vec3 N = normalize(vec3(
            cos(vWorldPos.x * 0.52 + t * 1.15) * 0.08 + cos((vWorldPos.x * 0.82 - vWorldPos.z * 0.72) + t * 1.65) * 0.055,
            1.0,
            -sin(vWorldPos.z * 0.48 - t * 0.85) * 0.08 - cos((vWorldPos.x * 0.82 - vWorldPos.z * 0.72) + t * 1.65) * 0.055
          ));
          vec3 V = normalize(cameraPosition - vWorldPos);
          vec3 L = normalize(uSunDir);
          vec3 H = normalize(L + V);

          float fresnel = pow(1.0 - max(dot(N, V), 0.0), 3.4);
          float spec = pow(max(dot(N, H), 0.0), 86.0) * 1.45;

          vec3 deepWater = vec3(0.03, 0.21, 0.38);
          vec3 shallowWater = vec3(0.14, 0.50, 0.58);
          vec3 skyReflect = vec3(0.72, 0.86, 0.97);

          float shallowFactor = smoothstep(0.32, 0.95, r);
          vec3 baseCol = mix(deepWater, shallowWater, shallowFactor);
          baseCol += vec3(0.24, 0.52, 0.54) * caustic * (0.28 + 0.52 * shallowFactor);
          baseCol += vec3(0.05, 0.12, 0.14) * ((w1 + w2 * 0.6 + w3 * 0.3) * 0.18);

          vec3 col = mix(baseCol, skyReflect, clamp(fresnel * 0.74 + 0.08, 0.0, 0.86));
          col += vec3(1.0, 0.97, 0.86) * spec;

          // Shoreline animated foam ring
          float angle = atan(c.y, c.x);
          float foam = smoothstep(0.87, 0.985, r + sin(angle * 8.0 + t * 1.3) * 0.025 + cos(angle * 5.0 - t) * 0.015);
          col = mix(col, vec3(0.90, 0.96, 0.99), foam * 0.52);

          float alpha = mix(0.92, 0.56, smoothstep(0.74, 1.0, r));
          gl_FragColor = vec4(col, alpha);
        }
      `,
    });

    const geo = new THREE.CircleGeometry(ob.radius * 1.05, 56);
    geo.rotateX(-Math.PI / 2);
    const mesh = new THREE.Mesh(geo, mat);
    mesh.position.set(ob.x, ob.z, -ob.y);
    mesh.receiveShadow = true;
    return mesh;
  }

  // =========================================================================
  // 6. Main Battlefield System Factory
  // =========================================================================
  function createBattlefieldSystem(opts) {
    const {
      THREE,
      scene,
      renderer,
      sunDir,
      terrainMeta,
      sampleTerrainHeight,
      updateSunShadowFrustum,
    } = opts;

    const maxAniso = renderer && renderer.capabilities ? renderer.capabilities.getMaxAnisotropy() : 4;
    const textures = createBattlefieldTextures(THREE, maxAniso);
    const geo = createBattlefieldGeometries(THREE);
    const mat = createBattlefieldMaterials(THREE, textures);

    // Track shared assets so disposal never frees shared textures/geometries/materials
    const sharedGeos = new Set(Object.values(geo));
    const sharedMats = new Set(Object.values(mat));

    // --- Sky Dome + Sun Visual ---
    const skyObj = createSkyDome(THREE, sunDir);
    scene.add(skyObj.mesh);
    const sunVisual = createSunVisual(THREE, sunDir, textures.sunCoronaMap);
    scene.add(sunVisual);

    // --- Battlefield Root Group ---
    const terrainGroup = new THREE.Group();
    scene.add(terrainGroup);

    let terrainWire = null;
    let poolUniforms = [];
    let radarDishes = [];
    let beaconMats = [];
    let lavaEmbers = null;
    let windMotes = null;
    let currentQuality = 'balanced';
    let lastTerrainData = null;
    let lastHalfSize = 520;

    // Live wind state (Slingo X, Y -> Three X, -Z)
    const windVec = { x: 0, z: 0, speed: 0 };

    // Quality tier budgets for instanced props
    const QUALITY_BUDGET = {
      high: { grass: 760, reeds: 190, cliffs: 95, craters: 26, windMotes: 140, embersPerLava: 28 },
      balanced: { grass: 440, reeds: 120, cliffs: 60, craters: 18, windMotes: 85, embersPerLava: 18 },
      perf: { grass: 140, reeds: 45, cliffs: 28, craters: 10, windMotes: 36, embersPerLava: 8 },
    };

    function disposeTerrainGroup() {
      for (const child of [...terrainGroup.children]) {
        child.traverse((obj) => {
          if (obj.geometry && !sharedGeos.has(obj.geometry)) {
            obj.geometry.dispose();
          }
          if (obj.material) {
            const mats = Array.isArray(obj.material) ? obj.material : [obj.material];
            for (const m of mats) {
              if (!sharedMats.has(m)) m.dispose();
            }
          }
        });
        terrainGroup.remove(child);
      }
      terrainWire = null;
      poolUniforms = [];
      radarDishes = [];
      beaconMats = [];
      lavaEmbers = null;
      windMotes = null;
    }

    // --- 6A. Outer Mountain Horizon Skirt (replaces floating box & grid void) ---
    function buildOuterMountainWorld(half, minH) {
      const rings = 9;
      const segsPerSide = 28;
      const perimCount = segsPerSide * 4;
      const ringRadiiScale = [1.0, 1.04, 1.16, 1.38, 1.72, 2.20, 2.85, 3.65, 4.75];

      const positions = [];
      const colors = [];
      const indices = [];

      const perimXY = [];
      for (let i = 0; i < segsPerSide; i++) {
        const t = i / segsPerSide;
        perimXY.push([-half + t * 2 * half, -half]);
      }
      for (let i = 0; i < segsPerSide; i++) {
        const t = i / segsPerSide;
        perimXY.push([half, -half + t * 2 * half]);
      }
      for (let i = 0; i < segsPerSide; i++) {
        const t = i / segsPerSide;
        perimXY.push([half - t * 2 * half, half]);
      }
      for (let i = 0; i < segsPerSide; i++) {
        const t = i / segsPerSide;
        perimXY.push([-half, half - t * 2 * half]);
      }

      for (let r = 0; r < rings; r++) {
        const sc = ringRadiiScale[r];
        const tOuter = r / (rings - 1);
        for (let i = 0; i < perimCount; i++) {
          const [bx, bz] = perimXY[i];
          const edgeH = sampleTerrainHeight(bx, bz);
          const wx = bx * sc;
          const wz = bz * sc;
          let wy = edgeH;

          if (r === 1) {
            // Concrete embankment berm shelf just outside the arena wall
            wy = edgeH - 0.65;
          } else if (r > 1) {
            const angle = Math.atan2(wz, wx);
            const distNorm = (sc - 1.04) / 3.71;
            const ridge1 = Math.sin(angle * 5.0 + 0.7) * 0.5 + 0.5;
            const ridge2 = Math.sin(angle * 11.0 - 1.4) * 0.5 + 0.5;
            const ridge3 = Math.cos(angle * 19.0 + 2.1) * 0.5 + 0.5;
            const mountainPeak = (ridge1 * 0.52 + ridge2 * 0.32 + ridge3 * 0.16);
            // Gently dip into surrounding valley then rise into distant mountain ring
            const valleyDip = -6.5 * Math.sin(Math.min(1, distNorm * 2.4) * Math.PI);
            const mountainRise = Math.pow(Math.max(0, distNorm - 0.12), 1.45) * (62 + mountainPeak * 155);
            wy = minH - 1.2 + valleyDip + mountainRise;
          }

          positions.push(wx, wy, wz);

          // Biome color gradient: valley olive-ochre -> rocky mountain slope -> misty alpine peak
          const elevNorm = Math.max(0, Math.min(1, (wy - (minH - 4)) / 150));
          let cr, cg, cb;
          if (elevNorm < 0.25) {
            const k = elevNorm / 0.25;
            cr = (88 + k * 28) / 255;
            cg = (106 + k * 14) / 255;
            cb = (72 + k * 16) / 255;
          } else if (elevNorm < 0.68) {
            const k = (elevNorm - 0.25) / 0.43;
            cr = (116 + k * 24) / 255;
            cg = (120 + k * 16) / 255;
            cb = (88 + k * 42) / 255;
          } else {
            const k = (elevNorm - 0.68) / 0.32;
            cr = (140 + k * 56) / 255;
            cg = (136 + k * 64) / 255;
            cb = (130 + k * 78) / 255;
          }
          // Subtle atmospheric perspective desaturation at far rings
          const hazeMix = tOuter * 0.22;
          cr = cr * (1 - hazeMix) + 0.68 * hazeMix;
          cg = cg * (1 - hazeMix) + 0.76 * hazeMix;
          cb = cb * (1 - hazeMix) + 0.84 * hazeMix;
          colors.push(cr, cg, cb);
        }
      }

      for (let r = 0; r < rings - 1; r++) {
        for (let i = 0; i < perimCount; i++) {
          const iNext = (i + 1) % perimCount;
          const a = r * perimCount + i;
          const b = r * perimCount + iNext;
          const c = (r + 1) * perimCount + iNext;
          const d = (r + 1) * perimCount + i;
          indices.push(a, b, d);
          indices.push(b, c, d);
        }
      }

      const outerGeo = new THREE.BufferGeometry();
      outerGeo.setAttribute('position', new THREE.Float32BufferAttribute(positions, 3));
      outerGeo.setAttribute('color', new THREE.Float32BufferAttribute(colors, 3));
      outerGeo.setIndex(indices);
      outerGeo.computeVertexNormals();

      const outerMat = new THREE.MeshStandardMaterial({
        vertexColors: true,
        roughness: 0.95,
        metalness: 0.02,
        flatShading: false,
      });
      const outerMesh = new THREE.Mesh(outerGeo, outerMat);
      outerMesh.receiveShadow = false;
      outerMesh.castShadow = false;
      terrainGroup.add(outerMesh);
    }

    // --- 6B. Fortified Military Proving Ground Perimeter ---
    function buildPerimeterArchitecture(half) {
      const wallOffset = half + 2.4;
      const wallStep = 14.0;
      const wallMatrices = [];
      const bollardMatrices = [];
      const glowMatrices = [];
      const dummy = new THREE.Object3D();

      const sides = [
        { ax: 1, az: 0, sx: -half + 10, sz: -wallOffset, rotY: 0 },
        { ax: 0, az: 1, sx: wallOffset, sz: -half + 10, rotY: -Math.PI / 2 },
        { ax: -1, az: 0, sx: half - 10, sz: wallOffset, rotY: Math.PI },
        { ax: 0, az: -1, sx: -wallOffset, sz: half - 10, rotY: Math.PI / 2 },
      ];

      const usableLen = Math.max(20, half * 2 - 20);
      const segCount = Math.max(4, Math.floor(usableLen / wallStep));

      for (const side of sides) {
        for (let i = 0; i <= segCount; i++) {
          const dist = (i / segCount) * usableLen;
          const wx = side.sx + side.ax * dist;
          const wz = side.sz + side.az * dist;
          const cx = Math.max(-half, Math.min(half, wx));
          const cz = Math.max(-half, Math.min(half, wz));
          const wy = sampleTerrainHeight(cx, cz);

          if (i < segCount) {
            const mx = wx + side.ax * (usableLen / segCount) * 0.5;
            const mz = wz + side.az * (usableLen / segCount) * 0.5;
            const my = sampleTerrainHeight(Math.max(-half, Math.min(half, mx)), Math.max(-half, Math.min(half, mz)));
            dummy.position.set(mx, my - 0.15, mz);
            dummy.rotation.set(0, side.rotY, 0);
            dummy.scale.set(1, 1, 1);
            dummy.updateMatrix();
            wallMatrices.push(dummy.matrix.clone());
          }

          // Tactical boundary bollard every 2 segments
          if (i % 2 === 0) {
            dummy.position.set(wx, wy - 0.1, wz);
            dummy.rotation.set(0, side.rotY, 0);
            dummy.scale.set(1, 1, 1);
            dummy.updateMatrix();
            bollardMatrices.push(dummy.matrix.clone());

            dummy.position.set(wx, wy + 2.42, wz);
            dummy.updateMatrix();
            glowMatrices.push(dummy.matrix.clone());
          }
        }
      }

      if (wallMatrices.length > 0) {
        const wallInst = new THREE.InstancedMesh(geo.bastionWall, mat.concrete, wallMatrices.length);
        for (let i = 0; i < wallMatrices.length; i++) wallInst.setMatrixAt(i, wallMatrices[i]);
        wallInst.instanceMatrix.needsUpdate = true;
        wallInst.castShadow = true;
        wallInst.receiveShadow = true;
        terrainGroup.add(wallInst);
      }

      if (bollardMatrices.length > 0) {
        const bolInst = new THREE.InstancedMesh(geo.bollard, mat.darkArmorSteel, bollardMatrices.length);
        const glowInst = new THREE.InstancedMesh(geo.bollardGlowRing, mat.bollardGlow, glowMatrices.length);
        for (let i = 0; i < bollardMatrices.length; i++) {
          bolInst.setMatrixAt(i, bollardMatrices[i]);
          glowInst.setMatrixAt(i, glowMatrices[i]);
        }
        bolInst.instanceMatrix.needsUpdate = true;
        glowInst.instanceMatrix.needsUpdate = true;
        bolInst.castShadow = true;
        bolInst.receiveShadow = true;
        terrainGroup.add(bolInst);
        terrainGroup.add(glowInst);
      }

      // 4 Corner Tactical Radar / Watchtower Bastions
      const cornerDist = half + 6.2;
      const corners = [
        [-cornerDist, -cornerDist, Math.PI * 0.25],
        [ cornerDist, -cornerDist, -Math.PI * 0.25],
        [ cornerDist,  cornerDist, -Math.PI * 0.75],
        [-cornerDist,  cornerDist, Math.PI * 0.75],
      ];
      for (let ci = 0; ci < corners.length; ci++) {
        const [cx, cz, initRot] = corners[ci];
        const gy = sampleTerrainHeight(Math.max(-half, Math.min(half, cx)), Math.max(-half, Math.min(half, cz)));
        const tower = new THREE.Group();
        tower.position.set(cx, gy - 1.2, cz);

        const base = new THREE.Mesh(geo.towerBase, mat.concrete);
        base.position.y = 3.75;
        base.castShadow = true;
        base.receiveShadow = true;
        tower.add(base);

        const collar = new THREE.Mesh(geo.towerCollar, mat.hazardStripe);
        collar.position.y = 6.95;
        tower.add(collar);

        const deck = new THREE.Mesh(geo.towerDeck, mat.darkArmorSteel);
        deck.position.y = 7.75;
        deck.castShadow = true;
        tower.add(deck);

        const mast = new THREE.Mesh(geo.towerMast, mat.darkArmorSteel);
        mast.position.y = 8.0;
        mast.castShadow = true;
        tower.add(mast);

        // Rotating radar head assembly
        const radarPivot = new THREE.Group();
        radarPivot.position.y = 15.8;
        radarPivot.rotation.y = initRot;
        const hub = new THREE.Mesh(geo.radarHub, mat.darkArmorSteel);
        radarPivot.add(hub);
        const dish = new THREE.Mesh(geo.radarDish, mat.radarDish);
        dish.position.set(0, 0.25, 0.45);
        dish.castShadow = true;
        radarPivot.add(dish);
        tower.add(radarPivot);
        radarDishes.push({ pivot: radarPivot, speed: 0.55 + (ci % 2) * 0.22 });

        // Aviation warning strobe
        const bMat = mat.beaconRed.clone();
        const beacon = new THREE.Mesh(geo.beaconBulb, bMat);
        beacon.position.y = 18.45;
        tower.add(beacon);
        beaconMats.push({ mat: bMat, phase: ci * 1.57 });

        terrainGroup.add(tower);
      }

      // Elevated crisp holographic boundary rail tracing exact arena perimeter
      const borderPts = [];
      const edgeSamples = 48;
      const span = half * 2;
      for (let i = 0; i <= edgeSamples; i++) {
        const x = -half + (span * i) / edgeSamples;
        borderPts.push(new THREE.Vector3(x, sampleTerrainHeight(x, -half) + 0.55, -half));
      }
      for (let i = 1; i <= edgeSamples; i++) {
        const z = -half + (span * i) / edgeSamples;
        borderPts.push(new THREE.Vector3(half, sampleTerrainHeight(half, z) + 0.55, z));
      }
      for (let i = 1; i <= edgeSamples; i++) {
        const x = half - (span * i) / edgeSamples;
        borderPts.push(new THREE.Vector3(x, sampleTerrainHeight(x, half) + 0.55, half));
      }
      for (let i = 1; i <= edgeSamples; i++) {
        const z = half - (span * i) / edgeSamples;
        borderPts.push(new THREE.Vector3(-half, sampleTerrainHeight(-half, z) + 0.55, z));
      }
      const borderGeo = new THREE.BufferGeometry().setFromPoints(borderPts);
      const borderMat = new THREE.LineBasicMaterial({ color: 0x38bdf8, transparent: true, opacity: 0.62 });
      terrainGroup.add(new THREE.Line(borderGeo, borderMat));
    }

    // --- 6C. Instanced Pool Rims, Volcanic Embers & Biome Ecology ---
    function buildPoolsAndEcology(t, half, obstacles, slopeAt) {
      const budget = QUALITY_BUDGET[currentQuality] || QUALITY_BUDGET.balanced;
      const dummy = new THREE.Object3D();
      const colorTmp = new THREE.Color();

      // 1. Lava & Water pool shaders
      const lavaPools = [];
      const waterPools = [];
      for (const ob of obstacles) {
        if (ob.kind === 'lava') {
          terrainGroup.add(createLavaPoolMesh(THREE, ob, poolUniforms));
          lavaPools.push(ob);
        } else if (ob.kind === 'water') {
          terrainGroup.add(createWaterPoolMesh(THREE, ob, sunDir, poolUniforms));
          waterPools.push(ob);
        }
      }

      // 2. Sculpted Tiered Pool Rim Rocks + Lakeside Reeds
      const lavaRimMatrices = [];
      const lavaEmberMatrices = [];
      const waterRockMatrices = [];
      const reedMatrices = [];

      for (const ob of lavaPools) {
        const rnd = mulberry32(ob.id * 97 + 13);
        const count = Math.max(12, Math.round(ob.radius * 0.95));
        for (let i = 0; i < count; i++) {
          const angle = (i / count) * Math.PI * 2 + (rnd() - 0.5) * 0.22;
          const dist = ob.radius * (1.01 + rnd() * 0.16);
          const rx = ob.x + Math.cos(angle) * dist;
          const ry = ob.y + Math.sin(angle) * dist;
          const sz = 1.05 + rnd() * 1.95;
          dummy.position.set(rx, ob.z + sz * 0.22, -ry);
          dummy.rotation.set(rnd() * Math.PI, rnd() * Math.PI, rnd() * Math.PI);
          dummy.scale.set(sz * 1.25, sz * (0.65 + rnd() * 0.65), sz);
          dummy.updateMatrix();
          if (i % 3 === 0) lavaEmberMatrices.push(dummy.matrix.clone());
          else lavaRimMatrices.push(dummy.matrix.clone());
        }
      }

      for (const ob of waterPools) {
        const rnd = mulberry32(ob.id * 131 + 29);
        const rockCount = Math.max(10, Math.round(ob.radius * 0.72));
        for (let i = 0; i < rockCount; i++) {
          const angle = (i / rockCount) * Math.PI * 2 + (rnd() - 0.5) * 0.26;
          const dist = ob.radius * (1.02 + rnd() * 0.14);
          const rx = ob.x + Math.cos(angle) * dist;
          const ry = ob.y + Math.sin(angle) * dist;
          const sz = 0.75 + rnd() * 1.35;
          dummy.position.set(rx, ob.z + sz * 0.12, -ry);
          dummy.rotation.set((rnd() - 0.5) * 0.4, rnd() * Math.PI * 2, (rnd() - 0.5) * 0.4);
          dummy.scale.set(sz * 1.35, sz * 0.65, sz);
          dummy.updateMatrix();
          waterRockMatrices.push(dummy.matrix.clone());
        }

        // Lakeside reeds in natural shoreline clusters
        const reedQuota = Math.max(12, Math.round(budget.reeds / Math.max(1, waterPools.length)));
        for (let i = 0; i < reedQuota; i++) {
          const clusterAngle = Math.floor(rnd() * 6) * (Math.PI / 3) + (rnd() - 0.5) * 0.55;
          const dist = ob.radius * (0.98 + rnd() * 0.24);
          const rx = ob.x + Math.cos(clusterAngle) * dist;
          const ry = ob.y + Math.sin(clusterAngle) * dist;
          const hGround = sampleTerrainHeight(rx, -ry);
          const sc = 0.65 + rnd() * 0.65;
          dummy.position.set(rx, Math.max(ob.z - 0.15, hGround - 0.08), -ry);
          dummy.rotation.set(0, rnd() * Math.PI * 2, 0);
          dummy.scale.set(sc, sc * (0.85 + rnd() * 0.45), sc);
          dummy.updateMatrix();
          reedMatrices.push(dummy.matrix.clone());
        }
      }

      const addInstanced = (geometry, material, matrices, castShadow, receiveShadow) => {
        if (!matrices.length) return null;
        const inst = new THREE.InstancedMesh(geometry, material, matrices.length);
        for (let i = 0; i < matrices.length; i++) inst.setMatrixAt(i, matrices[i]);
        inst.instanceMatrix.needsUpdate = true;
        inst.castShadow = !!castShadow;
        inst.receiveShadow = !!receiveShadow;
        terrainGroup.add(inst);
        return inst;
      };

      addInstanced(geo.volcanicRock, mat.volcanicRock, lavaRimMatrices, false, true);
      addInstanced(geo.volcanicRock, mat.volcanicEmberRock, lavaEmberMatrices, false, true);
      addInstanced(geo.riverRock, mat.riverRock, waterRockMatrices, false, true);
      addInstanced(geo.reedCluster, mat.reedCluster, reedMatrices, false, true);

      // 3. Rising Volcanic Embers over Lava Pools (single GPU Points object)
      if (lavaPools.length > 0 && budget.embersPerLava > 0) {
        const total = lavaPools.length * budget.embersPerLava;
        const posArr = new Float32Array(total * 3);
        const meta = [];
        const rnd = mulberry32(7717);
        let idx = 0;
        for (const ob of lavaPools) {
          for (let k = 0; k < budget.embersPerLava; k++) {
            const a = rnd() * Math.PI * 2;
            const r = Math.sqrt(rnd()) * ob.radius * 0.92;
            const bx = ob.x + Math.cos(a) * r;
            const bz = -(ob.y + Math.sin(a) * r);
            const phase = rnd();
            const maxRise = 8 + rnd() * 14;
            const speed = 0.14 + rnd() * 0.18;
            posArr[idx * 3] = bx;
            posArr[idx * 3 + 1] = ob.z + phase * maxRise;
            posArr[idx * 3 + 2] = bz;
            meta.push({ bx, by: ob.z + 0.4, bz, phase, maxRise, speed, sway: rnd() * Math.PI * 2 });
            idx++;
          }
        }
        const emberGeo = new THREE.BufferGeometry();
        emberGeo.setAttribute('position', new THREE.BufferAttribute(posArr, 3));
        const emberMat = new THREE.PointsMaterial({
          map: textures.emberGlowMap,
          size: 2.1,
          transparent: true,
          opacity: 0.88,
          blending: THREE.AdditiveBlending,
          depthWrite: false,
          sizeAttenuation: true,
        });
        const points = new THREE.Points(emberGeo, emberMat);
        points.frustumCulled = false;
        terrainGroup.add(points);
        lavaEmbers = { points, posAttr: emberGeo.attributes.position, meta };
      }

      // Helper to check pool clearance
      const nearPool = (wx, wy, pad) => {
        for (const ob of obstacles) {
          if (Math.hypot(wx - ob.x, wy - ob.y) < ob.radius * 1.28 + pad) return true;
        }
        return false;
      };

      const minH = t ? (t.min_height || 0) : 0;
      const maxH = t ? (t.max_height || 0) : 0;
      const spanH = Math.max(0.001, maxH - minH);
      const isFlat = !t || (maxH - minH) < 0.05;

      // 4. Biome-Matched Grass Tufts (low-profile, non-intrusive, tinted per elevation)
      const grassMatrices = [];
      const grassColors = [];
      const gRnd = mulberry32(202604);
      const maxAttempts = budget.grass * 4;
      for (let a = 0; a < maxAttempts && grassMatrices.length < budget.grass; a++) {
        const wx = (gRnd() * 2 - 1) * (half - 7);
        const wy = (gRnd() * 2 - 1) * (half - 7);
        if (Math.hypot(wx, wy) < 14) continue; // keep center tactical zone clean
        if (nearPool(wx, wy, 2.5)) continue;
        const sl = slopeAt(wx, -wy);
        if (sl > 0.24) continue;
        const h = sampleTerrainHeight(wx, -wy);
        const normH = isFlat ? 0.15 : Math.max(0, Math.min(1, (h - minH) / spanH));
        if (normH > 0.72) continue;

        const sc = 0.62 + gRnd() * 0.72;
        dummy.position.set(wx, h - 0.06, -wy);
        dummy.rotation.set(0, gRnd() * Math.PI * 2, 0);
        dummy.scale.set(sc, sc * (0.78 + gRnd() * 0.48), sc);
        dummy.updateMatrix();
        grassMatrices.push(dummy.matrix.clone());

        // Tint grass from fresh lowland green to golden-olive upland dry grass
        colorTmp.setRGB(
          0.66 + normH * 0.34 + (gRnd() - 0.5) * 0.08,
          0.78 + normH * 0.10 + (gRnd() - 0.5) * 0.08,
          0.48 + normH * 0.14
        );
        grassColors.push(colorTmp.clone());
      }
      if (grassMatrices.length > 0) {
        const grassInst = addInstanced(geo.grassTuft, mat.grassTuft, grassMatrices, false, true);
        for (let i = 0; i < grassColors.length; i++) grassInst.setColorAt(i, grassColors[i]);
        if (grassInst.instanceColor) grassInst.instanceColor.needsUpdate = true;
      }

      // 5. Steep-Slope Granite Outcrops (only on rocky hillsides so hills have crisp 3D silhouette)
      if (!isFlat) {
        const cliffMatrices = [];
        const cRnd = mulberry32(55109);
        for (let a = 0; a < budget.cliffs * 14 && cliffMatrices.length < budget.cliffs; a++) {
          const wx = (cRnd() * 2 - 1) * (half - 9);
          const wy = (cRnd() * 2 - 1) * (half - 9);
          if (nearPool(wx, wy, 5.0)) continue;
          const sl = slopeAt(wx, -wy);
          if (sl < 0.24) continue;
          const h = sampleTerrainHeight(wx, -wy);
          const sz = 1.15 + cRnd() * 2.1;
          dummy.position.set(wx, h - sz * 0.25, -wy);
          dummy.rotation.set((cRnd() - 0.5) * 0.6, cRnd() * Math.PI * 2, (cRnd() - 0.5) * 0.6);
          dummy.scale.set(sz * 1.4, sz * (0.65 + cRnd() * 0.5), sz * 1.1);
          dummy.updateMatrix();
          cliffMatrices.push(dummy.matrix.clone());
        }
        addInstanced(geo.cliffOutcrop, mat.cliffRock, cliffMatrices, true, true);
      }

      // 6. Weathered Proving Ground Shell Craters / Scorch Decals (flat, terrain-conforming)
      const craterMatrices = [];
      const crRnd = mulberry32(80801);
      const upVec = new THREE.Vector3(0, 1, 0);
      const normVec = new THREE.Vector3();
      const quat = new THREE.Quaternion();
      const eps = 2.0;
      for (let a = 0; a < budget.craters * 5 && craterMatrices.length < budget.craters; a++) {
        const wx = (crRnd() * 2 - 1) * (half - 16);
        const wy = (crRnd() * 2 - 1) * (half - 16);
        if (nearPool(wx, wy, 6.0)) continue;
        const sl = slopeAt(wx, -wy);
        if (sl > 0.22) continue;
        const wz = -wy;
        const h = sampleTerrainHeight(wx, wz);
        const hx = (sampleTerrainHeight(wx + eps, wz) - sampleTerrainHeight(wx - eps, wz)) / (2 * eps);
        const hz = (sampleTerrainHeight(wx, wz + eps) - sampleTerrainHeight(wx, wz - eps)) / (2 * eps);
        normVec.set(-hx, 1, -hz).normalize();
        quat.setFromUnitVectors(upVec, normVec);
        const spinQ = new THREE.Quaternion().setFromAxisAngle(normVec, crRnd() * Math.PI * 2);
        quat.premultiply(spinQ);

        const sz = 4.5 + crRnd() * 6.5;
        dummy.position.set(wx, h + 0.08, wz);
        dummy.quaternion.copy(quat);
        dummy.scale.set(sz, 1, sz);
        dummy.updateMatrix();
        craterMatrices.push(dummy.matrix.clone());
      }
      addInstanced(geo.craterDecal, mat.craterDecal, craterMatrices, false, true);

      // 7. Live Atmospheric Wind Dust Streaks
      if (budget.windMotes > 0) {
        const count = budget.windMotes;
        const wMat = new THREE.MeshBasicMaterial({
          color: 0xf1e8d6,
          transparent: true,
          opacity: 0.22,
          depthWrite: false,
          side: THREE.DoubleSide,
        });
        const inst = new THREE.InstancedMesh(geo.windStreak, wMat, count);
        inst.frustumCulled = false;
        const motes = [];
        const wRnd = mulberry32(99113);
        for (let i = 0; i < count; i++) {
          motes.push({
            x: (wRnd() * 2 - 1) * half,
            z: (wRnd() * 2 - 1) * half,
            alt: 3.5 + wRnd() * 44,
            speedMul: 0.75 + wRnd() * 0.65,
            scale: 0.65 + wRnd() * 0.95,
          });
        }
        terrainGroup.add(inst);
        windMotes = { inst, mat: wMat, motes, half, dummy: new THREE.Object3D() };
      }
    }

    // --- 6D. Main Terrain Build Entrypoint ---
    function buildTerrain(t, halfSize) {
      disposeTerrainGroup();
      lastTerrainData = t;
      const half = halfSize || 520;
      lastHalfSize = half;

      if (updateSunShadowFrustum) updateSunShadowFrustum(half);

      const span = half * 2;
      const n = (t && t.grid_size >= 2) ? t.grid_size : 21;
      const terrainGeo = new THREE.PlaneGeometry(span, span, n - 1, n - 1);
      terrainGeo.rotateX(-Math.PI / 2);

      const pos = terrainGeo.attributes.position;
      const colors = new Float32Array(pos.count * 3);
      const minH = t ? (t.min_height || 0) : 0;
      const maxH = t ? (t.max_height || 0) : 0;
      const spanH = Math.max(0.001, maxH - minH);
      const isFlat = !t || (maxH - minH) < 0.05;
      const obstacles = (t && Array.isArray(t.obstacles)) ? t.obstacles : [];
      const frictions = (t && Array.isArray(t.frictions)) ? t.frictions : null;
      const cellSize = span / Math.max(1, n - 1);

      const getH = (gRow, col) => {
        const rClamped = Math.max(0, Math.min(n - 1, gRow));
        const cClamped = Math.max(0, Math.min(n - 1, col));
        return (t && t.heights) ? (t.heights[rClamped * n + cClamped] || 0) : 0;
      };
      const getFric = (gRow, col) => {
        if (!frictions) return 0.30;
        const rClamped = Math.max(0, Math.min(n - 1, gRow));
        const cClamped = Math.max(0, Math.min(n - 1, col));
        const v = frictions[rClamped * n + cClamped];
        return typeof v === 'number' ? v : 0.30;
      };

      let sumH = 0;
      for (let i = 0; i < pos.count; i++) {
        const col = i % n;
        const rowThree = Math.floor(i / n);
        const gRow = (n - 1) - rowThree;
        const h = getH(gRow, col);
        pos.setY(i, h);
        sumH += h;

        const wx = -half + (col / Math.max(1, n - 1)) * span;
        const wy = -half + (gRow / Math.max(1, n - 1)) * span;

        const dhdx = (getH(gRow, col + 1) - getH(gRow, col - 1)) / (2 * cellSize);
        const dhdy = (getH(gRow + 1, col) - getH(gRow - 1, col)) / (2 * cellSize);
        const slope = Math.hypot(dhdx, dhdy);
        const norm = isFlat ? 0.18 : Math.max(0, Math.min(1, (h - minH) / spanH));

        // 1. Multi-biome elevation palette
        let r, g, b;
        if (norm < 0.42) {
          // Sunlit meadow grass -> warm steppe olive
          const k = norm / 0.42;
          r = (78 + k * 44) / 255;
          g = (120 + k * 24) / 255;
          b = (64 + k * 14) / 255;
        } else if (norm < 0.76) {
          // Dry upland grass -> sandy ochre hillside
          const k = (norm - 0.42) / 0.34;
          r = (122 + k * 46) / 255;
          g = (144 - k * 6) / 255;
          b = (78 + k * 26) / 255;
        } else {
          // Highland ridges: sunlit limestone / warm alpine granite
          const k = (norm - 0.76) / 0.24;
          r = (168 + k * 26) / 255;
          g = (138 + k * 34) / 255;
          b = (104 + k * 40) / 255;
        }

        // 2. Subtle friction-zone readability (slick damp slate vs rough churned mud/gravel)
        const fric = getFric(gRow, col);
        if (fric < 0.24) {
          const slickT = Math.min(0.42, (0.24 - fric) * 3.0);
          r = r * (1 - slickT) + (116 / 255) * slickT;
          g = g * (1 - slickT) + (142 / 255) * slickT;
          b = b * (1 - slickT) + (154 / 255) * slickT;
        } else if (fric > 0.38) {
          const roughT = Math.min(0.45, (fric - 0.38) * 2.2);
          r = r * (1 - roughT) + (112 / 255) * roughT;
          g = g * (1 - roughT) + (88 / 255) * roughT;
          b = b * (1 - roughT) + (66 / 255) * roughT;
        }

        // 3. Steep-slope stratified granite/rock exposure
        const rockFactor = Math.max(0, Math.min(0.82, (slope - 0.16) * 2.4));
        if (rockFactor > 0) {
          const strataBand = 0.92 + 0.08 * Math.sin(h * 1.45);
          r = r * (1 - rockFactor) + (128 / 255) * strataBand * rockFactor;
          g = g * (1 - rockFactor) + (120 / 255) * strataBand * rockFactor;
          b = b * (1 - rockFactor) + (110 / 255) * strataBand * rockFactor;
        }

        // 4. Subtle proving-ground perimeter compacted earth border
        const edgeDist = Math.min(half - Math.abs(wx), half - Math.abs(wy));
        if (edgeDist < 12) {
          const edgeT = (1 - edgeDist / 12) * 0.42;
          r = r * (1 - edgeT) + (124 / 255) * edgeT;
          g = g * (1 - edgeT) + (116 / 255) * edgeT;
          b = b * (1 - edgeT) + (102 / 255) * edgeT;
        }

        // 5. Pool shoreline & volcanic caldera rim tinting
        for (const ob of obstacles) {
          const dist = Math.hypot(wx - ob.x, wy - ob.y);
          const rimOuter = ob.radius * 1.48;
          if (dist < rimOuter) {
            const tPool = 1 - Math.max(0, Math.min(1, (dist - ob.radius * 0.86) / (rimOuter - ob.radius * 0.86)));
            if (ob.kind === 'lava') {
              // Scorched obsidian ash & faint inner ember warmth
              const innerHeat = Math.max(0, 1 - Math.abs(dist - ob.radius * 1.02) / (ob.radius * 0.18));
              r = r * (1 - tPool) + ((40 + innerHeat * 52) / 255) * tPool;
              g = g * (1 - tPool) + ((26 + innerHeat * 14) / 255) * tPool;
              b = b * (1 - tPool) + (24 / 255) * tPool;
            } else {
              // Wet dark pebble shore transitioning to dry sand
              const wetBand = dist < ob.radius * 1.12 ? 0.76 : 1.0;
              r = r * (1 - tPool) + (146 * wetBand / 255) * tPool;
              g = g * (1 - tPool) + (134 * wetBand / 255) * tPool;
              b = b * (1 - tPool) + (106 * wetBand / 255) * tPool;
            }
          }
        }

        colors[i * 3] = r;
        colors[i * 3 + 1] = g;
        colors[i * 3 + 2] = b;
      }

      terrainGeo.setAttribute('color', new THREE.BufferAttribute(colors, 3));
      terrainGeo.computeVertexNormals();

      // Update shared terrain metadata before sampling heights for perimeter & props
      terrainMeta.half = half;
      terrainMeta.gridSize = n;
      terrainMeta.heights = (t && t.heights) ? t.heights : null;
      terrainMeta.minHeight = minH;
      terrainMeta.maxHeight = maxH;
      terrainMeta.avgHeight = pos.count > 0 ? (sumH / pos.count) : 0;

      // Calibrate PBR texture repeat to world scale (~22m per tile for crisp close-up & mid-range grain)
      const tileRep = Math.max(12, Math.round(span / 22));
      textures.terrainDetailMap.repeat.set(tileRep, tileRep);
      textures.terrainNormalMap.repeat.set(tileRep, tileRep);
      textures.terrainRoughnessMap.repeat.set(tileRep, tileRep);

      const terrainMat = new THREE.MeshStandardMaterial({
        vertexColors: true,
        map: textures.terrainDetailMap,
        normalMap: textures.terrainNormalMap,
        normalScale: new THREE.Vector2(0.75, 0.75),
        roughnessMap: textures.terrainRoughnessMap,
        roughness: 0.94,
        metalness: 0.02,
        flatShading: false,
      });
      const terrainMesh = new THREE.Mesh(terrainGeo, terrainMat);
      terrainMesh.receiveShadow = true;
      terrainMesh.castShadow = true;
      terrainGroup.add(terrainMesh);

      // Wireframe toggle overlay
      const wireMat = new THREE.MeshBasicMaterial({
        color: 0x0f172a,
        wireframe: true,
        transparent: true,
        opacity: 0.20,
      });
      terrainWire = new THREE.Mesh(terrainGeo, wireMat);
      terrainWire.position.y = 0.07;
      terrainWire.visible = false;
      terrainGroup.add(terrainWire);

      // Slope helper for ecology & cliff placement
      const slopeAt = (x, z) => {
        const d = 2.5;
        const dx = (sampleTerrainHeight(x + d, z) - sampleTerrainHeight(x - d, z)) / (2 * d);
        const dz = (sampleTerrainHeight(x, z + d) - sampleTerrainHeight(x, z - d)) / (2 * d);
        return Math.hypot(dx, dz);
      };

      // Build surrounding world, fortifications, pools & biome ecology
      buildOuterMountainWorld(half, minH);
      buildPerimeterArchitecture(half);
      buildPoolsAndEcology(t, half, obstacles, slopeAt);
    }

    // --- 6E. Upgraded Tactical Energy Core Beacon ---
    function createEnergyPackMesh() {
      const group = new THREE.Group();

      const base = new THREE.Mesh(geo.energyBase, mat.energyBase);
      base.position.y = 0.24;
      base.castShadow = true;
      base.receiveShadow = true;
      group.add(base);

      const collar = new THREE.Mesh(geo.energyCollar, mat.hazardStripe);
      collar.position.y = 0.56;
      group.add(collar);

      const core = new THREE.Mesh(geo.energyCore, mat.energyCore);
      core.position.y = 1.85;
      core.castShadow = true;
      group.add(core);

      const ring = new THREE.Mesh(geo.energyRing, mat.energyRing);
      ring.position.y = 1.85;
      ring.rotation.x = Math.PI * 0.35;
      group.add(ring);

      group.userData.energyCore = core;
      group.userData.energyRing = ring;
      return group;
    }

    function updateEnergyPackMesh(mesh, elapsedSec) {
      const core = mesh.userData.energyCore;
      const ring = mesh.userData.energyRing;
      if (core) {
        core.rotation.y = elapsedSec * 2.2;
        core.position.y = 1.85 + Math.sin(elapsedSec * 3.1 + mesh.id) * 0.22;
      }
      if (ring) {
        ring.rotation.z = -elapsedSec * 1.7;
        ring.rotation.y = elapsedSec * 1.1;
        ring.position.y = 1.85 + Math.sin(elapsedSec * 3.1 + mesh.id) * 0.22;
      }
    }

    // --- 6E-2. Tactical Ammo Supply Crate Beacon ---
    function createAmmoPackMesh() {
      const group = new THREE.Group();

      const base = new THREE.Mesh(geo.energyBase, mat.energyBase);
      base.position.y = 0.24;
      base.castShadow = true;
      base.receiveShadow = true;
      group.add(base);

      const collar = new THREE.Mesh(geo.energyCollar, mat.hazardStripe);
      collar.position.y = 0.56;
      group.add(collar);

      const core = new THREE.Mesh(geo.ammoCore, mat.ammoCore);
      core.position.y = 1.75;
      core.castShadow = true;
      group.add(core);

      const ring = new THREE.Mesh(geo.ammoRing, mat.ammoRing);
      ring.position.y = 1.75;
      ring.rotation.x = Math.PI * 0.35;
      group.add(ring);

      group.userData.ammoCore = core;
      group.userData.ammoRing = ring;
      return group;
    }

    function updateAmmoPackMesh(mesh, elapsedSec) {
      const core = mesh.userData.ammoCore;
      const ring = mesh.userData.ammoRing;
      if (core) {
        core.rotation.y = -elapsedSec * 1.8;
        core.position.y = 1.75 + Math.sin(elapsedSec * 2.9 + mesh.id) * 0.2;
      }
      if (ring) {
        ring.rotation.z = elapsedSec * 1.5;
        ring.rotation.y = -elapsedSec * 1.0;
        ring.position.y = 1.75 + Math.sin(elapsedSec * 2.9 + mesh.id) * 0.2;
      }
    }

    // --- 6F. Per-Frame Animation Update ---
    function setWind(wx, wy) {
      windVec.x = wx || 0;
      windVec.z = -(wy || 0);
      windVec.speed = Math.hypot(windVec.x, windVec.z);
    }

    function setQuality(level) {
      const next = level === 'high' || level === 'perf' ? level : 'balanced';
      if (next === currentQuality) return;
      currentQuality = next;
      if (lastTerrainData) {
        const wasWire = terrainWire ? terrainWire.visible : false;
        buildTerrain(lastTerrainData, lastHalfSize);
        if (terrainWire) terrainWire.visible = wasWire;
      }
    }

    function setWireframeVisible(visible) {
      if (terrainWire) terrainWire.visible = !!visible;
    }

    function update(dt, elapsedSec) {
      // 1. Drifting clouds driven by live wind + gentle ambient drift
      skyObj.uniforms.uTime.value = elapsedSec;
      const driftX = (windVec.x * 0.0022 + 0.0065) * dt;
      const driftZ = (windVec.z * 0.0022 + 0.0032) * dt;
      skyObj.uniforms.uWindOffset.value.x += driftX;
      skyObj.uniforms.uWindOffset.value.y += driftZ;

      // 2. Animated water & lava shaders
      for (let i = 0; i < poolUniforms.length; i++) {
        poolUniforms[i].uTime.value = elapsedSec;
      }

      // 3. Rotating corner radar dishes & aviation warning strobes
      for (let i = 0; i < radarDishes.length; i++) {
        radarDishes[i].pivot.rotation.y += radarDishes[i].speed * dt;
      }
      for (let i = 0; i < beaconMats.length; i++) {
        const b = beaconMats[i];
        const pulse = Math.pow(0.5 + 0.5 * Math.sin(elapsedSec * 3.4 + b.phase), 4.0);
        b.mat.emissiveIntensity = 0.25 + pulse * 2.2;
      }

      // 4. Rising volcanic embers swayed by wind
      if (lavaEmbers) {
        const arr = lavaEmbers.posAttr.array;
        const meta = lavaEmbers.meta;
        for (let i = 0; i < meta.length; i++) {
          const m = meta[i];
          m.phase = (m.phase + m.speed * dt) % 1.0;
          const rise = m.phase * m.maxRise;
          const drift = m.phase * 0.65;
          arr[i * 3] = m.bx + Math.sin(elapsedSec * 2.2 + m.sway) * 0.85 + windVec.x * drift;
          arr[i * 3 + 1] = m.by + rise;
          arr[i * 3 + 2] = m.bz + Math.cos(elapsedSec * 1.9 + m.sway) * 0.85 + windVec.z * drift;
        }
        lavaEmbers.posAttr.needsUpdate = true;
      }

      // 5. Live atmospheric wind dust streaks
      if (windMotes) {
        const { inst, mat: wMat, motes, half, dummy } = windMotes;
        const spd = windVec.speed;
        const activeSpeed = Math.max(2.2, spd * 2.8);
        const dirX = spd > 0.15 ? windVec.x / spd : 0.85;
        const dirZ = spd > 0.15 ? windVec.z / spd : 0.52;
        const yaw = Math.atan2(-dirZ, dirX);
        const stretch = 0.6 + Math.min(2.4, spd * 0.24);
        wMat.opacity = Math.min(0.32, 0.08 + spd * 0.025);

        for (let i = 0; i < motes.length; i++) {
          const m = motes[i];
          m.x += dirX * activeSpeed * m.speedMul * dt;
          m.z += dirZ * activeSpeed * m.speedMul * dt;
          if (m.x > half) m.x -= half * 2;
          else if (m.x < -half) m.x += half * 2;
          if (m.z > half) m.z -= half * 2;
          else if (m.z < -half) m.z += half * 2;

          const gy = sampleTerrainHeight(m.x, m.z);
          dummy.position.set(m.x, gy + m.alt, m.z);
          dummy.rotation.set(0, yaw, 0);
          dummy.scale.set(m.scale * stretch, m.scale, 1);
          dummy.updateMatrix();
          inst.setMatrixAt(i, dummy.matrix);
        }
        inst.instanceMatrix.needsUpdate = true;
      }
    }

    function clear() {
      disposeTerrainGroup();
      lastTerrainData = null;
    }

    return {
      group: terrainGroup,
      buildTerrain,
      clear,
      setWind,
      setQuality,
      setWireframeVisible,
      update,
      createEnergyPackMesh,
      updateEnergyPackMesh,
      createAmmoPackMesh,
      updateAmmoPackMesh,
    };
  }

  global.SlingoBattlefield = {
    create: createBattlefieldSystem,
  };
})(window);
