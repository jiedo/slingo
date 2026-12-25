// Historically & Mechanically Authentic 3D Heavy Torsion Siege Catapult (Onager / Mangonel)
// Features procedural quarter-sawn oak, wrought iron, twisted sinew/hemp skein & stitched ox-hide PBR materials,
// true 3D open-spoked artillery wheels with shrunk-on iron tires & linchpins, mortised timber joinery,
// bronze modioli torsion washers & epizygis bars, ox-hide arrestor bolster with impact compression,
// composite iron-hooped throwing arm with gooseneck slip-hook & leather sling pouch, working trigger sear,
// dynamically tracking windlass haul-down tackle ropes, and graduated brass gunner's quadrant alidade.
// Maintains 100% API & HUD parity with viewer3d.html.
(function (global) {
  'use strict';

  function hash2D(ix, iy, seed) {
    let h = Math.imul(ix, 374761393) + Math.imul(iy, 668265263) + Math.imul(seed, 1442695041);
    h = (h ^ (h >>> 13)) | 0;
    h = Math.imul(h, 1274126177);
    return ((h ^ (h >>> 16)) >>> 0) / 4294967296;
  }

  function heightToNormalMap(THREE, heights, w, h, strength) {
    const data = new Uint8Array(w * h * 4);
    const at = (x, y) => heights[((y + h) % h) * w + ((x + w) % w)];
    for (let y = 0; y < h; y++) {
      for (let x = 0; x < w; x++) {
        const tl = at(x - 1, y - 1), t = at(x, y - 1), tr = at(x + 1, y - 1);
        const l = at(x - 1, y), r = at(x + 1, y);
        const bl = at(x - 1, y + 1), b = at(x, y + 1), br = at(x + 1, y + 1);
        const dx = (tr + 2 * r + br) - (tl + 2 * l + bl);
        const dy = (bl + 2 * b + br) - (tl + 2 * t + tr);
        let nx = -dx * strength;
        let ny = -dy * strength;
        let nz = 1.0;
        const inv = 1.0 / Math.hypot(nx, ny, nz);
        const idx = (y * w + x) * 4;
        data[idx] = Math.round((nx * inv * 0.5 + 0.5) * 255);
        data[idx + 1] = Math.round((ny * inv * 0.5 + 0.5) * 255);
        data[idx + 2] = Math.round((nz * inv * 0.5 + 0.5) * 255);
        data[idx + 3] = 255;
      }
    }
    const tex = new THREE.DataTexture(data, w, h, THREE.RGBAFormat);
    tex.wrapS = tex.wrapT = THREE.RepeatWrapping;
    tex.generateMipmaps = true;
    tex.minFilter = THREE.LinearMipmapLinearFilter;
    tex.magFilter = THREE.LinearFilter;
    tex.needsUpdate = true;
    return tex;
  }

  // Merges non-indexed/indexed BufferGeometries into a single multi-group BufferGeometry (1 draw call per wheel!)
  function mergePartGeometries(THREE, entries) {
    let totalVerts = 0;
    const prepared = [];
    for (const entry of entries) {
      const g = entry.geo.index ? entry.geo.toNonIndexed() : entry.geo.clone();
      if (entry.matrix) g.applyMatrix4(entry.matrix);
      g.computeVertexNormals();
      const pos = g.attributes.position;
      const norm = g.attributes.normal;
      const uv = g.attributes.uv;
      prepared.push({ pos, norm, uv, count: pos.count, matIndex: entry.matIndex || 0 });
      totalVerts += pos.count;
    }
    // Sort by matIndex so material groups are contiguous
    prepared.sort((a, b) => a.matIndex - b.matIndex);

    const positions = new Float32Array(totalVerts * 3);
    const normals = new Float32Array(totalVerts * 3);
    const uvs = new Float32Array(totalVerts * 2);

    const out = new THREE.BufferGeometry();
    let offset = 0;
    let groupStart = 0;
    let curMat = prepared.length ? prepared[0].matIndex : 0;

    for (let i = 0; i < prepared.length; i++) {
      const p = prepared[i];
      if (p.matIndex !== curMat) {
        out.addGroup(groupStart, offset - groupStart, curMat);
        groupStart = offset;
        curMat = p.matIndex;
      }
      positions.set(p.pos.array, offset * 3);
      normals.set(p.norm.array, offset * 3);
      if (p.uv) {
        uvs.set(p.uv.array, offset * 2);
      }
      offset += p.count;
    }
    if (offset > groupStart) {
      out.addGroup(groupStart, offset - groupStart, curMat);
    }
    out.setAttribute('position', new THREE.BufferAttribute(positions, 3));
    out.setAttribute('normal', new THREE.BufferAttribute(normals, 3));
    out.setAttribute('uv', new THREE.BufferAttribute(uvs, 2));
    return out;
  }

  function createCatapultTextures(THREE) {
    // 1. Seasoned Quarter-Sawn Siege Oak Timber (annual grain, mortise seams, checks & square iron bolts)
    const wSize = 256;
    const woodCanvas = document.createElement('canvas');
    woodCanvas.width = wSize;
    woodCanvas.height = wSize;
    const wg = woodCanvas.getContext('2d');
    const wImg = wg.createImageData(wSize, wSize);
    const wHeights = new Float32Array(wSize * wSize);

    for (let y = 0; y < wSize; y++) {
      const plankIdx = Math.floor(y / 64);
      const localY = y % 64;
      const plankTone = ((plankIdx * 17) % 21) - 10;
      for (let x = 0; x < wSize; x++) {
        // Fibrous longitudinal oak grain + subtle cathedral ring wave
        const n1 = hash2D(x >> 2, y + plankIdx * 31, 11);
        const n2 = hash2D(x >> 4, (y >> 1) + plankIdx * 57, 29);
        const ring = Math.sin(localY * 0.24 + Math.sin(x * 0.038 + plankIdx * 1.7) * 2.3 + n2 * 1.2) * 0.5 + 0.5;
        const pore = Math.pow(hash2D(x, y * 3, 71), 4.0);
        let hVal = 0.52 + ring * 0.24 + (n1 - 0.5) * 0.14 - pore * 0.26;

        // Horizontal plank bevel groove
        let seamDark = 0;
        if (localY < 3 || localY > 61) {
          hVal -= 0.34;
          seamDark = 0.44;
        }
        // Staggered mortise joint seams
        const jointX = (plankIdx * 96 + 64) % 256;
        if (Math.abs(x - jointX) < 2) {
          hVal -= 0.28;
          seamDark = Math.max(seamDark, 0.38);
        }

        wHeights[y * wSize + x] = hVal;
        const baseR = 128 + plankTone + ring * 26 - pore * 28;
        const baseG = 88 + Math.round(plankTone * 0.72) + ring * 19 - pore * 22;
        const baseB = 54 + Math.round(plankTone * 0.45) + ring * 11 - pore * 15;
        const mult = 1.0 - seamDark;

        const idx = (y * wSize + x) * 4;
        wImg.data[idx] = Math.max(22, Math.min(235, Math.round(baseR * mult)));
        wImg.data[idx + 1] = Math.max(15, Math.min(210, Math.round(baseG * mult)));
        wImg.data[idx + 2] = Math.max(10, Math.min(180, Math.round(baseB * mult)));
        wImg.data[idx + 3] = 255;
      }
    }
    wg.putImageData(wImg, 0, 0);

    // Hand-forged square blacksmith bolt heads & wooden treenail pegs near plank joints
    for (let p = 0; p < 4; p++) {
      const jointX = (p * 96 + 64) % 256;
      const py0 = p * 64;
      for (const dx of [-12, 12]) {
        const bx = (jointX + dx + 256) % 256;
        for (const dy of [15, 49]) {
          const by = py0 + dy;
          wg.fillStyle = 'rgba(26, 28, 34, 0.78)';
          wg.fillRect(bx - 2.6, by - 2.6, 5.2, 5.2);
          wg.fillStyle = 'rgba(186, 198, 212, 0.34)';
          wg.fillRect(bx - 2.0, by - 2.0, 2.2, 2.2);
        }
      }
    }

    const woodMap = new THREE.CanvasTexture(woodCanvas);
    woodMap.wrapS = woodMap.wrapT = THREE.RepeatWrapping;
    woodMap.repeat.set(1.35, 1.35);
    woodMap.colorSpace = THREE.SRGBColorSpace;
    const woodNormalMap = heightToNormalMap(THREE, wHeights, wSize, wSize, 2.4);
    woodNormalMap.repeat.set(1.35, 1.35);

    // 2. Hand-Forged Quenched Wrought Siege Iron (hammered scale patina & pyramid rivets)
    const iSize = 256;
    const ironCanvas = document.createElement('canvas');
    ironCanvas.width = iSize;
    ironCanvas.height = iSize;
    const ig = ironCanvas.getContext('2d');
    const iHeights = new Float32Array(iSize * iSize);
    ig.fillStyle = '#38424f';
    ig.fillRect(0, 0, iSize, iSize);
    for (let y = 0; y < iSize; y++) {
      for (let x = 0; x < iSize; x++) {
        const hammer = hash2D(x >> 2, y >> 2, 91) * 0.6 + hash2D(x, y, 131) * 0.4;
        iHeights[y * iSize + x] = hammer;
      }
    }
    for (let i = 0; i < 2400; i++) {
      const x = (i * 89) % iSize;
      const y = (i * 151) % iSize;
      const v = 42 + ((i * 23) % 44);
      const warmRust = (i % 11 === 0) ? 10 : 0;
      ig.fillStyle = `rgba(${v + warmRust},${v + 3},${v + 8 - (warmRust >> 1)},0.22)`;
      ig.fillRect(x, y, 5 + (i % 7), 3 + (i % 4));
    }
    ig.strokeStyle = 'rgba(12, 16, 23, 0.68)';
    ig.lineWidth = 3.5;
    ig.strokeRect(3, 3, 250, 250);
    // Square pyramid blacksmith rivets along strap edges
    for (let rx = 18; rx < 256; rx += 32) {
      for (const ry of [14, 242]) {
        ig.fillStyle = 'rgba(14, 18, 25, 0.78)';
        ig.fillRect(rx - 3.2, ry - 3.2, 6.4, 6.4);
        ig.fillStyle = 'rgba(210, 220, 232, 0.38)';
        ig.fillRect(rx - 2.4, ry - 2.4, 2.8, 2.8);
      }
    }
    const ironMap = new THREE.CanvasTexture(ironCanvas);
    ironMap.wrapS = ironMap.wrapT = THREE.RepeatWrapping;
    ironMap.repeat.set(1.4, 1.4);
    ironMap.colorSpace = THREE.SRGBColorSpace;
    const ironNormalMap = heightToNormalMap(THREE, iHeights, iSize, iSize, 1.9);
    ironNormalMap.repeat.set(1.4, 1.4);

    // 3. Twisted Sinew & Tarred Hemp Torsion Skein Cordage (3-ply high-relief helical strands)
    const rSize = 128;
    const ropeCanvas = document.createElement('canvas');
    ropeCanvas.width = rSize;
    ropeCanvas.height = rSize;
    const rg = ropeCanvas.getContext('2d');
    const rHeights = new Float32Array(rSize * rSize);
    for (let y = 0; y < rSize; y++) {
      for (let x = 0; x < rSize; x++) {
        const strandPhase = ((x + y) / 14.0) * Math.PI * 2;
        const ply = Math.sin(strandPhase) * 0.5 + 0.5;
        const fiber = Math.sin((x - y) * 1.1) * 0.12 + (hash2D(x, y, 313) - 0.5) * 0.14;
        rHeights[y * rSize + x] = Math.max(0, Math.min(1, ply * 0.78 + 0.15 + fiber));
      }
    }
    rg.fillStyle = '#8b6c46';
    rg.fillRect(0, 0, rSize, rSize);
    for (let i = -128; i < 256; i += 14) {
      rg.strokeStyle = '#362512';
      rg.lineWidth = 3.6;
      rg.beginPath(); rg.moveTo(i, 0); rg.lineTo(i + 128, 128); rg.stroke();

      rg.strokeStyle = '#b99666';
      rg.lineWidth = 5.0;
      rg.beginPath(); rg.moveTo(i + 4.5, 0); rg.lineTo(i + 132.5, 128); rg.stroke();

      rg.strokeStyle = '#e4ca9f';
      rg.lineWidth = 1.8;
      rg.beginPath(); rg.moveTo(i + 6.2, 0); rg.lineTo(i + 134.2, 128); rg.stroke();
    }
    const ropeMap = new THREE.CanvasTexture(ropeCanvas);
    ropeMap.wrapS = ropeMap.wrapT = THREE.RepeatWrapping;
    ropeMap.repeat.set(2.8, 2.8);
    ropeMap.colorSpace = THREE.SRGBColorSpace;
    const ropeNormalMap = heightToNormalMap(THREE, rHeights, rSize, rSize, 3.2);
    ropeNormalMap.repeat.set(2.8, 2.8);

    // 4. Stitched Ox-Hide & Rawhide Laced Bolster Leather
    const lCanvas = document.createElement('canvas');
    lCanvas.width = 128;
    lCanvas.height = 128;
    const lg = lCanvas.getContext('2d');
    lg.fillStyle = '#4a2b18';
    lg.fillRect(0, 0, 128, 128);
    for (let i = 0; i < 900; i++) {
      const x = (i * 47) % 128;
      const y = (i * 83) % 128;
      lg.fillStyle = (i % 2 === 0) ? 'rgba(28, 15, 8, 0.25)' : 'rgba(116, 76, 46, 0.20)';
      lg.fillRect(x, y, 3, 2);
    }
    // Cross-laced rawhide saddle stitching along cushion seam
    lg.strokeStyle = '#c8a676';
    lg.lineWidth = 2.0;
    for (let sx = 8; sx < 124; sx += 14) {
      lg.beginPath();
      lg.moveTo(sx, 56); lg.lineTo(sx + 8, 72);
      lg.moveTo(sx + 8, 56); lg.lineTo(sx, 72);
      lg.stroke();
    }
    const leatherMap = new THREE.CanvasTexture(lCanvas);
    leatherMap.wrapS = leatherMap.wrapT = THREE.RepeatWrapping;
    leatherMap.colorSpace = THREE.SRGBColorSpace;

    return {
      woodMap,
      woodNormalMap,
      ironMap,
      ironNormalMap,
      ropeMap,
      ropeNormalMap,
      leatherMap,
    };
  }

  // Builds a true 3D open-spoked artillery siege wheel (matIndex 0 = wrought iron, matIndex 1 = oak timber)
  function createTrueSpokedWheelGeo(THREE) {
    const parts = [];
    const m = new THREE.Matrix4();
    const q = new THREE.Quaternion();
    const v = new THREE.Vector3();
    const s = new THREE.Vector3(1, 1, 1);
    const zAxis = new THREE.Vector3(0, 0, 1);

    // 1. Hollow 3D Seasoned Oak Felloe Rim (outerR 0.635, innerR 0.495, depth 0.34)
    const felloeShape = new THREE.Shape();
    felloeShape.absarc(0, 0, 0.635, 0, Math.PI * 2, false);
    const felloeHole = new THREE.Path();
    felloeHole.absarc(0, 0, 0.495, 0, Math.PI * 2, true);
    felloeShape.holes.push(felloeHole);
    const felloeGeo = new THREE.ExtrudeGeometry(felloeShape, {
      depth: 0.34,
      bevelEnabled: true,
      bevelThickness: 0.02,
      bevelSize: 0.018,
      bevelSegments: 1,
      curveSegments: 22,
    });
    felloeGeo.translate(0, 0, -0.17);
    parts.push({ geo: felloeGeo, matIndex: 1 });

    // 2. Shrunk-on Hot-Forged Wrought-Iron Outer Tire Band (outerR 0.68, innerR 0.632, depth 0.38)
    const tireShape = new THREE.Shape();
    tireShape.absarc(0, 0, 0.68, 0, Math.PI * 2, false);
    const tireHole = new THREE.Path();
    tireHole.absarc(0, 0, 0.632, 0, Math.PI * 2, true);
    tireShape.holes.push(tireHole);
    const tireGeo = new THREE.ExtrudeGeometry(tireShape, {
      depth: 0.38,
      bevelEnabled: false,
      curveSegments: 22,
    });
    tireGeo.translate(0, 0, -0.19);
    parts.push({ geo: tireGeo, matIndex: 0 });

    // 3. 10 Radial Oak Artillery Spokes + 10 Iron Felloe Strake Clamps (unmistakable open-spoke spin!)
    const spokeCount = 10;
    const baseSpoke = new THREE.BoxGeometry(0.082, 0.38, 0.11);
    const baseClamp = new THREE.BoxGeometry(0.11, 0.09, 0.41);
    for (let i = 0; i < spokeCount; i++) {
      const a = (i / spokeCount) * Math.PI * 2;
      q.setFromAxisAngle(zAxis, a);
      v.set(-Math.sin(a) * 0.33, Math.cos(a) * 0.33, 0);
      m.compose(v, q, s);
      parts.push({ geo: baseSpoke, matrix: m.clone(), matIndex: 1 });

      // Iron tire strake joint clamp on outer rim
      v.set(-Math.sin(a) * 0.635, Math.cos(a) * 0.635, 0);
      m.compose(v, q, s);
      parts.push({ geo: baseClamp, matrix: m.clone(), matIndex: 0 });
    }

    // 4. Turned-Oak Central Wheel Nave (Hub) + Twin Shrunk-On Wrought-Iron Nave Hoops
    const naveGeo = new THREE.CylinderGeometry(0.185, 0.205, 0.50, 14);
    naveGeo.rotateX(Math.PI / 2);
    parts.push({ geo: naveGeo, matIndex: 1 });

    for (const hz of [-0.18, 0.18]) {
      const hoopGeo = new THREE.CylinderGeometry(0.215, 0.215, 0.075, 14);
      hoopGeo.rotateX(Math.PI / 2);
      hoopGeo.translate(0, 0, hz);
      parts.push({ geo: hoopGeo, matIndex: 0 });
    }

    return mergePartGeometries(THREE, parts);
  }

  function createCatapultGeometries(THREE) {
    // 1. Heavy Mortised Oak Carriage Bed Deck (XY side profile, extruded along Z)
    const hullShape = new THREE.Shape();
    hullShape.moveTo(-2.78, 0.60);
    hullShape.lineTo(2.58, 0.58);
    hullShape.lineTo(3.18, 0.88);
    hullShape.lineTo(2.96, 1.48);
    hullShape.lineTo(-2.90, 1.48);
    hullShape.lineTo(-3.08, 1.06);
    hullShape.closePath();
    const hullDeck = new THREE.ExtrudeGeometry(hullShape, {
      depth: 2.94,
      bevelEnabled: true,
      bevelThickness: 0.06,
      bevelSize: 0.05,
      bevelSegments: 2,
    });
    hullDeck.translate(0, 0, -1.47);
    hullDeck.computeVertexNormals();

    // 2. Massive Longitudinal Oak Chassis Sills (left & right main siege beams with chamfered ends)
    const sillShape = new THREE.Shape();
    sillShape.moveTo(-3.16, 0.68);
    sillShape.lineTo(3.18, 0.68);
    sillShape.lineTo(3.44, 0.98);
    sillShape.lineTo(3.14, 1.36);
    sillShape.lineTo(-3.08, 1.36);
    sillShape.lineTo(-3.28, 0.98);
    sillShape.closePath();
    const mainSill = new THREE.ExtrudeGeometry(sillShape, {
      depth: 0.38,
      bevelEnabled: true,
      bevelThickness: 0.04,
      bevelSize: 0.035,
      bevelSegments: 1,
    });
    mainSill.translate(0, 0, -0.19);
    mainSill.computeVertexNormals();

    // 3. Historical Sloped Timber-and-Iron Siege Mantlet Prow (+X bow shield, replaces modern tank dozer plow!)
    const mantletProwShape = new THREE.Shape();
    mantletProwShape.moveTo(2.84, 0.48);
    mantletProwShape.lineTo(3.54, 0.44);
    mantletProwShape.lineTo(3.96, 0.84);   // iron-shod boar-snout prow point
    mantletProwShape.lineTo(3.12, 1.78);   // sloped upper arrow-deflecting mantlet crest
    mantletProwShape.lineTo(2.74, 1.66);
    mantletProwShape.lineTo(3.38, 0.90);
    mantletProwShape.closePath();
    const siegeMantletProw = new THREE.ExtrudeGeometry(mantletProwShape, {
      depth: 3.48,
      bevelEnabled: true,
      bevelThickness: 0.05,
      bevelSize: 0.04,
      bevelSegments: 1,
    });
    siegeMantletProw.translate(0, 0, -1.74);
    siegeMantletProw.computeVertexNormals();

    // Central Forged-Iron Battering Ram Boss Beak (+X bow nose)
    const ramBeakShape = new THREE.Shape();
    ramBeakShape.moveTo(3.48, 0.62);
    ramBeakShape.lineTo(4.26, 0.86);
    ramBeakShape.lineTo(3.56, 1.24);
    ramBeakShape.closePath();
    const ramBeak = new THREE.ExtrudeGeometry(ramBeakShape, {
      depth: 0.72,
      bevelEnabled: true,
      bevelThickness: 0.05,
      bevelSize: 0.05,
      bevelSegments: 2,
    });
    ramBeak.translate(0, 0, -0.36);
    ramBeak.computeVertexNormals();

    // 4. Side Oak Siege Pavise Shields (protects upper carriage & axle trees)
    const paviseShape = new THREE.Shape();
    paviseShape.moveTo(-2.78, 0.92);
    paviseShape.lineTo(2.76, 0.92);
    paviseShape.lineTo(3.08, 1.18);
    paviseShape.lineTo(2.92, 1.50);
    paviseShape.lineTo(-2.74, 1.50);
    paviseShape.lineTo(-2.98, 1.20);
    paviseShape.closePath();
    const paviseSkirt = new THREE.ExtrudeGeometry(paviseShape, {
      depth: 0.14,
      bevelEnabled: true,
      bevelThickness: 0.025,
      bevelSize: 0.025,
      bevelSegments: 1,
    });
    paviseSkirt.translate(0, 0, -0.07);
    paviseSkirt.computeVertexNormals();

    // 5. Octagonal Mortised Oak Turntable Slew Deck
    const deckShape = new THREE.Shape();
    deckShape.moveTo(1.86, -0.82);
    deckShape.lineTo(1.86, 0.82);
    deckShape.lineTo(0.88, 1.64);
    deckShape.lineTo(-1.62, 1.52);
    deckShape.lineTo(-2.16, 1.04);
    deckShape.lineTo(-2.16, -1.04);
    deckShape.lineTo(-1.62, -1.52);
    deckShape.lineTo(0.88, -1.64);
    deckShape.closePath();
    const slewDeck = new THREE.ExtrudeGeometry(deckShape, {
      depth: 0.30,
      bevelEnabled: true,
      bevelThickness: 0.05,
      bevelSize: 0.06,
      bevelSegments: 2,
    });
    slewDeck.rotateX(-Math.PI / 2);
    slewDeck.translate(0, 0.14, 0);
    slewDeck.computeVertexNormals();

    // 6. Authentic Roman/Medieval Mortised Oak Onager A-Frame Stanchions + Forward Buttress Knee
    const aFrameShape = new THREE.Shape();
    aFrameShape.moveTo(-1.52, 0.36);   // rear mortised sill foot
    aFrameShape.lineTo(1.66, 0.36);    // front flying-buttress foot
    aFrameShape.lineTo(1.26, 2.58);    // sloped front buttress strut
    aFrameShape.lineTo(0.54, 2.72);    // heavy top arrestor crown mortise
    aFrameShape.lineTo(-0.36, 2.02);   // rear brace shoulder
    aFrameShape.lineTo(-1.52, 0.72);   // rear heel
    aFrameShape.closePath();

    const aHole = new THREE.Path();
    aHole.moveTo(-0.74, 0.74);
    aHole.lineTo(0.82, 0.74);
    aHole.lineTo(0.66, 1.94);
    aHole.lineTo(0.14, 1.94);
    aHole.closePath();
    aFrameShape.holes.push(aHole);

    const aFrame = new THREE.ExtrudeGeometry(aFrameShape, {
      depth: 0.30,
      bevelEnabled: true,
      bevelThickness: 0.035,
      bevelSize: 0.03,
      bevelSegments: 1,
    });
    aFrame.translate(0, 0, -0.15);
    aFrame.computeVertexNormals();

    // 7. Composite Tapered Ash/Oak Throwing Arm (from counterweight heel -0.78 to tip +3.56)
    const armShape = new THREE.Shape();
    armShape.moveTo(-0.78, -0.23);
    armShape.lineTo(0.34, -0.25);
    armShape.lineTo(3.56, -0.105);
    armShape.lineTo(3.56, 0.125);
    armShape.lineTo(0.34, 0.25);
    armShape.lineTo(-0.78, 0.21);
    armShape.closePath();
    const throwingArm = new THREE.ExtrudeGeometry(armShape, {
      depth: 0.26,
      bevelEnabled: true,
      bevelThickness: 0.03,
      bevelSize: 0.025,
      bevelSegments: 1,
    });
    throwingArm.translate(0, 0, -0.13);
    throwingArm.computeVertexNormals();

    // 8. Stitched Ox-Hide Sling Pouch & Iron-Strapped Throwing Cradle
    const cupPts = [
      new THREE.Vector2(0.0, 0.0),
      new THREE.Vector2(0.28, 0.03),
      new THREE.Vector2(0.48, 0.17),
      new THREE.Vector2(0.58, 0.40),
      new THREE.Vector2(0.60, 0.54),
      new THREE.Vector2(0.50, 0.54),
      new THREE.Vector2(0.46, 0.35),
      new THREE.Vector2(0.32, 0.16),
      new THREE.Vector2(0.0, 0.08),
    ];
    const spoonCup = new THREE.LatheGeometry(cupPts, 16);
    spoonCup.computeVertexNormals();

    // Forged Iron Gooseneck Slip-Hook Finger at distal arm tip (authentic sling release prong!)
    const hookShape = new THREE.Shape();
    hookShape.moveTo(0, -0.06);
    hookShape.lineTo(0.34, -0.04);
    hookShape.lineTo(0.46, 0.14);
    hookShape.lineTo(0.38, 0.22);
    hookShape.lineTo(0.26, 0.07);
    hookShape.lineTo(0, 0.06);
    hookShape.closePath();
    const slipHook = new THREE.ExtrudeGeometry(hookShape, { depth: 0.07, bevelEnabled: false });
    slipHook.translate(0, 0, -0.035);
    slipHook.computeVertexNormals();

    // 9. Graduated Brass Gunner's Elevation Quadrant Arc
    const arcShape = new THREE.Shape();
    arcShape.absarc(0, 0, 1.66, -0.04, Math.PI * 0.48, false);
    arcShape.absarc(0, 0, 1.45, Math.PI * 0.48, -0.04, true);
    arcShape.closePath();
    const quadrantArc = new THREE.ExtrudeGeometry(arcShape, { depth: 0.06, bevelEnabled: false });
    quadrantArc.translate(0, 0, -0.03);
    quadrantArc.computeVertexNormals();

    // 10. Swallowtail Siege Heraldic Pennant Banner
    const pennantShape = new THREE.Shape();
    pennantShape.moveTo(0, 0.30);
    pennantShape.lineTo(-1.18, 0.12);
    pennantShape.lineTo(-0.88, -0.01);
    pennantShape.lineTo(-1.18, -0.16);
    pennantShape.lineTo(0, -0.26);
    pennantShape.closePath();
    const pennantFlag = new THREE.ExtrudeGeometry(pennantShape, { depth: 0.025, bevelEnabled: false });
    pennantFlag.translate(0, 0, -0.0125);
    pennantFlag.computeVertexNormals();

    // 11. True 3D 10-Spoke Artillery Siege Wheel (radius 0.68) + Linchpin Axle Tip
    const spokedSiegeWheel = createTrueSpokedWheelGeo(THREE);
    const axleEnd = new THREE.CylinderGeometry(0.11, 0.11, 0.24, 10);
    axleEnd.rotateX(Math.PI / 2);
    const linchpin = new THREE.BoxGeometry(0.05, 0.28, 0.05);

    // 12. Multi-Strand Torsion Skein Bundle, Bronze Modioli Washers & Epizygis Lever Bars
    const torsionBundle = new THREE.CylinderGeometry(0.44, 0.44, 2.42, 18);
    torsionBundle.rotateX(Math.PI / 2);

    const modiolusWasher = new THREE.CylinderGeometry(0.52, 0.56, 0.18, 16);
    modiolusWasher.rotateX(Math.PI / 2);

    const epizygisBar = new THREE.BoxGeometry(0.96, 0.13, 0.11);

    // 13. Plump Stitched Ox-Hide Arrestor Bolster Cushion (axis along Z)
    const bolsterPad = new THREE.CylinderGeometry(0.26, 0.26, 1.92, 14);
    bolsterPad.rotateX(Math.PI / 2);
    const bolsterStrap = new THREE.CylinderGeometry(0.275, 0.275, 0.10, 14);
    bolsterStrap.rotateX(Math.PI / 2);

    // 14. Rear Capstan Windlass Drum, Ratchet Wheels, 4 Handspikes & Dynamic Haul-Rope Unit Cylinder
    const winchDrum = new THREE.CylinderGeometry(0.27, 0.27, 2.02, 14);
    winchDrum.rotateX(Math.PI / 2);
    const winchWheel = new THREE.TorusGeometry(0.43, 0.055, 8, 14);
    const winchSpoke = new THREE.BoxGeometry(0.82, 0.07, 0.06);
    const handspike = new THREE.CylinderGeometry(0.036, 0.048, 1.18, 8);

    // Unit-length haul rope along +Z (from z=0 to z=1) so lookAt() + scale.z stretches cleanly between any two 3D points!
    const unitHaulRope = new THREE.CylinderGeometry(0.042, 0.042, 1.0, 8);
    unitHaulRope.rotateX(Math.PI / 2);
    unitHaulRope.translate(0, 0, 0.5);

    // Wrought-Iron Cresset Brazier Basket for authentic siege illumination
    const cressetBasket = new THREE.CylinderGeometry(0.24, 0.15, 0.34, 8);
    const cressetEmber = new THREE.DodecahedronGeometry(0.17, 0);

    // Spare Tarred Torsion Rope Coils
    const ropeCoil = new THREE.CylinderGeometry(0.32, 0.32, 0.96, 14);
    ropeCoil.rotateX(Math.PI / 2);

    return {
      hullDeck,
      mainSill,
      siegeMantletProw,
      ramBeak,
      paviseSkirt,
      slewDeck,
      aFrame,
      throwingArm,
      spoonCup,
      slipHook,
      quadrantArc,
      pennantFlag,
      spokedSiegeWheel,
      axleEnd,
      linchpin,
      torsionBundle,
      modiolusWasher,
      epizygisBar,
      bolsterPad,
      bolsterStrap,
      winchDrum,
      winchWheel,
      winchSpoke,
      handspike,
      unitHaulRope,
      cressetBasket,
      cressetEmber,
      ropeCoil,
      axleTimber: new THREE.BoxGeometry(0.46, 0.40, 4.46),
      tenonPeg: new THREE.BoxGeometry(0.12, 0.28, 0.09),
      mantletStrap: new THREE.BoxGeometry(0.12, 1.38, 0.16),
      shieldBoss: new THREE.SphereGeometry(0.19, 10, 8),
      cressetArm: new THREE.BoxGeometry(0.44, 0.09, 0.09),
      ironBracket: new THREE.BoxGeometry(0.46, 0.36, 0.36),
      stopBeam: new THREE.BoxGeometry(0.52, 0.48, 2.92),
      armBand: new THREE.BoxGeometry(0.16, 0.44, 0.34),
      armSpline: new THREE.BoxGeometry(2.85, 0.05, 0.30),
      armCounterweight: new THREE.BoxGeometry(0.62, 0.50, 0.58),
      spoonStrap: new THREE.BoxGeometry(1.10, 0.08, 0.12),
      slingCord: new THREE.CylinderGeometry(0.028, 0.028, 0.62, 6),
      triggerPost: new THREE.BoxGeometry(0.28, 0.92, 0.32),
      triggerClaw: new THREE.BoxGeometry(0.52, 0.12, 0.18),
      alidadeRail: new THREE.BoxGeometry(3.15, 0.10, 0.09),
      alidadeCross: new THREE.BoxGeometry(0.14, 0.12, 1.48),
      alidadeSight: new THREE.BoxGeometry(0.10, 0.26, 0.12),
      quadrantTick: new THREE.BoxGeometry(0.16, 0.035, 0.08),
      trailSpade: new THREE.BoxGeometry(0.78, 0.14, 0.54),
      spadeArm: new THREE.BoxGeometry(0.64, 0.14, 0.16),
      heraldicTrim: new THREE.BoxGeometry(1.58, 0.11, 0.06),
      turntableRing: new THREE.CylinderGeometry(1.78, 1.90, 0.18, 24),
      gearTooth: new THREE.BoxGeometry(0.16, 0.14, 0.18),
      loadedStone: new THREE.DodecahedronGeometry(0.44, 1),
      loadedPb: new THREE.SphereGeometry(0.40, 14, 14),
    };
  }

  function createCatapultSharedMaterials(THREE, textures) {
    return {
      iron: new THREE.MeshStandardMaterial({
        color: 0x3b4654,
        map: textures.ironMap,
        normalMap: textures.ironNormalMap,
        normalScale: new THREE.Vector2(0.75, 0.75),
        roughness: 0.46,
        metalness: 0.68,
      }),
      darkIron: new THREE.MeshStandardMaterial({
        color: 0x232b35,
        map: textures.ironMap,
        normalMap: textures.ironNormalMap,
        normalScale: new THREE.Vector2(0.65, 0.65),
        roughness: 0.54,
        metalness: 0.62,
      }),
      bronze: new THREE.MeshStandardMaterial({
        color: 0xc9964c,
        roughness: 0.32,
        metalness: 0.84,
      }),
      rope: new THREE.MeshStandardMaterial({
        color: 0xd5b98e,
        map: textures.ropeMap,
        normalMap: textures.ropeNormalMap,
        normalScale: new THREE.Vector2(1.1, 1.1),
        roughness: 0.90,
        metalness: 0.03,
      }),
      leather: new THREE.MeshStandardMaterial({
        color: 0x5c3620,
        map: textures.leatherMap,
        bumpMap: textures.leatherMap,
        bumpScale: 0.035,
        roughness: 0.82,
        metalness: 0.06,
      }),
      fireEmber: new THREE.MeshStandardMaterial({
        color: 0xfff3c4,
        emissive: 0xf97316,
        emissiveIntensity: 2.1,
        roughness: 0.25,
      }),
      tailEmber: new THREE.MeshStandardMaterial({
        color: 0xfecaca,
        emissive: 0xdc2626,
        emissiveIntensity: 1.85,
        roughness: 0.28,
      }),
      loadedStone: new THREE.MeshStandardMaterial({
        color: 0xd6d3cb,
        roughness: 0.90,
        metalness: 0.04,
        flatShading: true,
      }),
      loadedPb: new THREE.MeshStandardMaterial({
        color: 0x38bdf8,
        emissive: 0x0369a1,
        emissiveIntensity: 0.62,
        metalness: 0.82,
        roughness: 0.22,
      }),
    };
  }

  let cachedAssets = null;
  function getAssets(THREE) {
    if (!cachedAssets) {
      const textures = createCatapultTextures(THREE);
      const geo = createCatapultGeometries(THREE);
      const mat = createCatapultSharedMaterials(THREE, textures);
      cachedAssets = { textures, geo, mat };
    }
    return cachedAssets;
  }

  const _tmpFrom = { x: 0, y: 0, z: 0 };
  const _tmpTo = { x: 0, y: 0, z: 0 };

  function createCatapultObject(THREE, opts) {
    const {
      name,
      color,
      hexColor,
      tankGeo,
      tankSharedMat,
      createNameSprite,
    } = opts;

    const { textures, geo, mat } = getAssets(THREE);

    const root = new THREE.Group();
    const tiltGroup = new THREE.Group();
    root.add(tiltGroup);

    // Per-vehicle PBR materials (cloned so destroyed state transitions never mutate other catapults)
    const bodyMat = new THREE.MeshStandardMaterial({
      color: 0x9c7149,
      map: textures.woodMap,
      normalMap: textures.woodNormalMap,
      normalScale: new THREE.Vector2(0.85, 0.85),
      roughness: 0.78,
      metalness: 0.05,
    });
    const accentMat = new THREE.MeshStandardMaterial({
      color,
      map: textures.woodMap,
      normalMap: textures.woodNormalMap,
      normalScale: new THREE.Vector2(0.55, 0.55),
      emissive: color,
      emissiveIntensity: 0.14,
      roughness: 0.52,
      metalness: 0.22,
    });
    const accentGlowMat = new THREE.MeshStandardMaterial({
      color,
      emissive: color,
      emissiveIntensity: 0.95,
      roughness: 0.30,
      metalness: 0.24,
    });

    const ironMat = mat.iron;
    const darkIronMat = mat.darkIron;
    const bronzeMat = mat.bronze;
    const ropeMat = mat.rope;
    // Wheel material groups: [0: forged outer iron tire & strakes, 1: seasoned oak spokes/felloe/nave]
    const wheelGroupMats = [darkIronMat, bodyMat];

    const addPart = (parent, mesh, castShadow = false) => {
      mesh.castShadow = castShadow;
      mesh.receiveShadow = true;
      parent.add(mesh);
      return mesh;
    };

    // === 1. CHASSIS GROUP (Mortised Oak Siege Carriage & Sloped Iron-Shod Mantlet Prow, +X forward) ===
    const chassis = new THREE.Group();

    // Main mortised oak carriage bed
    addPart(chassis, new THREE.Mesh(geo.hullDeck, bodyMat), true);

    // Twin massive longitudinal oak sills + mortised transverse axle-trees with wedged wooden tenon pegs
    for (const side of [-1, 1]) {
      const sill = addPart(chassis, new THREE.Mesh(geo.mainSill, bodyMat), true);
      sill.position.set(0, 0, side * 1.60);
    }
    for (const cx of [-2.04, 0.0, 2.04]) {
      const axle = addPart(chassis, new THREE.Mesh(geo.axleTimber, darkIronMat), false);
      axle.position.set(cx, 0.68, 0);
      // Protruding mortise tenon wedges on outer sill cheeks
      for (const side of [-1, 1]) {
        const peg = new THREE.Mesh(geo.tenonPeg, bronzeMat);
        peg.position.set(cx, 0.98, side * 1.82);
        chassis.add(peg);
      }
    }

    // Historical Sloped Timber-and-Iron Siege Mantlet Prow (+X bow, authentic replacement for modern dozer plow)
    addPart(chassis, new THREE.Mesh(geo.siegeMantletProw, bodyMat), true);
    addPart(chassis, new THREE.Mesh(geo.ramBeak, ironMat), true);
    for (const sz of [-1.46, -0.74, 0.0, 0.74, 1.46]) {
      const strap = addPart(chassis, new THREE.Mesh(geo.mantletStrap, darkIronMat), false);
      strap.position.set(3.44, 1.14, sz);
      strap.rotation.z = 0.62;
    }
    // Inlaid heraldic forward-pointing chevron (>) on sloped siege mantlet for instant front readability
    const mantletChevron = new THREE.Mesh(tankGeo.glacisChevron, tankSharedMat.frontChevron);
    mantletChevron.position.set(3.30, 1.38, 0);
    mantletChevron.rotation.z = -0.76;
    chassis.add(mantletChevron);

    // Forged-iron bow tow rings
    for (const tz of [-1.05, 1.05]) {
      const hook = addPart(chassis, new THREE.Mesh(tankGeo.towHook, ironMat), false);
      hook.position.set(3.84, 0.74, tz);
      hook.rotation.y = Math.PI / 2;
    }

    // Rear spare tarred torsion rope coils & heavy forged-iron recoil ground spades (-X rear)
    for (const fz of [-0.66, 0.66]) {
      const coil = addPart(chassis, new THREE.Mesh(geo.ropeCoil, ropeMat), true);
      coil.position.set(-3.20, 1.06, fz);
      for (const sz of [-0.28, 0.28]) {
        const strap = new THREE.Mesh(tankGeo.fuelDrumStrap, darkIronMat);
        strap.position.set(-3.20, 1.06, fz + sz);
        chassis.add(strap);
      }
    }
    for (const sz of [-1.34, 1.34]) {
      const sArm = addPart(chassis, new THREE.Mesh(geo.spadeArm, darkIronMat), false);
      sArm.position.set(-3.16, 0.58, sz);
      sArm.rotation.z = 0.42;
      const spade = addPart(chassis, new THREE.Mesh(geo.trailSpade, ironMat), false);
      spade.position.set(-3.46, 0.34, sz);
      spade.rotation.z = 0.74;
    }

    // Wrought-Iron Cresset Brazier Lanterns (front warm firelight cones + rear ruby coal cages)
    const lights = [];
    for (const lz of [-1.42, 1.42]) {
      // Front iron cresset bracket + fire basket
      const fArm = addPart(chassis, new THREE.Mesh(geo.cressetArm, darkIronMat), false);
      fArm.position.set(3.38, 1.30, lz);
      const fBasket = addPart(chassis, new THREE.Mesh(geo.cressetBasket, darkIronMat), false);
      fBasket.position.set(3.58, 1.38, lz);
      const fCoal = new THREE.Mesh(geo.cressetEmber, mat.fireEmber);
      fCoal.position.set(3.58, 1.50, lz);
      chassis.add(fCoal);
      lights.push(fCoal);

      const beam = new THREE.Mesh(tankGeo.headlightBeam, tankSharedMat.headlightBeam);
      beam.position.set(3.56, 0.96, lz);
      beam.rotation.z = -0.21;
      chassis.add(beam);
      lights.push(beam);

      // Rear ruby-ember tail cresset lantern
      const rBasket = addPart(chassis, new THREE.Mesh(geo.cressetBasket, darkIronMat), false);
      rBasket.scale.set(0.78, 0.78, 0.78);
      rBasket.position.set(-3.10, 1.38, lz);
      const rCoal = new THREE.Mesh(geo.cressetEmber, mat.tailEmber);
      rCoal.scale.set(0.78, 0.78, 0.78);
      rCoal.position.set(-3.10, 1.48, lz);
      chassis.add(rCoal);
      lights.push(rCoal);
    }

    // Planked Oak Side Pavise Shields & 6 True 3D 10-Spoke Iron-Tired Artillery Wheels
    const leftWheels = [];
    const rightWheels = [];
    for (const side of [-1, 1]) {
      const zWheel = side * 2.08;

      const pavise = addPart(chassis, new THREE.Mesh(geo.paviseSkirt, bodyMat), false);
      pavise.position.set(0, 0.04, side * 2.46);
      for (const rx of [-2.04, -1.02, 0.0, 1.02, 2.04]) {
        const strap = new THREE.Mesh(tankGeo.skirtRib, darkIronMat);
        strap.position.set(rx, 1.21, side * 2.50);
        chassis.add(strap);
      }
      // Forged iron shield umbos (盾脐) + faction heraldic stripe
      for (const bx of [-1.52, 0.0, 1.52]) {
        const boss = new THREE.Mesh(geo.shieldBoss, bronzeMat);
        boss.scale.set(1, 1, 0.45);
        boss.position.set(bx, 1.22, side * 2.53);
        chassis.add(boss);
      }
      const stripe = new THREE.Mesh(tankGeo.stripe, accentGlowMat);
      stripe.position.set(-0.06, 1.42, side * 2.54);
      chassis.add(stripe);

      const arrowUpper = new THREE.Mesh(tankGeo.skirtArrow, tankSharedMat.frontChevron);
      arrowUpper.position.set(2.38, 1.31, side * 2.55);
      arrowUpper.rotation.z = -0.52;
      chassis.add(arrowUpper);
      const arrowLower = new THREE.Mesh(tankGeo.skirtArrow, tankSharedMat.frontChevron);
      arrowLower.position.set(2.38, 1.12, side * 2.55);
      arrowLower.rotation.z = 0.52;
      chassis.add(arrowLower);

      // 3 True 3D 10-spoke siege wheels per side (radius 0.68 -> center y=0.68 flush on terrain!)
      for (const wx of [-2.04, 0.0, 2.04]) {
        const wheel = addPart(chassis, new THREE.Mesh(geo.spokedSiegeWheel, wheelGroupMats), true);
        wheel.position.set(wx, 0.68, zWheel);
        if (side < 0) leftWheels.push(wheel);
        else rightWheels.push(wheel);

        // Protruding iron axle tip + vertical forged linchpin (辖栓)
        const axTip = addPart(chassis, new THREE.Mesh(geo.axleEnd, ironMat), false);
        axTip.position.set(wx, 0.68, zWheel + side * 0.28);
        const pin = new THREE.Mesh(geo.linchpin, bronzeMat);
        pin.position.set(wx, 0.68, zWheel + side * 0.36);
        chassis.add(pin);
      }
    }
    tiltGroup.add(chassis);

    // === 2. INDEPENDENT TURNTABLE PLATFORM (yaw by aim_direction) ===
    const turretYaw = new THREE.Group();
    turretYaw.position.set(0.06, 1.50, 0);

    // Iron-bound timber slew raceway ring + traverse gear teeth
    const ring = addPart(turretYaw, new THREE.Mesh(geo.turntableRing, darkIronMat), false);
    ring.position.y = 0.07;
    for (let gi = 0; gi < 18; gi++) {
      const a = (gi / 18) * Math.PI * 2;
      const tooth = new THREE.Mesh(geo.gearTooth, bronzeMat);
      tooth.position.set(Math.cos(a) * 1.85, 0.07, Math.sin(a) * 1.85);
      tooth.rotation.y = -a;
      turretYaw.add(tooth);
    }

    // Octagonal mortised oak turntable deck (faction-tinted timber for team readability)
    addPart(turretYaw, new THREE.Mesh(geo.slewDeck, accentMat), true);

    // Twin Heavy Mortised Oak Onager A-Frames + Bronze Modioli Torsion Washers & Epizygis Lever Bars
    const skeinTwistVisuals = [];
    for (const side of [-1, 1]) {
      const frame = addPart(turretYaw, new THREE.Mesh(geo.aFrame, bodyMat), true);
      frame.position.set(0, 0, side * 1.14);

      // Wrought-iron mortise shoes at front & rear feet + upper arrestor crown
      for (const bx of [-1.32, 1.44]) {
        const br = addPart(turretYaw, new THREE.Mesh(geo.ironBracket, darkIronMat), false);
        br.position.set(bx, 0.56, side * 1.14);
      }
      const crown = addPart(turretYaw, new THREE.Mesh(geo.ironBracket, ironMat), false);
      crown.position.set(0.90, 2.56, side * 1.14);

      // Faction heraldic trim strip along outer buttress strut
      const trim = new THREE.Mesh(geo.heraldicTrim, accentGlowMat);
      trim.position.set(0.14, 1.22, side * 1.31);
      trim.rotation.z = 0.62;
      turretYaw.add(trim);

      // Cast-Bronze Modiolus Torsion Washer + Iron Epizygis Tension Lever Bar + Locking Pawl
      const modPivot = new THREE.Group();
      modPivot.position.set(0.52, 0.86, side * 1.34);
      addPart(modPivot, new THREE.Mesh(geo.modiolusWasher, bronzeMat), false);
      const epiBar = addPart(modPivot, new THREE.Mesh(geo.epizygisBar, ironMat), false);
      epiBar.position.z = side * 0.08;
      epiBar.rotation.z = 0.48;
      turretYaw.add(modPivot);
      skeinTwistVisuals.push(modPivot);
    }

    // Massive Upper Oak Arrestor Crossbeam + Elastic Stitched Ox-Hide Shock Bolster Cushion
    const stopBeam = addPart(turretYaw, new THREE.Mesh(geo.stopBeam, bodyMat), true);
    stopBeam.position.set(0.92, 2.52, 0);

    const bolsterGroup = new THREE.Group();
    bolsterGroup.position.set(0.60, 2.48, 0);
    addPart(bolsterGroup, new THREE.Mesh(geo.bolsterPad, mat.leather), false);
    for (const sz of [-0.68, 0.0, 0.68]) {
      const bStrap = new THREE.Mesh(geo.bolsterStrap, darkIronMat);
      bStrap.position.z = sz;
      bolsterGroup.add(bStrap);
    }
    turretYaw.add(bolsterGroup);

    // Multi-Strand Twisted Sinew/Hemp Torsion Skein Bundle spanning between the A-frames
    const torsionBundle = addPart(turretYaw, new THREE.Mesh(geo.torsionBundle, ropeMat), true);
    torsionBundle.position.set(0.52, 0.86, 0);

    // Rear Capstan Windlass Drum + Spoked Ratchet Wheels + 4 Wooden Capstan Handspikes
    const winchPivot = new THREE.Group();
    winchPivot.position.set(-1.26, 0.84, 0);
    addPart(winchPivot, new THREE.Mesh(geo.winchDrum, ropeMat), false);
    for (const side of [-1, 1]) {
      const wheelRing = addPart(winchPivot, new THREE.Mesh(geo.winchWheel, ironMat), false);
      wheelRing.position.z = side * 1.24;
      for (let si = 0; si < 3; si++) {
        const sp = new THREE.Mesh(geo.winchSpoke, bronzeMat);
        sp.position.z = side * 1.24;
        sp.rotation.z = (si / 3) * Math.PI;
        winchPivot.add(sp);
      }
      // Crossed oak capstan handspikes (绞盘撬杠)
      for (let hi = 0; hi < 2; hi++) {
        const hs = new THREE.Mesh(geo.handspike, bodyMat);
        hs.position.z = side * 0.82;
        hs.rotation.z = (hi * 0.5 + (side > 0 ? 0.25 : 0)) * Math.PI;
        winchPivot.add(hs);
      }
    }
    turretYaw.add(winchPivot);

    // Stout Oak Trigger Stanchion + Working Forged-Iron Gooseneck Slip-Sear (鹅颈扳机脱钩器)
    const triggerPost = addPart(turretYaw, new THREE.Mesh(geo.triggerPost, bodyMat), false);
    triggerPost.position.set(-0.88, 0.90, 0);
    const triggerSear = new THREE.Group();
    triggerSear.position.set(-0.88, 1.38, 0);
    const searMesh = addPart(triggerSear, new THREE.Mesh(geo.triggerClaw, bronzeMat), false);
    searMesh.position.x = -0.18;
    turretYaw.add(triggerSear);

    // Twin Dynamically Tracking Braided Haul-Down Tackle Ropes (windlass drum <-> moving arm shackle!)
    const haulRopes = [];
    for (const rz of [-0.34, 0.34]) {
      const rMesh = new THREE.Mesh(geo.unitHaulRope, ropeMat);
      rMesh.userData.zOff = rz;
      turretYaw.add(rMesh);
      haulRopes.push(rMesh);
    }

    // Rear Siege Shot Ready-Cradle (exact 6 Plumbum + 6 Stone 3D ammo readability parity)
    const rackBase = addPart(turretYaw, new THREE.Mesh(tankGeo.rackBase, bodyMat), false);
    rackBase.position.set(-1.76, 0.56, 0);
    for (const side of [-1, 1]) {
      const rail = addPart(turretYaw, new THREE.Mesh(tankGeo.bustleRail, darkIronMat), false);
      rail.position.set(-1.76, 0.68, side * 1.14);
    }
    const pbSlots = [];
    const stoneSlots = [];
    for (let row = 0; row < 2; row++) {
      const sx = -1.50 - row * 0.48;
      for (let col = 0; col < 3; col++) {
        const pbBall = new THREE.Mesh(tankGeo.rackPb, tankSharedMat.rackPb);
        pbBall.position.set(sx, 0.76, -0.26 - col * 0.36);
        turretYaw.add(pbBall);
        pbSlots.push(pbBall);

        const stBall = new THREE.Mesh(tankGeo.rackStone, tankSharedMat.rackStone);
        stBall.position.set(sx, 0.77, 0.26 + col * 0.36);
        turretYaw.add(stBall);
        stoneSlots.push(stBall);
      }
    }

    // Brass-rimmed Ready-Shot Status Indicator on forward deck
    const chamberRing = addPart(turretYaw, new THREE.Mesh(tankGeo.chamberRing, bronzeMat), false);
    chamberRing.position.set(1.56, 0.52, 0);
    const chamberMat = new THREE.MeshStandardMaterial({
      color: 0x334155,
      emissive: 0x000000,
      emissiveIntensity: 0.95,
      roughness: 0.22,
      metalness: 0.30,
    });
    const chamberOrb = new THREE.Mesh(tankGeo.chamberOrb, chamberMat);
    chamberOrb.position.set(1.56, 0.58, 0);
    turretYaw.add(chamberOrb);

    // Diegetic 10-segment Iron-Framed Structural Integrity Bar on rear transom (-24° tilt)
    const hpGroup = new THREE.Group();
    hpGroup.position.set(-2.24, 0.64, 0);
    hpGroup.rotation.z = -0.42;
    addPart(hpGroup, new THREE.Mesh(tankGeo.hpFrame, darkIronMat), false);
    const hpBack = new THREE.Mesh(tankGeo.hpBackplate, tankSharedMat.boreBlack);
    hpBack.position.x = -0.07;
    hpGroup.add(hpBack);
    const hpActiveMat = new THREE.MeshStandardMaterial({
      color: 0x4ade80,
      emissive: 0x22c55e,
      emissiveIntensity: 1.45,
      roughness: 0.18,
      metalness: 0.15,
    });
    const hpSegs = [];
    for (let hi = 0; hi < 10; hi++) {
      const seg = new THREE.Mesh(tankGeo.hpSeg, hpActiveMat);
      seg.position.set(-0.095, 0, -0.7425 + hi * 0.165);
      hpGroup.add(seg);
      hpSegs.push(seg);
    }
    turretYaw.add(hpGroup);

    // Swaying Iron-Bound Banner Standard Mast with Faction Swallowtail Pennant
    const antennaPivot = new THREE.Group();
    antennaPivot.position.set(-1.86, 0.56, 1.08);
    const mastBase = new THREE.Mesh(tankGeo.antennaBase, bronzeMat);
    mastBase.position.y = 0.10;
    antennaPivot.add(mastBase);
    const mastPole = new THREE.Mesh(tankGeo.antennaWhip, darkIronMat);
    mastPole.position.y = 1.24;
    antennaPivot.add(mastPole);
    const pennant = new THREE.Mesh(geo.pennantFlag, accentGlowMat);
    pennant.position.set(0, 2.02, 0);
    antennaPivot.add(pennant);
    const mastTip = new THREE.Mesh(tankGeo.antennaTip, bronzeMat);
    mastTip.position.y = 2.38;
    antennaPivot.add(mastTip);
    turretYaw.add(antennaPivot);

    // === 3. HISTORICAL BRASS GUNNER'S QUADRANT & SIGHTING ALIDADE (pitches with aim_elevation) ===
    for (const side of [-1, 1]) {
      const arc = new THREE.Mesh(geo.quadrantArc, bronzeMat);
      arc.position.set(0.52, 0.86, side * 0.84);
      turretYaw.add(arc);
      // Engraved degree tick bars along quadrant arc
      for (let ti = 0; ti <= 5; ti++) {
        const ta = (ti / 5) * Math.PI * 0.44;
        const tick = new THREE.Mesh(geo.quadrantTick, darkIronMat);
        tick.position.set(0.52 + Math.cos(ta) * 1.56, 0.86 + Math.sin(ta) * 1.56, side * 0.84);
        tick.rotation.z = ta;
        turretYaw.add(tick);
      }
    }

    const barrelPitch = new THREE.Group();
    barrelPitch.position.set(0.52, 0.86, 0);
    const barrelRecoil = new THREE.Group();
    for (const side of [-1, 1]) {
      const gRail = addPart(barrelRecoil, new THREE.Mesh(geo.alidadeRail, bronzeMat), false);
      gRail.position.set(1.74, 0, side * 0.74);
    }
    for (const cx of [1.62, 3.16]) {
      const gCross = addPart(barrelRecoil, new THREE.Mesh(geo.alidadeCross, darkIronMat), false);
      gCross.position.set(cx, 0, 0);
    }
    const foresight = new THREE.Mesh(geo.alidadeSight, bronzeMat);
    foresight.position.set(3.26, 0.14, 0);
    barrelRecoil.add(foresight);
    barrelPitch.add(barrelRecoil);
    turretYaw.add(barrelPitch);

    // === 4. COMPOSITE IRON-HOOPED THROWING ARM, GOOSENECK SLIP-HOOK & LEATHER SLING POUCH ===
    const armPivot = new THREE.Group();
    armPivot.position.set(0.52, 0.86, 0);
    armPivot.rotation.z = 2.54;

    addPart(armPivot, new THREE.Mesh(geo.throwingArm, bodyMat), true);

    // Longitudinal wrought-iron tension spline + 5 shrunk-on forged iron collar hoops
    const spline = addPart(armPivot, new THREE.Mesh(geo.armSpline, darkIronMat), false);
    spline.position.set(1.72, 0, 0);
    for (const bx of [0.12, 0.86, 1.62, 2.38, 3.10]) {
      const band = addPart(armPivot, new THREE.Mesh(geo.armBand, ironMat), false);
      band.position.set(bx, 0, 0);
    }
    // Iron-strapped counterweight heel behind torsion skein
    const cw = addPart(armPivot, new THREE.Mesh(geo.armCounterweight, darkIronMat), false);
    cw.position.set(-0.66, 0, 0);

    // Forged Gooseneck Slip-Hook Prong at distal tip (authentic sling release finger!)
    const hookProng = addPart(armPivot, new THREE.Mesh(geo.slipHook, ironMat), false);
    hookProng.position.set(3.54, 0.04, 0);

    // Leather-Lined Iron-Strapped Throwing Cradle & Taut Braided Sling Bridle Ropes
    const spoonGroup = new THREE.Group();
    spoonGroup.position.set(3.54, -0.05, 0);
    spoonGroup.rotation.z = Math.PI;
    const spoonMesh = addPart(spoonGroup, new THREE.Mesh(geo.spoonCup, mat.leather), true);
    spoonMesh.position.y = -0.14;
    for (let si = 0; si < 2; si++) {
      const strap = new THREE.Mesh(geo.spoonStrap, ironMat);
      strap.position.y = 0.02;
      strap.rotation.y = si * (Math.PI / 2);
      spoonGroup.add(strap);
    }
    // Twin braided hemp sling bridle cords connecting the pouch rim to the iron slip-hook
    for (const cz of [-0.36, 0.36]) {
      const cord = new THREE.Mesh(geo.slingCord, ropeMat);
      cord.position.set(-0.18, 0.16, cz * 0.65);
      cord.rotation.z = 0.48;
      cord.rotation.x = -cz * 0.55;
      spoonGroup.add(cord);
    }

    // Loaded Quarry Stone Boulder / Cast Lead-Iron Siege Shot inside leather pouch
    const loadedStoneMesh = new THREE.Mesh(geo.loadedStone, mat.loadedStone);
    loadedStoneMesh.position.set(0, 0.34, 0);
    loadedStoneMesh.castShadow = true;
    loadedStoneMesh.visible = false;
    spoonGroup.add(loadedStoneMesh);

    const loadedPbMesh = new THREE.Mesh(geo.loadedPb, mat.loadedPb);
    loadedPbMesh.position.set(0, 0.32, 0);
    loadedPbMesh.castShadow = true;
    loadedPbMesh.visible = false;
    spoonGroup.add(loadedPbMesh);

    armPivot.add(spoonGroup);
    turretYaw.add(armPivot);
    tiltGroup.add(turretYaw);

    const label = createNameSprite(name, hexColor);
    root.add(label.sprite);

    const obj = {
      isCatapult: true,
      wheelRadius: 0.68,
      baseBodyHex: 0x9c7149,
      root,
      tiltGroup,
      chassis,
      turretYaw,
      barrelPitch,
      barrelRecoil,
      armPivot,
      spoonGroup,
      bolsterGroup,
      torsionBundle,
      skeinTwistVisuals,
      triggerSear,
      winchPivot,
      haulRopes,
      loadedStoneMesh,
      loadedPbMesh,
      antennaPivot,
      leftWheels,
      rightWheels,
      treadTex: null,
      bodyMat,
      accentMat,
      accentGlowMat,
      baseColor: color,
      lights,
      labelSprite: label.sprite,
      labelMat: label.mat,
      labelCanvas: label.canvas,
      labelTex: label.tex,
      labelColor: label.hexColor,
      labelKey: '',
      pbSlots,
      stoneSlots,
      chamberMat,
      ammoKey: '',
      hpSegs,
      hpActiveMat,
      hpRatio: 1,
      hpBaseColor: 0x4ade80,
      hpBaseEmissive: 0x22c55e,
      hpBaseIntensity: 1.45,
      hpHitFlash: 0,
      lastHp: -1,
      hasPose: false,
      recoilOffset: 0,
      recoilRock: 0,
      recoilDir: 0,
      armWhipTime: -1,
      prevFwdSpeed: 0,
      tiltX: 0,
      tiltZ: 0,
      antSwayX: 0,
      antSwayZ: 0,
    };

    // Initialize dynamic haul-rope geometry for initial cocked pose
    updateHaulRopes(obj, armPivot.rotation.z, true);
    return obj;
  }

  // Updates twin windlass haul-down ropes in turretYaw local space from windlass drum (-1.26, 0.98) to moving arm shackle!
  function updateHaulRopes(obj, armAngle, visible) {
    if (!obj.haulRopes || !obj.haulRopes.length) return;
    if (!visible) {
      for (let i = 0; i < obj.haulRopes.length; i++) obj.haulRopes[i].visible = false;
      return;
    }
    // Arm pivot at (0.52, 0.86); haul shackle at localr = 2.38 along arm (+X rotated by armAngle around Z)
    const shackleR = 2.38;
    const ax = 0.52 + Math.cos(armAngle) * shackleR;
    const ay = 0.86 + Math.sin(armAngle) * shackleR - 0.12;
    const wx = -1.26;
    const wy = 1.02;

    const dx = ax - wx;
    const dy = ay - wy;
    const len = Math.hypot(dx, dy);
    if (len < 0.08) return;

    for (let i = 0; i < obj.haulRopes.length; i++) {
      const rMesh = obj.haulRopes[i];
      const zOff = rMesh.userData.zOff || 0;
      rMesh.visible = true;
      rMesh.position.set(wx, wy, zOff);
      _tmpFrom.x = wx; _tmpFrom.y = wy; _tmpFrom.z = zOff;
      _tmpTo.x = ax; _tmpTo.y = ay; _tmpTo.z = zOff * 0.42;
      const dz = _tmpTo.z - _tmpFrom.z;
      const fullLen = Math.hypot(dx, dy, dz);
      // Orient unit +Z cylinder toward (dx, dy, dz) in turretYaw local space
      const yaw = Math.atan2(dx, dz);
      const pitch = -Math.asin(Math.max(-1, Math.min(1, dy / fullLen)));
      rMesh.rotation.order = 'YXZ';
      rMesh.rotation.set(pitch, yaw, 0);
      rMesh.scale.set(1, 1, fullLen);
    }
  }

  // Mechanically authentic torsion whip, ox-hide bolster compression, trigger sear snap & windlass haul-back
  function updateCatapultArmAnimation(obj, dt, alive, aimElevRad) {
    if (!obj || !obj.armPivot) return;
    if (!alive) {
      obj.armPivot.rotation.z = 2.68;
      updateHaulRopes(obj, 2.68, false);
      if (obj.bolsterGroup) obj.bolsterGroup.scale.set(1, 1, 1);
      return;
    }

    const cockedAngle = 2.54 - Math.max(0, Math.min(1.2, aimElevRad)) * 0.15;
    const stopAngle = 1.48; // Slams solidly into the ox-hide arrestor bolster

    let curAngle = obj.armPivot.rotation.z;
    let showRopes = true;
    let bolsterSquash = 0;
    let searAngle = 0;
    let pouchSwing = 0;

    if (obj.armWhipTime >= 0) {
      obj.armWhipTime += dt;
      const t = obj.armWhipTime;
      const whipDur = 0.125;
      const holdDur = 0.12;
      const recockDur = 0.56;

      if (t < whipDur) {
        // Trigger sear snaps down & torsion skein unleashes explosive angular acceleration!
        const u = t / whipDur;
        const easeIn = u * u * (0.35 + 0.65 * u);
        curAngle = cockedAngle + (stopAngle - cockedAngle) * easeIn;
        showRopes = false;
        searAngle = -0.58;
        pouchSwing = -u * 0.42; // Centrifugal sling whip forward!
      } else if (t < whipDur + holdDur) {
        // Violent arrest against ox-hide bolster: cushion squashes & arm rebounds elastically
        const u = (t - whipDur) / holdDur;
        const damp = 1 - u;
        const bounce = Math.sin(u * Math.PI * 2.6) * 0.12 * damp;
        curAngle = stopAngle + Math.abs(bounce);
        bolsterSquash = Math.max(0, Math.sin(u * Math.PI) * 0.28 * damp);
        showRopes = false;
        searAngle = -0.45 * damp;
        pouchSwing = Math.sin(u * Math.PI * 3.0) * 0.32 * damp;
      } else if (t < whipDur + holdDur + recockDur) {
        // Windlass hooks engage & haul throwing arm steadily back under heavy skein tension
        const u = (t - whipDur - holdDur) / recockDur;
        const smooth = u * u * (3 - 2 * u);
        curAngle = stopAngle + (cockedAngle - stopAngle) * smooth;
        if (obj.winchPivot) obj.winchPivot.rotation.z -= dt * 8.2;
        showRopes = true;
        searAngle = u > 0.86 ? -(1 - u) * 2.2 : -0.22;
        pouchSwing = (1 - smooth) * 0.12;
      } else {
        obj.armWhipTime = -1;
        curAngle = cockedAngle;
        showRopes = true;
        searAngle = 0;
      }
    } else {
      const k = 1 - Math.exp(-10 * dt);
      curAngle += (cockedAngle - curAngle) * k;
    }

    obj.armPivot.rotation.z = curAngle;
    if (obj.spoonGroup) obj.spoonGroup.rotation.z = Math.PI + pouchSwing;
    if (obj.triggerSear) obj.triggerSear.rotation.z = searAngle;

    // Ox-hide bolster impact compression
    if (obj.bolsterGroup) {
      obj.bolsterGroup.scale.set(1 - bolsterSquash, 1 + bolsterSquash * 0.45, 1);
      obj.bolsterGroup.position.x = 0.60 + bolsterSquash * 0.08;
    }

    // Torsion skein & bronze modioli subtle twist response proportional to cocked tension
    const tension = Math.max(0, Math.min(1, (curAngle - stopAngle) / Math.max(0.1, cockedAngle - stopAngle)));
    if (obj.torsionBundle) {
      obj.torsionBundle.rotation.z = tension * 0.34;
    }
    if (obj.skeinTwistVisuals) {
      for (let i = 0; i < obj.skeinTwistVisuals.length; i++) {
        obj.skeinTwistVisuals[i].rotation.z = tension * 0.24;
      }
    }

    updateHaulRopes(obj, curAngle, showRopes);
  }

  global.CatapultModel = {
    createCatapultObject,
    updateCatapultArmAnimation,
  };
})(window);
