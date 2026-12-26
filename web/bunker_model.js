// Slingo Historical Ashlar Citadel Curtain Walls & Professional Armored Casemate Bunker Module
// Combines authentic siege fortification masonry (battered talus escarps, counterfort buttresses,
// Vauban half-round cordons, machicolation corbels, crenellated merlons with saddleback coping,
// splayed cruciform loopholes, interior chemin-de-ronde wall-walks, corner artillery rondelles,
// and barbican portcullis blast gates) with professional military casemate engineering
// (courtyard conduit aprons, steel-jacketed casemate piers, blast traverses, girdered Flakturm canopy
// with central armored oculus, multi-ring Faraday reactor core, and 4 articulated weapon systems).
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

  function heightFieldToNormalTexture(THREE, heights, size, strength) {
    const data = new Uint8Array(size * size * 4);
    const at = (x, y) => heights[((y + size) % size) * size + ((x + size) % size)];
    for (let y = 0; y < size; y++) {
      for (let x = 0; x < size; x++) {
        const tl = at(x - 1, y - 1), t = at(x, y - 1), tr = at(x + 1, y - 1);
        const l = at(x - 1, y), r = at(x + 1, y);
        const bl = at(x - 1, y + 1), b = at(x, y + 1), br = at(x + 1, y + 1);
        const dx = (tr + 2 * r + br) - (tl + 2 * l + bl);
        const dy = (bl + 2 * b + br) - (tl + 2 * t + tr);
        let nx = -dx * strength;
        let ny = -dy * strength;
        let nz = 1.0;
        const inv = 1.0 / Math.hypot(nx, ny, nz);
        const idx = (y * size + x) * 4;
        data[idx] = Math.round((nx * inv * 0.5 + 0.5) * 255);
        data[idx + 1] = Math.round((ny * inv * 0.5 + 0.5) * 255);
        data[idx + 2] = Math.round((nz * inv * 0.5 + 0.5) * 255);
        data[idx + 3] = 255;
      }
    }
    const tex = new THREE.DataTexture(data, size, size, THREE.RGBAFormat);
    tex.wrapS = tex.wrapT = THREE.RepeatWrapping;
    tex.generateMipmaps = true;
    tex.minFilter = THREE.LinearMipmapLinearFilter;
    tex.magFilter = THREE.LinearFilter;
    tex.needsUpdate = true;
    return tex;
  }

  // Projects uniform world-scale triplanar/box UVs so horizontal ashlar stone courses align seamlessly
  // across extruded battered walls, buttresses, merlons, gatehouse piers, and traverses!
  function applyWorldBoxUVs(geo, metersPerTile) {
    const g = geo.index ? geo.toNonIndexed() : geo;
    g.computeVertexNormals();
    const pos = g.attributes.position;
    const norm = g.attributes.normal;
    const uvs = new Float32Array(pos.count * 2);
    const inv = 1.0 / Math.max(0.25, metersPerTile);
    for (let i = 0; i < pos.count; i++) {
      const px = pos.getX(i), py = pos.getY(i), pz = pos.getZ(i);
      const ax = Math.abs(norm.getX(i));
      const ay = Math.abs(norm.getY(i));
      const az = Math.abs(norm.getZ(i));
      let u, v;
      if (az >= ax && az >= ay) {
        u = px * inv;
        v = py * inv;
      } else if (ax >= ay && ax >= az) {
        u = pz * inv;
        v = py * inv;
      } else {
        u = px * inv;
        v = pz * inv;
      }
      uvs[i * 2] = u;
      uvs[i * 2 + 1] = v;
    }
    g.setAttribute('uv', new pos.constructor(uvs, 2));
    return g;
  }

  function mergeStaticGeometries(THREE, parts) {
    let total = 0;
    const prepped = [];
    for (const part of parts) {
      let g = part.geo.index ? part.geo.toNonIndexed() : part.geo.clone();
      if (part.matrix) g.applyMatrix4(part.matrix);
      if (part.uvTileMeters) {
        g = applyWorldBoxUVs(g, part.uvTileMeters);
      } else {
        g.computeVertexNormals();
      }
      prepped.push(g);
      total += g.attributes.position.count;
    }
    const positions = new Float32Array(total * 3);
    const normals = new Float32Array(total * 3);
    const uvs = new Float32Array(total * 2);
    let offset = 0;
    for (const g of prepped) {
      const c = g.attributes.position.count;
      positions.set(g.attributes.position.array, offset * 3);
      normals.set(g.attributes.normal.array, offset * 3);
      if (g.attributes.uv) uvs.set(g.attributes.uv.array, offset * 2);
      offset += c;
    }
    const out = new THREE.BufferGeometry();
    out.setAttribute('position', new THREE.BufferAttribute(positions, 3));
    out.setAttribute('normal', new THREE.BufferAttribute(normals, 3));
    out.setAttribute('uv', new THREE.BufferAttribute(uvs, 2));
    return out;
  }

  // =========================================================================
  // 1. Procedural Historical Masonry & Military Casemate PBR Textures
  // =========================================================================
  function createBunkerTextures(THREE, maxAniso) {
    const aniso = Math.min(8, Math.max(1, maxAniso || 4));

    // --- 1A. Historical Dressed Ashlar Limestone & Granite Masonry (512x512 seamless) ---
    // 8 horizontal courses per tile (~5.6m per tile -> ~0.70m high x 1.4m wide fortress stone blocks!)
    const aSize = 512;
    const aCanvas = document.createElement('canvas');
    aCanvas.width = aSize;
    aCanvas.height = aSize;
    const ag = aCanvas.getContext('2d');
    const aImg = ag.createImageData(aSize, aSize);
    const aHeights = new Float32Array(aSize * aSize);

    const courses = 8;
    const courseH = aSize / courses; // 64px

    for (let y = 0; y < aSize; y++) {
      const cIdx = Math.floor(y / courseH);
      const ly = y - cIdx * courseH;
      // Alternating header/stretcher historical running bond
      const blocksInCourse = (cIdx % 2 === 0) ? 4 : 5;
      const blockW = aSize / blocksInCourse;
      const rowShift = ((cIdx * 173) % aSize);

      for (let x = 0; x < aSize; x++) {
        const sx = (x + rowShift) % aSize;
        const bIdx = Math.floor(sx / blockW);
        const lx = sx - bIdx * blockW;

        const blockSeed = hash2D(bIdx + cIdx * 13, cIdx * 7, 101);
        const blockSeed2 = hash2D(bIdx * 5, cIdx + 29, 307);

        // Chiseled grain + mineral pitting
        const grain = (hash2D(x >> 1, y >> 1, 503) - 0.5) * 0.16
                    + (hash2D(x >> 3, y >> 3, 709) - 0.5) * 0.22;
        const chiselMarks = Math.sin((lx * 0.55 + ly * 0.45 + blockSeed * 12.0)) * 0.04;

        // Lime mortar joint detection (3px recessed joint)
        const dEdgeY = Math.min(ly, courseH - 1 - ly);
        const dEdgeX = Math.min(lx, blockW - 1 - lx);
        const dEdge = Math.min(dEdgeX, dEdgeY);

        let hVal, r, g, b;
        if (dEdge < 2.6) {
          // Recessed weathered lime-sand mortar joint
          hVal = 0.14 + (hash2D(x, y, 911) - 0.5) * 0.08;
          const mortarLum = 92 + Math.round((hash2D(x >> 1, y >> 1, 977) - 0.5) * 20);
          r = mortarLum + 4;
          g = mortarLum + 2;
          b = mortarLum - 4;
        } else {
          // Drafted margin (chiseled flat border 7px wide) + rusticated bossed stone face center!
          const bossFactor = Math.min(1.0, Math.max(0.0, (dEdge - 2.6) / 7.5));
          hVal = 0.48 + bossFactor * 0.34 + grain + chiselMarks + (blockSeed - 0.5) * 0.10;

          // Natural quarry variation: warm buff limestone, weathered fortress ash-grey, occasional ironstone block
          const baseLum = 132 + (blockSeed - 0.5) * 34 + grain * 58 + chiselMarks * 35 + bossFactor * 10;
          const warmTint = (blockSeed2 - 0.44) * 18;
          r = baseLum + warmTint * 0.85;
          g = baseLum + warmTint * 0.32;
          b = baseLum - warmTint * 0.65;

          // Subtle moss / lichen / soot weathering stains on select lower-porosity stones
          const stain = hash2D(x >> 4, y >> 4, 1201);
          if (stain > 0.80) {
            const k = (stain - 0.80) * 1.9;
            r = r * (1 - k) + 84 * k;
            g = g * (1 - k) + 96 * k;
            b = b * (1 - k) + 68 * k;
          } else if (stain < 0.14) {
            const k = (0.14 - stain) * 2.1;
            r *= (1 - k * 0.35);
            g *= (1 - k * 0.35);
            b *= (1 - k * 0.32);
          }
        }

        aHeights[y * aSize + x] = Math.max(0, Math.min(1, hVal));
        const idx = (y * aSize + x) * 4;
        aImg.data[idx] = Math.max(24, Math.min(242, Math.round(r)));
        aImg.data[idx + 1] = Math.max(24, Math.min(240, Math.round(g)));
        aImg.data[idx + 2] = Math.max(22, Math.min(236, Math.round(b)));
        aImg.data[idx + 3] = 255;
      }
    }
    ag.putImageData(aImg, 0, 0);

    const ashlarMap = new THREE.CanvasTexture(aCanvas);
    ashlarMap.wrapS = ashlarMap.wrapT = THREE.RepeatWrapping;
    ashlarMap.colorSpace = THREE.SRGBColorSpace;
    ashlarMap.anisotropy = aniso;

    const ashlarNormalMap = heightFieldToNormalTexture(THREE, aHeights, aSize, 3.1);
    ashlarNormalMap.anisotropy = aniso;

    // --- 1B. Reinforced Military Casemate Board-Formed Concrete (256x256 seamless) ---
    const cSize = 256;
    const cCanvas = document.createElement('canvas');
    cCanvas.width = cSize;
    cCanvas.height = cSize;
    const cg = cCanvas.getContext('2d');
    const cHeights = new Float32Array(cSize * cSize);
    cg.fillStyle = '#7e8894';
    cg.fillRect(0, 0, cSize, cSize);
    const cRng = mulberry32(44201);

    // Horizontal timber shuttering formwork bands (board-formed bunker concrete!)
    for (let by = 0; by < cSize; by += 32) {
      const shade = 114 + Math.floor((cRng() - 0.5) * 20);
      cg.fillStyle = `rgb(${shade},${shade + 4},${shade + 9})`;
      cg.fillRect(0, by, cSize, 31);
      cg.fillStyle = 'rgba(28, 35, 44, 0.55)';
      cg.fillRect(0, by, cSize, 1.8);
    }
    for (let i = 0; i < 2800; i++) {
      const x = cRng() * cSize;
      const y = cRng() * cSize;
      const v = 96 + Math.floor(cRng() * 62);
      cg.fillStyle = `rgba(${v},${v + 2},${v + 5},0.20)`;
      cg.fillRect(x, y, 2 + cRng() * 5, 1 + cRng() * 2);
    }
    // Rainwater runoff streaks
    for (let i = 0; i < 36; i++) {
      const x = cRng() * cSize;
      const h = 45 + cRng() * 140;
      const grd = cg.createLinearGradient(0, 0, 0, h);
      grd.addColorStop(0, 'rgba(22, 28, 36, 0.30)');
      grd.addColorStop(1, 'rgba(22, 28, 36, 0.0)');
      cg.fillStyle = grd;
      cg.fillRect(x, 0, 2 + cRng() * 4, h);
    }
    // Formwork tie-rod cone holes
    for (const tx of [32, 96, 160, 224]) {
      for (const ty of [16, 80, 144, 208]) {
        cg.fillStyle = 'rgba(18, 23, 30, 0.72)';
        cg.beginPath(); cg.arc(tx, ty, 3.4, 0, Math.PI * 2); cg.fill();
        cg.fillStyle = 'rgba(205, 215, 225, 0.30)';
        cg.beginPath(); cg.arc(tx - 0.9, ty - 0.9, 1.4, 0, Math.PI * 2); cg.fill();
      }
    }
    const cData = cg.getImageData(0, 0, cSize, cSize).data;
    for (let i = 0; i < cSize * cSize; i++) {
      cHeights[i] = cData[i * 4] / 255;
    }
    const casemateMap = new THREE.CanvasTexture(cCanvas);
    casemateMap.wrapS = casemateMap.wrapT = THREE.RepeatWrapping;
    casemateMap.colorSpace = THREE.SRGBColorSpace;
    casemateMap.anisotropy = aniso;
    const casemateNormalMap = heightFieldToNormalTexture(THREE, cHeights, cSize, 2.2);
    casemateNormalMap.anisotropy = aniso;

    // --- 1C. Iron-Studded Fortress Oak & Riveted Blast Armor Plate (256x256) ---
    const gCanvas = document.createElement('canvas');
    gCanvas.width = 256;
    gCanvas.height = 256;
    const gg = gCanvas.getContext('2d');
    gg.fillStyle = '#3d2c1e';
    gg.fillRect(0, 0, 256, 256);
    // Vertical heavy oak gate planks
    for (let px = 0; px < 256; px += 32) {
      const tone = ((px * 7) % 18) - 9;
      gg.fillStyle = `rgb(${68 + tone},${48 + Math.round(tone * 0.7)},${32 + Math.round(tone * 0.5)})`;
      gg.fillRect(px + 2, 0, 28, 256);
      gg.fillStyle = 'rgba(12, 8, 5, 0.75)';
      gg.fillRect(px, 0, 2.2, 256);
    }
    // Horizontal wrought-iron strapping bands + square iron studs
    for (const sy of [24, 88, 152, 216]) {
      gg.fillStyle = '#2d3744';
      gg.fillRect(0, sy, 256, 22);
      gg.strokeStyle = '#64748b';
      gg.lineWidth = 1.5;
      gg.strokeRect(0, sy, 256, 22);
      for (let rx = 16; rx < 256; rx += 32) {
        gg.fillStyle = '#94a3b8';
        gg.fillRect(rx - 3.5, sy + 7.5, 7, 7);
        gg.fillStyle = '#0f172a';
        gg.fillRect(rx + 1.5, sy + 12.5, 3, 3);
      }
    }
    const gateArmorMap = new THREE.CanvasTexture(gCanvas);
    gateArmorMap.wrapS = gateArmorMap.wrapT = THREE.RepeatWrapping;
    gateArmorMap.colorSpace = THREE.SRGBColorSpace;
    gateArmorMap.anisotropy = aniso;

    // --- 1D. Engineered Citadel Courtyard Apron (Flagstone & Armored Conduit Deck, 512x512) ---
    const pCanvas = document.createElement('canvas');
    pCanvas.width = 512;
    pCanvas.height = 512;
    const pg = pCanvas.getContext('2d');
    pg.fillStyle = '#424b56';
    pg.fillRect(0, 0, 512, 512);

    // Dressed stone & concrete courtyard slab grid
    const pRng = mulberry32(77819);
    const slab = 32;
    for (let y = 0; y < 512; y += slab) {
      for (let x = 0; x < 512; x += slab) {
        const v = 58 + Math.floor(pRng() * 20);
        const warm = Math.floor((pRng() - 0.5) * 8);
        pg.fillStyle = `rgb(${v + warm},${v + 3},${v + 7 - warm})`;
        pg.fillRect(x + 1, y + 1, slab - 2, slab - 2);
      }
    }
    // Fine weathering & tire/cart wear grit
    for (let i = 0; i < 3600; i++) {
      const x = pRng() * 512;
      const y = pRng() * 512;
      pg.fillStyle = pRng() > 0.5 ? 'rgba(200,210,220,0.08)' : 'rgba(15,20,28,0.16)';
      pg.fillRect(x, y, 2 + pRng() * 5, 2 + pRng() * 4);
    }

    // Sunken armored power-cable trenches radiating from center (256,256) to pillars & gates
    pg.strokeStyle = '#1e2631';
    pg.lineWidth = 12;
    pg.beginPath();
    pg.moveTo(24, 256); pg.lineTo(488, 256);
    pg.moveTo(256, 24); pg.lineTo(256, 488);
    pg.moveTo(86, 86); pg.lineTo(426, 426);
    pg.moveTo(426, 86); pg.lineTo(86, 426);
    pg.stroke();

    pg.strokeStyle = '#64748b';
    pg.lineWidth = 1.5;
    pg.setLineDash([8, 6]);
    pg.beginPath();
    pg.moveTo(24, 256); pg.lineTo(488, 256);
    pg.moveTo(256, 24); pg.lineTo(256, 488);
    pg.stroke();
    pg.setLineDash([]);

    // Outer perimeter drainage gutter & painted tactical sector rings
    pg.strokeStyle = 'rgba(20, 26, 34, 0.78)';
    pg.lineWidth = 8;
    pg.strokeRect(22, 22, 468, 468);

    pg.strokeStyle = 'rgba(245, 158, 11, 0.50)';
    pg.lineWidth = 4;
    pg.setLineDash([16, 10]);
    pg.beginPath();
    pg.arc(256, 256, 108, 0, Math.PI * 2);
    pg.stroke();

    pg.strokeStyle = 'rgba(56, 189, 248, 0.55)';
    pg.lineWidth = 3;
    pg.beginPath();
    pg.arc(256, 256, 56, 0, Math.PI * 2);
    pg.stroke();
    pg.setLineDash([]);

    // East & West breach lane approach chevrons
    pg.fillStyle = 'rgba(245, 158, 11, 0.48)';
    for (let k = 0; k < 3; k++) {
      // West approach (+X toward center)
      const wx = 44 + k * 24;
      pg.beginPath();
      pg.moveTo(wx, 236); pg.lineTo(wx + 14, 256); pg.lineTo(wx, 276);
      pg.lineTo(wx + 8, 276); pg.lineTo(wx + 22, 256); pg.lineTo(wx + 8, 236);
      pg.closePath(); pg.fill();
      // East approach (-X toward center)
      const ex = 468 - k * 24;
      pg.beginPath();
      pg.moveTo(ex, 236); pg.lineTo(ex - 14, 256); pg.lineTo(ex, 276);
      pg.lineTo(ex - 8, 276); pg.lineTo(ex - 22, 256); pg.lineTo(ex - 8, 236);
      pg.closePath(); pg.fill();
    }

    const courtyardMap = new THREE.CanvasTexture(pCanvas);
    courtyardMap.colorSpace = THREE.SRGBColorSpace;
    courtyardMap.anisotropy = aniso;

    // --- 1E. Weathered Military Hazard Chevron Trim (256x64) ---
    const hCanvas = document.createElement('canvas');
    hCanvas.width = 256;
    hCanvas.height = 64;
    const hg = hCanvas.getContext('2d');
    hg.fillStyle = '#d99416';
    hg.fillRect(0, 0, 256, 64);
    hg.fillStyle = '#181e26';
    for (let x = -64; x < 320; x += 48) {
      hg.beginPath();
      hg.moveTo(x, 0); hg.lineTo(x + 24, 0);
      hg.lineTo(x + 56, 64); hg.lineTo(x + 32, 64);
      hg.closePath(); hg.fill();
    }
    for (let i = 0; i < 280; i++) {
      hg.fillStyle = pRng() > 0.5 ? 'rgba(255,255,255,0.12)' : 'rgba(15,20,28,0.24)';
      hg.fillRect(pRng() * 256, pRng() * 64, 3 + pRng() * 6, 2);
    }
    const hazardMap = new THREE.CanvasTexture(hCanvas);
    hazardMap.wrapS = hazardMap.wrapT = THREE.RepeatWrapping;
    hazardMap.colorSpace = THREE.SRGBColorSpace;
    hazardMap.anisotropy = aniso;

    return {
      ashlarMap,
      ashlarNormalMap,
      casemateMap,
      casemateNormalMap,
      gateArmorMap,
      courtyardMap,
      hazardMap,
    };
  }

  function createSharedMaterials(THREE, tex) {
    return {
      ashlarShared: new THREE.MeshStandardMaterial({
        color: 0xc2bcb0,
        map: tex.ashlarMap,
        normalMap: tex.ashlarNormalMap,
        normalScale: new THREE.Vector2(1.15, 1.15),
        roughness: 0.88,
        metalness: 0.05,
      }),
      copingStone: new THREE.MeshStandardMaterial({
        color: 0xa49e92,
        map: tex.ashlarMap,
        normalMap: tex.ashlarNormalMap,
        normalScale: new THREE.Vector2(0.75, 0.75),
        roughness: 0.82,
        metalness: 0.06,
      }),
      casemateConcrete: new THREE.MeshStandardMaterial({
        color: 0x9aa4b0,
        map: tex.casemateMap,
        normalMap: tex.casemateNormalMap,
        normalScale: new THREE.Vector2(0.95, 0.95),
        roughness: 0.86,
        metalness: 0.08,
      }),
      wroughtIron: new THREE.MeshStandardMaterial({
        color: 0x2a333f,
        roughness: 0.46,
        metalness: 0.74,
      }),
      armorSteel: new THREE.MeshStandardMaterial({
        color: 0x3b4756,
        roughness: 0.38,
        metalness: 0.76,
      }),
      brassTrim: new THREE.MeshStandardMaterial({
        color: 0xc8994d,
        roughness: 0.32,
        metalness: 0.82,
      }),
      loopholeDark: new THREE.MeshStandardMaterial({
        color: 0x090c10,
        roughness: 0.96,
        metalness: 0.04,
      }),
      hazardTrim: new THREE.MeshStandardMaterial({
        color: 0xffffff,
        map: tex.hazardMap,
        roughness: 0.58,
        metalness: 0.22,
      }),
      courtyardDeck: new THREE.MeshStandardMaterial({
        color: 0xb8c0c8,
        map: tex.courtyardMap,
        bumpMap: tex.courtyardMap,
        bumpScale: 0.05,
        roughness: 0.88,
        metalness: 0.10,
      }),
      oculusGlass: new THREE.MeshStandardMaterial({
        color: 0x38bdf8,
        emissive: 0x0284c7,
        emissiveIntensity: 0.28,
        roughness: 0.18,
        metalness: 0.55,
        transparent: true,
        opacity: 0.34,
      }),
      opticTeal: new THREE.MeshStandardMaterial({
        color: 0x0d9488,
        emissive: 0x2dd4bf,
        emissiveIntensity: 0.85,
        roughness: 0.12,
        metalness: 0.88,
      }),
      ruinRubble: new THREE.MeshStandardMaterial({
        color: 0x857f75,
        map: tex.ashlarMap,
        normalMap: tex.ashlarNormalMap,
        normalScale: new THREE.Vector2(1.25, 1.25),
        roughness: 0.94,
        metalness: 0.04,
      }),
    };
  }

  let cached = null;
  function getAssets(THREE, renderer) {
    if (!cached) {
      const maxAniso = renderer && renderer.capabilities ? renderer.capabilities.getMaxAnisotropy() : 4;
      const tex = createBunkerTextures(THREE, maxAniso);
      const mat = createSharedMaterials(THREE, tex);
      cached = { tex, mat };
    }
    return cached;
  }

  // =========================================================================
  // 2. Historical Curtain Wall Builder (5-Part Escarp + Merlons + Chemin-de-Ronde)
  // =========================================================================
  // Local space: X in [-L/2, +L/2], Y in [0, H], Z in [-T/2, +T/2], +Z = OUTWARD, -Z = INWARD
  function buildHistoricalWallSegment(THREE, spanLen, height, thickness, tex, sharedMat) {
    const group = new THREE.Group();
    const intact = new THREE.Group();
    const ruin = new THREE.Group();
    ruin.visible = false;
    group.add(intact);
    group.add(ruin);

    const halfT = thickness * 0.5; // 1.75m
    const hScale = height / 8.5;
    const tileScale = 5.6;

    // Per-segment masonry material so battle-damage scorching can tint individual walls cleanly
    const wallMat = sharedMat.ashlarShared.clone();

    // 1. Extruded 5-Part Historical Escarp Cross-Section (extruded along X from -L/2 to +L/2)
    // Shape defined in (x = Z_local, y = Y_local), then rotated around Y by -PI/2 so depth -> +X!
    const prof = new THREE.Shape();
    prof.moveTo(-halfT + 0.04, 0);                        // inner courtyard base
    prof.lineTo(halfT, 0);                                // outer toe of battered talus plinth (+1.75)
    prof.lineTo(halfT * 0.72, 2.40 * hScale);             // sloped talus escarp face (+1.26)
    prof.lineTo(halfT * 0.65, 2.58 * hScale);             // chamfered plinth water-table stringcourse
    prof.lineTo(halfT * 0.58, 6.38 * hScale);             // main ashlar curtain wall with subtle 2.5° batter
    prof.lineTo(halfT * 0.73, 6.56 * hScale);             // projecting Vauban half-round stone cordon lower lip
    prof.lineTo(halfT * 0.73, 6.76 * hScale);             // stone cordon crest
    prof.lineTo(halfT * 0.64, 6.86 * hScale);             // parapet base setback
    prof.lineTo(halfT * 0.64, 7.22 * hScale);             // outer breastwork sill under crenels
    prof.lineTo(0.14, 7.12 * hScale);                     // beveled artillery/musket embrasure sill slope
    prof.lineTo(0.14, 6.48 * hScale);                     // inner face of outer parapet
    prof.lineTo(-halfT * 0.76, 6.48 * hScale);            // Chemin-de-Ronde (巡城马道) stone walkway deck
    prof.lineTo(-halfT * 0.76, 7.08 * hScale);            // inner safety parapet curb
    prof.lineTo(-halfT * 0.92, 7.08 * hScale);            // inner curb outer edge
    prof.lineTo(-halfT + 0.04, 0);                        // inner battered courtyard wall face
    prof.closePath();

    const bodyExtrude = new THREE.ExtrudeGeometry(prof, {
      depth: spanLen,
      bevelEnabled: false,
    });
    // Map: shapeX -> +Z, shapeY -> +Y, extrudeZ -> +X centered at 0
    bodyExtrude.rotateY(Math.PI / 2);
    bodyExtrude.scale(1, 1, -1); // keep outward shapeX on +Z and preserve winding? Wait: negative scale flips winding!
    // Let's avoid negative scale so face normals never invert!
    // With rotateY(-Math.PI / 2): (x_shape, y_shape, z_ext) -> (-z_ext, y_shape, x_shape)!
    // Let's verify: rotateY(-Math.PI / 2) sends (1,0,0) -> (0,0,1) (+Z!) and (0,0,1) -> (-1,0,0) (-X)!
    // Then translate(+spanLen/2, 0, 0) puts X in [-spanLen/2, +spanLen/2] and shapeX directly on +Z with +1 determinant!
    const cleanExtrude = new THREE.ExtrudeGeometry(prof, {
      depth: spanLen,
      bevelEnabled: false,
    });
    cleanExtrude.rotateY(-Math.PI / 2);
    cleanExtrude.translate(spanLen * 0.5, 0, 0);
    bodyExtrude.dispose();

    const masonryParts = [{ geo: cleanExtrude, uvTileMeters: tileScale }];
    const copingParts = [];
    const darkParts = [];
    const ironParts = [];

    const m4 = new THREE.Matrix4();

    // 2. Exterior Sloped Counterfort Buttresses (外侧石砌斜坡扶壁墩)
    const buttressCount = Math.max(2, Math.round(spanLen / 8.2));
    const bShape = new THREE.Shape();
    bShape.moveTo(halfT * 0.52, 0);
    bShape.lineTo(halfT + 0.12, 0);
    bShape.lineTo(halfT * 0.68, 5.95 * hScale);
    bShape.lineTo(halfT * 0.52, 6.28 * hScale);
    bShape.closePath();
    const bWidth = 1.38;
    const baseButtress = new THREE.ExtrudeGeometry(bShape, { depth: bWidth, bevelEnabled: false });
    baseButtress.rotateY(-Math.PI / 2);
    baseButtress.translate(bWidth * 0.5, 0, 0);

    for (let bi = 0; bi < buttressCount; bi++) {
      const bx = -spanLen * 0.5 + ((bi + 0.5) / buttressCount) * spanLen;
      m4.makeTranslation(bx, 0, 0);
      masonryParts.push({ geo: baseButtress, matrix: m4.clone(), uvTileMeters: tileScale });
    }

    // 3. Stepped Stone Machicolation Corbel Brackets (挑出堞口石托臂) under the Cordon
    const corbelSpacing = 2.05;
    const corbelCount = Math.max(3, Math.floor((spanLen - 1.2) / corbelSpacing));
    const baseCorbel = new THREE.BoxGeometry(0.36, 0.72 * hScale, 0.34);
    for (let ci = 0; ci <= corbelCount; ci++) {
      const cx = -spanLen * 0.5 + 0.7 + (ci / Math.max(1, corbelCount)) * (spanLen - 1.4);
      m4.makeTranslation(cx, 6.18 * hScale, halfT * 0.66);
      masonryParts.push({ geo: baseCorbel, matrix: m4.clone(), uvTileMeters: tileScale });
    }

    // 4. Crenellated Battlement Parapet: Merlons (雉堞垛墙), Saddleback Coping Stones & Cruciform Loopholes (十字射孔)
    const pitch = 3.65;
    const merlonCount = Math.max(3, Math.round(spanLen / pitch));
    const actualPitch = spanLen / merlonCount;
    const merlonW = actualPitch * 0.64;
    const merlonH = 1.18 * hScale;
    const merlonD = 0.96;
    const merlonZ = halfT * 0.64 - merlonD * 0.5;
    const merlonY = 7.22 * hScale + merlonH * 0.5;

    const baseMerlon = new THREE.BoxGeometry(merlonW, merlonH, merlonD);
    // Saddleback sloped coping stone cap (斜坡压顶石)
    const capShape = new THREE.Shape();
    capShape.moveTo(-merlonD * 0.56, 0);
    capShape.lineTo(merlonD * 0.56, 0);
    capShape.lineTo(merlonD * 0.48, 0.14 * hScale);
    capShape.lineTo(0, 0.24 * hScale);
    capShape.lineTo(-merlonD * 0.48, 0.14 * hScale);
    capShape.closePath();
    const baseCap = new THREE.ExtrudeGeometry(capShape, { depth: merlonW + 0.14, bevelEnabled: false });
    baseCap.rotateY(-Math.PI / 2);
    baseCap.translate((merlonW + 0.14) * 0.5, 0, 0);

    const slitVert = new THREE.BoxGeometry(0.14, 0.74 * hScale, 0.14);
    const slitCross = new THREE.BoxGeometry(0.42, 0.13 * hScale, 0.14);
    const tieAnchorVert = new THREE.BoxGeometry(0.12, 0.92 * hScale, 0.08);
    const tieAnchorHoriz = new THREE.BoxGeometry(0.42, 0.12 * hScale, 0.08);

    for (let mi = 0; mi < merlonCount; mi++) {
      const mx = -spanLen * 0.5 + (mi + 0.5) * actualPitch;
      m4.makeTranslation(mx, merlonY, merlonZ);
      masonryParts.push({ geo: baseMerlon, matrix: m4.clone(), uvTileMeters: tileScale });

      m4.makeTranslation(mx, 7.22 * hScale + merlonH, merlonZ);
      copingParts.push({ geo: baseCap, matrix: m4.clone(), uvTileMeters: tileScale });

      // Cruciform arrow/gun loophole on merlon exterior face
      m4.makeTranslation(mx, merlonY - 0.04, halfT * 0.64 + 0.01);
      darkParts.push({ geo: slitVert, matrix: m4.clone() });
      m4.makeTranslation(mx, merlonY + 0.06, halfT * 0.64 + 0.01);
      darkParts.push({ geo: slitCross, matrix: m4.clone() });

      // Forged wrought-iron masonry tie-rod anchor plates on alternate bays
      if (mi % 2 === 0) {
        m4.makeTranslation(mx, 4.65 * hScale, halfT * 0.61 + 0.03);
        ironParts.push({ geo: tieAnchorVert, matrix: m4.clone() });
        ironParts.push({ geo: tieAnchorHoriz, matrix: m4.clone() });
      }
    }

    // 5. Interior Courtyard Wall-Walk Pilasters & Recessed Arched Ammo Niches (-Z courtyard side)
    const nicheBox = new THREE.BoxGeometry(1.45, 1.85 * hScale, 0.22);
    const pilasterBox = new THREE.BoxGeometry(0.75, 6.45 * hScale, 0.34);
    for (let ni = 0; ni < buttressCount; ni++) {
      const nx = -spanLen * 0.5 + ((ni + 0.5) / buttressCount) * spanLen;
      m4.makeTranslation(nx, 3.22 * hScale, -halfT + 0.18);
      masonryParts.push({ geo: pilasterBox, matrix: m4.clone(), uvTileMeters: tileScale });
      if (ni < buttressCount - 1) {
        const midNx = nx + (spanLen / buttressCount) * 0.5;
        m4.makeTranslation(midNx, 1.25 * hScale, -halfT + 0.09);
        darkParts.push({ geo: nicheBox, matrix: m4.clone() });
      }
    }

    const mainWallMesh = new THREE.Mesh(mergeStaticGeometries(THREE, masonryParts), wallMat);
    mainWallMesh.castShadow = true;
    mainWallMesh.receiveShadow = true;
    intact.add(mainWallMesh);

    if (copingParts.length) {
      const copingMesh = new THREE.Mesh(mergeStaticGeometries(THREE, copingParts), sharedMat.copingStone);
      copingMesh.castShadow = true;
      copingMesh.receiveShadow = true;
      intact.add(copingMesh);
    }
    if (darkParts.length) {
      const darkMesh = new THREE.Mesh(mergeStaticGeometries(THREE, darkParts), sharedMat.loopholeDark);
      intact.add(darkMesh);
    }
    if (ironParts.length) {
      const ironMesh = new THREE.Mesh(mergeStaticGeometries(THREE, ironParts), sharedMat.wroughtIron);
      intact.add(ironMesh);
    }

    // 6. Breached Ruin Foundation Sill (visible when wall is breached so it never vanishes into thin air!)
    const ruinParts = [];
    const sillBase = new THREE.BoxGeometry(spanLen, 0.24, thickness * 0.92);
    m4.makeTranslation(0, 0.12, 0);
    ruinParts.push({ geo: sillBase, matrix: m4.clone(), uvTileMeters: tileScale });

    const rnd = mulberry32(Math.round(spanLen * 97 + height * 31));
    const blockGeo = new THREE.BoxGeometry(1.15, 0.55, 0.95);
    // Jagged broken masonry stubs at extreme left/right ends + low drive-over rubble stones
    for (const endSign of [-1, 1]) {
      for (let k = 0; k < 3; k++) {
        const bx = endSign * (spanLen * 0.5 - 0.65 - k * 0.55);
        const bh = (1.15 - k * 0.34);
        m4.makeRotationY((rnd() - 0.5) * 0.28);
        m4.setPosition(bx, bh * 0.5, (rnd() - 0.5) * 0.75);
        const stub = new THREE.BoxGeometry(1.05, bh, 1.35);
        ruinParts.push({ geo: stub, matrix: m4.clone(), uvTileMeters: tileScale });
      }
    }
    for (let r = 0; r < 8; r++) {
      const rx = (rnd() - 0.5) * (spanLen - 3.6);
      const rz = (rnd() - 0.5) * (thickness * 0.85);
      m4.makeRotationY(rnd() * Math.PI);
      m4.setPosition(rx, 0.18, rz);
      ruinParts.push({ geo: blockGeo, matrix: m4.clone(), uvTileMeters: tileScale });
    }
    const ruinMesh = new THREE.Mesh(mergeStaticGeometries(THREE, ruinParts), sharedMat.ruinRubble);
    ruinMesh.receiveShadow = true;
    ruin.add(ruinMesh);

    return { group, intact, ruin, mat: wallMat, baseColor: 0xc2bcb0 };
  }

  // =========================================================================
  // 3. Fortified Barbican Gatehouse & Wrought-Iron Portcullis Blast Gate
  // =========================================================================
  function buildHistoricalGateSegment(THREE, spanLen, height, thickness, tex, sharedMat) {
    const group = new THREE.Group();
    const intact = new THREE.Group();
    const ruin = new THREE.Group();
    ruin.visible = false;
    group.add(intact);
    group.add(ruin);

    const tileScale = 5.6;
    const gateMat = new THREE.MeshStandardMaterial({
      color: 0xd4a373,
      map: tex.gateArmorMap,
      bumpMap: tex.gateArmorMap,
      bumpScale: 0.045,
      emissive: 0x3b1806,
      emissiveIntensity: 0.28,
      roughness: 0.56,
      metalness: 0.48,
    });

    // 1. Flanking Rusticated Stone Gatehouse Quoin Piers + Machicolated Arch Lintel
    const pierW = 1.65;
    const clearSpan = Math.max(4.0, spanLen - pierW * 2);
    const masonryParts = [];
    const m4 = new THREE.Matrix4();

    const pierGeo = new THREE.BoxGeometry(pierW, height + 0.45, thickness * 1.04);
    const pierCap = new THREE.BoxGeometry(pierW + 0.28, 0.36, thickness * 1.12);
    for (const side of [-1, 1]) {
      const px = side * (spanLen * 0.5 - pierW * 0.5);
      m4.makeTranslation(px, (height + 0.45) * 0.5, 0);
      masonryParts.push({ geo: pierGeo, matrix: m4.clone(), uvTileMeters: tileScale });
      m4.makeTranslation(px, height + 0.62, 0);
      masonryParts.push({ geo: pierCap, matrix: m4.clone(), uvTileMeters: tileScale });
    }
    // Overhead stone gatehouse architrave lintel & parapet breastwork
    const lintelH = 1.35;
    const lintelGeo = new THREE.BoxGeometry(clearSpan + 0.4, lintelH, thickness * 0.96);
    m4.makeTranslation(0, height - lintelH * 0.5 + 0.15, 0);
    masonryParts.push({ geo: lintelGeo, matrix: m4.clone(), uvTileMeters: tileScale });

    // Gatehouse upper merlons above lintel
    const gMerlonGeo = new THREE.BoxGeometry(1.85, 0.92, 0.95);
    for (const mx of [-clearSpan * 0.32, 0, clearSpan * 0.32]) {
      m4.makeTranslation(mx, height + 0.60, thickness * 0.26);
      masonryParts.push({ geo: gMerlonGeo, matrix: m4.clone(), uvTileMeters: tileScale });
    }
    const frameMesh = new THREE.Mesh(mergeStaticGeometries(THREE, masonryParts), sharedMat.ashlarShared);
    frameMesh.castShadow = true;
    frameMesh.receiveShadow = true;
    intact.add(frameMesh);

    // 2. Recessed Double-Leaf Iron-Studded Oak & Steel Fortress Blast Doors
    const doorH = Math.max(2.0, height - lintelH + 0.15);
    const leafGeo = new THREE.BoxGeometry(clearSpan * 0.49, doorH, 0.62);
    for (const side of [-1, 1]) {
      const leaf = new THREE.Mesh(leafGeo, gateMat);
      leaf.position.set(side * clearSpan * 0.25, doorH * 0.5, -0.14);
      leaf.castShadow = true;
      leaf.receiveShadow = true;
      intact.add(leaf);
    }

    // 3. Exterior Lowered Wrought-Iron Spiked Portcullis Grille (锻铁千斤闸) + Locking Drawbar
    const ironParts = [];
    const barCount = Math.max(7, Math.round(clearSpan / 1.45));
    const vBarGeo = new THREE.BoxGeometry(0.16, doorH - 0.15, 0.16);
    for (let bi = 0; bi < barCount; bi++) {
      const bx = -clearSpan * 0.46 + (bi / Math.max(1, barCount - 1)) * (clearSpan * 0.92);
      m4.makeTranslation(bx, doorH * 0.5, 0.48);
      ironParts.push({ geo: vBarGeo, matrix: m4.clone() });
    }
    const hBarGeo = new THREE.BoxGeometry(clearSpan, 0.18, 0.20);
    for (const hy of [0.22, 0.48, 0.74, 0.94]) {
      m4.makeTranslation(0, doorH * hy, 0.48);
      ironParts.push({ geo: hBarGeo, matrix: m4.clone() });
    }
    // Massive interior timber-and-iron locking drawbar
    const drawbarGeo = new THREE.BoxGeometry(clearSpan + 0.8, 0.36, 0.38);
    m4.makeTranslation(0, doorH * 0.46, -0.56);
    ironParts.push({ geo: drawbarGeo, matrix: m4.clone() });

    const portcullisMesh = new THREE.Mesh(mergeStaticGeometries(THREE, ironParts), sharedMat.wroughtIron);
    portcullisMesh.castShadow = true;
    intact.add(portcullisMesh);

    // 4. Military Hazard Clearance Beam & Armored Threshold Sill
    const hazardBeam = new THREE.Mesh(
      new THREE.BoxGeometry(clearSpan, 0.42, thickness * 1.02),
      sharedMat.hazardTrim
    );
    hazardBeam.position.set(0, height - lintelH + 0.06, 0);
    intact.add(hazardBeam);

    const sillPlate = new THREE.Mesh(
      new THREE.BoxGeometry(spanLen, 0.14, thickness * 0.98),
      sharedMat.hazardTrim
    );
    sillPlate.position.set(0, 0.07, 0);
    sillPlate.receiveShadow = true;
    group.add(sillPlate); // Stays visible on ground even after breach!

    // 5. Breached Gatehouse Jamb Stubs (non-blocking side remnants when gate is blown open)
    const ruinParts = [];
    const stubGeo = new THREE.BoxGeometry(1.15, 1.35, thickness * 0.85);
    for (const side of [-1, 1]) {
      m4.makeTranslation(side * (spanLen * 0.5 - 0.58), 0.68, 0);
      ruinParts.push({ geo: stubGeo, matrix: m4.clone(), uvTileMeters: tileScale });
    }
    const ruinMesh = new THREE.Mesh(mergeStaticGeometries(THREE, ruinParts), sharedMat.ruinRubble);
    ruinMesh.receiveShadow = true;
    ruin.add(ruinMesh);

    return { group, intact, ruin, mat: gateMat, baseColor: 0xd4a373 };
  }

  // =========================================================================
  // 4. Corner Artillery Bastion Rondelle (石砌圆形棱堡角楼炮台基座)
  // =========================================================================
  function buildCornerBastionDrum(THREE, wallHeight, sharedMat) {
    const grp = new THREE.Group();
    const tileScale = 5.6;
    const parts = [];
    const m4 = new THREE.Matrix4();

    // Battered circular stone bastion drum (baseR 2.52 -> topR 2.08, height = wallHeight + 0.52)
    const drumH = wallHeight + 0.48;
    const drumGeo = new THREE.CylinderGeometry(2.08, 2.54, drumH, 16);
    m4.makeTranslation(0, drumH * 0.5, 0);
    parts.push({ geo: drumGeo, matrix: m4.clone(), uvTileMeters: tileScale });

    // Projecting stone cordon torus collar at cordon height
    const cordonGeo = new THREE.CylinderGeometry(2.34, 2.30, 0.36, 16);
    m4.makeTranslation(0, wallHeight * 0.78, 0);
    parts.push({ geo: cordonGeo, matrix: m4.clone(), uvTileMeters: tileScale });

    // 6 Castellated radial gun-platform parapet merlons around the bastion rim
    const cMerlon = new THREE.BoxGeometry(0.95, 0.72, 0.48);
    for (let i = 0; i < 6; i++) {
      const a = (i / 6) * Math.PI * 2;
      m4.makeRotationY(-a);
      m4.setPosition(Math.sin(a) * 1.88, drumH + 0.34, Math.cos(a) * 1.88);
      parts.push({ geo: cMerlon, matrix: m4.clone(), uvTileMeters: tileScale });
    }

    const mesh = new THREE.Mesh(mergeStaticGeometries(THREE, parts), sharedMat.ashlarShared);
    mesh.castShadow = true;
    mesh.receiveShadow = true;
    grp.add(mesh);

    // Cast-steel gun-platform deck plate on top of the bastion
    const deck = new THREE.Mesh(
      new THREE.CylinderGeometry(1.96, 1.96, 0.16, 16),
      sharedMat.armorSteel
    );
    deck.position.y = drumH + 0.06;
    deck.receiveShadow = true;
    grp.add(deck);

    return grp;
  }

  // =========================================================================
  // 5. Casemate Pillars, Blast Traverses, Girdered Canopy & Faraday Core
  // =========================================================================
  function buildCasematePillarOrTraverse(THREE, sx, sy, sz, sharedMat) {
    const group = new THREE.Group();
    const intact = new THREE.Group();
    const ruin = new THREE.Group();
    ruin.visible = false;
    group.add(intact);
    group.add(ruin);

    const isRoofPillar = sy >= 7.5 && sx <= 3.2 && sz <= 3.2;
    const mat = sharedMat.casemateConcrete.clone();
    const tileScale = 4.8;
    const m4 = new THREE.Matrix4();

    if (isRoofPillar) {
      // Heavy Steel-Jacketed Octagonal Casemate Support Column (2.5m x 2.5m x 8.8m)
      const rCol = Math.min(sx, sz) * 0.46;
      const colGeo = applyWorldBoxUVs(new THREE.CylinderGeometry(rCol, rCol * 1.08, sy, 8), tileScale);
      const colMesh = new THREE.Mesh(colGeo, mat);
      colMesh.position.y = sy * 0.5;
      colMesh.castShadow = true;
      colMesh.receiveShadow = true;
      intact.add(colMesh);

      // Flared armored base plinth + upper steel truss corbel capital + 4 corner steel angles
      const steelParts = [];
      const plinth = new THREE.BoxGeometry(sx * 1.04, 0.72, sz * 1.04);
      m4.makeTranslation(0, 0.36, 0);
      steelParts.push({ geo: plinth, matrix: m4.clone() });

      const capital = new THREE.CylinderGeometry(rCol * 1.52, rCol * 1.04, 1.25, 8);
      m4.makeTranslation(0, sy - 0.62, 0);
      steelParts.push({ geo: capital, matrix: m4.clone() });

      const flange = new THREE.BoxGeometry(0.22, sy - 1.2, 0.22);
      for (const fx of [-1, 1]) {
        for (const fz of [-1, 1]) {
          m4.makeTranslation(fx * rCol * 0.74, sy * 0.5, fz * rCol * 0.74);
          steelParts.push({ geo: flange, matrix: m4.clone() });
        }
      }
      const steelMesh = new THREE.Mesh(mergeStaticGeometries(THREE, steelParts), sharedMat.armorSteel);
      steelMesh.castShadow = true;
      intact.add(steelMesh);

      // Military caution stencil collar at vehicle eye level
      const collar = new THREE.Mesh(
        new THREE.CylinderGeometry(rCol * 1.07, rCol * 1.07, 0.54, 8),
        sharedMat.hazardTrim
      );
      collar.position.y = 2.65;
      intact.add(collar);
    } else {
      // Interior Sloped Blast-Deflector Traverse Wall (防爆折墙掩体)
      const longAlongX = sx >= sz;
      const len = longAlongX ? sx : sz;
      const dep = longAlongX ? sz : sx;
      const halfD = dep * 0.5;

      const tShape = new THREE.Shape();
      tShape.moveTo(-halfD, 0);
      tShape.lineTo(halfD, 0);
      tShape.lineTo(halfD, 0.75);
      tShape.lineTo(halfD * 0.72, sy - 0.35);
      tShape.lineTo(halfD * 0.55, sy);
      tShape.lineTo(-halfD * 0.55, sy);
      tShape.lineTo(-halfD * 0.72, sy - 0.35);
      tShape.lineTo(-halfD, 0.75);
      tShape.closePath();

      const tExt = new THREE.ExtrudeGeometry(tShape, { depth: len, bevelEnabled: false });
      tExt.rotateY(-Math.PI / 2);
      tExt.translate(len * 0.5, 0, 0);
      if (!longAlongX) tExt.rotateY(Math.PI / 2);

      const tMesh = new THREE.Mesh(applyWorldBoxUVs(tExt, tileScale), mat);
      tMesh.castShadow = true;
      tMesh.receiveShadow = true;
      intact.add(tMesh);

      // Armored steel end-bumpers, coping cap & recessed horizontal observation slit
      const armorParts = [];
      const capGeo = new THREE.BoxGeometry(
        longAlongX ? len + 0.16 : dep * 1.18,
        0.22,
        longAlongX ? dep * 1.18 : len + 0.16
      );
      m4.makeTranslation(0, sy + 0.08, 0);
      armorParts.push({ geo: capGeo, matrix: m4.clone() });

      for (const sgn of [-1, 1]) {
        const endGuard = new THREE.BoxGeometry(
          longAlongX ? 0.32 : dep * 0.96,
          sy * 0.92,
          longAlongX ? dep * 0.96 : 0.32
        );
        m4.makeTranslation(
          longAlongX ? sgn * (len * 0.5 - 0.14) : 0,
          sy * 0.46,
          longAlongX ? 0 : sgn * (len * 0.5 - 0.14)
        );
        armorParts.push({ geo: endGuard, matrix: m4.clone() });
      }
      const armorMesh = new THREE.Mesh(mergeStaticGeometries(THREE, armorParts), sharedMat.armorSteel);
      intact.add(armorMesh);

      // Caution base stripe
      const stripe = new THREE.Mesh(
        new THREE.BoxGeometry(sx * 1.01, 0.36, sz * 1.01),
        sharedMat.hazardTrim
      );
      stripe.position.y = 0.22;
      intact.add(stripe);
    }

    // Low concrete rubble footing when destroyed
    const stub = new THREE.Mesh(
      new THREE.BoxGeometry(sx * 0.92, 0.24, sz * 0.92),
      sharedMat.ruinRubble
    );
    stub.position.y = 0.12;
    ruin.add(stub);

    return { group, intact, ruin, mat, baseColor: 0x9aa4b0 };
  }

  // Builds the Flakturm / Armored Artillery Casemate Canopy with underside steel box-girders & central oculus!
  function buildCasemateRoofCanopy(THREE, sx, sy, sz, sharedMat) {
    const group = new THREE.Group();
    const mat = sharedMat.casemateConcrete.clone();
    const halfW = sx * 0.5;
    const halfD = sz * 0.5;
    const oculusR = Math.min(5.2, Math.min(halfW, halfD) * 0.38);

    // Sculpted 2D plan with central octagonal armored inspection oculus (lets top-down cameras see the core naturally!)
    const plan = new THREE.Shape();
    const ch = 2.4; // chamfered military casemate corners
    plan.moveTo(-halfW + ch, -halfD);
    plan.lineTo(halfW - ch, -halfD);
    plan.lineTo(halfW, -halfD + ch);
    plan.lineTo(halfW, halfD - ch);
    plan.lineTo(halfW - ch, halfD);
    plan.lineTo(-halfW + ch, halfD);
    plan.lineTo(-halfW, halfD - ch);
    plan.lineTo(-halfW, -halfD + ch);
    plan.closePath();

    const hole = new THREE.Path();
    const sides = 8;
    for (let i = sides; i >= 0; i--) {
      const a = (i / sides) * Math.PI * 2;
      const hx = Math.cos(a) * oculusR;
      const hy = Math.sin(a) * oculusR;
      if (i === sides) hole.moveTo(hx, hy);
      else hole.lineTo(hx, hy);
    }
    plan.holes.push(hole);

    const slabGeo = new THREE.ExtrudeGeometry(plan, {
      depth: sy * 0.72,
      bevelEnabled: true,
      bevelThickness: sy * 0.16,
      bevelSize: 0.45,
      bevelSegments: 1,
    });
    slabGeo.rotateX(-Math.PI / 2);
    slabGeo.translate(0, sy * 0.16, 0);

    const slabMesh = new THREE.Mesh(applyWorldBoxUVs(slabGeo, 6.0), mat);
    slabMesh.receiveShadow = true;
    group.add(slabMesh);

    // Underside Heavy Steel Box-Girder Truss Grid & Central Oculus Blast-Grate Ribs
    const girderParts = [];
    const m4 = new THREE.Matrix4();
    const beamOffsets = [-halfW + 1.35, -oculusR - 0.35, oculusR + 0.35, halfW - 1.35];
    const gAlongX = new THREE.BoxGeometry(sx - 1.2, 0.56, 0.46);
    const gAlongZ = new THREE.BoxGeometry(0.46, 0.56, sz - 1.2);
    for (const off of beamOffsets) {
      m4.makeTranslation(0, -0.14, off);
      girderParts.push({ geo: gAlongX, matrix: m4.clone() });
      m4.makeTranslation(off, -0.14, 0);
      girderParts.push({ geo: gAlongZ, matrix: m4.clone() });
    }
    // Cross-ribs spanning the central oculus blast grate + octagonal collar ring
    const grateBarX = new THREE.BoxGeometry(oculusR * 2.04, 0.28, 0.24);
    const grateBarZ = new THREE.BoxGeometry(0.24, 0.28, oculusR * 2.04);
    for (const goff of [-oculusR * 0.42, 0, oculusR * 0.42]) {
      m4.makeTranslation(0, sy * 0.48, goff);
      girderParts.push({ geo: grateBarX, matrix: m4.clone() });
      m4.makeTranslation(goff, sy * 0.48, 0);
      girderParts.push({ geo: grateBarZ, matrix: m4.clone() });
    }
    // Rooftop armored perimeter parapet curb
    const rimX = new THREE.BoxGeometry(sx - 3.6, 0.42, 0.44);
    const rimZ = new THREE.BoxGeometry(0.44, 0.42, sz - 3.6);
    for (const sgn of [-1, 1]) {
      m4.makeTranslation(0, sy + 0.14, sgn * (halfD - 0.65));
      girderParts.push({ geo: rimX, matrix: m4.clone() });
      m4.makeTranslation(sgn * (halfW - 0.65), sy + 0.14, 0);
      girderParts.push({ geo: rimZ, matrix: m4.clone() });
    }

    const girderMesh = new THREE.Mesh(mergeStaticGeometries(THREE, girderParts), sharedMat.armorSteel);
    group.add(girderMesh);

    // Armored ballistic skylight ring inside the central oculus
    const oculusLens = new THREE.Mesh(
      new THREE.CylinderGeometry(oculusR * 0.98, oculusR * 0.98, 0.12, 8),
      sharedMat.oculusGlass
    );
    oculusLens.position.y = sy * 0.52;
    group.add(oculusLens);

    return { group, intact: group, ruin: null, mat, baseColor: 0x9aa4b0 };
  }

  // Builds the Central Citadel Faraday Power Reactor Core
  function buildReactorCoreAssembly(THREE, sx, sy, sharedMat) {
    const group = new THREE.Group();
    const coreMat = new THREE.MeshStandardMaterial({
      color: 0x0ea5e9,
      emissive: 0x0284c7,
      emissiveIntensity: 1.05,
      roughness: 0.18,
      metalness: 0.45,
    });

    const rCore = sx * 0.34;
    // Inner glowing Cherenkov plasma column
    const plasmaCol = new THREE.Mesh(
      new THREE.CylinderGeometry(rCore * 0.86, rCore * 0.94, sy - 0.9, 16),
      coreMat
    );
    plasmaCol.position.y = sy * 0.5;
    plasmaCol.castShadow = true;
    group.add(plasmaCol);

    // Heavy armored octagonal base manifold, top crown & 4 vertical Faraday containment ribs
    const armorParts = [];
    const m4 = new THREE.Matrix4();

    const basePlinth = new THREE.CylinderGeometry(sx * 0.54, sx * 0.62, 0.86, 8);
    m4.makeTranslation(0, 0.43, 0);
    armorParts.push({ geo: basePlinth, matrix: m4.clone() });

    const topCrown = new THREE.CylinderGeometry(sx * 0.50, sx * 0.56, 0.82, 8);
    m4.makeTranslation(0, sy - 0.41, 0);
    armorParts.push({ geo: topCrown, matrix: m4.clone() });

    // Intermediate containment choke collars
    for (const fy of [0.28, 0.50, 0.72]) {
      const choke = new THREE.CylinderGeometry(rCore * 1.12, rCore * 1.12, 0.22, 12);
      m4.makeTranslation(0, sy * fy, 0);
      armorParts.push({ geo: choke, matrix: m4.clone() });
    }

    // 4 Vertical Faraday containment armor ribs + radial busbar feet
    const ribGeo = new THREE.BoxGeometry(0.38, sy - 1.1, 0.64);
    const busGeo = new THREE.BoxGeometry(0.46, 0.36, 1.45);
    for (let i = 0; i < 4; i++) {
      const a = (i / 4) * Math.PI * 2 + Math.PI * 0.25;
      m4.makeRotationY(-a);
      m4.setPosition(Math.sin(a) * (rCore + 0.36), sy * 0.5, Math.cos(a) * (rCore + 0.36));
      armorParts.push({ geo: ribGeo, matrix: m4.clone() });

      m4.makeRotationY(-a);
      m4.setPosition(Math.sin(a) * (sx * 0.64), 0.20, Math.cos(a) * (sx * 0.64));
      armorParts.push({ geo: busGeo, matrix: m4.clone() });
    }

    const cageMesh = new THREE.Mesh(mergeStaticGeometries(THREE, armorParts), sharedMat.wroughtIron);
    cageMesh.castShadow = true;
    cageMesh.receiveShadow = true;
    group.add(cageMesh);

    // Hazard collar around base plinth
    const hazCollar = new THREE.Mesh(
      new THREE.CylinderGeometry(sx * 0.57, sx * 0.59, 0.28, 8),
      sharedMat.hazardTrim
    );
    hazCollar.position.y = 0.62;
    group.add(hazCollar);

    // Dual counter-rotating electromagnetic stabilizer torus rings
    const ring1 = new THREE.Mesh(new THREE.TorusGeometry(rCore * 1.38, 0.10, 8, 24), coreMat);
    ring1.position.y = sy * 0.42;
    ring1.rotation.x = Math.PI * 0.38;
    group.add(ring1);

    const ring2 = new THREE.Mesh(new THREE.TorusGeometry(rCore * 1.34, 0.09, 8, 24), sharedMat.brassTrim);
    ring2.position.y = sy * 0.60;
    ring2.rotation.x = -Math.PI * 0.36;
    group.add(ring2);

    return { group, mat: coreMat, ring1, ring2 };
  }

  // =========================================================================
  // 6. Four Articulated Professional Defense Turret Emplacements
  // =========================================================================
  function buildTurretEmplacement(THREE, t, sharedMat) {
    const tRoot = new THREE.Group();
    tRoot.position.set(t.pos.x, t.pos.z, -t.pos.y);

    let bodyColor = 0x3b4756;
    let accentColor = 0xf59e0b;
    if (t.kind === 'mortar') { bodyColor = 0x3d4a35; accentColor = 0xf97316; }
    else if (t.kind === 'autocannon') { bodyColor = 0x3f4c5c; accentColor = 0xfbbf24; }
    else if (t.kind === 'interceptor') { bodyColor = 0x164e63; accentColor = 0x38bdf8; }
    else if (t.kind === 'laser') { bodyColor = 0x5c1d24; accentColor = 0xef4444; }

    const baseMat = new THREE.MeshStandardMaterial({
      color: bodyColor,
      roughness: 0.46,
      metalness: 0.68,
    });
    const accentMat = new THREE.MeshStandardMaterial({
      color: accentColor,
      emissive: accentColor,
      emissiveIntensity: 0.48,
      roughness: 0.30,
      metalness: 0.65,
    });

    // 1. Bolted Cast-Steel Barbette Pedestal & Traverse Gear Ring
    const barbetteParts = [];
    const m4 = new THREE.Matrix4();
    barbetteParts.push({ geo: new THREE.CylinderGeometry(1.85, 2.28, 1.15, 16) });
    const flange = new THREE.CylinderGeometry(2.44, 2.48, 0.22, 16);
    m4.makeTranslation(0, -0.48, 0);
    barbetteParts.push({ geo: flange, matrix: m4.clone() });

    const tooth = new THREE.BoxGeometry(0.16, 0.16, 0.16);
    for (let gi = 0; gi < 16; gi++) {
      const a = (gi / 16) * Math.PI * 2;
      m4.makeRotationY(-a);
      m4.setPosition(Math.sin(a) * 1.90, 0.56, Math.cos(a) * 1.90);
      barbetteParts.push({ geo: tooth, matrix: m4.clone() });
    }
    const pedestal = new THREE.Mesh(mergeStaticGeometries(THREE, barbetteParts), sharedMat.wroughtIron);
    pedestal.castShadow = true;
    pedestal.receiveShadow = true;
    tRoot.add(pedestal);

    // Caution ring around barbette collar
    const haz = new THREE.Mesh(new THREE.CylinderGeometry(2.04, 2.10, 0.24, 16), sharedMat.hazardTrim);
    haz.position.y = 0.22;
    tRoot.add(haz);

    // 2. Traversing Turret Gunhouse Head
    const head = new THREE.Group();
    head.position.y = 0.88;
    tRoot.add(head);

    const barrelPivot = new THREE.Group();
    const barrelRecoil = new THREE.Group();
    barrelPivot.add(barrelRecoil);
    let radarSpinner = null;

    if (t.kind === 'mortar') {
      // Heavy Banded Siege Mortar Carriage: trunnion cheeks, ready-round rack, thick banded mortar tube & hydro-recoil cylinders
      for (const side of [-1, 1]) {
        const cheek = new THREE.Mesh(new THREE.BoxGeometry(2.05, 1.28, 0.34), baseMat);
        cheek.position.set(-0.1, 0.38, side * 0.88);
        cheek.castShadow = true;
        head.add(cheek);
      }
      const bed = new THREE.Mesh(new THREE.BoxGeometry(2.15, 0.32, 1.95), sharedMat.armorSteel);
      bed.position.y = -0.06;
      head.add(bed);

      // 2 Ready-use siege mortar shells racked on left flank
      for (let si = 0; si < 2; si++) {
        const shell = new THREE.Mesh(new THREE.SphereGeometry(0.32, 10, 10), accentMat);
        shell.position.set(-0.85 + si * 0.68, 0.34, -1.32);
        head.add(shell);
      }

      barrelPivot.position.set(0.18, 0.56, 0);
      // Heavy stepped mortar tube + bronze reinforcing bands + dark hollow bore
      const breech = new THREE.Mesh(new THREE.SphereGeometry(0.56, 12, 12), sharedMat.wroughtIron);
      barrelRecoil.add(breech);

      const tube = new THREE.Mesh(new THREE.CylinderGeometry(0.52, 0.58, 3.05, 14), baseMat);
      tube.rotation.z = -Math.PI / 2;
      tube.position.x = 1.45;
      tube.castShadow = true;
      barrelRecoil.add(tube);

      for (const bx of [0.65, 1.65, 2.75]) {
        const band = new THREE.Mesh(new THREE.CylinderGeometry(0.59, 0.59, 0.20, 14), accentMat);
        band.rotation.z = -Math.PI / 2;
        band.position.x = bx;
        barrelRecoil.add(band);
      }
      const bore = new THREE.Mesh(new THREE.CylinderGeometry(0.38, 0.38, 0.14, 12), sharedMat.loopholeDark);
      bore.rotation.z = -Math.PI / 2;
      bore.position.x = 2.94;
      barrelRecoil.add(bore);

      // Twin hydro-pneumatic recoil recuperator cylinders underneath mortar barrel
      for (const rz of [-0.36, 0.36]) {
        const rec = new THREE.Mesh(new THREE.CylinderGeometry(0.14, 0.16, 1.95, 8), sharedMat.brassTrim);
        rec.rotation.z = -Math.PI / 2;
        rec.position.set(1.02, -0.48, rz);
        barrelPivot.add(rec);
      }
    } else if (t.kind === 'autocannon') {
      // Angular Sloped Casemate Gunhouse + Twin Perforated Autocannons + Dual Drum Magazines + EO Sight
      const dome = new THREE.Mesh(new THREE.BoxGeometry(2.35, 1.16, 1.96), baseMat);
      dome.position.set(-0.15, 0.32, 0);
      dome.castShadow = true;
      head.add(dome);

      for (const side of [-1, 1]) {
        const drum = new THREE.Mesh(new THREE.CylinderGeometry(0.46, 0.46, 0.48, 12), sharedMat.wroughtIron);
        drum.rotation.x = Math.PI / 2;
        drum.position.set(0.05, 0.34, side * 1.18);
        head.add(drum);
      }
      // Electro-optical rangefinder doghouse
      const eoBox = new THREE.Mesh(new THREE.BoxGeometry(0.58, 0.42, 0.48), sharedMat.armorSteel);
      eoBox.position.set(0.35, 1.06, -0.48);
      head.add(eoBox);
      const eoLens = new THREE.Mesh(new THREE.BoxGeometry(0.10, 0.24, 0.32), sharedMat.opticTeal);
      eoLens.position.set(0.62, 1.06, -0.48);
      head.add(eoLens);

      barrelPivot.position.set(0.76, 0.36, 0);
      const mantlet = new THREE.Mesh(new THREE.BoxGeometry(0.64, 0.62, 1.24), sharedMat.wroughtIron);
      barrelPivot.add(mantlet);

      for (const zOff of [-0.36, 0.36]) {
        const shroud = new THREE.Mesh(new THREE.CylinderGeometry(0.20, 0.22, 1.65, 10), sharedMat.wroughtIron);
        shroud.rotation.z = -Math.PI / 2;
        shroud.position.set(0.95, 0, zOff);
        barrelRecoil.add(shroud);

        const b = new THREE.Mesh(new THREE.CylinderGeometry(0.11, 0.13, 3.45, 10), accentMat);
        b.rotation.z = -Math.PI / 2;
        b.position.set(1.85, 0, zOff);
        b.castShadow = true;
        barrelRecoil.add(b);

        const brake = new THREE.Mesh(new THREE.BoxGeometry(0.38, 0.24, 0.26), sharedMat.wroughtIron);
        brake.position.set(3.52, 0, zOff);
        barrelRecoil.add(brake);
      }
    } else if (t.kind === 'interceptor') {
      // Point-Defense CIWS: Armored Pedestal Turret + 6-Tube Kinetic Interceptor Pod + Spinning X-Band Search Radar!
      const housing = new THREE.Mesh(new THREE.BoxGeometry(1.92, 1.22, 1.84), baseMat);
      housing.position.y = 0.34;
      housing.castShadow = true;
      head.add(housing);

      // Spinning X-band search radar bar atop turret roof
      radarSpinner = new THREE.Group();
      radarSpinner.position.set(-0.22, 1.18, 0);
      const rMast = new THREE.Mesh(new THREE.CylinderGeometry(0.14, 0.18, 0.42, 8), sharedMat.wroughtIron);
      radarSpinner.add(rMast);
      const rBar = new THREE.Mesh(new THREE.BoxGeometry(0.34, 0.28, 2.25), accentMat);
      rBar.position.y = 0.24;
      radarSpinner.add(rBar);
      head.add(radarSpinner);

      barrelPivot.position.set(0.62, 0.42, 0);
      // Tracking dish + 6-cell interceptor pod
      const pod = new THREE.Mesh(new THREE.BoxGeometry(1.55, 0.92, 1.36), sharedMat.armorSteel);
      pod.position.x = 0.68;
      barrelRecoil.add(pod);

      for (let r = -1; r <= 1; r += 2) {
        for (let c = -1; c <= 1; c++) {
          const cell = new THREE.Mesh(new THREE.CylinderGeometry(0.14, 0.14, 0.32, 8), accentMat);
          cell.rotation.z = -Math.PI / 2;
          cell.position.set(1.38, r * 0.22, c * 0.38);
          barrelRecoil.add(cell);
        }
      }
      const radome = new THREE.Mesh(new THREE.SphereGeometry(0.44, 12, 10), accentMat);
      radome.scale.set(1.2, 0.9, 0.9);
      radome.position.set(0.95, 0.64, 0);
      barrelRecoil.add(radome);
    } else {
      // High-Energy Inner Defense Laser: U-Yoke Gimbal + Cryo-Radiator Fins + Focusing Ruby Beam Director
      for (const side of [-1, 1]) {
        const yoke = new THREE.Mesh(new THREE.BoxGeometry(1.25, 1.42, 0.28), baseMat);
        yoke.position.set(0, 0.46, side * 0.92);
        head.add(yoke);
      }
      barrelPivot.position.set(0.12, 0.68, 0);
      const bodyCyl = new THREE.Mesh(new THREE.CylinderGeometry(0.48, 0.54, 1.85, 12), baseMat);
      bodyCyl.rotation.z = -Math.PI / 2;
      bodyCyl.position.x = 0.45;
      barrelRecoil.add(bodyCyl);

      // Brass cryo-cooling radiator rings
      for (const fx of [0.05, 0.38, 0.72, 1.05]) {
        const fin = new THREE.Mesh(new THREE.CylinderGeometry(0.62, 0.62, 0.08, 12), sharedMat.brassTrim);
        fin.rotation.z = -Math.PI / 2;
        fin.position.x = fx;
        barrelRecoil.add(fin);
      }
      const aperture = new THREE.Mesh(new THREE.CylinderGeometry(0.26, 0.44, 1.25, 12), sharedMat.wroughtIron);
      aperture.rotation.z = -Math.PI / 2;
      aperture.position.x = 1.82;
      barrelRecoil.add(aperture);

      const crystal = new THREE.Mesh(new THREE.SphereGeometry(0.23, 12, 12), accentMat);
      crystal.position.x = 2.42;
      barrelRecoil.add(crystal);
    }

    head.add(barrelPivot);

    return {
      root: tRoot,
      head,
      barrelPivot,
      barrelRecoil,
      radarSpinner,
      baseMat,
      accentMat,
      bodyColor,
      accentColor,
      kind: t.kind,
      recoil: 0,
    };
  }

  // =========================================================================
  // 7. Complete Bunker 3D Factory & Per-Frame Updater
  // =========================================================================
  function createBunkerSystem(opts) {
    const { THREE, scene, renderer } = opts;
    const { tex, mat: sharedMat } = getAssets(THREE, renderer);

    const bunkerGroups = new Map();
    const mortarWarningMeshes = new Map();
    const laserBeamPool = [];

    function clearBunkerVisuals() {
      for (const bg of bunkerGroups.values()) {
        scene.remove(bg.root);
      }
      bunkerGroups.clear();
      for (const mw of mortarWarningMeshes.values()) {
        scene.remove(mw.root);
      }
      mortarWarningMeshes.clear();
      for (const lb of laserBeamPool) {
        lb.visible = false;
      }
    }

    function makeOwnershipBannerTexture(line1, line2, borderHex, bgRgba, textHex) {
      const c = document.createElement('canvas');
      c.width = 768;
      c.height = 192;
      const g = c.getContext('2d');
      g.clearRect(0, 0, c.width, c.height);

      // Rounded futuristic tactical sign plate
      const r = 24;
      g.beginPath();
      g.moveTo(r + 8, 12);
      g.lineTo(c.width - r - 8, 12);
      g.quadraticCurveTo(c.width - 8, 12, c.width - 8, r + 12);
      g.lineTo(c.width - 8, c.height - r - 12);
      g.quadraticCurveTo(c.width - 8, c.height - 12, c.width - r - 8, c.height - 12);
      g.lineTo(r + 8, c.height - 12);
      g.quadraticCurveTo(8, c.height - 12, 8, c.height - r - 12);
      g.lineTo(8, r + 12);
      g.quadraticCurveTo(8, 12, r + 8, 12);
      g.closePath();

      g.fillStyle = bgRgba;
      g.fill();
      g.lineWidth = 8;
      g.strokeStyle = borderHex;
      g.stroke();

      g.textAlign = 'center';
      g.textBaseline = 'middle';
      g.font = '900 58px -apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", sans-serif';
      g.fillStyle = textHex;
      g.fillText(line1, c.width * 0.5, 72);

      if (line2) {
        g.font = '700 32px -apple-system, BlinkMacSystemFont, "PingFang SC", "Microsoft YaHei", sans-serif';
        g.fillStyle = '#e2e8f0';
        g.fillText(line2, c.width * 0.5, 138);
      }

      const t = new THREE.CanvasTexture(c);
      t.colorSpace = THREE.SRGBColorSpace;
      t.needsUpdate = true;
      return t;
    }

    // Subterranean hangar ramp with stairs, parked reserve tanks & mini-fighter, plus glowing command console
    function buildHangarBayAndConsole(bx, by, bz) {
      const grp = new THREE.Group();
      grp.position.set(bx, by + 0.30, bz);

      const bayMat = new THREE.MeshStandardMaterial({ color: 0x111827, roughness: 0.9, metalness: 0.35 });
      const stairMat = new THREE.MeshStandardMaterial({ color: 0x475569, roughness: 0.72, metalness: 0.45 });
      const railMat = new THREE.MeshStandardMaterial({ color: 0xf59e0b, roughness: 0.5, metalness: 0.5 });
      const glowMat = new THREE.MeshBasicMaterial({ color: 0x22c55e, transparent: true, opacity: 0.8 });
      const tankHullMat = new THREE.MeshStandardMaterial({ color: 0x16a34a, roughness: 0.55, metalness: 0.4 });
      const tankDarkMat = new THREE.MeshStandardMaterial({ color: 0x1e293b, roughness: 0.75, metalness: 0.5 });
      const jetMat = new THREE.MeshStandardMaterial({ color: 0x38bdf8, roughness: 0.35, metalness: 0.65 });

      // Hangar bay frame positioned in courtyard SE corner near core (+8.5, +8.5)
      const hangar = new THREE.Group();
      hangar.position.set(8.2, 0, 8.0);

      // Recessed dark bay floor plate
      const floor = new THREE.Mesh(new THREE.BoxGeometry(7.2, 0.14, 5.4), bayMat);
      floor.position.set(0, 0.05, 0);
      hangar.add(floor);

      // Glowing perimeter strip
      const stripF = new THREE.Mesh(new THREE.BoxGeometry(7.3, 0.12, 0.18), glowMat);
      stripF.position.set(0, 0.14, 2.75);
      hangar.add(stripF);
      const stripB = new THREE.Mesh(new THREE.BoxGeometry(7.3, 0.12, 0.18), glowMat);
      stripB.position.set(0, 0.14, -2.75);
      hangar.add(stripB);

      // Access staircase descending on the left side of the hangar bay (6 treads)
      for (let i = 0; i < 6; i++) {
        const step = new THREE.Mesh(new THREE.BoxGeometry(0.45, 0.12 + i * 0.08, 1.8), stairMat);
        step.position.set(-4.0 - i * 0.38, 0.06 + i * 0.04, 0);
        hangar.add(step);
      }
      // Stair handrails
      for (const rz of [-0.95, 0.95]) {
        const rail = new THREE.Mesh(new THREE.BoxGeometry(2.5, 0.10, 0.08), railMat);
        rail.position.set(-4.9, 0.65, rz);
        rail.rotation.z = 0.22;
        hangar.add(rail);
      }

      // 2 Parked miniature reserve tanks inside the hangar bay
      for (const tz of [-1.45, 0.25]) {
        const miniTank = new THREE.Group();
        miniTank.position.set(-0.9, 0.36, tz);
        const hull = new THREE.Mesh(new THREE.BoxGeometry(1.75, 0.48, 1.15), tankHullMat);
        miniTank.add(hull);
        const tracksL = new THREE.Mesh(new THREE.BoxGeometry(1.85, 0.34, 0.24), tankDarkMat);
        tracksL.position.set(0, -0.08, 0.62);
        miniTank.add(tracksL);
        const tracksR = tracksL.clone();
        tracksR.position.z = -0.62;
        miniTank.add(tracksR);
        const tur = new THREE.Mesh(new THREE.BoxGeometry(0.85, 0.34, 0.72), tankHullMat);
        tur.position.set(0, 0.38, 0);
        miniTank.add(tur);
        const barrel = new THREE.Mesh(new THREE.CylinderGeometry(0.06, 0.07, 1.15, 8), tankDarkMat);
        barrel.rotation.z = Math.PI / 2;
        barrel.position.set(0.85, 0.40, 0);
        miniTank.add(barrel);
        hangar.add(miniTank);
      }

      // 1 Sleek parked reserve fighter/drone craft beside the tanks
      const jet = new THREE.Group();
      jet.position.set(1.8, 0.44, 0.65);
      const fuselage = new THREE.Mesh(new THREE.ConeGeometry(0.32, 2.2, 6), jetMat);
      fuselage.rotation.z = -Math.PI / 2;
      jet.add(fuselage);
      const wings = new THREE.Mesh(new THREE.BoxGeometry(0.75, 0.08, 2.3), jetMat);
      wings.position.set(-0.2, -0.04, 0);
      jet.add(wings);
      const tail = new THREE.Mesh(new THREE.BoxGeometry(0.38, 0.52, 0.08), railMat);
      tail.position.set(-0.85, 0.22, 0);
      jet.add(tail);
      hangar.add(jet);

      grp.add(hangar);

      // Holographic Command Console pedestal right near the core (-6.5, -5.5)
      const consoleGrp = new THREE.Group();
      consoleGrp.position.set(-6.5, 0, -5.5);
      const ped = new THREE.Mesh(new THREE.CylinderGeometry(0.75, 0.95, 1.35, 8), tankDarkMat);
      ped.position.y = 0.68;
      consoleGrp.add(ped);
      const screen = new THREE.Mesh(new THREE.BoxGeometry(1.4, 0.85, 0.14), glowMat);
      screen.position.set(0, 1.65, 0);
      screen.rotation.x = -0.25;
      consoleGrp.add(screen);
      const padRing = new THREE.Mesh(
        new THREE.RingGeometry(1.3, 1.75, 24),
        glowMat
      );
      padRing.rotation.x = -Math.PI / 2;
      padRing.position.y = 0.06;
      consoleGrp.add(padRing);
      grp.add(consoleGrp);

      return { group: grp, glowMat, screen };
    }

    function createBunker3D(bunker) {
      const root = new THREE.Group();
      const segMeshes = new Map();
      const turretMeshes = new Map();

      const bx = bunker.center.x;
      const by = bunker.center.z;
      const bz = -bunker.center.y;
      const hs = bunker.half_size;
      const padSize = hs * 2;

      // 1. Engineered Citadel Courtyard Apron + Sloped Stone Glacis Embankment Skirt
      const glacisMesh = new THREE.Mesh(
        applyWorldBoxUVs(new THREE.CylinderGeometry(hs * Math.SQRT2 + 0.6, hs * Math.SQRT2 + 3.4, 0.65, 4, 1), 5.6),
        sharedMat.ashlarShared
      );
      glacisMesh.rotation.y = Math.PI * 0.25;
      glacisMesh.position.set(bx, by - 0.16, bz);
      glacisMesh.receiveShadow = true;
      root.add(glacisMesh);

      const padGeo = new THREE.BoxGeometry(padSize - 0.4, 0.34, padSize - 0.4);
      const padMesh = new THREE.Mesh(padGeo, sharedMat.courtyardDeck);
      padMesh.position.set(bx, by + 0.12, bz);
      padMesh.receiveShadow = true;
      root.add(padMesh);

      // 2. Central Reactor Containment Pit Ring & 12-Segment Diegetic Core Integrity Halo
      const ringGeo = new THREE.RingGeometry(5.1, 6.4, 32);
      const ringMat = new THREE.MeshBasicMaterial({
        color: 0x38bdf8,
        side: THREE.DoubleSide,
        transparent: true,
        opacity: 0.68,
      });
      const coreRing = new THREE.Mesh(ringGeo, ringMat);
      coreRing.rotation.x = -Math.PI / 2;
      coreRing.position.set(bx, by + 0.34, bz);
      root.add(coreRing);

      // 3. 4 Historical Stone Corner Artillery Bastion Rondelles (NW, NE, SE, SW)
      let wallHeight = 8.5;
      let wallThickness = 3.5;
      for (const s of bunker.segments || []) {
        if (s.kind === 'wall') {
          wallHeight = Math.max(2.0, s.max_z - s.min_z);
          wallThickness = Math.min(s.max_x - s.min_x, s.max_y - s.min_y);
          break;
        }
      }
      const cornerOff = hs - wallThickness * 0.5;
      const cornerBastions = [];
      const cornerSigns = [
        { sx: -1, sz: -1 }, // NW (Slingo -X, +Y -> Three -X, -Z)
        { sx:  1, sz: -1 }, // NE
        { sx:  1, sz:  1 }, // SE (Slingo +X, -Y -> Three +X, +Z)
        { sx: -1, sz:  1 }, // SW
      ];
      for (const cs of cornerSigns) {
        const drum = buildCornerBastionDrum(THREE, wallHeight, sharedMat);
        drum.position.set(bx + cs.sx * cornerOff, by, bz + cs.sz * cornerOff);
        root.add(drum);
        cornerBastions.push({ mesh: drum, cx: bx + cs.sx * cornerOff, cz: bz + cs.sz * cornerOff });
      }

      // 4. Build All Structural Segments (Walls, Gates, Pillars/Traverses, Roof Canopy, Reactor Core)
      let coreEntry = null;
      for (const seg of bunker.segments || []) {
        const sx = Math.max(0.2, seg.max_x - seg.min_x);
        const sy = Math.max(0.2, seg.max_z - seg.min_z);
        const sz = Math.max(0.2, seg.max_y - seg.min_y);
        const midX = (seg.min_x + seg.max_x) * 0.5;
        const baseY = seg.min_z;
        const midZ = -(seg.min_y + seg.max_y) * 0.5;

        if (seg.kind === 'wall' || seg.kind === 'gate') {
          const alongX = sx >= sz;
          const spanLen = alongX ? sx : sz;
          const depth = alongX ? sz : sx;
          let outwardYaw = 0;
          if (alongX) {
            outwardYaw = (midZ >= bz) ? 0 : Math.PI;
          } else {
            outwardYaw = (midX >= bx) ? (Math.PI * 0.5) : (-Math.PI * 0.5);
          }

          const built = seg.kind === 'wall'
            ? buildHistoricalWallSegment(THREE, spanLen, sy, depth, tex, sharedMat)
            : buildHistoricalGateSegment(THREE, spanLen, sy, depth, tex, sharedMat);

          built.group.position.set(midX, baseY, midZ);
          built.group.rotation.y = outwardYaw;
          root.add(built.group);

          segMeshes.set(seg.id, {
            mesh: built.group,
            intact: built.intact,
            ruin: built.ruin,
            mat: built.mat,
            baseColor: built.baseColor,
            kind: seg.kind,
            midX,
            midZ,
            height: sy,
            curGateLift: 0,
          });
        } else if (seg.kind === 'baffle') {
          const built = buildCasematePillarOrTraverse(THREE, sx, sy, sz, sharedMat);
          built.group.position.set(midX, baseY, midZ);
          root.add(built.group);
          segMeshes.set(seg.id, {
            mesh: built.group,
            intact: built.intact,
            ruin: built.ruin,
            mat: built.mat,
            baseColor: built.baseColor,
            kind: seg.kind,
          });
        } else if (seg.kind === 'roof') {
          const built = buildCasemateRoofCanopy(THREE, sx, sy, sz, sharedMat);
          built.group.position.set(midX, baseY, midZ);
          root.add(built.group);
          segMeshes.set(seg.id, {
            mesh: built.group,
            intact: built.intact,
            ruin: null,
            mat: built.mat,
            baseColor: built.baseColor,
            kind: seg.kind,
          });
        } else if (seg.kind === 'core') {
          const built = buildReactorCoreAssembly(THREE, sx, sy, sharedMat);
          built.group.position.set(midX, baseY, midZ);
          root.add(built.group);
          coreEntry = built;
          segMeshes.set(seg.id, {
            mesh: built.group,
            intact: built.group,
            ruin: null,
            mat: built.mat,
            baseColor: 0x0ea5e9,
            kind: seg.kind,
          });
        }
      }

      // 5. Build All 8 Articulated Automated Defense Turret Emplacements
      for (const t of bunker.turrets || []) {
        const tm = buildTurretEmplacement(THREE, t, sharedMat);
        root.add(tm.root);
        turretMeshes.set(t.id, tm);
      }

      // 6. Subterranean Hangar Bay (stairs + parked reserve tanks/fighter) & Command Console
      const hangarBay = buildHangarBayAndConsole(bx, by, bz);
      root.add(hangarBay.group);

      // 7. Floating Ownership Sign Sprite above the bunker roof
      const bannerMat = new THREE.SpriteMaterial({ transparent: true, depthTest: false });
      const bannerSprite = new THREE.Sprite(bannerMat);
      bannerSprite.position.set(bx, by + 18.5, bz);
      bannerSprite.scale.set(24, 6, 1);
      bannerSprite.visible = false;
      bannerSprite.renderOrder = 20;
      root.add(bannerSprite);

      scene.add(root);
      return {
        id: bunker.id,
        name: bunker.name,
        root,
        segMeshes,
        turretMeshes,
        cornerBastions,
        coreRing,
        ringMat,
        coreEntry,
        hangarBay,
        bannerSprite,
        bannerMat,
        lastBannerKey: '',
      };
    }

    function onBunkerEvent(ev) {
      if (!ev) return;
      if (ev.type === 'bunker_fire' && ev.pos) {
        // Trigger smooth barrel recoil on whichever bunker turret just fired!
        const fx = ev.pos.x;
        const fz = -ev.pos.y;
        let bestTm = null;
        let bestD = 6.0;
        for (const bg of bunkerGroups.values()) {
          for (const tm of bg.turretMeshes.values()) {
            const d = Math.hypot(tm.root.position.x - fx, tm.root.position.z - fz);
            if (d < bestD) {
              bestD = d;
              bestTm = tm;
            }
          }
        }
        if (bestTm) {
          bestTm.recoil = bestTm.kind === 'mortar' ? 0.55 : 0.34;
        }
      }
    }

    function updateBunkers3D(frame, dt, myPlayerId = '') {
      const stepDt = typeof dt === 'number' && dt > 0 ? dt : 0.016;
      const now = performance.now();
      const elapsed = now * 0.001;
      const pulse = 0.55 + 0.45 * Math.sin(now * 0.006);

      const bunkers = (frame && frame.bunkers) || [];
      const seenBunkers = new Set();

      for (const b of bunkers) {
        seenBunkers.add(b.id);
        let bg = bunkerGroups.get(b.id);
        if (!bg) {
          bg = createBunker3D(b);
          bunkerGroups.set(b.id, bg);
        }
        bg.root.visible = true;

        const isCaptured = !!b.captured;
        const isMine = !!(isCaptured && myPlayerId && b.owner_player_id === myPlayerId);
        const coreRatio = b.core_max_hp > 0 ? Math.max(0, Math.min(1, b.core_hp / b.core_max_hp)) : 1;
        bg.ringMat.opacity = b.destroyed ? 0.10 : (0.42 + 0.44 * pulse);
        if (b.destroyed) {
          bg.ringMat.color.setHex(0x475569);
        } else if (isMine) {
          bg.ringMat.color.setHex(0x22c55e);
        } else if (isCaptured) {
          bg.ringMat.color.setHex(0xa855f7);
        } else {
          bg.ringMat.color.setHex(coreRatio < 0.40 ? 0xef4444 : (coreRatio < 0.68 ? 0xf59e0b : 0x38bdf8));
        }

        // Update hangar bay & command console glow
        if (bg.hangarBay) {
          bg.hangarBay.glowMat.color.setHex(isMine ? 0x22c55e : (isCaptured ? 0xa855f7 : 0x38bdf8));
          bg.hangarBay.glowMat.opacity = isCaptured ? (0.62 + 0.34 * pulse) : 0.22;
          bg.hangarBay.screen.rotation.y = elapsed * 0.8;
        }

        // Update floating ownership sign above the bunker
        if (bg.bannerSprite) {
          if (isCaptured && !b.destroyed) {
            const allies = b.alive_allies || 0;
            const maxAllies = b.max_allies || 4;
            const bannerKey = isMine
              ? `mine|${allies}|${maxAllies}`
              : `other|${b.owner_name || ''}`;
            if (bannerKey !== bg.lastBannerKey) {
              bg.lastBannerKey = bannerKey;
              if (bg.bannerMat.map) bg.bannerMat.map.dispose();
              bg.bannerMat.map = isMine
                ? makeOwnershipBannerTexture(
                    '★ 这个地堡是你的 ★',
                    `靠近核心按 A 释放友军战车 (${allies}/${maxAllies})`,
                    '#22c55e',
                    'rgba(5, 46, 22, 0.88)',
                    '#86efac'
                  )
                : makeOwnershipBannerTexture(
                    `🏴 ${b.owner_name || '敌方'} 的地堡`,
                    '已占领 · 击破核心可夺回',
                    '#a855f7',
                    'rgba(46, 16, 101, 0.88)',
                    '#e9d5ff'
                  );
              bg.bannerMat.needsUpdate = true;
            }
            bg.bannerSprite.visible = true;
            bg.bannerSprite.position.y = b.center.z + 18.2 + Math.sin(elapsed * 2.2) * 0.45;
          } else {
            bg.bannerSprite.visible = false;
          }
        }

        // Animate central reactor core stabilizer rings
        if (bg.coreEntry && !b.destroyed) {
          const speedMult = coreRatio < 0.40 ? 2.1 : 1.0;
          bg.coreEntry.ring1.rotation.z = elapsed * 1.6 * speedMult;
          bg.coreEntry.ring1.rotation.y = elapsed * 0.9 * speedMult;
          bg.coreEntry.ring2.rotation.z = -elapsed * 1.3 * speedMult;
          bg.coreEntry.ring2.rotation.y = -elapsed * 1.1 * speedMult;
        }

        // Update structural segments (intact vs authentic breached masonry ruins + progressive damage glow)
        let intactWallsNearCorner = [0, 0, 0, 0];
        for (const seg of b.segments || []) {
          const entry = bg.segMeshes.get(seg.id);
          if (!entry) continue;

          if (entry.ruin) {
            entry.intact.visible = !seg.destroyed;
            entry.ruin.visible = !!seg.destroyed;
          } else {
            entry.mesh.visible = !seg.destroyed;
          }

          if (!seg.destroyed && seg.kind === 'wall' && bg.cornerBastions) {
            for (let ci = 0; ci < bg.cornerBastions.length; ci++) {
              const cb = bg.cornerBastions[ci];
              if (Math.hypot(entry.midX - cb.cx, entry.midZ - cb.cz) < b.half_size * 0.95) {
                intactWallsNearCorner[ci]++;
              }
            }
          }

          if (!seg.destroyed && seg.max_hp > 0) {
            const hpRatio = Math.max(0, Math.min(1, seg.hp / seg.max_hp));
            if (seg.kind === 'core') {
              let cHex, eHex;
              if (isMine) {
                cHex = hpRatio < 0.40 ? 0xf59e0b : 0x22c55e;
                eHex = hpRatio < 0.40 ? 0xd97706 : 0x10b981;
              } else if (isCaptured) {
                cHex = 0xa855f7;
                eHex = 0x9333ea;
              } else {
                cHex = hpRatio < 0.40 ? 0xef4444 : (hpRatio < 0.68 ? 0xf59e0b : 0x0ea5e9);
                eHex = hpRatio < 0.40 ? 0xdc2626 : (hpRatio < 0.68 ? 0xd97706 : 0x0284c7);
              }
              entry.mat.color.setHex(cHex);
              entry.mat.emissive.setHex(eHex);
              entry.mat.emissiveIntensity = 0.65 + 0.72 * pulse;
            } else if (seg.kind === 'gate') {
              const targetLift = Math.max(0, Math.min(1, seg.gate_open_ratio || 0));
              entry.curGateLift += (targetLift - (entry.curGateLift || 0)) * Math.min(1, stepDt * 10.0);
              if (entry.intact) {
                entry.intact.position.y = entry.curGateLift * ((entry.height || 7.2) * 0.92);
              }
              if (isMine) {
                entry.mat.emissive.setHex(seg.gate_open ? 0x22c55e : 0x15803d);
                entry.mat.emissiveIntensity = seg.gate_open ? (0.55 + 0.35 * pulse) : 0.28;
              } else {
                entry.mat.emissive.setHex(hpRatio < 0.5 ? 0x991b1b : 0x3b1806);
                entry.mat.emissiveIntensity = hpRatio < 0.5 ? (0.45 + 0.35 * pulse) : 0.25;
              }
            } else if (seg.kind !== 'roof') {
              if (hpRatio < 0.75) {
                const dmg = (0.75 - hpRatio) / 0.75;
                // Scorch masonry/concrete darker & add faint hot impact fracture glow when heavily battered
                entry.mat.emissive.setHex(hpRatio < 0.35 ? 0x7c2d12 : 0x291810);
                entry.mat.emissiveIntensity = dmg * 0.48;
              } else {
                entry.mat.emissive.setHex(0x000000);
                entry.mat.emissiveIntensity = 0;
              }
            }
          }
        }

        // Keep corner artillery bastions standing as long as at least 1 adjacent wall or corner mortar is intact
        if (bg.cornerBastions) {
          for (let ci = 0; ci < bg.cornerBastions.length; ci++) {
            bg.cornerBastions[ci].mesh.visible = !b.destroyed && intactWallsNearCorner[ci] > 0;
          }
        }

        // Update 8 automated defense turrets
        for (const t of b.turrets || []) {
          const tm = bg.turretMeshes.get(t.id);
          if (!tm) continue;
          tm.head.rotation.y = (t.aim_direction || 0) * Math.PI / 180;

          if (!t.alive) {
            tm.baseMat.color.setHex(0x1e242c);
            tm.accentMat.color.setHex(0x334155);
            tm.accentMat.emissive.setHex(0x000000);
            tm.accentMat.emissiveIntensity = 0;
            tm.barrelPivot.rotation.z = -0.32;
            tm.barrelRecoil.position.x = 0;
          } else {
            const accentHex = isMine ? 0x22c55e : (isCaptured ? 0xa855f7 : tm.accentColor);
            tm.baseMat.color.setHex(tm.bodyColor);
            tm.accentMat.color.setHex(accentHex);
            tm.accentMat.emissive.setHex(accentHex);
            tm.accentMat.emissiveIntensity = 0.36 + 0.38 * pulse;
            tm.barrelPivot.rotation.z = (t.aim_elevation || 0) * Math.PI / 180;

            if (tm.radarSpinner) {
              tm.radarSpinner.rotation.y = elapsed * 3.8;
            }
            if (tm.recoil > 0.003) {
              tm.recoil *= Math.exp(-10 * stepDt);
              tm.barrelRecoil.position.x = -tm.recoil;
            } else {
              tm.recoil = 0;
              tm.barrelRecoil.position.x = 0;
            }
          }
        }
      }

      for (const [id, bg] of bunkerGroups.entries()) {
        if (!seenBunkers.has(id)) bg.root.visible = false;
      }

      // Mortar landing tactical reticle rings
      const seenWarn = new Set();
      for (const w of (frame && frame.mortar_warnings) || []) {
        seenWarn.add(w.id);
        let mw = mortarWarningMeshes.get(w.id);
        if (!mw) {
          const grp = new THREE.Group();
          const outer = new THREE.Mesh(
            new THREE.RingGeometry(Math.max(0.5, w.radius - 0.75), w.radius, 36),
            new THREE.MeshBasicMaterial({ color: 0xef4444, side: THREE.DoubleSide, transparent: true, opacity: 0.88 })
          );
          outer.rotation.x = -Math.PI / 2;
          const inner = new THREE.Mesh(
            new THREE.RingGeometry(w.radius * 0.38, w.radius * 0.46, 24),
            new THREE.MeshBasicMaterial({ color: 0xfca5a5, side: THREE.DoubleSide, transparent: true, opacity: 0.72 })
          );
          inner.rotation.x = -Math.PI / 2;
          const fill = new THREE.Mesh(
            new THREE.CircleGeometry(w.radius, 36),
            new THREE.MeshBasicMaterial({ color: 0xef4444, side: THREE.DoubleSide, transparent: true, opacity: 0.16 })
          );
          fill.rotation.x = -Math.PI / 2;
          grp.add(outer);
          grp.add(inner);
          grp.add(fill);
          scene.add(grp);
          mw = { root: grp, outer, inner, fill };
          mortarWarningMeshes.set(w.id, mw);
        }
        mw.root.visible = true;
        mw.root.position.set(w.pos.x, w.pos.z + 0.25, -w.pos.y);
        const s = 0.90 + 0.10 * pulse;
        mw.root.scale.set(s, 1, s);
      }
      for (const [id, mw] of mortarWarningMeshes.entries()) {
        if (!seenWarn.has(id)) {
          scene.remove(mw.root);
          mortarWarningMeshes.delete(id);
        }
      }

      // High-energy dual-layer inner defense laser beams (bright white-hot core + crimson halo sheath)
      const beams = (frame && frame.laser_beams) || [];
      for (let i = 0; i < laserBeamPool.length; i++) {
        laserBeamPool[i].visible = false;
      }
      for (let i = 0; i < beams.length; i++) {
        const b = beams[i];
        let beamGrp = laserBeamPool[i];
        if (!beamGrp) {
          beamGrp = new THREE.Group();
          const coreGeo = new THREE.CylinderGeometry(0.09, 0.09, 1, 8);
          coreGeo.rotateX(Math.PI / 2);
          const sheathGeo = new THREE.CylinderGeometry(0.24, 0.24, 1, 10);
          sheathGeo.rotateX(Math.PI / 2);
          beamGrp.add(new THREE.Mesh(coreGeo, new THREE.MeshBasicMaterial({ color: 0xfff1f2 })));
          beamGrp.add(new THREE.Mesh(sheathGeo, new THREE.MeshBasicMaterial({
            color: 0xff1f1f,
            transparent: true,
            opacity: 0.52,
          })));
          scene.add(beamGrp);
          laserBeamPool.push(beamGrp);
        }
        const p1 = new THREE.Vector3(b.from.x, b.from.z, -b.from.y);
        const p2 = new THREE.Vector3(b.to.x, b.to.z, -b.to.y);
        const dist = p1.distanceTo(p2);
        if (dist > 0.1) {
          const isFriendlyBeam = !!(b.captured && myPlayerId && b.owner_player_id === myPlayerId);
          if (beamGrp.children[1] && beamGrp.children[1].material) {
            beamGrp.children[1].material.color.setHex(isFriendlyBeam ? 0x22c55e : (b.captured ? 0xa855f7 : 0xff1f1f));
          }
          beamGrp.position.copy(p1).lerp(p2, 0.5);
          beamGrp.scale.set(1, 1, dist);
          beamGrp.lookAt(p2);
          beamGrp.visible = true;
        }
      }
    }

    return {
      clearBunkerVisuals,
      updateBunkers3D,
      onBunkerEvent,
    };
  }

  global.BunkerModel = {
    create: createBunkerSystem,
  };
})(window);
