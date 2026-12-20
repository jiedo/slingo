// Professional 3D Heavy Siege Catapult Model Module
// Matches TANK_TEXTURES / TANK_GEO / TANK_SHARED_MAT PBR fidelity, scale, silhouette readability & diegetic HUD parity.
(function (global) {
  'use strict';

  function createCatapultTextures(THREE) {
    // 1. Seasoned Siege Oak Timber Planks (wood grain, plank seams, iron bolt heads)
    const woodCanvas = document.createElement('canvas');
    woodCanvas.width = 256;
    woodCanvas.height = 256;
    const wg = woodCanvas.getContext('2d');
    wg.fillStyle = '#8b6342';
    wg.fillRect(0, 0, 256, 256);

    // Subtle multi-tone wood grain fibers
    for (let i = 0; i < 2600; i++) {
      const x = (i * 67) % 256;
      const y = (i * 113) % 256;
      const shade = (i * 31) % 38;
      const r = 104 + shade;
      const g = 72 + Math.floor(shade * 0.72);
      const b = 45 + Math.floor(shade * 0.45);
      wg.fillStyle = `rgba(${r},${g},${b},0.22)`;
      wg.fillRect(x, y, 12 + (i % 18), 1.4);
    }
    // Horizontal plank seams + warm top-edge highlight bevels
    for (let py = 0; py < 256; py += 64) {
      wg.fillStyle = 'rgba(32, 20, 11, 0.58)';
      wg.fillRect(0, py, 256, 2.5);
      wg.fillStyle = 'rgba(214, 178, 138, 0.22)';
      wg.fillRect(0, py + 3, 256, 1.2);
    }
    // Vertical timber joint seams
    wg.strokeStyle = 'rgba(32, 20, 11, 0.44)';
    wg.lineWidth = 2;
    wg.beginPath();
    wg.moveTo(128, 0); wg.lineTo(128, 64);
    wg.moveTo(64, 64); wg.lineTo(64, 128);
    wg.moveTo(192, 128); wg.lineTo(192, 192);
    wg.moveTo(112, 192); wg.lineTo(112, 256);
    wg.stroke();

    // Forged iron timber bolts near seams
    for (const by of [14, 50, 78, 114, 142, 178, 206, 242]) {
      for (const bx of [18, 110, 146, 238]) {
        wg.fillStyle = 'rgba(20, 24, 30, 0.62)';
        wg.beginPath(); wg.arc(bx, by, 2.4, 0, Math.PI * 2); wg.fill();
        wg.fillStyle = 'rgba(203, 213, 225, 0.32)';
        wg.beginPath(); wg.arc(bx - 0.7, by - 0.7, 1.0, 0, Math.PI * 2); wg.fill();
      }
    }
    const woodMap = new THREE.CanvasTexture(woodCanvas);
    woodMap.wrapS = woodMap.wrapT = THREE.RepeatWrapping;
    woodMap.repeat.set(1.4, 1.4);
    woodMap.colorSpace = THREE.SRGBColorSpace;

    const woodBump = new THREE.CanvasTexture(woodCanvas);
    woodBump.wrapS = woodBump.wrapT = THREE.RepeatWrapping;
    woodBump.repeat.set(1.4, 1.4);

    // 2. Forged Blackened Siege Iron (hammered patina, bolted strapping seams)
    const ironCanvas = document.createElement('canvas');
    ironCanvas.width = 256;
    ironCanvas.height = 256;
    const ig = ironCanvas.getContext('2d');
    ig.fillStyle = '#475569';
    ig.fillRect(0, 0, 256, 256);
    for (let i = 0; i < 2000; i++) {
      const x = (i * 89) % 256;
      const y = (i * 151) % 256;
      const v = 52 + ((i * 23) % 44);
      ig.fillStyle = `rgba(${v},${v + 5},${v + 12},0.20)`;
      ig.fillRect(x, y, 4 + (i % 6), 2 + (i % 3));
    }
    ig.strokeStyle = 'rgba(15, 23, 42, 0.55)';
    ig.lineWidth = 3;
    ig.strokeRect(3, 3, 250, 250);
    for (let rx = 18; rx < 256; rx += 32) {
      for (const ry of [14, 242]) {
        ig.fillStyle = 'rgba(15, 23, 42, 0.65)';
        ig.beginPath(); ig.arc(rx, ry, 2.8, 0, Math.PI * 2); ig.fill();
        ig.fillStyle = 'rgba(226, 232, 240, 0.36)';
        ig.beginPath(); ig.arc(rx - 0.8, ry - 0.8, 1.1, 0, Math.PI * 2); ig.fill();
      }
    }
    const ironMap = new THREE.CanvasTexture(ironCanvas);
    ironMap.wrapS = ironMap.wrapT = THREE.RepeatWrapping;
    ironMap.repeat.set(1.5, 1.5);
    ironMap.colorSpace = THREE.SRGBColorSpace;

    const ironBump = new THREE.CanvasTexture(ironCanvas);
    ironBump.wrapS = ironBump.wrapT = THREE.RepeatWrapping;
    ironBump.repeat.set(1.5, 1.5);

    // 3. Braided Hemp Torsion Skein Rope (crisp diagonal twisted strands)
    const ropeCanvas = document.createElement('canvas');
    ropeCanvas.width = 128;
    ropeCanvas.height = 128;
    const rg = ropeCanvas.getContext('2d');
    rg.fillStyle = '#9c7b52';
    rg.fillRect(0, 0, 128, 128);
    for (let i = -128; i < 256; i += 12) {
      // Dark strand groove
      rg.strokeStyle = '#4a351d';
      rg.lineWidth = 3.2;
      rg.beginPath();
      rg.moveTo(i, 0);
      rg.lineTo(i + 128, 128);
      rg.stroke();
      // Mid strand body
      rg.strokeStyle = '#c2a072';
      rg.lineWidth = 4.2;
      rg.beginPath();
      rg.moveTo(i + 4, 0);
      rg.lineTo(i + 132, 128);
      rg.stroke();
      // Sunlit fiber crest
      rg.strokeStyle = '#e2c79d';
      rg.lineWidth = 1.6;
      rg.beginPath();
      rg.moveTo(i + 5.5, 0);
      rg.lineTo(i + 133.5, 128);
      rg.stroke();
    }
    // Cross-fiber micro noise
    for (let i = 0; i < 650; i++) {
      const x = (i * 53) % 128;
      const y = (i * 97) % 128;
      rg.fillStyle = (i % 2 === 0) ? 'rgba(60,40,18,0.22)' : 'rgba(245,228,196,0.18)';
      rg.fillRect(x, y, 3, 2);
    }
    const ropeMap = new THREE.CanvasTexture(ropeCanvas);
    ropeMap.wrapS = ropeMap.wrapT = THREE.RepeatWrapping;
    ropeMap.repeat.set(2.4, 2.4);
    ropeMap.colorSpace = THREE.SRGBColorSpace;

    const ropeBump = new THREE.CanvasTexture(ropeCanvas);
    ropeBump.wrapS = ropeBump.wrapT = THREE.RepeatWrapping;
    ropeBump.repeat.set(2.4, 2.4);

    // 4. Iron-Rimmed Spoked Wooden Siege Wheel Face (unmistakable spin visibility)
    const wheelCanvas = document.createElement('canvas');
    wheelCanvas.width = 128;
    wheelCanvas.height = 128;
    const wh = wheelCanvas.getContext('2d');
    wh.fillStyle = '#0f141b';
    wh.fillRect(0, 0, 128, 128);

    // Outer forged iron tire band
    wh.fillStyle = '#334155';
    wh.beginPath(); wh.arc(64, 64, 62, 0, Math.PI * 2); wh.fill();
    wh.strokeStyle = '#94a3b8';
    wh.lineWidth = 3;
    wh.beginPath(); wh.arc(64, 64, 59, 0, Math.PI * 2); wh.stroke();

    // Wooden inner felloe rim
    wh.fillStyle = '#6b472a';
    wh.beginPath(); wh.arc(64, 64, 53, 0, Math.PI * 2); wh.fill();
    // Dark cutout interior behind spokes
    wh.fillStyle = '#12161d';
    wh.beginPath(); wh.arc(64, 64, 41, 0, Math.PI * 2); wh.fill();

    // 8 heavy oak spokes with iron reinforcement straps
    for (let i = 0; i < 8; i++) {
      const a = (i / 8) * Math.PI * 2;
      wh.save();
      wh.translate(64, 64);
      wh.rotate(a);
      wh.fillStyle = '#8b5e38';
      wh.fillRect(10, -4.5, 34, 9);
      wh.fillStyle = '#b48356';
      wh.fillRect(10, -3.5, 34, 2.5);
      // Outer rim rivet bolt
      wh.fillStyle = '#cbd5e1';
      wh.beginPath(); wh.arc(56, 0, 2.2, 0, Math.PI * 2); wh.fill();
      wh.restore();
    }

    // Heavy iron hub collar & 6 lug bolts + bronze axle cap
    wh.fillStyle = '#475569';
    wh.beginPath(); wh.arc(64, 64, 18, 0, Math.PI * 2); wh.fill();
    wh.strokeStyle = '#94a3b8';
    wh.lineWidth = 2;
    wh.stroke();
    for (let i = 0; i < 6; i++) {
      const a = (i / 6) * Math.PI * 2;
      wh.fillStyle = '#e2e8f0';
      wh.beginPath(); wh.arc(64 + Math.cos(a) * 12.5, 64 + Math.sin(a) * 12.5, 1.9, 0, Math.PI * 2); wh.fill();
    }
    wh.fillStyle = '#b48a4e';
    wh.beginPath(); wh.arc(64, 64, 7.5, 0, Math.PI * 2); wh.fill();
    wh.fillStyle = '#1e293b';
    wh.beginPath(); wh.arc(64, 64, 3.2, 0, Math.PI * 2); wh.fill();

    const wheelMap = new THREE.CanvasTexture(wheelCanvas);
    wheelMap.colorSpace = THREE.SRGBColorSpace;

    return { woodMap, woodBump, ironMap, ironBump, ropeMap, ropeBump, wheelMap };
  }

  function createCatapultGeometries(THREE) {
    // 1. Sculpted Heavy Timber Carriage Hull Deck (XY side profile, extruded along Z)
    const hullShape = new THREE.Shape();
    hullShape.moveTo(-2.72, 0.56);
    hullShape.lineTo(2.54, 0.52);   // solid undercarriage belly
    hullShape.lineTo(3.46, 1.00);   // angled lower bow prow
    hullShape.lineTo(3.42, 1.18);   // nose lip
    hullShape.lineTo(1.88, 1.56);   // sloped front oak glacis
    hullShape.lineTo(-2.84, 1.56);  // flat main siege deck
    hullShape.lineTo(-3.10, 1.18);  // rear transom slope
    hullShape.lineTo(-2.72, 0.56);
    const hullDeck = new THREE.ExtrudeGeometry(hullShape, {
      depth: 3.12,
      bevelEnabled: true,
      bevelThickness: 0.07,
      bevelSize: 0.06,
      bevelSegments: 2,
    });
    hullDeck.translate(0, 0, -1.56);
    hullDeck.computeVertexNormals();

    // 2. Heavy Outer Carriage Longitudinal Timber Beams (left & right chassis rails)
    const railShape = new THREE.Shape();
    railShape.moveTo(-2.98, 0.74);
    railShape.lineTo(3.04, 0.74);
    railShape.lineTo(3.36, 1.10);
    railShape.lineTo(2.96, 1.38);
    railShape.lineTo(-2.94, 1.38);
    railShape.lineTo(-3.16, 1.06);
    railShape.closePath();
    const sideRail = new THREE.ExtrudeGeometry(railShape, {
      depth: 0.34,
      bevelEnabled: true,
      bevelThickness: 0.04,
      bevelSize: 0.03,
      bevelSegments: 1,
    });
    sideRail.translate(0, 0, -0.17);
    sideRail.computeVertexNormals();

    // 3. Sculpted Side Armored Pavise Skirt (protects upper half of siege wheels)
    const paviseShape = new THREE.Shape();
    paviseShape.moveTo(-2.86, 0.90);
    paviseShape.lineTo(2.84, 0.90);
    paviseShape.lineTo(3.22, 1.16);
    paviseShape.lineTo(3.08, 1.44);
    paviseShape.lineTo(-2.84, 1.44);
    paviseShape.lineTo(-3.08, 1.16);
    paviseShape.closePath();
    const paviseSkirt = new THREE.ExtrudeGeometry(paviseShape, {
      depth: 0.16,
      bevelEnabled: true,
      bevelThickness: 0.03,
      bevelSize: 0.03,
      bevelSegments: 1,
    });
    paviseSkirt.translate(0, 0, -0.08);
    paviseSkirt.computeVertexNormals();

    // 4. Sculpted Octagonal Turntable Slew Deck (top-down profile -> extruded +Y)
    const deckShape = new THREE.Shape();
    deckShape.moveTo(1.82, -0.78);
    deckShape.lineTo(1.82, 0.78);
    deckShape.lineTo(0.86, 1.62);
    deckShape.lineTo(-1.58, 1.50);
    deckShape.lineTo(-2.12, 1.02);
    deckShape.lineTo(-2.12, -1.02);
    deckShape.lineTo(-1.58, -1.50);
    deckShape.lineTo(0.86, -1.62);
    deckShape.closePath();
    const slewDeck = new THREE.ExtrudeGeometry(deckShape, {
      depth: 0.34,
      bevelEnabled: true,
      bevelThickness: 0.06,
      bevelSize: 0.07,
      bevelSegments: 2,
    });
    slewDeck.rotateX(-Math.PI / 2);
    slewDeck.translate(0, 0.12, 0);
    slewDeck.computeVertexNormals();

    // 5. Twin Sculpted Siege A-Frame Torsion Uprights (XY plane, extruded along Z)
    const aFrameShape = new THREE.Shape();
    aFrameShape.moveTo(-1.38, 0.36);   // rear foot
    aFrameShape.lineTo(1.52, 0.36);    // front foot
    aFrameShape.lineTo(1.24, 2.52);    // front upper stanchion
    aFrameShape.lineTo(0.58, 2.66);    // top arrestor crown
    aFrameShape.lineTo(-0.34, 1.98);   // rear diagonal strut knee
    aFrameShape.lineTo(-1.38, 0.68);   // rear heel
    aFrameShape.closePath();

    // Triangular structural cutout inside the A-frame for authentic siege silhouette!
    const aHole = new THREE.Path();
    aHole.moveTo(-0.68, 0.72);
    aHole.lineTo(0.76, 0.72);
    aHole.lineTo(0.64, 1.88);
    aHole.lineTo(0.18, 1.88);
    aHole.closePath();
    aFrameShape.holes.push(aHole);

    const aFrame = new THREE.ExtrudeGeometry(aFrameShape, {
      depth: 0.28,
      bevelEnabled: true,
      bevelThickness: 0.035,
      bevelSize: 0.03,
      bevelSegments: 1,
    });
    aFrame.translate(0, 0, -0.14);
    aFrame.computeVertexNormals();

    // 6. Sculpted Tapered Throwing Arm Beam (extending along +X from pivot 0 to +3.42)
    const armShape = new THREE.Shape();
    armShape.moveTo(-0.72, -0.22);  // counterweight tail behind torsion axle
    armShape.lineTo(0.32, -0.24);   // thick torsion hub section
    armShape.lineTo(3.42, -0.11);   // slender distal throwing tip
    armShape.lineTo(3.42, 0.13);
    armShape.lineTo(0.32, 0.24);
    armShape.lineTo(-0.72, 0.20);
    armShape.closePath();
    const throwingArm = new THREE.ExtrudeGeometry(armShape, {
      depth: 0.28,
      bevelEnabled: true,
      bevelThickness: 0.03,
      bevelSize: 0.025,
      bevelSegments: 1,
    });
    throwingArm.translate(0, 0, -0.14);
    throwingArm.computeVertexNormals();

    // 7. Cupped Steel-Strapped Projectile Spoon / Basket (LatheGeometry bowl)
    const cupPts = [
      new THREE.Vector2(0.0, 0.0),
      new THREE.Vector2(0.26, 0.03),
      new THREE.Vector2(0.46, 0.16),
      new THREE.Vector2(0.56, 0.38),
      new THREE.Vector2(0.58, 0.52),
      new THREE.Vector2(0.49, 0.52),
      new THREE.Vector2(0.45, 0.34),
      new THREE.Vector2(0.32, 0.16),
      new THREE.Vector2(0.0, 0.08),
    ];
    const spoonCup = new THREE.LatheGeometry(cupPts, 16);
    spoonCup.computeVertexNormals();

    // 8. Calibrated Brass Elevation Quadrant Arc (XY plane)
    const arcShape = new THREE.Shape();
    const rOut = 1.65;
    const rIn = 1.44;
    arcShape.absarc(0, 0, rOut, -0.05, Math.PI * 0.48, false);
    arcShape.absarc(0, 0, rIn, Math.PI * 0.48, -0.05, true);
    arcShape.closePath();
    const quadrantArc = new THREE.ExtrudeGeometry(arcShape, {
      depth: 0.08,
      bevelEnabled: false,
    });
    quadrantArc.translate(0, 0, -0.04);
    quadrantArc.computeVertexNormals();

    // 9. War-Banner Triangular Pennant Flag (mounted on swaying signal mast)
    const pennantShape = new THREE.Shape();
    pennantShape.moveTo(0, 0.28);
    pennantShape.lineTo(-1.12, 0.08);
    pennantShape.lineTo(-0.88, -0.02);
    pennantShape.lineTo(-1.12, -0.14);
    pennantShape.lineTo(0, -0.24);
    pennantShape.closePath();
    const pennantFlag = new THREE.ExtrudeGeometry(pennantShape, {
      depth: 0.03,
      bevelEnabled: false,
    });
    pennantFlag.translate(0, 0, -0.015);
    pennantFlag.computeVertexNormals();

    // 10. Heavy Large Spoked Siege Wheel (axis along Z, radius 0.66 so center y=0.66 touches ground y=0)
    const siegeWheel = new THREE.CylinderGeometry(0.66, 0.66, 0.54, 20);
    siegeWheel.rotateX(Math.PI / 2);

    const wheelHub = new THREE.CylinderGeometry(0.18, 0.20, 0.66, 12);
    wheelHub.rotateX(Math.PI / 2);

    // 11. Torsion Rope Skein Bundle & Ratchet Drums (axis along Z)
    const torsionBundle = new THREE.CylinderGeometry(0.42, 0.42, 2.38, 16);
    torsionBundle.rotateX(Math.PI / 2);

    const torsionRatchet = new THREE.CylinderGeometry(0.48, 0.48, 0.16, 12);
    torsionRatchet.rotateX(Math.PI / 2);

    // 12. Rear Winch Windlass Drum & Spoked Crank Wheels (axis along Z)
    const winchDrum = new THREE.CylinderGeometry(0.28, 0.28, 1.98, 14);
    winchDrum.rotateX(Math.PI / 2);

    const winchWheel = new THREE.TorusGeometry(0.42, 0.055, 8, 14);
    const winchSpoke = new THREE.BoxGeometry(0.80, 0.07, 0.06);

    // 13. Rear Spare Rope Supply Coils (matching tank rear fuel drums silhouette!)
    const ropeCoil = new THREE.CylinderGeometry(0.32, 0.32, 1.04, 14);
    ropeCoil.rotateX(Math.PI / 2);

    return {
      hullDeck,
      sideRail,
      paviseSkirt,
      slewDeck,
      aFrame,
      throwingArm,
      spoonCup,
      quadrantArc,
      pennantFlag,
      siegeWheel,
      wheelHub,
      torsionBundle,
      torsionRatchet,
      winchDrum,
      winchWheel,
      winchSpoke,
      ropeCoil,
      axleStrut: new THREE.BoxGeometry(0.44, 0.38, 4.18),
      wheelArch: new THREE.BoxGeometry(1.42, 0.12, 0.72),
      crossbeam: new THREE.BoxGeometry(0.34, 0.30, 3.60),
      ironBracket: new THREE.BoxGeometry(0.42, 0.34, 0.34),
      stopBeam: new THREE.BoxGeometry(0.48, 0.44, 2.86),
      stopBumper: new THREE.BoxGeometry(0.18, 0.40, 1.48),
      armBand: new THREE.BoxGeometry(0.18, 0.42, 0.36),
      armCounterweight: new THREE.BoxGeometry(0.58, 0.46, 0.56),
      spoonStrap: new THREE.BoxGeometry(1.06, 0.08, 0.12),
      guideRail: new THREE.BoxGeometry(3.30, 0.11, 0.10),
      guideCrossbar: new THREE.BoxGeometry(0.16, 0.14, 1.52),
      guideTipSight: new THREE.BoxGeometry(0.14, 0.24, 0.14),
      winchCable: new THREE.CylinderGeometry(0.045, 0.045, 1.75, 8),
      trailSpade: new THREE.BoxGeometry(0.68, 0.12, 0.48),
      cheekGlow: new THREE.BoxGeometry(1.56, 0.11, 0.06),
      turntableRing: new THREE.CylinderGeometry(1.76, 1.88, 0.18, 24),
      gearTooth: new THREE.BoxGeometry(0.16, 0.14, 0.18),
      loadedStone: new THREE.IcosahedronGeometry(0.44, 1),
      loadedPb: new THREE.SphereGeometry(0.40, 12, 12),
    };
  }

  function createCatapultSharedMaterials(THREE, textures) {
    return {
      iron: new THREE.MeshStandardMaterial({
        color: 0x3b4758,
        map: textures.ironMap,
        bumpMap: textures.ironBump,
        bumpScale: 0.032,
        roughness: 0.44,
        metalness: 0.66,
      }),
      darkIron: new THREE.MeshStandardMaterial({
        color: 0x26303d,
        map: textures.ironMap,
        bumpMap: textures.ironBump,
        bumpScale: 0.025,
        roughness: 0.52,
        metalness: 0.58,
      }),
      brass: new THREE.MeshStandardMaterial({
        color: 0xd4a459,
        roughness: 0.30,
        metalness: 0.82,
      }),
      rope: new THREE.MeshStandardMaterial({
        color: 0xd8be96,
        map: textures.ropeMap,
        bumpMap: textures.ropeBump,
        bumpScale: 0.065,
        roughness: 0.90,
        metalness: 0.04,
      }),
      leather: new THREE.MeshStandardMaterial({
        color: 0x3f2718,
        roughness: 0.84,
        metalness: 0.08,
      }),
      wheelFace: new THREE.MeshStandardMaterial({
        color: 0xe6ddd0,
        map: textures.wheelMap,
        roughness: 0.60,
        metalness: 0.28,
      }),
      wheelRim: new THREE.MeshStandardMaterial({
        color: 0x334155,
        map: textures.ironMap,
        roughness: 0.46,
        metalness: 0.68,
      }),
      loadedStone: new THREE.MeshStandardMaterial({
        color: 0xe2e8f0,
        roughness: 0.86,
        flatShading: true,
      }),
      loadedPb: new THREE.MeshStandardMaterial({
        color: 0x38bdf8,
        emissive: 0x0284c7,
        emissiveIntensity: 0.72,
        metalness: 0.78,
        roughness: 0.20,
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

  // Creates a complete 3D Heavy Siege Catapult with 100% API parity with the Tank object in viewer3d.html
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

    // Per-vehicle PBR materials (cloned for alive/destroyed state transitions)
    const bodyMat = new THREE.MeshStandardMaterial({
      color: 0x9c724c,
      map: textures.woodMap,
      bumpMap: textures.woodBump,
      bumpScale: 0.042,
      roughness: 0.74,
      metalness: 0.08,
    });
    const accentMat = new THREE.MeshStandardMaterial({
      color,
      map: textures.ironMap,
      bumpMap: textures.ironBump,
      bumpScale: 0.028,
      emissive: color,
      emissiveIntensity: 0.20,
      roughness: 0.36,
      metalness: 0.52,
    });
    const accentGlowMat = new THREE.MeshStandardMaterial({
      color,
      emissive: color,
      emissiveIntensity: 1.15,
      roughness: 0.22,
      metalness: 0.20,
    });

    const ironMat = mat.iron;
    const darkIronMat = mat.darkIron;
    const brassMat = mat.brass;
    const ropeMat = mat.rope;
    const wheelMats = [mat.wheelRim, mat.wheelFace, mat.wheelFace];

    const addPart = (parent, mesh, castShadow = false) => {
      mesh.castShadow = castShadow;
      mesh.receiveShadow = true;
      parent.add(mesh);
      return mesh;
    };

    // === CHASSIS GROUP (rotated by vehicle direction, +X is forward) ===
    const chassis = new THREE.Group();

    // Main sculpted oak siege hull deck
    addPart(chassis, new THREE.Mesh(geo.hullDeck, bodyMat), true);

    // Heavy forged-iron & timber longitudinal carriage side rails + structural crossbeams
    for (const side of [-1, 1]) {
      const rail = addPart(chassis, new THREE.Mesh(geo.sideRail, darkIronMat), false);
      rail.position.set(0, 0, side * 1.62);
    }
    for (const cx of [-2.02, 0.0, 2.02]) {
      const axle = addPart(chassis, new THREE.Mesh(geo.axleStrut, darkIronMat), false);
      axle.position.set(cx, 0.66, 0);
    }

    // Heavy V-shaped iron-shod battering ram / siege plow (+X bow) matching tank bow silhouette!
    addPart(chassis, new THREE.Mesh(tankGeo.dozerBlade, ironMat), true);
    for (const dz of [-1.12, 1.12]) {
      const arm = addPart(chassis, new THREE.Mesh(tankGeo.dozerArm, darkIronMat), false);
      arm.position.set(3.26, 0.54, dz);
    }
    for (const side of [-1, 1]) {
      const edge = new THREE.Mesh(tankGeo.dozerEdge, accentGlowMat);
      edge.position.set(3.88, 0.82, side * 1.13);
      edge.rotation.y = -side * 0.268;
      chassis.add(edge);
    }

    // Iron-bound timber reinforcement ribs & bold forward-pointing chevron (>) on sloped front glacis
    for (const ez of [-1.06, 1.06]) {
      const plate = addPart(chassis, new THREE.Mesh(tankGeo.eraBlock, darkIronMat), false);
      plate.position.set(2.58, 1.38, ez);
      plate.rotation.z = -0.25;
    }
    const glacisArrow = new THREE.Mesh(tankGeo.glacisChevron, tankSharedMat.frontChevron);
    glacisArrow.position.set(2.68, 1.41, 0);
    glacisArrow.rotation.z = -0.25;
    chassis.add(glacisArrow);

    // Front heavy iron tow shackles
    for (const tz of [-0.86, 0.86]) {
      const hook = addPart(chassis, new THREE.Mesh(tankGeo.towHook, brassMat), false);
      hook.position.set(3.48, 0.86, tz);
      hook.rotation.y = Math.PI / 2;
    }

    // Rear spare braided rope coils with iron mounting straps (-X rear, matching tank fuel drums silhouette)
    for (const fz of [-0.66, 0.66]) {
      const coil = addPart(chassis, new THREE.Mesh(geo.ropeCoil, ropeMat), true);
      coil.position.set(-3.22, 1.06, fz);
      for (const sz of [-0.28, 0.28]) {
        const strap = new THREE.Mesh(tankGeo.fuelDrumStrap, darkIronMat);
        strap.position.set(-3.22, 1.06, fz + sz);
        chassis.add(strap);
      }
    }
    // Twin forged-iron recoil trail spades at the rear corners
    for (const sz of [-1.36, 1.36]) {
      const spade = addPart(chassis, new THREE.Mesh(geo.trailSpade, ironMat), false);
      spade.position.set(-3.16, 0.52, sz);
      spade.rotation.z = 0.62;
    }

    // Front armored siege lanterns + ground beam cones & rear red warning lights + full-width brake bar
    const lights = [];
    for (const lz of [-1.32, 1.32]) {
      const hlCage = addPart(chassis, new THREE.Mesh(tankGeo.headlightCage, darkIronMat), false);
      hlCage.position.set(3.24, 1.24, lz);
      const hl = new THREE.Mesh(tankGeo.headlightLens, tankSharedMat.headlight);
      hl.position.set(3.39, 1.24, lz);
      chassis.add(hl);
      lights.push(hl);

      const hlBrow = new THREE.Mesh(tankGeo.headlightBrow, tankSharedMat.headlight);
      hlBrow.position.set(3.24, 1.40, lz);
      hlBrow.rotation.z = -0.24;
      chassis.add(hlBrow);
      lights.push(hlBrow);

      const beam = new THREE.Mesh(tankGeo.headlightBeam, tankSharedMat.headlightBeam);
      beam.position.set(3.45, 0.96, lz);
      beam.rotation.z = -0.21;
      chassis.add(beam);
      lights.push(beam);

      const tl = new THREE.Mesh(tankGeo.taillightBar, tankSharedMat.taillight);
      tl.position.set(-3.06, 1.44, lz);
      chassis.add(tl);
      lights.push(tl);

      const tlTop = new THREE.Mesh(tankGeo.taillightTop, tankSharedMat.taillight);
      tlTop.position.set(-2.94, 1.60, lz);
      chassis.add(tlTop);
      lights.push(tlTop);
    }
    const rearBrake = new THREE.Mesh(tankGeo.rearBrakeStrip, tankSharedMat.taillight);
    rearBrake.position.set(-3.06, 1.54, 0);
    chassis.add(rearBrake);
    lights.push(rearBrake);

    // Left & right armored pavise side shields, wheel fenders & 6 large iron-rimmed spoked siege wheels
    const leftWheels = [];
    const rightWheels = [];
    for (const side of [-1, 1]) {
      const zWheel = side * 2.08;

      // Armored timber-and-iron side pavise skirt + forged ribs + glowing team strip + forward arrow
      const pavise = addPart(chassis, new THREE.Mesh(geo.paviseSkirt, bodyMat), false);
      pavise.position.set(0, 0.04, side * 2.48);
      for (const rx of [-2.02, -0.96, 0.0, 0.96, 2.02]) {
        const rib = new THREE.Mesh(tankGeo.skirtRib, ironMat);
        rib.position.set(rx, 1.20, side * 2.52);
        chassis.add(rib);
      }
      const stripe = new THREE.Mesh(tankGeo.stripe, accentGlowMat);
      stripe.position.set(-0.08, 1.24, side * 2.58);
      chassis.add(stripe);

      const arrowUpper = new THREE.Mesh(tankGeo.skirtArrow, tankSharedMat.frontChevron);
      arrowUpper.position.set(2.38, 1.30, side * 2.59);
      arrowUpper.rotation.z = -0.52;
      chassis.add(arrowUpper);
      const arrowLower = new THREE.Mesh(tankGeo.skirtArrow, tankSharedMat.frontChevron);
      arrowLower.position.set(2.38, 1.11, side * 2.59);
      arrowLower.rotation.z = 0.52;
      chassis.add(arrowLower);

      // 3 large heavy spoked siege wheels per side (radius 0.66 -> center y=0.66 flush with ground!)
      for (const wx of [-2.02, 0.0, 2.02]) {
        const wheel = addPart(chassis, new THREE.Mesh(geo.siegeWheel, wheelMats), true);
        wheel.position.set(wx, 0.66, zWheel);
        if (side < 0) leftWheels.push(wheel);
        else rightWheels.push(wheel);

        // Bronze/iron axle hub boss
        const hub = addPart(chassis, new THREE.Mesh(geo.wheelHub, brassMat), false);
        hub.position.set(wx, 0.66, zWheel + side * 0.04);

        // Iron mudguard arch over each wheel
        const arch = addPart(chassis, new THREE.Mesh(geo.wheelArch, darkIronMat), false);
        arch.position.set(wx, 1.42, zWheel);
      }
    }
    tiltGroup.add(chassis);

    // === INDEPENDENT TURNTABLE PLATFORM (yaw by aim_direction) ===
    const turretYaw = new THREE.Group();
    turretYaw.position.set(0.06, 1.56, 0);

    // Heavy iron geared turntable bearing ring
    const ring = addPart(turretYaw, new THREE.Mesh(geo.turntableRing, darkIronMat), false);
    ring.position.y = 0.06;
    for (let gi = 0; gi < 16; gi++) {
      const a = (gi / 16) * Math.PI * 2;
      const tooth = new THREE.Mesh(geo.gearTooth, ironMat);
      tooth.position.set(Math.cos(a) * 1.84, 0.06, Math.sin(a) * 1.84);
      tooth.rotation.y = -a;
      turretYaw.add(tooth);
    }

    // Sculpted octagonal armored turntable slew deck (in faction accent color for instant team readability)
    addPart(turretYaw, new THREE.Mesh(geo.slewDeck, accentMat), true);

    // Twin heavy mortised oak & forged-iron A-Frame torsion stanchions
    for (const side of [-1, 1]) {
      const frame = addPart(turretYaw, new THREE.Mesh(geo.aFrame, bodyMat), true);
      frame.position.set(0, 0, side * 1.12);

      // Forged iron corner reinforcement brackets on front & rear feet
      for (const bx of [-1.20, 1.32]) {
        const br = addPart(turretYaw, new THREE.Mesh(geo.ironBracket, ironMat), false);
        br.position.set(bx, 0.56, side * 1.12);
      }
      // Top iron crown cap
      const crown = addPart(turretYaw, new THREE.Mesh(geo.ironBracket, ironMat), false);
      crown.position.set(0.92, 2.52, side * 1.12);

      // Glowing faction tactical strip along outer A-frame flank
      const glow = new THREE.Mesh(geo.cheekGlow, accentGlowMat);
      glow.position.set(0.14, 1.18, side * 1.29);
      glow.rotation.z = 0.62;
      turretYaw.add(glow);

      // Outer torsion ratchet gear wheel & brass tension hub
      const ratchet = addPart(turretYaw, new THREE.Mesh(geo.torsionRatchet, brassMat), false);
      ratchet.position.set(0.52, 0.84, side * 1.30);
    }

    // Heavy iron-bound crossbar arrestor stop beam + stitched leather shock bumper pad
    const stopBeam = addPart(turretYaw, new THREE.Mesh(geo.stopBeam, bodyMat), true);
    stopBeam.position.set(0.92, 2.48, 0);
    const stopBumper = addPart(turretYaw, new THREE.Mesh(geo.stopBumper, mat.leather), false);
    stopBumper.position.set(0.64, 2.46, 0);

    // Massive braided hemp torsion rope skein bundle spanning between the A-frames
    const torsionBundle = addPart(turretYaw, new THREE.Mesh(geo.torsionBundle, ropeMat), true);
    torsionBundle.position.set(0.52, 0.84, 0);

    // Rear winch windlass drum + twin spoked iron crank wheels (spins when re-cocking!)
    const winchPivot = new THREE.Group();
    winchPivot.position.set(-1.12, 0.82, 0);
    addPart(winchPivot, new THREE.Mesh(geo.winchDrum, ropeMat), false);
    for (const side of [-1, 1]) {
      const wheelRing = addPart(winchPivot, new THREE.Mesh(geo.winchWheel, ironMat), false);
      wheelRing.position.z = side * 1.24;
      for (let si = 0; si < 3; si++) {
        const sp = new THREE.Mesh(geo.winchSpoke, brassMat);
        sp.position.z = side * 1.24;
        sp.rotation.z = (si / 3) * Math.PI;
        winchPivot.add(sp);
      }
    }
    turretYaw.add(winchPivot);

    // Tension pull-back rope line from winch drum up toward the throwing arm
    const winchCable = new THREE.Mesh(geo.winchCable, ropeMat);
    winchCable.position.set(-1.05, 1.56, 0);
    winchCable.rotation.z = 0.24;
    turretYaw.add(winchCable);

    // Rear bustle armored ammo rack (exact 3D ammo readability parity: 6 Plumbum + 6 Stone)
    const rackBase = addPart(turretYaw, new THREE.Mesh(tankGeo.rackBase, darkIronMat), false);
    rackBase.position.set(-1.74, 0.56, 0);
    for (const side of [-1, 1]) {
      const rail = addPart(turretYaw, new THREE.Mesh(tankGeo.bustleRail, ironMat), false);
      rail.position.set(-1.74, 0.68, side * 1.14);
    }
    const pbSlots = [];
    const stoneSlots = [];
    for (let row = 0; row < 2; row++) {
      const sx = -1.48 - row * 0.48;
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

    // Chamber loaded status core recessed in forged iron ring on forward deck
    const chamberRing = addPart(turretYaw, new THREE.Mesh(tankGeo.chamberRing, brassMat), false);
    chamberRing.position.set(1.52, 0.52, 0);
    const chamberMat = new THREE.MeshStandardMaterial({
      color: 0x334155,
      emissive: 0x000000,
      emissiveIntensity: 0.95,
      roughness: 0.22,
      metalness: 0.30,
    });
    const chamberOrb = new THREE.Mesh(tankGeo.chamberOrb, chamberMat);
    chamberOrb.position.set(1.52, 0.58, 0);
    turretYaw.add(chamberOrb);

    // Diegetic 10-segment armored LED HP bar on upper-rear bustle (tilted -24° for chase & top-down readability)
    const hpGroup = new THREE.Group();
    hpGroup.position.set(-2.22, 0.64, 0);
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

    // Brass Rangefinder Alidade Optic Pod on right front deck
    const sightBase = addPart(turretYaw, new THREE.Mesh(tankGeo.citvBase, brassMat), false);
    sightBase.position.set(1.22, 0.62, 1.06);
    const sightLens = new THREE.Mesh(tankGeo.citvLens, tankSharedMat.opticGlass);
    sightLens.position.set(1.42, 0.65, 1.06);
    turretYaw.add(sightLens);

    // Flexible War-Banner Signal Mast with faction pennant & glowing finial (dynamic sway!)
    const antennaPivot = new THREE.Group();
    antennaPivot.position.set(-1.84, 0.56, 1.08);
    const mastBase = new THREE.Mesh(tankGeo.antennaBase, brassMat);
    mastBase.position.y = 0.10;
    antennaPivot.add(mastBase);
    const mastPole = new THREE.Mesh(tankGeo.antennaWhip, darkIronMat);
    mastPole.position.y = 1.24;
    antennaPivot.add(mastPole);
    const pennant = new THREE.Mesh(geo.pennantFlag, accentGlowMat);
    pennant.position.set(0, 2.02, 0);
    antennaPivot.add(pennant);
    const mastTip = new THREE.Mesh(tankGeo.antennaTip, brassMat);
    mastTip.position.y = 2.38;
    antennaPivot.add(mastTip);
    turretYaw.add(antennaPivot);

    // === ELEVATION AIMING GUIDE RAILS (pitch by aim_elevation around +Z) ===
    // Shows exact ballistic aim_elevation angle clearly in chase, gunner & spectator views!
    const barrelPitch = new THREE.Group();
    barrelPitch.position.set(0.52, 0.84, 0);

    // Calibrated brass elevation quadrant arcs on both sides (concentric with torsion pivot)
    for (const side of [-1, 1]) {
      const arc = new THREE.Mesh(geo.quadrantArc, brassMat);
      arc.position.set(0.52, 0.84, side * 0.84);
      turretYaw.add(arc);
    }

    // Twin sleek iron-and-brass ballistic aiming rails + glowing foresight bead (pitch with aim_elevation)
    const barrelRecoil = new THREE.Group();
    for (const side of [-1, 1]) {
      const gRail = addPart(barrelRecoil, new THREE.Mesh(geo.guideRail, ironMat), false);
      gRail.position.set(1.78, 0, side * 0.74);
    }
    for (const cx of [1.65, 3.22]) {
      const gCross = addPart(barrelRecoil, new THREE.Mesh(geo.guideCrossbar, brassMat), false);
      gCross.position.set(cx, 0, 0);
    }
    const foresight = new THREE.Mesh(geo.guideTipSight, tankSharedMat.opticGlass);
    foresight.position.set(3.40, 0.12, 0);
    barrelRecoil.add(foresight);

    barrelPitch.add(barrelRecoil);
    turretYaw.add(barrelPitch);

    // === DYNAMIC THROWING ARM & CUPPED SPOON (pivoted at torsion bundle!) ===
    const armPivot = new THREE.Group();
    armPivot.position.set(0.52, 0.84, 0);
    // Default cocked resting angle (~144 deg up-and-back over rear deck)
    armPivot.rotation.z = 2.52;

    // Tapered oak throwing beam
    addPart(armPivot, new THREE.Mesh(geo.throwingArm, bodyMat), true);

    // Forged iron reinforcement collar bands along the throwing arm
    for (const bx of [0.10, 0.96, 1.88, 2.74]) {
      const band = addPart(armPivot, new THREE.Mesh(geo.armBand, ironMat), false);
      band.position.set(bx, 0, 0);
    }
    // Heavy rear iron counterweight block behind the torsion axle
    const cw = addPart(armPivot, new THREE.Mesh(geo.armCounterweight, darkIronMat), false);
    cw.position.set(-0.62, 0, 0);

    // Cupped steel-strapped siege spoon / projectile basket at arm tip
    // Rotated PI around Z so bowl opens toward arm's local -Y (which points UP-FORWARD when cocked & straight FORWARD at release!)
    const spoonGroup = new THREE.Group();
    spoonGroup.position.set(3.52, -0.04, 0);
    spoonGroup.rotation.z = Math.PI;
    const spoonMesh = addPart(spoonGroup, new THREE.Mesh(geo.spoonCup, bodyMat), true);
    spoonMesh.position.y = -0.14;
    for (let si = 0; si < 2; si++) {
      const strap = new THREE.Mesh(geo.spoonStrap, ironMat);
      strap.position.y = 0.02;
      strap.rotation.y = si * (Math.PI / 2);
      spoonGroup.add(strap);
    }
    // Visible loaded projectile nestled right inside the throwing spoon!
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

    return {
      isCatapult: true,
      wheelRadius: 0.66,
      baseBodyHex: 0x9c724c,
      root,
      tiltGroup,
      chassis,
      turretYaw,
      barrelPitch,
      barrelRecoil,
      armPivot,
      winchPivot,
      winchCable,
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
  }

  // Smooth, punchy catapult throwing-arm whip & winch re-cock animation helper
  function updateCatapultArmAnimation(obj, dt, alive, aimElevRad) {
    if (!obj || !obj.armPivot) return;
    if (!alive) {
      // Limp wrecked arm
      obj.armPivot.rotation.z = 2.68;
      if (obj.winchCable) obj.winchCable.visible = false;
      return;
    }

    // Cocked resting angle subtly responds to aim elevation
    const cockedAngle = 2.52 - Math.max(0, Math.min(1.2, aimElevRad)) * 0.14;
    const stopAngle = 1.50; // Slams cleanly into padded crossbar stop bumper without clipping

    if (obj.armWhipTime >= 0) {
      obj.armWhipTime += dt;
      const t = obj.armWhipTime;
      const whipDur = 0.13;
      const holdDur = 0.10;
      const recockDur = 0.52;

      if (t < whipDur) {
        // Rapid accelerating whip forward!
        const u = t / whipDur;
        const easeIn = u * u * u;
        obj.armPivot.rotation.z = cockedAngle + (stopAngle - cockedAngle) * easeIn;
        if (obj.winchCable) obj.winchCable.visible = false;
      } else if (t < whipDur + holdDur) {
        // Elastic impact bounce against the padded arrestor crossbar
        const u = (t - whipDur) / holdDur;
        const bounce = Math.sin(u * Math.PI * 2.5) * 0.11 * (1 - u);
        obj.armPivot.rotation.z = stopAngle + Math.abs(bounce);
        if (obj.winchCable) obj.winchCable.visible = false;
      } else if (t < whipDur + holdDur + recockDur) {
        // Smooth winch re-cock back to ready position
        const u = (t - whipDur - holdDur) / recockDur;
        const smooth = u * u * (3 - 2 * u);
        obj.armPivot.rotation.z = stopAngle + (cockedAngle - stopAngle) * smooth;
        if (obj.winchPivot) obj.winchPivot.rotation.z -= dt * 7.5;
        if (obj.winchCable) obj.winchCable.visible = true;
      } else {
        obj.armWhipTime = -1;
        obj.armPivot.rotation.z = cockedAngle;
        if (obj.winchCable) obj.winchCable.visible = true;
      }
    } else {
      // Smoothly track cocked angle
      const k = 1 - Math.exp(-10 * dt);
      obj.armPivot.rotation.z += (cockedAngle - obj.armPivot.rotation.z) * k;
      if (obj.winchCable) obj.winchCable.visible = true;
    }
  }

  global.CatapultModel = {
    createCatapultObject,
    updateCatapultArmAnimation,
  };
})(window);
