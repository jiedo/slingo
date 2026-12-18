(() => {
  'use strict';

  const MAX_WHEEL_FORCE = 200;
  const MIN_FIRE_SPEED = 18;
  const MAX_FIRE_SPEED = 75;
  const CHARGE_RATE = 46; // m/s per second while holding fire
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

  class SlingoPlayerController {
    constructor(opts = {}) {
      this.onCameraModeChange = opts.onCameraModeChange || (() => {});
      this.onPlayerChange = opts.onPlayerChange || (() => {});

      this.playerId = '';
      this.playerName = '';
      this.alive = false;
      this.syncedAimFromServer = false;

      this.driveMode = 'arcade'; // 'arcade' | 'tank'
      this.cameraMode = 'free';  // 'free' | 'follow'
      this.preferredAmmo = 'stone';

      this.leftForce = 0;
      this.rightForce = 0;
      this.aimDir = 0;
      this.aimElev = 38;

      this.charging = false;
      this.chargeStartTs = 0;
      this.chargeSpeed = 42;
      this.lastFireSpeed = 45;
      this.prevFireTrigger = false;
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
      this.hudCollapsed = false;

      this._rafId = null;
      this._lastFrameTs = performance.now();
      this._hudRoot = null;

      this._bindEvents();
      this._startLoop();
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
          this.leftForce = 0;
          this.rightForce = 0;
          this._sendInput(true);
          this.flashStatus('手柄已断开');
          this._renderHUD();
        }
      });

      window.addEventListener('keydown', (e) => {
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
      this._renderHUD();
    }

    toggleCameraMode() {
      this.cameraMode = this.cameraMode === 'follow' ? 'free' : 'follow';
      this.onCameraModeChange(this.cameraMode);
      this.flashStatus(this.cameraMode === 'follow' ? '视角: 跟随我的战车' : '视角: 自由全局');
      this._renderHUD();
    }

    toggleDriveMode() {
      this.driveMode = this.driveMode === 'arcade' ? 'tank' : 'arcade';
      this.flashStatus(this.driveMode === 'arcade' ? '驾驶: 单摇杆街机' : '驾驶: 双摇杆坦克');
      this._renderHUD();
    }

    toggleAmmoAndReload() {
      this.preferredAmmo = this.preferredAmmo === 'stone' ? 'plumbum' : 'stone';
      this.enqueueAction({ name: 'reload', material: this.preferredAmmo });
      this.flashStatus(`切换并装填: ${this.preferredAmmo === 'plumbum' ? '铅弹 (高伤)' : '石弹 (轻快)'}`);
      this._renderHUD();
    }

    _beginCharge() {
      if (!this.playerId || !this.alive) return;
      this.charging = true;
      this.chargeStartTs = performance.now();
      this.chargeSpeed = MIN_FIRE_SPEED;
    }

    _releaseChargeFire() {
      if (!this.charging) return;
      this.charging = false;
      const heldMs = performance.now() - this.chargeStartTs;
      const mine = this.getMyCatapult(this.lastSnap);
      if (mine && !mine.loaded && mine.stone_count === 0 && mine.plumbum_count === 0) {
        this.flashStatus('弹药耗尽！靠近地面炮弹按 A / F 拾取', 2600);
        return;
      }
      if (mine && mine.energy < 5) {
        this.flashStatus('能量不足，无法发射！请拾取绿色能量包', 2600);
        return;
      }
      // Quick tap (<150ms) fires at lastFireSpeed (default 45 m/s); hold charges 18..75 m/s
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

    enqueueAction(act) {
      if (!this.playerId) return;
      this.pendingActions.push(act);
      this._sendInput(true);
    }

    async spawnPlayer(name = '', pos = null) {
      const payload = {};
      if (name && name.trim()) payload.name = name.trim();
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
      this.onPlayerChange(null);
      this._renderHUD();
      try {
        await fetch('/api/player/remove', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ player_id: id }),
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
      this.lastProcessedTick = -1;
      this.onPlayerChange(this.playerId ? { playerId: this.playerId, name: this.playerName } : null);
      this._renderHUD();
    }

    onMatchReset() {
      this.syncedAimFromServer = false;
      this.lastProcessedTick = -1;
      this.charging = false;
      this.leftForce = 0;
      this.rightForce = 0;
      // Keep playerId empty until auto-bound from snapshot or new spawn
      this.playerId = '';
      this.playerName = '';
      this.alive = false;
      this.onPlayerChange(null);
      this._renderHUD();
    }

    getMyCatapult(frame) {
      const f = frame || this.lastSnap;
      if (!f || !Array.isArray(f.catapults)) return null;
      if (this.playerId) {
        const byId = f.catapults.find((c) => c.player_id === this.playerId);
        if (byId) return byId;
      }
      if (this.playerName) {
        const byName = f.catapults.find((c) => c.name === this.playerName && c.controller === 'human');
        if (byName) return byName;
      }
      return null;
    }

    onFrame(frame) {
      if (!frame) return;
      this.lastSnap = frame;

      // Auto-bind to the first human catapult if a match started with human_players
      if (!this.playerId && Array.isArray(frame.catapults)) {
        const firstHuman = frame.catapults.find((c) => c.controller === 'human' && c.player_id && c.alive);
        if (firstHuman) {
          this.bindPlayer(firstHuman.player_id, firstHuman.name);
        }
      }

      const mine = this.getMyCatapult(frame);
      if (mine) {
        this.alive = !!mine.alive;
        if (!this.syncedAimFromServer) {
          this.aimDir = normDeg(mine.aim_direction || 0);
          this.aimElev = clamp(mine.aim_elevation || 38, 5, 85);
          this.syncedAimFromServer = true;
        }
      } else if (this.playerId) {
        this.alive = false;
      }

      if (frame.tick !== this.lastProcessedTick) {
        this.lastProcessedTick = frame.tick;
        this._triggerHapticsFromEvents(frame);
      }
      this._renderHUD();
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

    _pollInputs(dt, now) {
      const gp = this._getActiveGamepad();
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

        // Start button (9): quick spawn / respawn
        if (justPressed(9)) {
          if (!this.playerId || !this.alive) {
            this.spawnPlayer();
          }
        }

        // Select/Back button (8): toggle camera mode
        if (justPressed(8)) {
          this.toggleCameraMode();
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

          // D-pad fine aim
          if (btn(14)) aimDirDelta += 45 * dt; // Left (CCW)
          if (btn(15)) aimDirDelta -= 45 * dt; // Right (CW)
          if (btn(12)) aimElevDelta += 25 * dt; // Up
          if (btn(13)) aimElevDelta -= 25 * dt; // Down

          // RT/R2 (7) OR RB/R1 (5): tap to quick-fire, hold to charge & release to fire
          const fireDown = btn(7) || btn(5);
          if (fireDown && !this.prevFireTrigger) this._beginCharge();
          if (!fireDown && this.prevFireTrigger && this.charging) this._releaseChargeFire();
          this.prevFireTrigger = fireDown;

          // LB/L1 (4): toggle ammo & reload
          if (justPressed(4)) this.toggleAmmoAndReload();
          // X (2): manual reload
          if (justPressed(2)) {
            this.enqueueAction({ name: 'reload', material: this.preferredAmmo });
            this.flashStatus(`装填 ${this.preferredAmmo === 'plumbum' ? '铅弹' : '石弹'}`);
          }
          // A (0): pick up ammo
          if (justPressed(0)) {
            this.enqueueAction({ name: 'pick_up', number: 2 });
            this.flashStatus('拾取附近弹药');
          }
          // B (1): throw away ammo
          if (justPressed(1)) {
            this.enqueueAction({ name: 'throw_away', material: this.preferredAmmo, number: 1 });
            this.flashStatus('丢弃 1 颗弹药');
          }
          // Y (3): repair
          if (justPressed(3)) {
            this.enqueueAction({ name: 'repair', life_point: 10 });
            this.flashStatus('修复生命 +10');
          }
        } else {
          this.prevFireTrigger = false;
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
        this.aimDir = normDeg(this.aimDir + aimDirDelta);
        this.aimElev = clamp(this.aimElev + aimElevDelta, 5, 85);

        const forceZeroNow = this.leftForce === 0 && this.rightForce === 0;
        const payloadKey = `${this.leftForce},${this.rightForce},${Math.round(this.aimDir)},${Math.round(this.aimElev)}`;
        const changed = payloadKey !== this.lastSentPayloadKey;
        const dueInterval = now - this.lastSendTime >= SEND_INTERVAL_MS;
        const dueHeartbeat = now - this.lastSendTime >= HEARTBEAT_MS;

        if (this.pendingActions.length > 0 || (changed && dueInterval) || (forceZeroNow && changed) || dueHeartbeat) {
          this._sendInput(false);
        }
      }

      if (this.charging && this._hudRoot) {
        this._updateChargeBarOnly();
      }
    }

    async _sendInput(immediate) {
      if (!this.playerId) return;
      if (this.sending && !immediate) return;

      const actions = this.pendingActions.splice(0, this.pendingActions.length);
      const body = {
        player_id: this.playerId,
        left_wheel_force: this.leftForce,
        right_wheel_force: this.rightForce,
        aim_direction: Number(this.aimDir.toFixed(1)),
        aim_elevation: Number(this.aimElev.toFixed(1)),
        preferred_ammo: this.preferredAmmo,
      };
      if (actions.length > 0) {
        body.actions = actions;
      }

      this.lastSendTime = performance.now();
      this.lastSentPayloadKey = `${this.leftForce},${this.rightForce},${Math.round(this.aimDir)},${Math.round(this.aimElev)}`;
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
     */
    predictTrajectory(frame, heightAtFn) {
      const mine = this.getMyCatapult(frame);
      if (!mine || !mine.alive) return null;

      const speed = this.charging ? this.chargeSpeed : this.lastFireSpeed;
      const dirRad = (this.aimDir * Math.PI) / 180;
      const elevRad = (this.aimElev * Math.PI) / 180;
      const cosE = Math.cos(elevRad);

      let x = mine.pos.x;
      let y = mine.pos.y;
      let z = mine.pos.z + 1.0; // MuzzleHeight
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

        const groundZ = typeof heightAtFn === 'function' ? heightAtFn(x, y) : 0;
        if (z <= groundZ) {
          pts.push({ x, y, z: groundZ });
          return { points: pts, landing: { x, y, z: groundZ }, speed, charging: this.charging };
        }
        pts.push({ x, y, z });
      }
      return { points: pts, landing: pts[pts.length - 1], speed, charging: this.charging };
    }

    mountHUD(parentEl) {
      if (!parentEl) return;
      if (!document.getElementById('slingo-player-hud-style')) {
        const style = document.createElement('style');
        style.id = 'slingo-player-hud-style';
        style.textContent = `
          .player-hud {
            position: absolute; left: 12px; bottom: 12px; z-index: 12;
            width: 310px; background: rgba(15, 23, 42, 0.88);
            border: 1px solid rgba(56, 189, 248, 0.45);
            border-radius: 10px; padding: 10px 12px;
            color: #e2e8f0; font-size: 12px;
            backdrop-filter: blur(8px);
            box-shadow: 0 10px 28px rgba(0,0,0,0.45);
            user-select: none;
          }
          .player-hud.collapsed .ph-body { display: none; }
          .ph-head { display: flex; align-items: center; justify-content: space-between; gap: 6px; }
          .ph-title { font-weight: 700; color: #38bdf8; display: flex; align-items: center; gap: 6px; }
          .ph-dot { width: 8px; height: 8px; border-radius: 50%; background: #64748b; display: inline-block; }
          .ph-dot.on { background: #22c55e; box-shadow: 0 0 8px #22c55e; }
          .ph-actions { display: flex; gap: 4px; }
          .ph-btn {
            background: #1e293b; color: #e2e8f0; border: 1px solid #334155;
            border-radius: 5px; padding: 3px 7px; font-size: 11px; cursor: pointer;
          }
          .ph-btn:hover { background: #334155; }
          .ph-btn.primary { background: #0284c7; border-color: #0284c7; color: #fff; font-weight: 600; }
          .ph-btn.primary:hover { background: #0369a1; }
          .ph-btn.danger { background: #7f1d1d; border-color: #991b1b; color: #fecaca; }
          .ph-body { margin-top: 8px; display: flex; flex-direction: column; gap: 7px; }
          .ph-row { display: flex; justify-content: space-between; align-items: center; gap: 8px; color: #cbd5e1; }
          .ph-bar { height: 7px; background: #0f172a; border-radius: 4px; overflow: hidden; flex: 1; border: 1px solid #334155; }
          .ph-fill { height: 100%; transition: width 0.06s linear; }
          .ph-fill.hp { background: linear-gradient(90deg, #ef4444, #22c55e); }
          .ph-fill.en { background: linear-gradient(90deg, #0284c7, #38bdf8); }
          .ph-fill.charge { background: linear-gradient(90deg, #f59e0b, #ef4444); }
          .ph-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 4px 10px; font-size: 11px; color: #94a3b8; }
          .ph-grid b { color: #f8fafc; font-weight: 600; }
          .ph-help { font-size: 10.5px; color: #94a3b8; line-height: 1.45; border-top: 1px solid #1e293b; padding-top: 6px; }
          .ph-toast { font-size: 11px; color: #38bdf8; min-height: 14px; }
        `;
        document.head.appendChild(style);
      }

      const el = document.createElement('div');
      el.className = 'player-hud';
      parentEl.appendChild(el);
      this._hudRoot = el;
      this._renderHUD();
    }

    _updateChargeBarOnly() {
      if (!this._hudRoot) return;
      const bar = this._hudRoot.querySelector('.ph-charge-fill');
      const lbl = this._hudRoot.querySelector('.ph-charge-lbl');
      const pct = ((this.chargeSpeed - MIN_FIRE_SPEED) / (MAX_FIRE_SPEED - MIN_FIRE_SPEED)) * 100;
      if (bar) bar.style.width = `${clamp(pct, 0, 100).toFixed(0)}%`;
      if (lbl) lbl.textContent = `${this.chargeSpeed.toFixed(0)} m/s`;
    }

    _renderHUD() {
      if (!this._hudRoot) return;
      const gpConnected = this.gamepadIndex !== null;
      const mine = this.getMyCatapult(this.lastSnap);
      const showToast = performance.now() < this.statusMsgUntil ? this.statusMsg : '';
      const chargePct = this.charging
        ? ((this.chargeSpeed - MIN_FIRE_SPEED) / (MAX_FIRE_SPEED - MIN_FIRE_SPEED)) * 100
        : ((this.lastFireSpeed - MIN_FIRE_SPEED) / (MAX_FIRE_SPEED - MIN_FIRE_SPEED)) * 100;

      this._hudRoot.classList.toggle('collapsed', this.hudCollapsed);
      this._hudRoot.innerHTML = `
        <div class="ph-head">
          <div class="ph-title">
            <span class="ph-dot ${gpConnected ? 'on' : ''}"></span>
            <span>${this.playerId ? `驾驶中: ${this.playerName}` : '玩家控制台'}</span>
          </div>
          <div class="ph-actions">
            ${!this.playerId || !this.alive
              ? `<button class="ph-btn primary" data-act="spawn">${this.playerId ? '复活战车' : '+ 加入战车'}</button>`
              : `<button class="ph-btn danger" data-act="leave">退出</button>`}
            <button class="ph-btn" data-act="collapse">${this.hudCollapsed ? '展开' : '收起'}</button>
          </div>
        </div>
        <div class="ph-body">
          <div class="ph-row" style="font-size:11px;">
            <span>手柄: <b style="color:${gpConnected ? '#4ade80' : '#94a3b8'}">${gpConnected ? this.shortGamepadName() : '未连接 (可用键鼠)'}</b>${this.lastButtonText ? ` <span style="color:#38bdf8">[${this.lastButtonText}]</span>` : ''}</span>
          </div>
          ${mine ? `
            <div class="ph-row">
              <span style="width:36px;">HP</span>
              <div class="ph-bar"><div class="ph-fill hp" style="width:${Math.max(0, (mine.life / Math.max(1, mine.max_life)) * 100).toFixed(0)}%"></div></div>
              <span style="width:48px;text-align:right;">${mine.life}/${mine.max_life}</span>
            </div>
            <div class="ph-row">
              <span style="width:36px;">能量</span>
              <div class="ph-bar"><div class="ph-fill en" style="width:${Math.max(0, (mine.energy / Math.max(1, mine.capacity_energy)) * 100).toFixed(0)}%"></div></div>
              <span style="width:48px;text-align:right;">${mine.energy}/${mine.capacity_energy}</span>
            </div>
            <div class="ph-row">
              <span style="width:36px;">${this.charging ? '蓄力' : '初速'}</span>
              <div class="ph-bar"><div class="ph-fill charge ph-charge-fill" style="width:${clamp(chargePct, 0, 100).toFixed(0)}%"></div></div>
              <span class="ph-charge-lbl" style="width:48px;text-align:right;">${(this.charging ? this.chargeSpeed : this.lastFireSpeed).toFixed(0)} m/s</span>
            </div>
            <div class="ph-grid">
              <div>瞄准: <b>${this.aimDir.toFixed(0)}° / 仰${this.aimElev.toFixed(0)}°</b></div>
              <div>轮力: <b>L${this.leftForce} R${this.rightForce}</b></div>
              <div>弹药: <b>石${mine.stone_count} 铅${mine.plumbum_count}</b></div>
              <div>炮膛: <b>${mine.loaded ? (mine.loaded_material === 'plumbum' ? '已装铅弹' : '已装石弹') : '空膛'}</b></div>
            </div>
            <div class="ph-row">
              <button class="ph-btn primary" data-act="fire">🔥 发射</button>
              <button class="ph-btn" data-act="camera">视角: ${this.cameraMode === 'follow' ? '跟随' : '全局'}</button>
              <button class="ph-btn" data-act="drive">模式: ${this.driveMode === 'arcade' ? '街机' : '坦克'}</button>
              <button class="ph-btn" data-act="ammo">弹种: ${this.preferredAmmo === 'plumbum' ? '铅弹' : '石弹'}</button>
            </div>
          ` : `
            <div style="color:#94a3b8;font-size:11px;">点击 <b>+ 加入战车</b>（或按手柄 <b>Start</b>）即可随时投入一辆由你操控的投石车参与战场。</div>
          `}
          ${showToast ? `<div class="ph-toast">${showToast}</div>` : ''}
          <div class="ph-help">
            <b>手柄</b>: 左摇杆驾驶 · 右摇杆瞄准 · <b>RT/RB</b> 轻按快射/长按蓄力 · LB切弹 · A拾取 · Y修复 · Select切视角<br>
            <b>键盘</b>: WASD驾驶 · 方向键瞄准 · <b>空格</b> 轻按快射/长按蓄力 · Q切弹 · F拾取 · R修复 · C切视角
          </div>
        </div>
      `;

      this._hudRoot.querySelectorAll('button[data-act]').forEach((btn) => {
        btn.onclick = () => {
          const act = btn.getAttribute('data-act');
          if (act === 'spawn') this.spawnPlayer();
          else if (act === 'leave') this.leavePlayer();
          else if (act === 'fire') {
            this.enqueueAction({ name: 'fire', speed: Number(this.lastFireSpeed.toFixed(1)), material: this.preferredAmmo, auto_reload: true });
            this.flashStatus(`发射! 初速 ${this.lastFireSpeed.toFixed(0)} m/s`);
          }
          else if (act === 'collapse') { this.hudCollapsed = !this.hudCollapsed; this._renderHUD(); }
          else if (act === 'camera') this.toggleCameraMode();
          else if (act === 'drive') this.toggleDriveMode();
          else if (act === 'ammo') this.toggleAmmoAndReload();
        };
      });
    }
  }

  window.SlingoPlayerController = SlingoPlayerController;
})();
