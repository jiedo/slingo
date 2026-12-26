(() => {
  'use strict';

  const MAX_WHEEL_FORCE = 200;
  const MIN_FIRE_SPEED = 18;
  const MAX_FIRE_SPEED = 75;
  const CHARGE_RATE = 46; // m/s per second while holding Space
  const RT_DEADZONE = 0.08;
  const RT_SWEEP_RATE = 46; // m/s per second for digital RT triggers
  const RT_RELEASE_LOOKBACK_MS = 105;
  const RT_MANUAL_OVERRIDE_MS = 2500;
  const AIM_DIR_SPEED = 125; // deg/s
  const AIM_ELEV_SPEED = 55; // deg/s
  const SEND_INTERVAL_MS = 50;
  const HEARTBEAT_MS = 350;
  const DEADZONE = 0.14;

  function clamp(v, lo, hi) {
    return v < lo ? lo : (v > hi ? hi : v);
  }

  function normDeg(d) {
    let r = d % 360;
    if (r < 0) r += 360;
    return r;
  }

  function signedAngleDiff(a, b) {
    let d = (a - b) % 360;
    if (d > 180) d -= 360;
    if (d <= -180) d += 360;
    return d;
  }

  function sampleTerrainHeight(terrain, halfSize, x, y) {
    if (!terrain || !Array.isArray(terrain.heights) || !terrain.grid_size) return 0;
    const n = terrain.grid_size;
    const half = halfSize || 260;
    const u = clamp((x + half) / (2 * half), 0, 1) * (n - 1);
    const v = clamp((y + half) / (2 * half), 0, 1) * (n - 1);
    const i0 = Math.floor(u), j0 = Math.floor(v);
    const i1 = Math.min(n - 1, i0 + 1), j1 = Math.min(n - 1, j0 + 1);
    const fu = u - i0, fv = v - j0;
    const h00 = terrain.heights[j0 * n + i0] || 0;
    const h10 = terrain.heights[j0 * n + i1] || 0;
    const h01 = terrain.heights[j1 * n + i0] || 0;
    const h11 = terrain.heights[j1 * n + i1] || 0;
    return (h00 * (1 - fu) + h10 * fu) * (1 - fv) + (h01 * (1 - fu) + h11 * fu) * fv;
  }

  /**
   * Simulates a projectile under exact Slingo physics (dt=0.1, g=9.8, airDrag=0.02, wind)
   * until it crosses horizontal distance targetDist along baseDirRad.
   * When terrain is provided, also checks for intermediate hill collisions before targetDist.
   */
  function simulateBallisticToDist(mx, my, mz, dirDeg, elevDeg, speed, wind, targetDist, baseDirRad, terrain, halfSize) {
    const dirRad = (dirDeg * Math.PI) / 180;
    const elevRad = (elevDeg * Math.PI) / 180;
    const cosE = Math.cos(elevRad);
    let x = mx, y = my, z = mz + 1.0;
    let vx = speed * cosE * Math.cos(dirRad);
    let vy = speed * cosE * Math.sin(dirRad);
    let vz = speed * Math.sin(elevRad);
    const wx = (wind && wind.x) || 0;
    const wy = (wind && wind.y) || 0;
    const wz = (wind && wind.z) || 0;
    const fwdX = Math.cos(baseDirRad), fwdY = Math.sin(baseDirRad);
    const rightX = Math.sin(baseDirRad), rightY = -Math.cos(baseDirRad); // CW right
    const dt = 0.1, g = 9.8, drag = 0.02;

    let prevAlong = 0, prevZ = z, prevLat = 0, prevT = 0;
    for (let step = 1; step <= 110; step++) {
      vx += -drag * (vx - wx) * dt;
      vy += -drag * (vy - wy) * dt;
      vz += (-drag * (vz - wz) - g) * dt;
      x += vx * dt;
      y += vy * dt;
      z += vz * dt;
      const dx = x - mx, dy = y - my;
      const along = dx * fwdX + dy * fwdY;
      const lat = dx * rightX + dy * rightY;
      const t = step * dt;
      if (along >= targetDist) {
        const frac = (targetDist - prevAlong) / Math.max(1e-5, along - prevAlong);
        return {
          reached: true,
          blocked: false,
          zAtDist: prevZ + (z - prevZ) * frac,
          lateralErr: prevLat + (lat - prevLat) * frac,
          time: prevT + (t - prevT) * frac,
        };
      }
      if (terrain && along < targetDist - 2.0) {
        const groundZ = sampleTerrainHeight(terrain, halfSize, x, y);
        if (z <= groundZ + 0.15) {
          return { reached: false, blocked: true, zAtDist: -999, lateralErr: lat, time: t };
        }
      }
      prevAlong = along; prevZ = z; prevLat = lat; prevT = t;
      if (z < mz - 60) break;
    }
    return { reached: false, blocked: false, zAtDist: -999, lateralErr: prevLat, time: prevT };
  }

  /**
   * Computes the preferred high launch speed for auto-aim: favors MAX_FIRE_SPEED (75 m/s)
   * for minimal flight time, while gently respecting low-energy situations to avoid misfires.
   */
  function getPreferredAutoAimSpeed(mine, preferredAmmo) {
    if (!mine || typeof mine.energy !== 'number') return MAX_FIRE_SPEED;
    let mat = preferredAmmo || 'stone';
    let reloadCost = 0;
    if (mine.loaded) {
      mat = mine.loaded_material || mat;
    } else {
      const hasPlumbum = (mine.plumbum_count || 0) > 0;
      const hasStone = (mine.stone_count || 0) > 0;
      if (mat === 'plumbum' && !hasPlumbum && hasStone) mat = 'stone';
      else if (mat !== 'plumbum' && !hasStone && hasPlumbum) mat = 'plumbum';
      reloadCost = mat === 'plumbum' ? 5 : 2;
    }
    const weight = mat === 'plumbum' ? 25 : 10;
    const availEnergy = mine.energy - reloadCost;
    if (availEnergy <= 0) return MAX_FIRE_SPEED;
    const affordable = Math.floor(availEnergy / (weight * 0.015));
    if (affordable >= MAX_FIRE_SPEED) return MAX_FIRE_SPEED;
    return clamp(affordable, MIN_FIRE_SPEED, MAX_FIRE_SPEED);
  }

  const BUNKER_TURRET_LABELS = {
    mortar: '迫击炮',
    autocannon: '速射炮',
    interceptor: '拦截炮',
    laser: '激光塔',
  };

  /**
   * Collects key destructible bunker targets (core, alive defense turrets, intact blast gates)
   * with their exact 3D hitbox centers for auto-aim locking and gunner scope rendering.
   */
  function collectBunkerKeyTargets(frame, myPlayerId = '') {
    if (!frame || !Array.isArray(frame.bunkers) || frame.bunkers.length === 0) return [];
    const multiBunker = frame.bunkers.length > 1;
    const out = [];
    for (const b of frame.bunkers) {
      if (!b || b.destroyed) continue;
      if (b.captured && myPlayerId && b.owner_player_id === myPlayerId) continue;
      const prefix = multiBunker ? `${(b.name || '地堡').replace(/^Citadel-/i, '')}·` : '';

      if (Array.isArray(b.segments)) {
        for (const s of b.segments) {
          if (!s || s.destroyed) continue;
          if (s.kind !== 'core' && s.kind !== 'gate') continue;
          const cx = (s.min_x + s.max_x) * 0.5;
          const cy = (s.min_y + s.max_y) * 0.5;
          const cz = (s.min_z + s.max_z) * 0.5;
          let shortLabel = '反应堆核心';
          if (s.kind === 'gate') {
            shortLabel = cx >= b.center.x ? '东闸门' : '西闸门';
          }
          const fullName = `${prefix}${shortLabel}`;
          out.push({
            id: s.id,
            lockKey: `bunker:${s.id}`,
            name: fullName,
            shortName: shortLabel,
            isBunkerTarget: true,
            bunkerKind: s.kind,
            turretKind: '',
            pos: { x: cx, y: cy, z: cz },
            speed: { x: 0, y: 0, z: 0 },
            life: s.hp,
            max_life: s.max_hp || 1,
            useExactZ: true,
          });
        }
      }

      if (Array.isArray(b.turrets)) {
        for (const t of b.turrets) {
          if (!t || !t.alive || !t.pos) continue;
          const kindLabel = BUNKER_TURRET_LABELS[t.kind] || '炮塔';
          const fullName = `${prefix}${kindLabel}`;
          out.push({
            id: t.id,
            lockKey: `bunker:${t.id}`,
            name: fullName,
            shortName: kindLabel,
            isBunkerTarget: true,
            bunkerKind: 'turret',
            turretKind: t.kind || '',
            pos: { x: t.pos.x, y: t.pos.y, z: t.pos.z },
            speed: { x: 0, y: 0, z: 0 },
            life: t.hp,
            max_life: t.max_hp || 1,
            useExactZ: true,
          });
        }
      }
    }
    return out;
  }

  /**
   * Solves exact (aim_direction, aim_elevation, fire_speed) to hit a moving target with wind compensation.
   * Strongly prefers high-velocity, low-arc trajectories to minimize projectile flight time so moving
   * targets have much less time to evade, while automatically raising arc if terrain blocks a flat shot.
   */
  function solveBallisticShot(mine, target, wind, terrain, halfSize, preferredAmmo) {
    const mx = mine.pos.x, my = mine.pos.y, mz = mine.pos.z;
    const tvx = (target.speed && target.speed.x) || 0;
    const tvy = (target.speed && target.speed.y) || 0;
    const half = halfSize || 260;
    const useExactZ = !!target.useExactZ;

    const highSpeed = getPreferredAutoAimSpeed(mine, preferredAmmo);
    let estTime = Math.hypot(target.pos.x - mx, target.pos.y - my) / Math.max(45, highSpeed * 0.9);
    let aimX = target.pos.x, aimY = target.pos.y, aimZ = target.pos.z;
    let bestDir = 0, bestElev = 20, bestSpeed = highSpeed, inRange = false, dist = 0;

    const binarySearchSpeed = (baseDirDeg, elev, maxSpd, targetZ, distNow, baseDirRad) => {
      let lo = MIN_FIRE_SPEED, hi = maxSpd;
      let sim = simulateBallisticToDist(mx, my, mz, baseDirDeg, elev, hi, wind, distNow, baseDirRad, terrain, half);
      if (!sim.reached || sim.zAtDist < targetZ) {
        return { ok: false, speed: hi, sim };
      }
      for (let iter = 0; iter < 12; iter++) {
        const mid = (lo + hi) * 0.5;
        const s = simulateBallisticToDist(mx, my, mz, baseDirDeg, elev, mid, wind, distNow, baseDirRad, terrain, half);
        if (s.reached && s.zAtDist >= targetZ) {
          hi = mid;
          sim = s;
        } else {
          lo = mid;
        }
      }
      return { ok: true, speed: hi, sim };
    };

    for (let leadPass = 0; leadPass < 3; leadPass++) {
      const leadT = Math.min(2.6, estTime * 0.88);
      aimX = clamp(target.pos.x + tvx * leadT, -half * 0.96, half * 0.96);
      aimY = clamp(target.pos.y + tvy * leadT, -half * 0.96, half * 0.96);
      aimZ = useExactZ
        ? target.pos.z
        : (terrain ? sampleTerrainHeight(terrain, half, aimX, aimY) : target.pos.z);

      const dx = aimX - mx, dy = aimY - my;
      dist = Math.max(2.0, Math.hypot(dx, dy));
      const targetZ = useExactZ ? aimZ : (aimZ + 0.85);
      const baseDirRad = Math.atan2(dy, dx);
      const baseDirDeg = normDeg((baseDirRad * 180) / Math.PI);

      const minElev = 0.0;
      const directPitchDeg = (Math.atan2(Math.max(0, targetZ - (mz + 1.0)), dist) * 180) / Math.PI;
      const maxLowArcElev = Math.max(44.0, Math.min(72.0, directPitchDeg + 18.0));
      let sim = null;

      // 1. Try flattest trajectory at highSpeed (fastest arrival)
      const simMin = simulateBallisticToDist(mx, my, mz, baseDirDeg, minElev, highSpeed, wind, dist, baseDirRad, terrain, half);
      const simMax = simulateBallisticToDist(mx, my, mz, baseDirDeg, maxLowArcElev, highSpeed, wind, dist, baseDirRad, terrain, half);

      if (simMin.reached && simMin.zAtDist >= targetZ) {
        // Close downhill shot: even at 0 deg, highSpeed overshoots vertically; reduce speed at 0 deg
        bestElev = minElev;
        const solved = binarySearchSpeed(baseDirDeg, bestElev, highSpeed, targetZ, dist, baseDirRad);
        bestSpeed = solved.speed;
        sim = solved.sim;
        inRange = true;
      } else if (simMax.reached && simMax.zAtDist >= targetZ) {
        // Binary search lowest elevation in [0, 44] at highSpeed that clears terrain and reaches targetZ
        let loE = minElev, hiE = maxLowArcElev;
        let hiSim = simMax;
        for (let iter = 0; iter < 14; iter++) {
          const midE = (loE + hiE) * 0.5;
          const s = simulateBallisticToDist(mx, my, mz, baseDirDeg, midE, highSpeed, wind, dist, baseDirRad, terrain, half);
          if (s.reached && s.zAtDist >= targetZ) {
            hiE = midE;
            hiSim = s;
          } else {
            loE = midE;
          }
        }
        bestElev = hiE;
        bestSpeed = highSpeed;
        sim = hiSim;
        inRange = true;

        // If an intermediate hill forced elevation high so highSpeed overshoots targetZ,
        // step elevation slightly if needed and binary-search the highest speed that clears the hill and lands on target.
        if (sim.zAtDist > targetZ + 1.5) {
          let foundClear = false;
          for (let tryE = hiE; tryE <= 68; tryE += 4) {
            const solved = binarySearchSpeed(baseDirDeg, tryE, highSpeed, targetZ, dist, baseDirRad);
            if (solved.ok && solved.sim.zAtDist <= targetZ + 1.8) {
              bestElev = tryE;
              bestSpeed = solved.speed;
              sim = solved.sim;
              foundClear = true;
              break;
            }
          }
          if (!foundClear) {
            // Fallback: keep the clearing shot at reduced speed
            const solved = binarySearchSpeed(baseDirDeg, bestElev, highSpeed, targetZ, dist, baseDirRad);
            bestSpeed = solved.speed;
            sim = solved.sim;
          }
        }
      } else {
        // Out of range at highSpeed (try full MAX_FIRE_SPEED at optimal 43 deg range angle)
        bestElev = 43;
        bestSpeed = MAX_FIRE_SPEED;
        sim = simulateBallisticToDist(mx, my, mz, baseDirDeg, bestElev, MAX_FIRE_SPEED, wind, dist, baseDirRad, terrain, half);
        inRange = sim.reached && sim.zAtDist >= targetZ - 2.0;
      }

      // Compensate wind lateral drift
      const latDeg = (Math.atan2((sim && sim.lateralErr) || 0, Math.max(4, dist)) * 180) / Math.PI;
      bestDir = normDeg(baseDirDeg + latDeg);
      estTime = (sim && sim.time) || estTime;
    }

    return {
      dir: bestDir,
      elev: bestElev,
      speed: clamp(bestSpeed, MIN_FIRE_SPEED, MAX_FIRE_SPEED),
      dist,
      flightTime: estTime,
      inRange,
      target,
      aimPoint: { x: aimX, y: aimY, z: aimZ },
    };
  }

  function applyDeadzone(v, dz = DEADZONE) {
    const av = Math.abs(v);
    if (av < dz) return 0;
    const scaled = (av - dz) / (1 - dz);
    // Mild curve for finer low-speed control
    return Math.sign(v) * (0.4 * scaled + 0.6 * scaled * scaled);
  }

  function isEditableTarget(el) {
    if (!el) return false;
    const tag = (el.tagName || '').toUpperCase();
    return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || el.isContentEditable;
  }

  function mintClientId() {
    return 'c-' + Math.random().toString(36).slice(2, 10) + Date.now().toString(36).slice(-4);
  }

  function escapeHtml(str) {
    return String(str || '')
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  const CLIENT_ID_STORAGE_KEY = 'slingo_client_id';
  const PLAYER_NAME_STORAGE_KEY = 'slingo_player_name';

  class SlingoPlayerController {
    constructor(opts = {}) {
      this.onCameraModeChange = opts.onCameraModeChange || (() => {});
      this.onPlayerChange = opts.onPlayerChange || (() => {});
      this.canRematch = typeof opts.canRematch === 'function' ? opts.canRematch : (() => false);
      this.onRematch = typeof opts.onRematch === 'function' ? opts.onRematch : (() => {});

      this.clientId = '';
      this.preferredName = '';
      this._clientIdReady = false;
      this._syncingMe = false;
      this._lastCheckedHumanSig = '';
      this._pageInstanceId = mintClientId();
      this._claimChan = null;

      this.playerId = '';
      this.playerName = '';
      this.alive = false;
      this.gamePaused = false;
      this.syncedAimFromServer = false;

      this.driveMode = 'arcade'; // 'arcade' | 'tank'
      this.cameraMode = 'free';  // 'free' | 'follow'
      this.scopeEnabled = true;  // First-person gunner auto-aim scope (optional / toggleable)
      this.turretLocked = false; // Lock turret yaw to vehicle driving direction (toggleable)
      this.preferredAmmo = 'stone';

      this.terrain = null;
      this.arenaHalf = 260;
      this.lockedSolution = null;
      this.scopeProjectedTargets = [];

      this.leftForce = 0;
      this.rightForce = 0;
      this.aimDir = 0;
      this.aimElev = 38;

      this.charging = false;
      this.chargeStartTs = 0;
      this.chargeSpeed = 42;
      this.lastFireSpeed = 45;
      this.adjustingRange = false;
      this._rtIsAnalog = false;
      this._rtPressStartTs = 0;
      this._rtSweepDir = 1;
      this._rtHistory = [];
      this.manualRangeOverrideUntil = 0;
      this.lastButtonText = '';

      this.gamepadIndex = null;
      this.gamepadName = '';
      this.prevButtons = [];
      this.keys = new Set();

      this.pendingActions = [];
      this.sending = false;
      this.lastSendTime = 0;
      this.lastSentPayloadKey = '';
      this.lastProcessedTick = -1;
      this.lastSnap = null;
      this.statusMsg = '';
      this.statusMsgUntil = 0;
      this.hudCollapsed = true;

      // Performance memoization state
      this._lastLockTick = -1;
      this._lastLockAimDir = NaN;
      this._lastLockScope = null;
      this._lastScopeTick = -1;
      this._lastScopeAimDir = NaN;
      this._lastScopeW = 0;
      this._lastScopeH = 0;
      this._scopeSkyGrad = null;
      this._scopeGndGrad = null;
      this._lastHudRenderAt = 0;
      this._hudDirty = true;

      this._rafId = null;
      this._lastFrameTs = performance.now();
      this._dockRoot = null;
      this._scopeRoot = null;
      this._scopeCanvas = null;
      this._scopeCtx = null;
      this._hudRoot = null;
      this._lockBannerEl = null;
      this._aabBadge = null;
      this._aabName = null;
      this._aabMeta = null;
      this._aabHpFill = null;
      this._lastLockBannerKey = '';
      this.nearbyOwnedBunker = null;
      this._deployingAlly = false;
      this._repairingBunker = false;
      this._bunkerConsoleEl = null;
      this._lastBunkerConsoleKey = '';

      this._initClientSession();
      this._bindEvents();
      this._startLoop();
    }

    _openClaimChannel() {
      if (this._claimChan || typeof BroadcastChannel === 'undefined') return;
      try {
        const ch = new BroadcastChannel('slingo_client_claim');
        ch.onmessage = (ev) => {
          const msg = ev && ev.data;
          if (!msg || !msg.clientId || msg.clientId !== this.clientId) return;
          if (msg.type === 'who_has' && msg.sender && msg.sender !== this._pageInstanceId) {
            ch.postMessage({
              type: 'i_have',
              clientId: this.clientId,
              holder: this._pageInstanceId,
              target: msg.sender,
            });
          } else if (msg.type === 'i_have' && msg.target === this._pageInstanceId && msg.holder !== this._pageInstanceId) {
            // Duplicate Tab detected: mint an isolated client_id for this cloned tab
            this.clientId = mintClientId();
            this.preferredName = '';
            try {
              sessionStorage.setItem(CLIENT_ID_STORAGE_KEY, this.clientId);
              sessionStorage.removeItem(PLAYER_NAME_STORAGE_KEY);
            } catch (_) {}
            if (this.playerId) {
              this.bindPlayer('', '');
            }
            this._lastCheckedHumanSig = '';
            this._clientIdReady = true;
            this._renderHUD(true);
          }
        };
        this._claimChan = ch;
      } catch (_) {}
    }

    _initClientSession() {
      let savedId = '';
      let savedName = '';
      try {
        savedId = (sessionStorage.getItem(CLIENT_ID_STORAGE_KEY) || '').trim();
        savedName = (sessionStorage.getItem(PLAYER_NAME_STORAGE_KEY) || '').trim();
      } catch (_) {}

      this.preferredName = savedName;
      window.addEventListener('pagehide', () => {
        if (this._claimChan) {
          try { this._claimChan.close(); } catch (_) {}
          this._claimChan = null;
        }
      });
      window.addEventListener('pageshow', (e) => {
        if (e.persisted) {
          this._openClaimChannel();
        }
      });

      if (!savedId) {
        this.clientId = mintClientId();
        try { sessionStorage.setItem(CLIENT_ID_STORAGE_KEY, this.clientId); } catch (_) {}
        this._openClaimChannel();
        this._clientIdReady = true;
        this.syncMyPlayer();
        return;
      }

      this.clientId = savedId;
      this._openClaimChannel();
      if (this._claimChan) {
        try {
          this._claimChan.postMessage({
            type: 'who_has',
            clientId: this.clientId,
            sender: this._pageInstanceId,
          });
        } catch (_) {}
        setTimeout(() => {
          this._clientIdReady = true;
          this.syncMyPlayer();
        }, 30);
      } else {
        this._clientIdReady = true;
        this.syncMyPlayer();
      }
    }

    setPreferredName(name) {
      const clean = String(name || '').trim();
      this.preferredName = clean;
      try {
        if (clean) sessionStorage.setItem(PLAYER_NAME_STORAGE_KEY, clean);
        else sessionStorage.removeItem(PLAYER_NAME_STORAGE_KEY);
      } catch (_) {}
    }

    async syncMyPlayer() {
      if (!this.clientId || this._syncingMe || !location.protocol.startsWith('http')) return;
      const cid = this.clientId;
      this._syncingMe = true;
      try {
        const resp = await fetch(`/api/player/me?client_id=${encodeURIComponent(cid)}`);
        if (!resp.ok) return;
        const data = await resp.json();
        if (cid !== this.clientId || !data || !data.ok) return;
        if (data.found && data.player && data.player.player_id) {
          if (this.playerId !== data.player.player_id || this.playerName !== data.player.name) {
            this.bindPlayer(data.player.player_id, data.player.name);
          }
          this.alive = data.player.alive !== false;
          this._renderHUD(true);
        }
      } catch (_) {
        // Ignore offline/transient errors
      } finally {
        this._syncingMe = false;
      }
    }

    _bindEvents() {
      window.addEventListener('gamepadconnected', (e) => {
        this.gamepadIndex = e.gamepad.index;
        this.gamepadName = e.gamepad.id || `Gamepad #${e.gamepad.index}`;
        this.prevButtons = e.gamepad.buttons.map((b) => !!b.pressed);
        this.flashStatus(`手柄已连接: ${this.shortGamepadName()}`);
        this._renderHUD();
      });

      window.addEventListener('gamepaddisconnected', (e) => {
        if (this.gamepadIndex === e.gamepad.index) {
          this.gamepadIndex = null;
          this.gamepadName = '';
          this.prevButtons = [];
          this.adjustingRange = false;
          this._rtIsAnalog = false;
          this._rtHistory = [];
          this.manualRangeOverrideUntil = 0;
          this.leftForce = 0;
          this.rightForce = 0;
          this._sendInput(true);
          this.flashStatus('手柄已断开');
          this._renderHUD();
        }
      });

      window.addEventListener('keydown', (e) => {
        if (this.gamePaused) return;
        if (isEditableTarget(e.target)) return;
        const code = e.code;
        if (!this.playerId) return;

        if (['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'Space'].includes(code)) {
          e.preventDefault();
        }

        const firstPress = !this.keys.has(code);
        this.keys.add(code);

        if (firstPress) {
          if (code === 'Space') {
            this._beginCharge();
          } else if (code === 'KeyQ') {
            this.toggleAmmoAndReload();
          } else if (code === 'KeyE') {
            this.enqueueAction({ name: 'reload', material: this.preferredAmmo });
            this.flashStatus(`装填 ${this.preferredAmmo === 'plumbum' ? '铅弹' : '石弹'}`);
          } else if (code === 'KeyF') {
            this.enqueueAction({ name: 'pick_up', number: 2 });
            this.flashStatus('拾取附近弹药');
          } else if (code === 'KeyG') {
            this.enqueueAction({ name: 'throw_away', material: this.preferredAmmo, number: 1 });
            this.flashStatus('丢弃 1 颗弹药');
          } else if (code === 'KeyR') {
            this.enqueueAction({ name: 'repair', life_point: 10 });
            this.flashStatus('修复生命 +10');
          } else if (code === 'KeyC') {
            this.toggleCameraMode();
          } else if (code === 'KeyV') {
            this.toggleScope();
          } else if (code === 'KeyL') {
            this.toggleTurretLock();
          } else if (this.nearbyOwnedBunker && code === 'KeyH') {
            this.deployBunkerAlly();
          } else if (this.nearbyOwnedBunker && (code === 'KeyB' || code === 'KeyJ')) {
            this.repairBunker('walls');
          } else if (this.nearbyOwnedBunker && code === 'KeyK') {
            this.repairBunker('turrets');
          } else if (this.nearbyOwnedBunker && code === 'KeyU') {
            this.repairBunker('core');
          }
        }
      });

      window.addEventListener('keyup', (e) => {
        const code = e.code;
        if (this.keys.has(code)) {
          this.keys.delete(code);
          if (code === 'Space' && this.charging) {
            this._releaseChargeFire();
          }
        }
      });

      window.addEventListener('blur', () => {
        this.keys.clear();
        if (this.charging) {
          this.charging = false;
        }
        if (this.playerId) {
          this.leftForce = 0;
          this.rightForce = 0;
          this._sendInput(true);
        }
      });
    }

    shortGamepadName() {
      if (!this.gamepadName) return '未连接';
      return this.gamepadName.length > 26 ? this.gamepadName.slice(0, 26) + '…' : this.gamepadName;
    }

    flashStatus(msg, durationMs = 2200) {
      this.statusMsg = msg;
      this.statusMsgUntil = performance.now() + durationMs;
      this._renderHUD(true);
    }

    toggleCameraMode() {
      this.cameraMode = this.cameraMode === 'follow' ? 'free' : 'follow';
      this.onCameraModeChange(this.cameraMode);
      this.flashStatus(this.cameraMode === 'follow' ? '视角: 跟随我的战车' : '视角: 自由全局');
      this._renderHUD(true);
    }

    toggleScope() {
      this.scopeEnabled = !this.scopeEnabled;
      this._lastLockScope = null;
      this._lastScopeTick = -1;
      if (this.scopeEnabled) {
        this.adjustingRange = false;
        this._rtHistory = [];
        this.manualRangeOverrideUntil = 0;
      } else {
        this.lockedSolution = null;
      }
      this.flashStatus(this.scopeEnabled
        ? '第一人称自动瞄准镜: 开启（RT 扳机射击）'
        : '第一人称自动瞄准镜: 关闭（手动瞄准：RT 调远近 / RB 发射）');
      this._renderHUD(true);
      this._renderLockBanner();
      this._renderGunnerScope(this.lastSnap, this.getMyCatapult(this.lastSnap), true);
    }

    toggleDriveMode() {
      this.driveMode = this.driveMode === 'arcade' ? 'tank' : 'arcade';
      this.flashStatus(this.driveMode === 'arcade' ? '驾驶: 单摇杆街机' : '驾驶: 双摇杆坦克');
      this._renderHUD(true);
    }

    toggleTurretLock() {
      this.turretLocked = !this.turretLocked;
      const mine = this.getMyCatapult(this.lastSnap);
      if (this.turretLocked && mine) {
        this.aimDir = normDeg(mine.direction || 0);
      }
      this._lastLockTick = -1;
      this._lastScopeTick = -1;
      this._sendInput(true);
      this.flashStatus(this.turretLocked ? '🔒 炮台方向: 已锁定行车方向' : '🔓 炮台方向: 已解锁（自由旋转）');
      this._renderHUD(true);
      this._renderGunnerScope(this.lastSnap, mine, true);
    }

    toggleAmmoAndReload() {
      this.preferredAmmo = this.preferredAmmo === 'stone' ? 'plumbum' : 'stone';
      this.enqueueAction({ name: 'reload', material: this.preferredAmmo });
      this.flashStatus(`切换并装填: ${this.preferredAmmo === 'plumbum' ? '铅弹 (高伤)' : '石弹 (轻快)'}`);
      this._renderHUD(true);
    }

    _fireAutoAim() {
      if (!this.playerId || !this.alive) return;
      if (this.scopeEnabled && this.lockedSolution) {
        this._fireLockedOrManual(true);
      } else {
        this._fireAtCurrentSpeed();
      }
    }

    _fireFromRB() {
      if (!this.playerId || !this.alive) return;
      if (this.scopeEnabled) return;
      this._fireAtCurrentSpeed();
    }

    _fireAtCurrentSpeed() {
      const mine = this.getMyCatapult(this.lastSnap);
      if (mine && !mine.loaded && mine.stone_count === 0 && mine.plumbum_count === 0) {
        this.flashStatus('弹药耗尽！靠近地面炮弹按 A / F 拾取', 2600);
        return;
      }
      if (mine && mine.energy < 5) {
        this.flashStatus('能量不足，无法发射！请拾取绿色能量包', 2600);
        return;
      }
      const spd = clamp(this.lastFireSpeed, MIN_FIRE_SPEED, MAX_FIRE_SPEED);
      this.lastFireSpeed = spd;
      this.enqueueAction({
        name: 'fire',
        speed: Number(spd.toFixed(1)),
        material: this.preferredAmmo,
        auto_reload: true,
      });
      this.flashStatus(`发射! 初速 ${spd.toFixed(0)} m/s`);
    }

    _updateRangeFromRT(rtVal, dt, now) {
      const val = clamp(Number(rtVal) || 0, 0, 1);
      if (val > RT_DEADZONE) {
        if (!this.adjustingRange) {
          this.adjustingRange = true;
          this._rtPressStartTs = now;
          this._rtHistory = [];
          if (this.lastFireSpeed >= MAX_FIRE_SPEED - 0.5) this._rtSweepDir = -1;
          else if (this.lastFireSpeed <= MIN_FIRE_SPEED + 0.5) this._rtSweepDir = 1;
        }
        if (val > 0.02 && val < 0.98) {
          this._rtIsAnalog = true;
        }
        if (this._rtIsAnalog || val < 0.98) {
          const t = clamp((val - RT_DEADZONE) / (1 - RT_DEADZONE), 0, 1);
          const spd = MIN_FIRE_SPEED + t * (MAX_FIRE_SPEED - MIN_FIRE_SPEED);
          this.lastFireSpeed = spd;
          this._rtHistory.push({ ts: now, val, speed: spd });
          const cutoff = now - 240;
          while (this._rtHistory.length > 1 && this._rtHistory[0].ts < cutoff) {
            this._rtHistory.shift();
          }
        } else if (now - this._rtPressStartTs >= 180) {
          // Digital trigger fallback (0/1 only): smoothly oscillate near <-> far while held
          let next = this.lastFireSpeed + this._rtSweepDir * RT_SWEEP_RATE * dt;
          if (next >= MAX_FIRE_SPEED) {
            next = MAX_FIRE_SPEED;
            this._rtSweepDir = -1;
          } else if (next <= MIN_FIRE_SPEED) {
            next = MIN_FIRE_SPEED;
            this._rtSweepDir = 1;
          }
          this.lastFireSpeed = next;
        } else {
          this.lastFireSpeed = MAX_FIRE_SPEED;
        }
        this.manualRangeOverrideUntil = now + RT_MANUAL_OVERRIDE_MS;
      } else if (this.adjustingRange) {
        // Trigger released: never fire; preserve chosen range before release drop
        this.adjustingRange = false;
        if (this._rtIsAnalog && this._rtHistory.length > 0) {
          const heldMs = now - this._rtPressStartTs;
          let restored = this._rtHistory[0];
          if (heldMs < 140) {
            for (const s of this._rtHistory) {
              if (s.val >= restored.val) restored = s;
            }
          } else {
            const targetTs = now - RT_RELEASE_LOOKBACK_MS;
            for (const s of this._rtHistory) {
              if (s.ts <= targetTs) restored = s;
              else break;
            }
          }
          this.lastFireSpeed = clamp(restored.speed, MIN_FIRE_SPEED, MAX_FIRE_SPEED);
        }
        this._rtHistory = [];
        this.manualRangeOverrideUntil = now + RT_MANUAL_OVERRIDE_MS;
        this._updateChargeBarOnly();
        this._renderHUD(true);
      }
    }

    _beginCharge() {
      if (!this.playerId || !this.alive) return;
      // In Auto-Aim Scope mode with a locked enemy, fire immediately on trigger press!
      if (this.scopeEnabled && this.lockedSolution) {
        this._fireLockedOrManual(true);
        return;
      }
      this.charging = true;
      this.chargeStartTs = performance.now();
      this.chargeSpeed = MIN_FIRE_SPEED;
    }

    _fireLockedOrManual(fromAutoLock) {
      const mine = this.getMyCatapult(this.lastSnap);
      if (mine && !mine.loaded && mine.stone_count === 0 && mine.plumbum_count === 0) {
        this.flashStatus('弹药耗尽！靠近地面炮弹按 A / F 拾取', 2600);
        return;
      }
      if (mine && mine.energy < 5) {
        this.flashStatus('能量不足，无法发射！请拾取绿色能量包', 2600);
        return;
      }

      if (fromAutoLock && this.scopeEnabled && this.lockedSolution) {
        const sol = this.lockedSolution;
        if (!sol.inRange) {
          this.flashStatus(`目标 ${sol.target.name} 超出射程 (${sol.dist.toFixed(0)}m)，请靠近后再射`, 2400);
        }
        this.aimElev = clamp(sol.elev, 0, 85);
        this.lastFireSpeed = sol.speed;
        this.enqueueAction({
          name: 'fire',
          speed: Number(sol.speed.toFixed(1)),
          aim_direction: Number(sol.dir.toFixed(2)),
          aim_elevation: Number(sol.elev.toFixed(2)),
          material: this.preferredAmmo,
          auto_reload: true,
        });
        this.flashStatus(`🎯 自动锁定发射 → ${sol.target.name} (${sol.dist.toFixed(0)}m)`);
        return;
      }

      const heldMs = performance.now() - this.chargeStartTs;
      const spd = heldMs < 150
        ? clamp(this.lastFireSpeed, MIN_FIRE_SPEED, MAX_FIRE_SPEED)
        : clamp(this.chargeSpeed, MIN_FIRE_SPEED, MAX_FIRE_SPEED);
      this.lastFireSpeed = spd;
      this.enqueueAction({
        name: 'fire',
        speed: Number(spd.toFixed(1)),
        material: this.preferredAmmo,
        auto_reload: true,
      });
      this.flashStatus(`发射! 初速 ${spd.toFixed(0)} m/s`);
    }

    _releaseChargeFire() {
      if (!this.charging) return;
      this.charging = false;
      this._fireLockedOrManual(false);
    }

    enqueueAction(act) {
      if (!this.playerId) return;
      this.pendingActions.push(act);
      this._sendInput(true);
    }

    _readHudNameInput() {
      if (!this._hudRoot) return '';
      const inp = this._hudRoot.querySelector('.ph-name-in');
      return inp ? inp.value.trim() : '';
    }

    async spawnPlayer(name = '', pos = null) {
      const explicitName = String(name || '').trim();
      const hudName = this._readHudNameInput();
      const chosenName = explicitName || hudName || this.preferredName || '';
      if (explicitName || hudName) {
        this.setPreferredName(explicitName || hudName);
      }
      const payload = {
        client_id: this.clientId,
      };
      if (chosenName) payload.name = chosenName;
      if (pos && Number.isFinite(pos.x) && Number.isFinite(pos.y)) {
        payload.pos = { x: pos.x, y: pos.y };
      }
      try {
        const resp = await fetch('/api/player/spawn', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(payload),
        });
        const data = await resp.json();
        if (!resp.ok || !data.ok) {
          this.flashStatus('加入失败: ' + (data.error || resp.statusText), 3200);
          return null;
        }
        this.bindPlayer(data.player_id, data.name);
        this.flashStatus(`已驾驶战车: ${data.name}`, 2800);
        return data;
      } catch (err) {
        this.flashStatus('加入失败: ' + err.message, 3200);
        return null;
      }
    }

    async leavePlayer() {
      if (!this.playerId) return;
      const id = this.playerId;
      this.playerId = '';
      this.playerName = '';
      this.alive = false;
      this.leftForce = 0;
      this.rightForce = 0;
      this.charging = false;
      this.adjustingRange = false;
      this._rtHistory = [];
      this.manualRangeOverrideUntil = 0;
      this.lockedSolution = null;
      this.nearbyOwnedBunker = null;
      this.onPlayerChange(null);
      this._renderHUD(true);
      this._renderLockBanner();
      this._renderBunkerConsole(true);
      try {
        await fetch('/api/player/remove', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ client_id: this.clientId, player_id: id }),
        });
      } catch (_) {}
      this.flashStatus('已退出战车控制');
    }

    bindPlayer(playerId, playerName) {
      this.playerId = playerId || '';
      this.playerName = playerName || '';
      this.alive = !!playerId;
      this.syncedAimFromServer = false;
      this.leftForce = 0;
      this.rightForce = 0;
      this.charging = false;
      this.adjustingRange = false;
      this._rtHistory = [];
      this.manualRangeOverrideUntil = 0;
      this.lastProcessedTick = -1;
      this.onPlayerChange(this.playerId ? { playerId: this.playerId, name: this.playerName } : null);
      this._renderHUD(true);
    }

    onMatchReset() {
      this.syncedAimFromServer = false;
      this.lastProcessedTick = -1;
      this._lastCheckedHumanSig = '';
      this.charging = false;
      this.adjustingRange = false;
      this._rtHistory = [];
      this.manualRangeOverrideUntil = 0;
      this.leftForce = 0;
      this.rightForce = 0;
      this.terrain = null;
      this.lockedSolution = null;
      this.nearbyOwnedBunker = null;
      this.playerId = '';
      this.playerName = '';
      this.alive = false;
      this.onPlayerChange(null);
      this._renderHUD(true);
      this._renderLockBanner();
      this._renderBunkerConsole(true);
      if (this._clientIdReady) {
        this.syncMyPlayer();
      }
    }

    getMyCatapult(frame) {
      const f = frame || this.lastSnap;
      if (!f || !Array.isArray(f.catapults)) return null;
      if (this.playerId) {
        const byId = f.catapults.find((c) => c.player_id === this.playerId);
        if (byId) return byId;
      }
      return null;
    }

    onFrame(frame) {
      if (!frame) return;
      this.lastSnap = frame;
      if (frame.terrain) this.terrain = frame.terrain;
      if (frame.arena_half_size) this.arenaHalf = frame.arena_half_size;

      // Re-attach only to THIS browser's own seat via /api/player/me (never hijack other browsers' catapults)
      if (!this.playerId && this._clientIdReady && Array.isArray(frame.catapults)) {
        const humanSig = frame.catapults
          .filter((c) => c && c.controller === 'human' && c.player_id)
          .map((c) => c.player_id)
          .join(',');
        if (humanSig && humanSig !== this._lastCheckedHumanSig) {
          this._lastCheckedHumanSig = humanSig;
          this.syncMyPlayer();
        }
      }

      const mine = this.getMyCatapult(frame);
      if (mine) {
        this.alive = !!mine.alive;
        if (!this.syncedAimFromServer) {
          this.aimDir = normDeg(this.turretLocked ? (mine.direction || 0) : (mine.aim_direction || 0));
          this.aimElev = clamp(mine.aim_elevation || 38, 0, 85);
          this.syncedAimFromServer = true;
          if (typeof mine.turret_locked === 'boolean' && mine.turret_locked !== this.turretLocked) {
            this._sendInput(true);
          }
        } else if (this.turretLocked) {
          this.aimDir = normDeg(mine.direction || 0);
        }
      } else if (this.playerId) {
        this.alive = false;
      }

      this._updateAutoLock(frame, mine);
      this._updateNearbyOwnedBunker(frame, mine);

      if (frame.tick !== this.lastProcessedTick) {
        this.lastProcessedTick = frame.tick;
        this._triggerHapticsFromEvents(frame);
      }
      this._renderHUD(false);
      this._renderGunnerScope(frame, mine, false);
    }

    _updateNearbyOwnedBunker(frame, mine) {
      let found = null;
      if (frame && mine && mine.alive && this.playerId && Array.isArray(frame.bunkers)) {
        let bestDist = 24.0;
        for (const b of frame.bunkers) {
          if (!b || b.destroyed || !b.captured || b.owner_player_id !== this.playerId) continue;
          const d = Math.hypot(mine.pos.x - b.center.x, mine.pos.y - b.center.y);
          if (d <= bestDist) {
            bestDist = d;
            found = b;
          }
        }
      }
      this.nearbyOwnedBunker = found;
      this._renderBunkerConsole();
    }

    async deployBunkerAlly() {
      if (!this.playerId || !this.alive || !this.nearbyOwnedBunker || this._deployingAlly) return;
      const b = this.nearbyOwnedBunker;
      if ((b.deploy_cooldown_ticks || 0) > 0) {
        const sec = ((b.deploy_cooldown_ticks || 0) * 0.1).toFixed(1);
        this.flashStatus(`地堡正在修补战车，还需 ${sec} 秒`, 1800);
        return;
      }
      if ((b.alive_allies || 0) >= (b.max_allies || 4)) {
        this.flashStatus(`该地堡友军战车已达上限 (${b.alive_allies}/${b.max_allies || 4})`, 2200);
        return;
      }
      this._deployingAlly = true;
      this._renderBunkerConsole(true);
      try {
        const resp = await fetch('/api/bunker/deploy', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            player_id: this.playerId,
            bunker_id: b.id,
          }),
        });
        const data = await resp.json();
        if (!resp.ok || !data.ok) {
          this.flashStatus(data.error || '释放战车失败', 2400);
          return;
        }
        this._rumble(120, 0.35, 0.5);
        this.flashStatus(`🚀 地堡已释放友军战车: ${data.name} (${data.alive_allies}/${data.max_allies})！`, 3000);
      } catch (err) {
        this.flashStatus('释放战车失败: ' + err.message, 2400);
      } finally {
        this._deployingAlly = false;
        this._renderBunkerConsole(true);
      }
    }

    async repairBunker(kind) {
      if (!this.playerId || !this.alive || !this.nearbyOwnedBunker || this._repairingBunker) return;
      const b = this.nearbyOwnedBunker;
      if ((b.repair_cooldown_ticks || 0) > 0) {
        const sec = ((b.repair_cooldown_ticks || 0) * 0.1).toFixed(1);
        this.flashStatus(`维修系统冷却中，还需 ${sec} 秒`, 1800);
        return;
      }
      this._repairingBunker = true;
      this._renderBunkerConsole(true);
      try {
        const resp = await fetch('/api/bunker/repair', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            player_id: this.playerId,
            bunker_id: b.id,
            kind,
          }),
        });
        const data = await resp.json();
        if (!resp.ok || !data.ok) {
          this.flashStatus(data.error || '维修失败', 2400);
          return;
        }
        if ((data.repaired || 0) > 0) {
          this._rumble(140, 0.4, 0.55);
        }
        this.flashStatus(`🔧 ${data.message || '维修完成'}`, 2800);
      } catch (err) {
        this.flashStatus('维修失败: ' + err.message, 2400);
      } finally {
        this._repairingBunker = false;
        this._renderBunkerConsole(true);
      }
    }

    _updateAutoLock(frame, mine, force = false) {
      if (!this.scopeEnabled || !mine || !mine.alive || !frame) {
        this.lockedSolution = null;
        this._lastLockTick = -1;
        this._lastLockScope = this.scopeEnabled;
        this._renderLockBanner();
        return;
      }
      const tick = frame.tick != null ? frame.tick : -1;
      const aimMoved = !Number.isFinite(this._lastLockAimDir) || Math.abs(signedAngleDiff(this.aimDir, this._lastLockAimDir)) > 0.18;
      if (!force && tick === this._lastLockTick && !aimMoved && this._lastLockScope === this.scopeEnabled) {
        return;
      }
      this._lastLockTick = tick;
      this._lastLockAimDir = this.aimDir;
      this._lastLockScope = this.scopeEnabled;

      const LOCK_CONE_DEG = 14.0;
      let bestTarget = null;
      let bestAbsYaw = LOCK_CONE_DEG;
      let bestDist = Infinity;

      const considerCandidate = (cand) => {
        const dx = cand.pos.x - mine.pos.x;
        const dy = cand.pos.y - mine.pos.y;
        const dist = Math.hypot(dx, dy);
        if (dist < 0.8) return;
        const bearing = normDeg((Math.atan2(dy, dx) * 180) / Math.PI);
        const absYaw = Math.abs(signedAngleDiff(bearing, this.aimDir));
        if (absYaw > LOCK_CONE_DEG) return;
        if (!bestTarget) {
          bestAbsYaw = absYaw;
          bestDist = dist;
          bestTarget = cand;
          return;
        }
        // Prefer targets closer to crosshair; break near-ties (e.g. gate in front of core) by closer distance
        if (absYaw < bestAbsYaw - 1.5 || (Math.abs(absYaw - bestAbsYaw) <= 1.5 && dist < bestDist)) {
          bestAbsYaw = absYaw;
          bestDist = dist;
          bestTarget = cand;
        }
      };

      if (Array.isArray(frame.catapults)) {
        for (const c of frame.catapults) {
          if (!c || !c.alive || c.name === mine.name) continue;
          if (this.playerId && (c.player_id === this.playerId || c.owner_player_id === this.playerId)) continue;
          considerCandidate(c);
        }
      }

      const bunkerTargets = collectBunkerKeyTargets(frame, this.playerId);
      for (const bt of bunkerTargets) {
        considerCandidate(bt);
      }

      if (bestTarget) {
        const sol = solveBallisticShot(mine, bestTarget, frame.wind, this.terrain, this.arenaHalf, this.preferredAmmo);
        sol.lockKey = bestTarget.lockKey || bestTarget.name;
        this.lockedSolution = sol;
        // Keep HUD/trajectory preview synced with the auto-solved elevation & speed
        // unless the player is adjusting range manually with RT
        if (!this.adjustingRange && performance.now() >= this.manualRangeOverrideUntil) {
          this.aimElev = clamp(sol.elev, 0, 85);
          this.lastFireSpeed = sol.speed;
        }
      } else {
        this.lockedSolution = null;
      }
      this._renderLockBanner();
    }

    _getActiveGamepad() {
      if (!navigator.getGamepads) return null;
      const pads = navigator.getGamepads();
      if (!pads) return null;
      if (this.gamepadIndex !== null && pads[this.gamepadIndex]) {
        return pads[this.gamepadIndex];
      }
      for (let i = 0; i < pads.length; i++) {
        if (pads[i] && pads[i].connected) {
          this.gamepadIndex = pads[i].index;
          this.gamepadName = pads[i].id || `Gamepad #${pads[i].index}`;
          this.prevButtons = pads[i].buttons.map((b) => !!b.pressed);
          return pads[i];
        }
      }
      return null;
    }

    _rumble(durationMs, weakMag, strongMag) {
      const gp = this._getActiveGamepad();
      if (!gp || !gp.vibrationActuator || !gp.vibrationActuator.playEffect) return;
      try {
        gp.vibrationActuator.playEffect('dual-rumble', {
          startDelay: 0,
          duration: durationMs,
          weakMagnitude: clamp(weakMag, 0, 1),
          strongMagnitude: clamp(strongMag, 0, 1),
        });
      } catch (_) {}
    }

    _triggerHapticsFromEvents(frame) {
      if (!this.playerName || !Array.isArray(frame.events)) return;
      for (const ev of frame.events) {
        if (ev.type === 'fire' && ev.actor === this.playerName) {
          this._rumble(85, 0.45, 0.25);
        } else if (ev.type === 'hit' && ev.target === this.playerName) {
          this._rumble(210, 0.75, 0.9);
        } else if (ev.type === 'destroy' && ev.target === this.playerName) {
          this._rumble(420, 1.0, 1.0);
        } else if (ev.type === 'bunker_captured' && ev.actor === this.playerName) {
          this._rumble(260, 0.5, 0.85);
          this.flashStatus(`🏰 已攻占 ${ev.target}！核心与炮塔全部恢复，靠近核心按 A 释放友军战车！`, 4800);
        }
      }
    }

    _startLoop() {
      const tick = (now) => {
        const dt = Math.min(0.1, Math.max(0.001, (now - this._lastFrameTs) / 1000));
        this._lastFrameTs = now;
        this._pollInputs(dt, now);
        this._rafId = requestAnimationFrame(tick);
      };
      this._rafId = requestAnimationFrame(tick);
    }

    setGamePaused(flag) {
      this.gamePaused = !!flag;
      if (this.gamePaused) {
        this.charging = false;
        this.adjustingRange = false;
        this.leftForce = 0;
        this.rightForce = 0;
        this.keys.clear();
        this.pendingActions.length = 0;
      }
    }

    _pollInputs(dt, now) {
      const gp = this._getActiveGamepad();
      if (this.gamePaused) {
        if (gp) {
          this.prevButtons = gp.buttons.map((b) => !!b.pressed || Number(b.value || 0) > 0.35);
        }
        return;
      }
      let leftF = 0;
      let rightF = 0;
      let aimDirDelta = 0;
      let aimElevDelta = 0;

      // 1. Gamepad inputs
      if (gp) {
        const ax0 = applyDeadzone(gp.axes[0] || 0); // Left Stick X (+right)
        const ax1 = applyDeadzone(gp.axes[1] || 0); // Left Stick Y (+down)
        const ax2 = applyDeadzone(gp.axes[2] || 0); // Right Stick X (+right)
        const ax3 = applyDeadzone(gp.axes[3] || 0); // Right Stick Y (+down)

        const btn = (i) => (gp.buttons[i] ? (!!gp.buttons[i].pressed || Number(gp.buttons[i].value || 0) > 0.35) : false);
        const btnVal = (i) => (gp.buttons[i] ? Number(gp.buttons[i].value || 0) : 0);
        const justPressed = (i) => btn(i) && !this.prevButtons[i];

        // Track last pressed button for user visibility
        for (let i = 0; i < gp.buttons.length; i++) {
          if (btn(i) && !this.prevButtons[i]) {
            this.lastButtonText = `B${i}`;
          }
        }

        // Start button (9):
        // - Fullscreen + match completely over: trigger "再来一局" (rematch)
        // - While match is active: quick spawn / respawn
        if (justPressed(9)) {
          if (this.canRematch()) {
            this.flashStatus('手柄 Start → 再来一局！');
            this.onRematch();
          } else if (!(this.lastSnap && this.lastSnap.game_over)) {
            if (!this.playerId || !this.alive) {
              this.spawnPlayer();
            }
          }
        }

        // Select/Back button (8): toggle camera mode
        if (justPressed(8)) {
          this.toggleCameraMode();
        }
        // LT/L2 (6) or R3 (11): toggle first-person auto-aim scope
        if (justPressed(6) || justPressed(11)) {
          this.toggleScope();
        }
        // L3 (10): toggle turret lock to driving direction
        if (justPressed(10)) {
          this.toggleTurretLock();
        }

        if (this.playerId && this.alive) {
          if (this.driveMode === 'tank') {
            leftF = clamp(-ax1, -1, 1) * MAX_WHEEL_FORCE;
            rightF = clamp(-ax3, -1, 1) * MAX_WHEEL_FORCE;
            aimDirDelta -= ax2 * AIM_DIR_SPEED * dt;
          } else {
            // Arcade mode: Left Stick Y drives forward/back, Left Stick X steers
            const throttle = clamp(-ax1, -1, 1);
            const steer = ax0; // +1 = right, -1 = left
            // Slingo physics: omega = (fr - fl) / WheelBase -> right turn needs fl > fr
            const turnMix = 0.85;
            leftF = clamp(throttle + steer * turnMix, -1, 1) * MAX_WHEEL_FORCE;
            rightF = clamp(throttle - steer * turnMix, -1, 1) * MAX_WHEEL_FORCE;

            // Right stick aims turret
            aimDirDelta -= ax2 * AIM_DIR_SPEED * dt;
            aimElevDelta -= ax3 * AIM_ELEV_SPEED * dt;
          }

          // D-pad fine aim (ignore D-pad Left while middle-click voice PTT is active so remapped PTT doesn't spin turret)
          if (btn(14) && !window.__slingoPttActive) aimDirDelta += 45 * dt; // Left (CCW)
          if (btn(15)) aimDirDelta -= 45 * dt; // Right (CW)
          if (btn(12)) aimElevDelta += 25 * dt; // Up
          if (btn(13)) aimElevDelta -= 25 * dt; // Down

          if (this.scopeEnabled) {
            // Auto-aim mode: RT/R2 (7) fires directly; RB/R1 (5) is only for manual aim
            if (this.adjustingRange) {
              this.adjustingRange = false;
              this._rtHistory = [];
            }
            this.manualRangeOverrideUntil = 0;
            if (justPressed(7)) {
              this._fireAutoAim();
            }
          } else {
            // Manual-aim mode: RT/R2 (7) adjusts firing range / speed; RB/R1 (5) fires
            this._updateRangeFromRT(btnVal(7), dt, now);
            if (justPressed(5)) {
              this._fireFromRB();
            }
          }

          // LB/L1 (4): toggle ammo & reload
          if (justPressed(4)) this.toggleAmmoAndReload();
          // X (2): repair bunker turrets when near owned bunker core, otherwise manual reload
          if (justPressed(2)) {
            if (this.nearbyOwnedBunker) {
              this.repairBunker('turrets');
            } else {
              this.enqueueAction({ name: 'reload', material: this.preferredAmmo });
              this.flashStatus(`装填 ${this.preferredAmmo === 'plumbum' ? '铅弹' : '石弹'}`);
            }
          }
          // A (0): deploy allied tank when near captured bunker core, otherwise pick up ammo
          if (justPressed(0)) {
            if (this.nearbyOwnedBunker) {
              this.deployBunkerAlly();
            } else {
              this.enqueueAction({ name: 'pick_up', number: 2 });
              this.flashStatus('拾取附近弹药');
            }
          }
          // B (1): repair bunker walls/gates when near captured bunker core, otherwise throw away ammo
          if (justPressed(1)) {
            if (this.nearbyOwnedBunker) {
              this.repairBunker('walls');
            } else {
              this.enqueueAction({ name: 'throw_away', material: this.preferredAmmo, number: 1 });
              this.flashStatus('丢弃 1 颗弹药');
            }
          }
          // Y (3): recharge bunker core & self-repair when near owned bunker core, otherwise self-repair
          if (justPressed(3)) {
            if (this.nearbyOwnedBunker) {
              this.repairBunker('core');
            } else {
              this.enqueueAction({ name: 'repair', life_point: 10 });
              this.flashStatus('修复生命 +10');
            }
          }
        } else {
          this.adjustingRange = false;
          this._rtHistory = [];
        }

        this.prevButtons = gp.buttons.map((b) => !!b.pressed || Number(b.value || 0) > 0.35);
      }

      // 2. Keyboard fallback (combines cleanly when gamepad is idle or absent)
      if (this.playerId && this.alive) {
        let kbThrottle = 0;
        let kbSteer = 0;
        if (this.keys.has('KeyW')) kbThrottle += 1;
        if (this.keys.has('KeyS')) kbThrottle -= 1;
        if (this.keys.has('KeyD')) kbSteer += 1;
        if (this.keys.has('KeyA')) kbSteer -= 1;

        if (kbThrottle !== 0 || kbSteer !== 0) {
          leftF = clamp(kbThrottle + kbSteer * 0.85, -1, 1) * MAX_WHEEL_FORCE;
          rightF = clamp(kbThrottle - kbSteer * 0.85, -1, 1) * MAX_WHEEL_FORCE;
        }

        if (this.keys.has('ArrowLeft')) aimDirDelta += AIM_DIR_SPEED * 0.8 * dt;
        if (this.keys.has('ArrowRight')) aimDirDelta -= AIM_DIR_SPEED * 0.8 * dt;
        if (this.keys.has('ArrowUp')) aimElevDelta += AIM_ELEV_SPEED * 0.8 * dt;
        if (this.keys.has('ArrowDown')) aimElevDelta -= AIM_ELEV_SPEED * 0.8 * dt;

        // Charge progression
        if (this.charging) {
          this.chargeSpeed = clamp(this.chargeSpeed + CHARGE_RATE * dt, MIN_FIRE_SPEED, MAX_FIRE_SPEED);
        }

        this.leftForce = Math.round(leftF);
        this.rightForce = Math.round(rightF);
        if (this.turretLocked) {
          const mineNow = this.getMyCatapult(this.lastSnap);
          if (mineNow) {
            this.aimDir = normDeg(mineNow.direction || 0);
          }
        } else {
          this.aimDir = normDeg(this.aimDir + aimDirDelta);
        }
        this.aimElev = clamp(this.aimElev + aimElevDelta, 0, 85);

        const forceZeroNow = this.leftForce === 0 && this.rightForce === 0;
        const aimKey = this.turretLocked ? `L,${Math.round(this.aimElev)}` : `${Math.round(this.aimDir)},${Math.round(this.aimElev)}`;
        const payloadKey = `${this.leftForce},${this.rightForce},${aimKey}`;
        const changed = payloadKey !== this.lastSentPayloadKey;
        const dueInterval = now - this.lastSendTime >= SEND_INTERVAL_MS;
        const dueHeartbeat = now - this.lastSendTime >= HEARTBEAT_MS;

        if (this.pendingActions.length > 0 || (changed && dueInterval) || (forceZeroNow && changed) || dueHeartbeat) {
          this._sendInput(false);
        }
      }

      if ((this.charging || this.adjustingRange) && this._hudRoot) {
        this._updateChargeBarOnly();
      }
      if (this.scopeEnabled && this.playerId && this.lastSnap) {
        const mine = this.getMyCatapult(this.lastSnap);
        this._updateAutoLock(this.lastSnap, mine, false);
        this._renderGunnerScope(this.lastSnap, mine, false);
      }
    }

    async _sendInput(immediate) {
      if (this.gamePaused) return;
      if (!this.playerId) return;
      if (this.sending && !immediate) return;

      const actions = this.pendingActions.splice(0, this.pendingActions.length);
      const body = {
        player_id: this.playerId,
        left_wheel_force: this.leftForce,
        right_wheel_force: this.rightForce,
        aim_direction: Number(this.aimDir.toFixed(1)),
        aim_elevation: Number(this.aimElev.toFixed(1)),
        turret_locked: this.turretLocked,
        preferred_ammo: this.preferredAmmo,
      };
      if (actions.length > 0) {
        body.actions = actions;
      }

      this.lastSendTime = performance.now();
      const aimKey = this.turretLocked ? `L,${Math.round(this.aimElev)}` : `${Math.round(this.aimDir)},${Math.round(this.aimElev)}`;
      this.lastSentPayloadKey = `${this.leftForce},${this.rightForce},${aimKey}`;
      this.sending = true;
      try {
        await fetch('/api/player/input', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(body),
        });
      } catch (_) {
        // Ignore transient network hiccups; next tick will overwrite state
      } finally {
        this.sending = false;
      }
    }

    /**
     * Predicts ballistic trajectory matching core/physics.go (dt=0.1, g=9.8, airDrag=0.02).
     * Accepts optional overridePos {x, y, z} in Slingo coordinates for smooth 60fps anchored arcs.
     */
    predictTrajectory(frame, heightAtFn, overridePos, overrideDir) {
      const mine = this.getMyCatapult(frame);
      if (!mine || !mine.alive) return null;

      const manualRange = this.adjustingRange || performance.now() < this.manualRangeOverrideUntil;
      const useAutoLock = !this.charging && !manualRange && this.scopeEnabled && this.lockedSolution;
      const speed = this.charging
        ? this.chargeSpeed
        : (useAutoLock ? this.lockedSolution.speed : this.lastFireSpeed);
      const baseAimDir = Number.isFinite(overrideDir) ? overrideDir : this.aimDir;
      const useDir = useAutoLock ? this.lockedSolution.dir : baseAimDir;
      const useElev = useAutoLock ? this.lockedSolution.elev : this.aimElev;
      const dirRad = (useDir * Math.PI) / 180;
      const elevRad = (useElev * Math.PI) / 180;
      const cosE = Math.cos(elevRad);

      let x = overridePos ? overridePos.x : mine.pos.x;
      let y = overridePos ? overridePos.y : mine.pos.y;
      let z = (overridePos ? overridePos.z : mine.pos.z) + 1.0; // MuzzleHeight
      let vx = speed * cosE * Math.cos(dirRad);
      let vy = speed * cosE * Math.sin(dirRad);
      let vz = speed * Math.sin(elevRad);

      const wind = (frame && frame.wind) || { x: 0, y: 0, z: 0 };
      const dt = 0.1;
      const g = 9.8;
      const drag = 0.02;

      const pts = [{ x, y, z }];
      for (let i = 0; i < 65; i++) {
        const rvx = vx - wind.x;
        const rvy = vy - wind.y;
        const rvz = vz - wind.z;
        vx += -drag * rvx * dt;
        vy += -drag * rvy * dt;
        vz += (-drag * rvz - g) * dt;
        x += vx * dt;
        y += vy * dt;
        z += vz * dt;

        const groundZ = typeof heightAtFn === 'function'
          ? heightAtFn(x, y)
          : sampleTerrainHeight(this.terrain, this.arenaHalf, x, y);
        if (z <= groundZ) {
          pts.push({ x, y, z: groundZ });
          return { points: pts, landing: { x, y, z: groundZ }, speed, charging: this.charging || this.adjustingRange };
        }
        pts.push({ x, y, z });
      }
      return { points: pts, landing: pts[pts.length - 1], speed, charging: this.charging || this.adjustingRange };
    }

    mountHUD(parentEl) {
      if (!parentEl) return;
      if (!document.getElementById('slingo-player-hud-style')) {
        const style = document.createElement('style');
        style.id = 'slingo-player-hud-style';
        style.textContent = `
          .player-left-dock {
            position: absolute; left: 12px; top: 12px; bottom: 12px; z-index: 14;
            width: clamp(330px, 27vw, 440px);
            display: flex; flex-direction: column; justify-content: flex-end; gap: 10px;
            pointer-events: none;
          }
          .gunner-scope {
            pointer-events: auto;
            background: rgba(6, 15, 22, 0.94);
            border: 1.5px solid rgba(34, 197, 94, 0.55);
            border-radius: 10px; overflow: hidden;
            box-shadow: 0 12px 28px rgba(0, 0, 0, 0.55), inset 0 0 20px rgba(16, 185, 129, 0.12);
            display: none; flex-direction: column;
            user-select: none;
          }
          .gunner-scope.visible { display: flex; }
          .gs-head {
            display: flex; align-items: center; justify-content: space-between;
            padding: 7px 12px; background: rgba(15, 23, 42, 0.92);
            border-bottom: 1px solid rgba(34, 197, 94, 0.28);
            font-size: 14px; color: #86efac; font-weight: 700; letter-spacing: 0.3px;
          }
          .gs-canvas-wrap { position: relative; width: 100%; height: 240px; cursor: crosshair; }
          .gs-canvas { width: 100%; height: 100%; display: block; }
          .gs-foot {
            display: flex; align-items: center; justify-content: space-between; gap: 6px;
            padding: 6px 12px; background: rgba(10, 18, 28, 0.94);
            border-top: 1px solid rgba(34, 197, 94, 0.22);
            font-size: 13px; color: #94a3b8;
          }
          .player-hud {
            pointer-events: auto;
            width: 100%; background: rgba(13, 21, 38, 0.93);
            border: 1px solid rgba(56, 189, 248, 0.45);
            border-radius: 10px; padding: 11px 14px;
            color: #e2e8f0; font-size: 15px;
            box-shadow: 0 10px 24px rgba(0,0,0,0.45);
            user-select: none;
          }
          .player-hud.collapsed .ph-body { display: none; }
          .ph-head { display: flex; align-items: center; justify-content: space-between; gap: 8px; }
          .ph-title { font-weight: 700; color: #38bdf8; display: flex; align-items: center; gap: 7px; font-size: 15px; }
          .ph-dot { width: 9px; height: 9px; border-radius: 50%; background: #64748b; display: inline-block; }
          .ph-dot.on { background: #22c55e; box-shadow: 0 0 8px #22c55e; }
          .ph-actions { display: flex; gap: 6px; }
          .ph-btn {
            background: #1e293b; color: #e2e8f0; border: 1px solid #334155;
            border-radius: 6px; padding: 5px 10px; font-size: 13.5px; cursor: pointer;
          }
          .ph-btn:hover { background: #334155; }
          .ph-btn.primary { background: #0284c7; border-color: #0284c7; color: #fff; font-weight: 600; }
          .ph-btn.primary:hover { background: #0369a1; }
          .ph-btn.active { background: #14532d; border-color: #22c55e; color: #86efac; }
          .ph-btn.danger { background: #7f1d1d; border-color: #991b1b; color: #fecaca; }
          .ph-body { margin-top: 10px; display: flex; flex-direction: column; gap: 8px; }
          .ph-row { display: flex; justify-content: space-between; align-items: center; gap: 8px; flex-wrap: wrap; color: #cbd5e1; }
          .ph-bar { height: 8px; background: #0f172a; border-radius: 4px; overflow: hidden; flex: 1; border: 1px solid #334155; }
          .ph-fill { height: 100%; transition: width 0.06s linear; }
          .ph-fill.hp { background: linear-gradient(90deg, #ef4444, #22c55e); }
          .ph-fill.en { background: linear-gradient(90deg, #0284c7, #38bdf8); }
          .ph-fill.charge { background: linear-gradient(90deg, #f59e0b, #ef4444); }
          .ph-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 5px 12px; font-size: 14px; color: #94a3b8; }
          .ph-grid b { color: #f8fafc; font-weight: 600; }
          .ph-help { font-size: 13px; color: #94a3b8; line-height: 1.5; border-top: 1px solid #1e293b; padding-top: 7px; }
          .ph-toast { font-size: 13.5px; color: #38bdf8; min-height: 18px; }
          .ph-badge { font-size: 12px; font-weight: 600; color: #86efac; background: rgba(20, 83, 45, 0.72); border: 1px solid rgba(34, 197, 94, 0.45); border-radius: 999px; padding: 1px 8px; }
          .ph-name-in { flex: 1; min-width: 120px; background: #0f172a; color: #f8fafc; border: 1px solid #334155; border-radius: 6px; padding: 5px 9px; font-size: 13.5px; outline: none; }
          .ph-name-in:focus { border-color: #38bdf8; }
          :fullscreen .player-hud, :-webkit-full-screen .player-hud, .pseudo-fullscreen .player-hud { font-size: 16.5px; }
          :fullscreen .ph-title, :-webkit-full-screen .ph-title, .pseudo-fullscreen .ph-title { font-size: 17px; }
          :fullscreen .ph-btn, :-webkit-full-screen .ph-btn, .pseudo-fullscreen .ph-btn { font-size: 15px; padding: 6px 12px; }
          .auto-aim-banner {
            position: absolute; top: 62px; left: 12px;
            z-index: 26; pointer-events: none; user-select: none;
            display: none; flex-direction: column; align-items: flex-start; gap: 5px;
            background: rgba(6, 15, 24, 0.90);
            border: 2.5px solid #22c55e;
            border-radius: 14px;
            padding: 10px 20px 13px;
            min-width: 240px; max-width: min(56vw, 680px);
            box-shadow: 0 12px 32px rgba(0, 0, 0, 0.62), 0 0 24px rgba(34, 197, 94, 0.28);
            backdrop-filter: blur(6px);
            overflow: hidden;
          }
          .auto-aim-banner.visible { display: flex; }
          .auto-aim-banner.out-of-range {
            border-color: #f59e0b;
            box-shadow: 0 12px 32px rgba(0, 0, 0, 0.62), 0 0 24px rgba(245, 158, 11, 0.28);
          }
          .aab-main {
            display: flex; align-items: center; justify-content: flex-start; gap: 12px;
            max-width: 100%;
          }
          .aab-badge {
            flex-shrink: 0;
            font-size: clamp(16px, 1.5vw, 22px); font-weight: 800; letter-spacing: 0.4px;
            color: #052e16; background: #4ade80;
            border-radius: 7px; padding: 3px 10px; line-height: 1.2;
          }
          .auto-aim-banner.out-of-range .aab-badge {
            color: #451a03; background: #fbbf24;
          }
          .aab-name {
            font-size: clamp(30px, 3.4vw, 46px); font-weight: 900; line-height: 1.12;
            color: #f8fafc; letter-spacing: 0.4px;
            text-shadow: 0 2px 10px rgba(0, 0, 0, 0.85);
            white-space: nowrap; overflow: hidden; text-overflow: ellipsis;
          }
          .aab-meta {
            font-size: clamp(16px, 1.5vw, 22px); font-weight: 700;
            font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
            color: #86efac; white-space: nowrap;
          }
          .auto-aim-banner.out-of-range .aab-meta { color: #fde68a; }
          .aab-hp-track {
            position: absolute; left: 0; right: 0; bottom: 0; height: 5px;
            background: rgba(15, 23, 42, 0.85);
          }
          .aab-hp-fill {
            height: 100%; width: 100%; background: #22c55e;
            transition: width 0.12s linear;
          }
          :fullscreen .auto-aim-banner, :-webkit-full-screen .auto-aim-banner, .pseudo-fullscreen .auto-aim-banner {
            top: 70px; left: 12px;
            padding: 12px 24px 16px; border-width: 3px;
          }
          :fullscreen .aab-name, :-webkit-full-screen .aab-name, .pseudo-fullscreen .aab-name {
            font-size: clamp(38px, 4.2vw, 58px);
          }
          :fullscreen .aab-badge, :-webkit-full-screen .aab-badge, .pseudo-fullscreen .aab-badge,
          :fullscreen .aab-meta, :-webkit-full-screen .aab-meta, .pseudo-fullscreen .aab-meta {
            font-size: clamp(18px, 1.8vw, 26px);
          }
          .bunker-deploy-console {
            position: absolute; bottom: 16px; right: 12px;
            z-index: 28; pointer-events: auto; user-select: none;
            display: none; flex-direction: column; align-items: stretch; gap: 7px;
            background: rgba(5, 36, 22, 0.94);
            border: 2px solid #22c55e;
            border-radius: 14px;
            padding: 11px 14px;
            width: 356px; max-width: calc(100vw - 24px);
            box-shadow: 0 14px 36px rgba(0, 0, 0, 0.65), 0 0 26px rgba(34, 197, 94, 0.35);
            backdrop-filter: blur(8px);
            color: #ecfdf5;
          }
          :fullscreen .bunker-deploy-console,
          :-webkit-full-screen .bunker-deploy-console,
          .pseudo-fullscreen .bunker-deploy-console {
            bottom: 64px;
            right: 12px;
          }
          .bunker-deploy-console.visible { display: flex; }
          .bdc-title {
            font-size: 15px; font-weight: 800; color: #86efac; letter-spacing: 0.3px;
            display: flex; align-items: center; justify-content: space-between; gap: 6px;
          }
          .bdc-sub {
            font-size: 12px; color: #a7f3d0; line-height: 1.35;
          }
          .bdc-actions {
            display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 7px; width: 100%;
          }
          .bdc-btn {
            background: linear-gradient(135deg, #16a34a, #059669);
            border: 1.5px solid #4ade80;
            color: #ffffff;
            font-size: 13px; font-weight: 800;
            padding: 7px 9px; border-radius: 9px;
            cursor: pointer;
            display: inline-flex; align-items: center; justify-content: center; gap: 6px;
            box-shadow: 0 4px 12px rgba(16, 185, 129, 0.35);
            transition: transform 0.1s ease, filter 0.15s ease;
            white-space: nowrap;
          }
          .bdc-btn.walls { background: linear-gradient(135deg, #d97706, #b45309); border-color: #fbbf24; box-shadow: 0 4px 12px rgba(245, 158, 11, 0.35); }
          .bdc-btn.turrets { background: linear-gradient(135deg, #0284c7, #0369a1); border-color: #38bdf8; box-shadow: 0 4px 12px rgba(56, 189, 248, 0.35); }
          .bdc-btn.core { background: linear-gradient(135deg, #7c3aed, #6d28d9); border-color: #c084fc; box-shadow: 0 4px 12px rgba(168, 85, 247, 0.35); }
          .bdc-btn:hover:not(:disabled) { filter: brightness(1.12); transform: translateY(-1px); }
          .bdc-btn:disabled {
            background: #1e293b; border-color: #475569; color: #94a3b8;
            box-shadow: none; cursor: not-allowed;
          }
          .bdc-key {
            display: inline-flex; align-items: center; justify-content: center;
            min-width: 22px; height: 22px; padding: 0 5px;
            border-radius: 999px; background: #fef08a; color: #052e16;
            font-size: 12.5px; font-weight: 900;
          }
          .bdc-badge {
            font-size: 11.5px; font-weight: 700; padding: 1px 6px; border-radius: 999px;
            background: rgba(0, 0, 0, 0.32); color: #f8fafc;
          }
        `;
        document.head.appendChild(style);
      }

      const dock = document.createElement('div');
      dock.className = 'player-left-dock';

      const scope = document.createElement('div');
      scope.className = 'gunner-scope';
      scope.innerHTML = `
        <div class="gs-head">
          <span>🎯 第一人称炮手瞄准镜 (AUTO-AIM)</span>
          <button class="ph-btn" data-scope-close="1" title="关闭瞄准镜 (V / LT)">关闭</button>
        </div>
        <div class="gs-canvas-wrap">
          <canvas class="gs-canvas"></canvas>
        </div>
        <div class="gs-foot">
          <span>右摇杆/方向键/点击搜敌 · 准心对准自动锁定</span>
          <span style="color:#4ade80">RT 扳机射击</span>
        </div>
      `;
      scope.querySelector('[data-scope-close]').onclick = () => this.toggleScope();
      const scopeCanvas = scope.querySelector('.gs-canvas');

      // Allow clicking/dragging inside the scope to pan or snap onto an enemy
      scopeCanvas.addEventListener('click', (e) => {
        if (!this.playerId || !this.alive) return;
        if (this.turretLocked) {
          this.flashStatus('炮台已锁定行车方向，按 L / L3 或点击按钮解锁后可自由旋转');
          return;
        }
        const rect = scopeCanvas.getBoundingClientRect();
        const cx = e.clientX - rect.left;
        const cy = e.clientY - rect.top;
        // If clicked near a projected enemy, snap directly to it
        let clickedEnemy = null;
        let bestD = 26;
        for (const t of this.scopeProjectedTargets) {
          const d = Math.hypot(cx - t.sx, cy - t.sy);
          if (d < bestD) {
            bestD = d;
            clickedEnemy = t;
          }
        }
        if (clickedEnemy) {
          this.aimDir = clickedEnemy.bearing;
          this._updateAutoLock(this.lastSnap, this.getMyCatapult(this.lastSnap));
          this._sendInput(true);
          this.flashStatus(`已瞄准目标: ${clickedEnemy.name}`);
        } else {
          // Pan crosshair toward clicked X inside 76-deg FOV
          const hfov = 76;
          const relYaw = -((cx - rect.width * 0.5) / (rect.width * 0.5)) * (hfov * 0.5);
          this.aimDir = normDeg(this.aimDir + relYaw);
          this._sendInput(true);
        }
      });

      const hud = document.createElement('div');
      hud.className = 'player-hud';
      this._hudPointerDown = false;
      this._lastHudHtml = '';

      hud.addEventListener('pointerdown', (e) => {
        e.stopPropagation();
        if (e.target.closest('button[data-act]')) {
          this._hudPointerDown = true;
        }
      });
      const releaseHudPointer = () => {
        if (!this._hudPointerDown) return;
        this._hudPointerDown = false;
        this._renderHUD();
      };
      hud.addEventListener('pointerup', releaseHudPointer);
      hud.addEventListener('pointercancel', releaseHudPointer);
      window.addEventListener('pointerup', releaseHudPointer);

      hud.addEventListener('input', (e) => {
        if (e.target && e.target.classList && e.target.classList.contains('ph-name-in')) {
          this.setPreferredName(e.target.value);
        }
      });

      hud.addEventListener('keydown', (e) => {
        if (e.target && e.target.classList && e.target.classList.contains('ph-name-in')) {
          e.stopPropagation();
          if (e.key === 'Enter') {
            e.preventDefault();
            this.setPreferredName(e.target.value);
            e.target.blur();
            this.spawnPlayer(e.target.value);
          }
        }
      });

      hud.addEventListener('click', (e) => {
        const btn = e.target.closest('button[data-act]');
        if (!btn) return;
        e.stopPropagation();
        this._hudPointerDown = false;
        const act = btn.getAttribute('data-act');
        if (act === 'spawn') this.spawnPlayer();
        else if (act === 'leave') this.leavePlayer();
        else if (act === 'fire') this._fireLockedOrManual(true);
        else if (act === 'scope') this.toggleScope();
        else if (act === 'collapse') {
          this.hudCollapsed = !this.hudCollapsed;
          this._lastHudHtml = '';
          this._renderHUD(true);
        }
        else if (act === 'camera') this.toggleCameraMode();
        else if (act === 'drive') this.toggleDriveMode();
        else if (act === 'turretLock') this.toggleTurretLock();
        else if (act === 'ammo') this.toggleAmmoAndReload();
      });

      const lockBanner = document.createElement('div');
      lockBanner.className = 'auto-aim-banner';
      lockBanner.innerHTML = `
        <div class="aab-main">
          <span class="aab-badge"></span>
          <span class="aab-name"></span>
        </div>
        <div class="aab-meta"></div>
        <div class="aab-hp-track"><div class="aab-hp-fill"></div></div>
      `;

      const bunkerConsole = document.createElement('div');
      bunkerConsole.className = 'bunker-deploy-console';
      bunkerConsole.innerHTML = `
        <div class="bdc-title"></div>
        <div class="bdc-sub"></div>
        <div class="bdc-actions">
          <button class="bdc-btn deploy" data-bdc="deploy" type="button"><span class="bdc-key">A</span><span class="bdc-txt-deploy">释放战车</span><span class="bdc-badge bdc-b-deploy"></span></button>
          <button class="bdc-btn walls" data-bdc="walls" type="button"><span class="bdc-key">B</span><span class="bdc-txt-walls">修复城墙城门</span><span class="bdc-badge bdc-b-walls"></span></button>
          <button class="bdc-btn turrets" data-bdc="turrets" type="button"><span class="bdc-key">X</span><span class="bdc-txt-turrets">修复全部大炮</span><span class="bdc-badge bdc-b-turrets"></span></button>
          <button class="bdc-btn core" data-bdc="core" type="button"><span class="bdc-key">Y</span><span class="bdc-txt-core">充能核心+自修</span></button>
        </div>
      `;
      bunkerConsole.addEventListener('pointerdown', (e) => e.stopPropagation());
      bunkerConsole.addEventListener('click', (e) => {
        const btn = e.target.closest('button[data-bdc]');
        if (!btn) return;
        e.stopPropagation();
        const act = btn.getAttribute('data-bdc');
        if (act === 'deploy') this.deployBunkerAlly();
        else if (act === 'walls') this.repairBunker('walls');
        else if (act === 'turrets') this.repairBunker('turrets');
        else if (act === 'core') this.repairBunker('core');
      });

      dock.appendChild(scope);
      dock.appendChild(hud);
      parentEl.appendChild(dock);
      parentEl.appendChild(lockBanner);
      parentEl.appendChild(bunkerConsole);

      this._dockRoot = dock;
      this._scopeRoot = scope;
      this._scopeCanvas = scopeCanvas;
      this._scopeCtx = scopeCanvas.getContext('2d');
      this._hudRoot = hud;
      this._lockBannerEl = lockBanner;
      this._aabBadge = lockBanner.querySelector('.aab-badge');
      this._aabName = lockBanner.querySelector('.aab-name');
      this._aabMeta = lockBanner.querySelector('.aab-meta');
      this._aabHpFill = lockBanner.querySelector('.aab-hp-fill');
      this._bunkerConsoleEl = bunkerConsole;
      this._bdcTitle = bunkerConsole.querySelector('.bdc-title');
      this._bdcSub = bunkerConsole.querySelector('.bdc-sub');
      this._bdcBtnDeploy = bunkerConsole.querySelector('[data-bdc="deploy"]');
      this._bdcBtnWalls = bunkerConsole.querySelector('[data-bdc="walls"]');
      this._bdcBtnTurrets = bunkerConsole.querySelector('[data-bdc="turrets"]');
      this._bdcBtnCore = bunkerConsole.querySelector('[data-bdc="core"]');
      this._bdcTxtDeploy = bunkerConsole.querySelector('.bdc-txt-deploy');
      this._bdcBDeploy = bunkerConsole.querySelector('.bdc-b-deploy');
      this._bdcBWalls = bunkerConsole.querySelector('.bdc-b-walls');
      this._bdcBTurrets = bunkerConsole.querySelector('.bdc-b-turrets');
      this._renderHUD();
      this._renderLockBanner();
      this._renderBunkerConsole(true);
    }

    _renderBunkerConsole(force = false) {
      if (!this._bunkerConsoleEl) return;
      const b = this.nearbyOwnedBunker;
      const show = !!(b && this.playerId && this.alive);
      if (!show) {
        if (this._lastBunkerConsoleKey !== '' || force) {
          this._bunkerConsoleEl.classList.remove('visible');
          this._lastBunkerConsoleKey = '';
        }
        return;
      }
      const allies = b.alive_allies || 0;
      const maxAllies = b.max_allies || 4;
      const cdDeploy = b.deploy_cooldown_ticks || 0;
      const cdRepair = b.repair_cooldown_ticks || 0;
      const dmgWalls = b.damaged_walls || 0;
      const dmgTurrets = b.damaged_turrets || 0;
      const full = allies >= maxAllies;
      const key = `${b.id}|${allies}|${maxAllies}|${cdDeploy}|${cdRepair}|${dmgWalls}|${dmgTurrets}|${this._deployingAlly ? 1 : 0}|${this._repairingBunker ? 1 : 0}`;
      if (!force && key === this._lastBunkerConsoleKey) return;
      this._lastBunkerConsoleKey = key;

      this._bunkerConsoleEl.classList.add('visible');
      this._bdcTitle.textContent = `🏰 ${b.name || '地堡'} · 你的地堡指挥台`;
      this._bdcSub.textContent = cdRepair > 0
        ? `🔧 维修系统冷却中 (${(cdRepair * 0.1).toFixed(1)}s) · 城门靠近自动开启`
        : '手柄 A/B/X/Y 或 键盘 H/J/K/U 或 点击操作 · 友军靠近城门自动开启';

      this._bdcBDeploy.textContent = `${allies}/${maxAllies}`;
      if (full) this._bdcTxtDeploy.textContent = '编队已满';
      else if (cdDeploy > 0) this._bdcTxtDeploy.textContent = `出库 ${(cdDeploy * 0.1).toFixed(1)}s`;
      else if (this._deployingAlly) this._bdcTxtDeploy.textContent = '释放中...';
      else this._bdcTxtDeploy.textContent = '释放战车';
      this._bdcBtnDeploy.disabled = this._deployingAlly || cdDeploy > 0 || full;

      this._bdcBWalls.textContent = dmgWalls > 0 ? `损${dmgWalls}` : '完好';
      this._bdcBtnWalls.disabled = this._repairingBunker || cdRepair > 0 || dmgWalls === 0;

      this._bdcBTurrets.textContent = dmgTurrets > 0 ? `损${dmgTurrets}` : '满血';
      this._bdcBtnTurrets.disabled = this._repairingBunker || cdRepair > 0 || dmgTurrets === 0;

      this._bdcBtnCore.disabled = this._repairingBunker || cdRepair > 0;
    }

    _renderLockBanner() {
      if (!this._lockBannerEl) return;
      const sol = this.lockedSolution;
      const show = !!(this.scopeEnabled && this.playerId && this.alive && sol && sol.target);
      if (!show) {
        if (this._lastLockBannerKey !== '') {
          this._lockBannerEl.classList.remove('visible', 'out-of-range');
          this._lastLockBannerKey = '';
        }
        return;
      }

      const t = sol.target;
      const inRange = !!sol.inRange;
      const dist = Math.round(sol.dist || 0);
      const hp = Math.max(0, Math.round(t.life || 0));
      const maxHp = Math.max(1, Math.round(t.max_life || 100));
      const hpPct = clamp((hp / maxHp) * 100, 0, 100);
      const ft = Number.isFinite(sol.flightTime) ? sol.flightTime.toFixed(1) : '0.0';
      const key = `${t.name}|${inRange ? 1 : 0}|${dist}|${hp}|${maxHp}|${ft}`;
      if (key === this._lastLockBannerKey) return;
      this._lastLockBannerKey = key;

      this._lockBannerEl.classList.add('visible');
      this._lockBannerEl.classList.toggle('out-of-range', !inRange);
      this._aabBadge.style.display = inRange ? 'none' : '';
      this._aabBadge.textContent = inRange ? '' : '⚠ 超射程';
      this._aabName.textContent = t.name || '目标';
      this._aabMeta.textContent = inRange
        ? `${dist}m · HP ${hp}/${maxHp} · 飞行 ${ft}s`
        : `${dist}m · HP ${hp}/${maxHp} · 请靠近`;
      this._aabHpFill.style.width = `${hpPct.toFixed(0)}%`;
      this._aabHpFill.style.background = hpPct > 40 ? (inRange ? '#22c55e' : '#f59e0b') : '#ef4444';
    }

    _renderGunnerScope(frame, mine, force = false) {
      if (!this._scopeRoot || !this._scopeCanvas || !this._scopeCtx) return;
      const show = !!(this.scopeEnabled && this.playerId && mine && mine.alive);
      this._scopeRoot.classList.toggle('visible', show);
      if (!show) return;

      const canvas = this._scopeCanvas;
      const ctx = this._scopeCtx;
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      const W = canvas.clientWidth || 320;
      const H = canvas.clientHeight || 228;
      const tick = frame && frame.tick != null ? frame.tick : -1;
      const aimMoved = !Number.isFinite(this._lastScopeAimDir) || Math.abs(signedAngleDiff(this.aimDir, this._lastScopeAimDir)) > 0.12;
      const sizeChanged = W !== this._lastScopeW || H !== this._lastScopeH;
      if (!force && !sizeChanged && tick === this._lastScopeTick && !aimMoved) {
        return;
      }
      this._lastScopeTick = tick;
      this._lastScopeAimDir = this.aimDir;

      if (canvas.width !== Math.round(W * dpr) || canvas.height !== Math.round(H * dpr) || sizeChanged) {
        canvas.width = Math.round(W * dpr);
        canvas.height = Math.round(H * dpr);
        this._lastScopeW = W;
        this._lastScopeH = H;
        const horizonYInit = H * 0.54;
        const skyGrad = ctx.createLinearGradient(0, 0, 0, horizonYInit);
        skyGrad.addColorStop(0, '#041019');
        skyGrad.addColorStop(1, '#0b2530');
        this._scopeSkyGrad = skyGrad;
        const gndGrad = ctx.createLinearGradient(0, horizonYInit, 0, H);
        gndGrad.addColorStop(0, '#0c241d');
        gndGrad.addColorStop(1, '#040d0a');
        this._scopeGndGrad = gndGrad;
      }
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

      const HFOV = 76; // horizontal field of view in degrees
      const VFOV = 44; // vertical field of view in degrees
      const horizonY = H * 0.54;
      const eyeZ = mine.pos.z + 2.2;

      // 1. Sky & Ground tactical optic gradient (cached)
      ctx.fillStyle = this._scopeSkyGrad || '#081c26';
      ctx.fillRect(0, 0, W, horizonY);

      ctx.fillStyle = this._scopeGndGrad || '#081b15';
      ctx.fillRect(0, horizonY, W, H - horizonY);

      // 2. First-person terrain contour ridges across FOV
      const bands = [
        { dist: 190, color: 'rgba(16, 185, 129, 0.14)', stroke: 'rgba(52, 211, 153, 0.24)' },
        { dist: 110, color: 'rgba(16, 185, 129, 0.20)', stroke: 'rgba(52, 211, 153, 0.34)' },
        { dist: 55,  color: 'rgba(6, 78, 59, 0.30)',   stroke: 'rgba(52, 211, 153, 0.45)' },
      ];
      const cols = 32;
      for (const b of bands) {
        ctx.beginPath();
        for (let i = 0; i <= cols; i++) {
          const sx = (i / cols) * W;
          const relYaw = -((sx - W * 0.5) / (W * 0.5)) * (HFOV * 0.5);
          const rayRad = (normDeg(this.aimDir + relYaw) * Math.PI) / 180;
          const wx = mine.pos.x + Math.cos(rayRad) * b.dist;
          const wy = mine.pos.y + Math.sin(rayRad) * b.dist;
          const gz = sampleTerrainHeight(this.terrain, this.arenaHalf, wx, wy);
          const pitchDeg = (Math.atan2(gz - eyeZ, b.dist) * 180) / Math.PI;
          const sy = clamp(horizonY - (pitchDeg / (VFOV * 0.5)) * (H * 0.5), 18, H - 4);
          if (i === 0) ctx.moveTo(sx, sy);
          else ctx.lineTo(sx, sy);
        }
        ctx.strokeStyle = b.stroke;
        ctx.lineWidth = 1;
        ctx.stroke();
        ctx.lineTo(W, H);
        ctx.lineTo(0, H);
        ctx.closePath();
        ctx.fillStyle = b.color;
        ctx.fill();
      }

      // Subtle horizon line
      ctx.strokeStyle = 'rgba(74, 222, 128, 0.22)';
      ctx.lineWidth = 1;
      ctx.beginPath();
      ctx.moveTo(0, horizonY);
      ctx.lineTo(W, horizonY);
      ctx.stroke();

      const project3D = (wx, wy, wz) => {
        const dx = wx - mine.pos.x;
        const dy = wy - mine.pos.y;
        const dist = Math.hypot(dx, dy);
        if (dist < 0.8) return null;
        const bearing = normDeg((Math.atan2(dy, dx) * 180) / Math.PI);
        const relYaw = signedAngleDiff(bearing, this.aimDir); // +left, -right
        const pitchDeg = (Math.atan2(wz - eyeZ, dist) * 180) / Math.PI;
        const sx = W * 0.5 - (relYaw / (HFOV * 0.5)) * (W * 0.5);
        const sy = horizonY - (pitchDeg / (VFOV * 0.5)) * (H * 0.5);
        return { sx, sy, dist, bearing, relYaw, inFov: Math.abs(relYaw) <= HFOV * 0.5 + 3 };
      };

      // 3. Energy packs & ammo packs in perspective
      if (Array.isArray(frame.energy_packs)) {
        for (const p of frame.energy_packs) {
          const pr = project3D(p.pos.x, p.pos.y, p.pos.z + 1.0);
          if (!pr || !pr.inFov) continue;
          const r = clamp(240 / pr.dist, 2.5, 7);
          ctx.fillStyle = 'rgba(52, 211, 153, 0.85)';
          ctx.beginPath();
          ctx.moveTo(pr.sx, pr.sy - r);
          ctx.lineTo(pr.sx + r, pr.sy);
          ctx.lineTo(pr.sx, pr.sy + r);
          ctx.lineTo(pr.sx - r, pr.sy);
          ctx.closePath();
          ctx.fill();
        }
      }
      if (Array.isArray(frame.ammo_packs)) {
        for (const p of frame.ammo_packs) {
          const pr = project3D(p.pos.x, p.pos.y, p.pos.z + 1.0);
          if (!pr || !pr.inFov) continue;
          const r = clamp(240 / pr.dist, 2.5, 7);
          ctx.fillStyle = 'rgba(251, 191, 36, 0.9)';
          ctx.fillRect(pr.sx - r * 0.85, pr.sy - r * 0.85, r * 1.7, r * 1.7);
        }
      }

      // 4. In-flight shells in perspective
      if (Array.isArray(frame.balls)) {
        for (const b of frame.balls) {
          if (!b.in_flight) continue;
          const pr = project3D(b.pos.x, b.pos.y, b.pos.z);
          if (!pr || !pr.inFov) continue;
          const r = clamp(180 / pr.dist, 2, 6);
          ctx.fillStyle = b.material === 'plumbum' ? '#38bdf8' : '#fbbf24';
          ctx.beginPath();
          ctx.arc(pr.sx, pr.sy, r, 0, Math.PI * 2);
          ctx.fill();
        }
      }

      // 5. Enemy catapults & bunker key targets in first-person view + off-screen directional hints
      this.scopeProjectedTargets = [];
      let leftHint = null, rightHint = null;
      const lockedKey = this.lockedSolution
        ? (this.lockedSolution.lockKey || (this.lockedSolution.target && this.lockedSolution.target.name) || '')
        : '';

      const scopeItems = [];
      if (Array.isArray(frame.catapults)) {
        for (const c of frame.catapults) {
          if (!c || !c.alive || c.name === mine.name) continue;
          if (this.playerId && (c.player_id === this.playerId || c.owner_player_id === this.playerId)) continue;
          const pr = project3D(c.pos.x, c.pos.y, c.pos.z + 1.2);
          if (pr) scopeItems.push({ target: c, lockKey: c.name, isBunker: false, pr });
        }
      }
      for (const bt of collectBunkerKeyTargets(frame, this.playerId)) {
        const pr = project3D(bt.pos.x, bt.pos.y, bt.pos.z);
        if (pr) scopeItems.push({ target: bt, lockKey: bt.lockKey, isBunker: true, pr });
      }
      scopeItems.sort((a, b) => b.pr.dist - a.pr.dist); // back-to-front

      let lockedScopeLabel = null;
      for (const { target: t, lockKey, isBunker, pr } of scopeItems) {
        if (!pr.inFov) {
          const label = isBunker ? t.shortName : t.name;
          if (pr.relYaw > 0 && (!leftHint || pr.dist < leftHint.dist)) {
            leftHint = { name: label, dist: pr.dist };
          } else if (pr.relYaw < 0 && (!rightHint || pr.dist < rightHint.dist)) {
            rightHint = { name: label, dist: pr.dist };
          }
          continue;
        }

        const isLocked = lockKey === lockedKey;
        const sz = clamp(820 / pr.dist, 9, 34);
        const sy = clamp(pr.sy, 26, H - 20);
        this.scopeProjectedTargets.push({ name: t.name, sx: pr.sx, sy, bearing: pr.bearing, dist: pr.dist });

        ctx.save();
        if (isBunker) {
          if (t.bunkerKind === 'core') {
            // Glowing reactor core diamond
            const r = sz * 0.48;
            ctx.fillStyle = isLocked ? '#22d3ee' : '#e879f9';
            ctx.beginPath();
            ctx.moveTo(pr.sx, sy - r);
            ctx.lineTo(pr.sx + r, sy);
            ctx.lineTo(pr.sx, sy + r);
            ctx.lineTo(pr.sx - r, sy);
            ctx.closePath();
            ctx.fill();
          } else if (t.bunkerKind === 'gate') {
            // Armored blast gate bar
            ctx.fillStyle = isLocked ? '#fb923c' : '#94a3b8';
            ctx.fillRect(pr.sx - sz * 0.55, sy - sz * 0.34, sz * 1.1, sz * 0.68);
            ctx.strokeStyle = '#f59e0b';
            ctx.lineWidth = 1.2;
            ctx.strokeRect(pr.sx - sz * 0.55, sy - sz * 0.34, sz * 1.1, sz * 0.68);
          } else {
            // Defense turret dome
            ctx.fillStyle = isLocked ? '#facc15' : '#f59e0b';
            ctx.beginPath();
            ctx.arc(pr.sx, sy, sz * 0.36, 0, Math.PI * 2);
            ctx.fill();
          }
        } else {
          // Tank silhouette
          ctx.fillStyle = isLocked ? '#ef4444' : '#f97316';
          ctx.fillRect(pr.sx - sz * 0.55, sy - sz * 0.22, sz * 1.1, sz * 0.44);
          ctx.fillStyle = isLocked ? '#fca5a5' : '#fdba74';
          ctx.fillRect(pr.sx - sz * 0.28, sy - sz * 0.45, sz * 0.56, sz * 0.25);
        }

        // Target bracket
        const pad = sz * 0.72 + (isLocked ? 5 : 2);
        const defaultStroke = isBunker
          ? (t.bunkerKind === 'core' ? 'rgba(232, 121, 249, 0.85)' : 'rgba(251, 191, 36, 0.8)')
          : 'rgba(248, 113, 113, 0.75)';
        ctx.strokeStyle = isLocked ? (this.lockedSolution.inRange ? '#4ade80' : '#f59e0b') : defaultStroke;
        ctx.lineWidth = isLocked ? 2 : 1.2;
        const corner = Math.max(4, pad * 0.38);
        ctx.beginPath();
        // 4 corners
        ctx.moveTo(pr.sx - pad, sy - pad + corner); ctx.lineTo(pr.sx - pad, sy - pad); ctx.lineTo(pr.sx - pad + corner, sy - pad);
        ctx.moveTo(pr.sx + pad - corner, sy - pad); ctx.lineTo(pr.sx + pad, sy - pad); ctx.lineTo(pr.sx + pad, sy - pad + corner);
        ctx.moveTo(pr.sx - pad, sy + pad - corner); ctx.lineTo(pr.sx - pad, sy + pad); ctx.lineTo(pr.sx - pad + corner, sy + pad);
        ctx.moveTo(pr.sx + pad - corner, sy + pad); ctx.lineTo(pr.sx + pad, sy + pad); ctx.lineTo(pr.sx + pad, sy + pad - corner);
        ctx.stroke();

        // HP bar & label
        const hpRatio = clamp(t.life / Math.max(1, t.max_life || 100), 0, 1);
        const bw = Math.max(24, sz * 1.3);
        ctx.fillStyle = 'rgba(0,0,0,0.65)';
        ctx.fillRect(pr.sx - bw * 0.5, sy - pad - 10, bw, 4);
        ctx.fillStyle = hpRatio > 0.4 ? (isBunker ? '#f59e0b' : '#22c55e') : '#ef4444';
        ctx.fillRect(pr.sx - bw * 0.5, sy - pad - 10, bw * hpRatio, 4);

        const dispLabel = isBunker ? t.shortName : t.name;
        if (isLocked) {
          lockedScopeLabel = {
            text: `${dispLabel} ${pr.dist.toFixed(0)}m`,
            x: pr.sx,
            y: sy - pad - 14,
            inRange: !!this.lockedSolution.inRange,
          };
        } else {
          ctx.fillStyle = isBunker ? '#fde68a' : '#f8fafc';
          ctx.font = 'bold 13px ui-monospace, monospace';
          ctx.textAlign = 'center';
          ctx.fillText(`${dispLabel} ${pr.dist.toFixed(0)}m`, pr.sx, sy - pad - 14);
        }
        ctx.restore();
      }

      if (lockedScopeLabel) {
        ctx.save();
        ctx.font = 'bold 18px system-ui, -apple-system, "PingFang SC", "Microsoft YaHei", sans-serif';
        const tw = ctx.measureText(lockedScopeLabel.text).width;
        const boxW = tw + 16;
        const boxH = 26;
        const lx = clamp(lockedScopeLabel.x, boxW * 0.5 + 4, W - boxW * 0.5 - 4);
        const ly = clamp(lockedScopeLabel.y - 10, 28 + boxH * 0.5, H - 36 - boxH * 0.5);
        ctx.fillStyle = 'rgba(4, 12, 18, 0.90)';
        ctx.fillRect(lx - boxW * 0.5, ly - boxH * 0.5, boxW, boxH);
        ctx.strokeStyle = lockedScopeLabel.inRange ? '#4ade80' : '#fbbf24';
        ctx.lineWidth = 1.8;
        ctx.strokeRect(lx - boxW * 0.5, ly - boxH * 0.5, boxW, boxH);
        ctx.fillStyle = lockedScopeLabel.inRange ? '#86efac' : '#fde68a';
        ctx.textAlign = 'center';
        ctx.textBaseline = 'middle';
        ctx.fillText(lockedScopeLabel.text, lx, ly);
        ctx.restore();
      }

      // 6. Off-screen enemy arrows
      ctx.font = 'bold 13px ui-monospace, monospace';
      if (leftHint) {
        ctx.fillStyle = 'rgba(239, 68, 68, 0.9)';
        ctx.textAlign = 'left';
        ctx.fillText(`◀ ${leftHint.name} ${leftHint.dist.toFixed(0)}m`, 6, horizonY - 12);
      }
      if (rightHint) {
        ctx.fillStyle = 'rgba(239, 68, 68, 0.9)';
        ctx.textAlign = 'right';
        ctx.fillText(`${rightHint.name} ${rightHint.dist.toFixed(0)}m ▶`, W - 6, horizonY - 12);
      }

      // 7. Top compass azimuth tape
      ctx.fillStyle = 'rgba(4, 12, 18, 0.72)';
      ctx.fillRect(0, 0, W, 24);
      const startDeg = Math.floor((this.aimDir - HFOV * 0.5) / 15) * 15;
      ctx.fillStyle = '#94a3b8';
      ctx.strokeStyle = 'rgba(148, 163, 184, 0.4)';
      ctx.font = '11.5px ui-monospace, monospace';
      ctx.textAlign = 'center';
      for (let d = startDeg; d <= this.aimDir + HFOV * 0.5 + 15; d += 15) {
        const nd = normDeg(d);
        const rel = signedAngleDiff(nd, this.aimDir);
        const sx = W * 0.5 - (rel / (HFOV * 0.5)) * (W * 0.5);
        if (sx < 4 || sx > W - 4) continue;
        ctx.beginPath();
        ctx.moveTo(sx, 17);
        ctx.lineTo(sx, 24);
        ctx.stroke();
        const label = nd === 0 ? 'E' : nd === 90 ? 'N' : nd === 180 ? 'W' : nd === 270 ? 'S' : `${nd}`;
        ctx.fillText(label, sx, 14);
      }
      // Chassis heading tick (cyan triangle on compass)
      const hullRel = signedAngleDiff(mine.direction || 0, this.aimDir);
      if (Math.abs(hullRel) <= HFOV * 0.5) {
        const hx = W * 0.5 - (hullRel / (HFOV * 0.5)) * (W * 0.5);
        ctx.fillStyle = '#38bdf8';
        ctx.beginPath();
        ctx.moveTo(hx, 24);
        ctx.lineTo(hx - 4, 17);
        ctx.lineTo(hx + 4, 17);
        ctx.closePath();
        ctx.fill();
      }

      // 8. Center Gunner Crosshair & Auto-Lock Status
      const cx = W * 0.5;
      const cy = horizonY;
      const locked = !!this.lockedSolution;
      const inRange = locked && this.lockedSolution.inRange;
      const retColor = locked ? (inRange ? '#4ade80' : '#f59e0b') : 'rgba(56, 189, 248, 0.85)';

      ctx.strokeStyle = retColor;
      ctx.lineWidth = locked ? 1.8 : 1.2;
      // Lock cone ring
      const lockR = (14 / (HFOV * 0.5)) * (W * 0.5);
      ctx.setLineDash(locked ? [] : [4, 4]);
      ctx.beginPath();
      ctx.arc(cx, cy, lockR * 0.55, 0, Math.PI * 2);
      ctx.stroke();
      ctx.setLineDash([]);

      // Crosshair lines
      ctx.beginPath();
      ctx.moveTo(cx - 22, cy); ctx.lineTo(cx - 6, cy);
      ctx.moveTo(cx + 6, cy); ctx.lineTo(cx + 22, cy);
      ctx.moveTo(cx, cy - 18); ctx.lineTo(cx, cy - 6);
      ctx.moveTo(cx, cy + 6); ctx.lineTo(cx, cy + 18);
      ctx.stroke();
      ctx.fillStyle = retColor;
      ctx.beginPath();
      ctx.arc(cx, cy, 2, 0, Math.PI * 2);
      ctx.fill();

      // Bottom telemetry bar inside scope
      ctx.fillStyle = 'rgba(4, 12, 18, 0.84)';
      ctx.fillRect(0, H - 32, W, 32);
      ctx.font = 'bold 15px system-ui, -apple-system, "PingFang SC", "Microsoft YaHei", sans-serif';
      ctx.textAlign = 'left';
      ctx.textBaseline = 'middle';
      if (locked) {
        const s = this.lockedSolution;
        ctx.fillStyle = inRange ? '#4ade80' : '#fbbf24';
        ctx.fillText(
          inRange
            ? `🎯 ${s.target.name} · ${s.dist.toFixed(0)}m · ${s.flightTime.toFixed(1)}s`
            : `⚠ ${s.target.name} · ${s.dist.toFixed(0)}m (超射程)`,
          8, H - 16
        );
      } else {
        ctx.fillStyle = '#94a3b8';
        ctx.fillText(`搜索目标中… 方位 ${this.aimDir.toFixed(0)}°`, 8, H - 16);
      }
      ctx.textAlign = 'right';
      ctx.font = 'bold 13px ui-monospace, monospace';
      ctx.fillStyle = '#38bdf8';
      ctx.fillText(`风 ${Math.hypot((frame.wind && frame.wind.x) || 0, (frame.wind && frame.wind.y) || 0).toFixed(1)}m/s`, W - 8, H - 16);
      ctx.textBaseline = 'alphabetic';
    }

    _updateChargeBarOnly() {
      if (!this._hudRoot) return;
      const bar = this._hudRoot.querySelector('.ph-charge-fill');
      const lbl = this._hudRoot.querySelector('.ph-charge-lbl');
      const curSpd = this.charging ? this.chargeSpeed : this.lastFireSpeed;
      const pct = ((curSpd - MIN_FIRE_SPEED) / (MAX_FIRE_SPEED - MIN_FIRE_SPEED)) * 100;
      if (bar) bar.style.width = `${clamp(pct, 0, 100).toFixed(0)}%`;
      if (lbl) lbl.textContent = `${curSpd.toFixed(0)} m/s`;
    }

    _renderHUD(force = false) {
      if (!this._hudRoot) return;
      const now = performance.now();
      if (!force && now - this._lastHudRenderAt < 80) return;
      const activeEl = document.activeElement;
      if (activeEl && this._hudRoot.contains(activeEl) && activeEl.classList && activeEl.classList.contains('ph-name-in')) {
        return;
      }
      this._lastHudRenderAt = now;
      const gpConnected = this.gamepadIndex !== null;
      const mine = this.getMyCatapult(this.lastSnap);
      const onlineHumans = (this.lastSnap && Array.isArray(this.lastSnap.catapults))
        ? this.lastSnap.catapults.filter((c) => c && c.controller === 'human' && c.alive).length
        : 0;
      const showToast = now < this.statusMsgUntil ? this.statusMsg : '';
      const chargePct = this.charging
        ? ((this.chargeSpeed - MIN_FIRE_SPEED) / (MAX_FIRE_SPEED - MIN_FIRE_SPEED)) * 100
        : ((this.lastFireSpeed - MIN_FIRE_SPEED) / (MAX_FIRE_SPEED - MIN_FIRE_SPEED)) * 100;

      this._hudRoot.classList.toggle('collapsed', this.hudCollapsed);
      if (this._hudPointerDown) return;
      const nextHtml = `
        <div class="ph-head">
          <div class="ph-title">
            <span class="ph-dot ${gpConnected ? 'on' : ''}"></span>
            <span>${this.playerId ? `驾驶中: ${escapeHtml(this.playerName)}` : '玩家控制台'}</span>
            ${onlineHumans > 0 ? `<span class="ph-badge" title="当前同局在线真人战车数">在线 ${onlineHumans}人</span>` : ''}
          </div>
          <div class="ph-actions">
            ${!this.playerId || !this.alive
              ? `<button class="ph-btn primary" data-act="spawn">${this.playerId ? '复活战车' : '+ 加入战车'}</button>`
              : `<button class="ph-btn danger" data-act="leave">退出</button>`}
            <button class="ph-btn" data-act="collapse">${this.hudCollapsed ? '展开' : '收起'}</button>
          </div>
        </div>
        <div class="ph-body">
          <div class="ph-row" style="font-size:13.5px;">
            <span>手柄: <b style="color:${gpConnected ? '#4ade80' : '#94a3b8'}">${gpConnected ? escapeHtml(this.shortGamepadName()) : '未连接 (可用键鼠)'}</b>${this.lastButtonText ? ` <span style="color:#38bdf8">[${escapeHtml(this.lastButtonText)}]</span>` : ''}</span>
          </div>
          ${!this.playerId ? `
            <div class="ph-row">
              <input class="ph-name-in" type="text" maxlength="20" value="${escapeHtml(this.preferredName)}" placeholder="我的战车名 (留空自动分配 Player-1/2…)" />
              <button class="ph-btn primary" data-act="spawn">加入</button>
            </div>
          ` : (!this.alive && mine && (mine.respawn_ticks || 0) > 0 ? `
            <div class="ph-row" style="color:#38bdf8;font-weight:700;">
              <span>⏳ 战车正在自动复活：${(mine.respawn_ticks * 0.1).toFixed(1)}s ...</span>
            </div>
          ` : (!this.alive ? `
            <div class="ph-row">
              <input class="ph-name-in" type="text" maxlength="20" value="${escapeHtml(this.preferredName)}" placeholder="我的战车名 (留空自动分配 Player-1/2…)" />
              <button class="ph-btn primary" data-act="spawn">复活</button>
            </div>
          ` : ''))}
          ${mine ? `
            <div class="ph-row">
              <span style="width:44px;">HP</span>
              <div class="ph-bar"><div class="ph-fill hp" style="width:${Math.max(0, (mine.life / Math.max(1, mine.max_life)) * 100).toFixed(0)}%"></div></div>
              <span style="width:64px;text-align:right;">${mine.life}/${mine.max_life}</span>
            </div>
            <div class="ph-row">
              <span style="width:44px;">能量</span>
              <div class="ph-bar"><div class="ph-fill en" style="width:${Math.max(0, (mine.energy / Math.max(1, mine.capacity_energy)) * 100).toFixed(0)}%"></div></div>
              <span style="width:64px;text-align:right;">${mine.energy}/${mine.capacity_energy}</span>
            </div>
            <div class="ph-row">
              <span style="width:44px;">${this.charging ? '蓄力' : (this.adjustingRange ? '调距' : '初速')}</span>
              <div class="ph-bar"><div class="ph-fill charge ph-charge-fill" style="width:${clamp(chargePct, 0, 100).toFixed(0)}%"></div></div>
              <span class="ph-charge-lbl" style="width:64px;text-align:right;">${(this.charging ? this.chargeSpeed : this.lastFireSpeed).toFixed(0)} m/s</span>
            </div>
            <div class="ph-grid">
              <div>瞄准: <b>${this.aimDir.toFixed(0)}° / 仰${this.aimElev.toFixed(0)}°${this.turretLocked ? ' 🔒' : ''}</b></div>
              <div>战绩: <b>💀死${mine.deaths || 0} · ♻活${mine.respawns || 0}</b></div>
              <div>弹药: <b>石${mine.stone_count} 铅${mine.plumbum_count}</b></div>
              <div>炮膛: <b>${mine.loaded ? (mine.loaded_material === 'plumbum' ? '已装铅弹' : '已装石弹') : '空膛'}</b></div>
            </div>
            <div class="ph-row">
              <button class="ph-btn primary" data-act="fire">🔥 发射</button>
              <button class="ph-btn ${this.turretLocked ? 'active' : ''}" data-act="turretLock" title="切换炮台是否锁定行车方向 (L / L3)">${this.turretLocked ? '🔒 炮台: 锁定' : '🔓 炮台: 自由'}</button>
              <button class="ph-btn ${this.scopeEnabled ? 'active' : ''}" data-act="scope">🎯 瞄准镜: ${this.scopeEnabled ? '开' : '关'}</button>
              <button class="ph-btn" data-act="camera">视角: ${this.cameraMode === 'follow' ? '跟随' : '全局'}</button>
              <button class="ph-btn" data-act="drive">模式: ${this.driveMode === 'arcade' ? '街机' : '坦克'}</button>
              <button class="ph-btn" data-act="ammo">弹种: ${this.preferredAmmo === 'plumbum' ? '铅弹' : '石弹'}</button>
            </div>
          ` : `
            <div style="color:#94a3b8;font-size:13.5px;line-height:1.45;">支持多浏览器/多台电脑联机同局混战：点击 <b>+ 加入战车</b>（或按手柄 <b>Start</b>）即可生成专属战车。</div>
          `}
          ${showToast ? `<div class="ph-toast">${escapeHtml(showToast)}</div>` : ''}
          <div class="ph-help">
            <b>手柄</b>: 左摇杆驾驶 · 右摇杆瞄准 · 自动瞄准 <b>RT</b> 射击 · 手动瞄准 <b>RT</b> 调远近/<b>RB</b> 发射 · <b>L3</b> 锁炮台 · <b>LT/R3</b> 开关瞄准镜 · LB切弹 · A拾取 · Y修复 · Select切视角 · <b>Start</b> 加入/全屏终局重开<br>
            <b>键盘</b>: WASD驾驶 · 方向键瞄准 · <b>空格</b> 发射 · <b>L</b> 锁炮台 · <b>V</b> 开关瞄准镜 · Q切弹 · F拾取 · R修复 · C切视角
          </div>
        </div>
      `;
      if (nextHtml !== this._lastHudHtml) {
        this._hudRoot.innerHTML = nextHtml;
        this._lastHudHtml = nextHtml;
      }
    }
  }

  window.SlingoPlayerController = SlingoPlayerController;
})();
