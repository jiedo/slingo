// Slingo Procedural Realistic Sound Engine (Web Audio API)
// Zero external audio assets required; synthesizes layered physical siege warfare SFX & dynamic wind.
(function (global) {
  'use strict';

  const STORAGE_KEY_ENABLED = 'slingo_sfx_enabled';
  const STORAGE_KEY_VOLUME = 'slingo_sfx_volume';

  function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
  }

  function randRange(lo, hi) {
    return lo + Math.random() * (hi - lo);
  }

  class SlingoAudio {
    constructor() {
      this.ctx = null;
      this.masterGain = null;
      this.dryGain = null;
      this.wetGain = null;
      this.convolver = null;
      this.compressor = null;

      this.whiteBuf = null;
      this.pinkBuf = null;
      this.brownBuf = null;

      // Ambient wind nodes
      this.windGain = null;
      this.windFilter1 = null;
      this.windFilter2 = null;
      this.windLfo = null;
      this.windStarted = false;

      // Preferences
      const savedEnabled = localStorage.getItem(STORAGE_KEY_ENABLED);
      const savedVol = localStorage.getItem(STORAGE_KEY_VOLUME);
      this.enabled = savedEnabled === null ? true : savedEnabled === 'true';
      this.volume = savedVol !== null && Number.isFinite(parseFloat(savedVol))
        ? clamp(parseFloat(savedVol), 0, 1)
        : 0.75;

      // Rate-limiting timestamps (AudioContext time or performance.now)
      this.lastPlayed = Object.create(null);

      // Previous frame state for inferring physical transitions (landings, reloads, repairs, game over)
      this.prevFrameTick = -1;
      this.prevBalls = new Map();     // id -> { in_flight, material, pos }
      this.prevCatapults = new Map(); // name -> { alive, life, loaded }
      this.prevGameOver = false;

      // UI hooks
      this.onStateChange = null;
      this._boundUnlock = () => this.unlock();
      window.addEventListener('pointerdown', this._boundUnlock, { passive: true });
      window.addEventListener('keydown', this._boundUnlock, { passive: true });
    }

    isUnlocked() {
      return !!(this.ctx && this.ctx.state === 'running');
    }

    _notify() {
      if (typeof this.onStateChange === 'function') {
        this.onStateChange({
          enabled: this.enabled,
          volume: this.volume,
          unlocked: this.isUnlocked(),
        });
      }
    }

    _initContext() {
      if (this.ctx) return;
      const AudioCtx = window.AudioContext || window.webkitAudioContext;
      if (!AudioCtx) return;

      const ctx = new AudioCtx();
      this.ctx = ctx;

      // Bus compressor to keep intense multi-impact moments punchy and distortion-free
      this.compressor = ctx.createDynamicsCompressor();
      this.compressor.threshold.value = -14;
      this.compressor.knee.value = 18;
      this.compressor.ratio.value = 5;
      this.compressor.attack.value = 0.003;
      this.compressor.release.value = 0.18;

      this.masterGain = ctx.createGain();
      this.masterGain.gain.value = this.enabled ? this.volume : 0;

      // Dry + subtle open-air canyon reverb send
      this.dryGain = ctx.createGain();
      this.dryGain.gain.value = 0.88;

      this.wetGain = ctx.createGain();
      this.wetGain.gain.value = 0.22;

      this.convolver = ctx.createConvolver();
      this.convolver.buffer = this._createOutdoorIR(ctx, 1.35, 2.8);

      this.dryGain.connect(this.compressor);
      this.wetGain.connect(this.convolver);
      this.convolver.connect(this.compressor);
      this.compressor.connect(this.masterGain);
      this.masterGain.connect(ctx.destination);

      // Pre-generate noise buffers
      this.whiteBuf = this._createWhiteNoise(ctx, 2.0);
      this.pinkBuf = this._createPinkNoise(ctx, 3.0);
      this.brownBuf = this._createBrownNoise(ctx, 3.0);

      this._initAmbientWind();
    }

    _createWhiteNoise(ctx, durationSec) {
      const len = Math.floor(ctx.sampleRate * durationSec);
      const buf = ctx.createBuffer(1, len, ctx.sampleRate);
      const data = buf.getChannelData(0);
      for (let i = 0; i < len; i++) {
        data[i] = Math.random() * 2 - 1;
      }
      return buf;
    }

    _createPinkNoise(ctx, durationSec) {
      const len = Math.floor(ctx.sampleRate * durationSec);
      const buf = ctx.createBuffer(1, len, ctx.sampleRate);
      const data = buf.getChannelData(0);
      let b0 = 0, b1 = 0, b2 = 0, b3 = 0, b4 = 0, b5 = 0, b6 = 0;
      for (let i = 0; i < len; i++) {
        const w = Math.random() * 2 - 1;
        b0 = 0.99886 * b0 + w * 0.0555179;
        b1 = 0.99332 * b1 + w * 0.0750759;
        b2 = 0.96900 * b2 + w * 0.1538520;
        b3 = 0.86650 * b3 + w * 0.3104856;
        b4 = 0.55000 * b4 + w * 0.5329522;
        b5 = -0.7616 * b5 - w * 0.0168980;
        data[i] = (b0 + b1 + b2 + b3 + b4 + b5 + b6 + w * 0.5362) * 0.11;
        b6 = w * 0.115926;
      }
      return buf;
    }

    _createBrownNoise(ctx, durationSec) {
      const len = Math.floor(ctx.sampleRate * durationSec);
      const buf = ctx.createBuffer(1, len, ctx.sampleRate);
      const data = buf.getChannelData(0);
      let lastOut = 0;
      for (let i = 0; i < len; i++) {
        const w = Math.random() * 2 - 1;
        lastOut = (lastOut + 0.02 * w) / 1.02;
        data[i] = clamp(lastOut * 3.5, -1, 1);
      }
      return buf;
    }

    // Procedural outdoor battlefield impulse response (early ground reflection + warm airy tail)
    _createOutdoorIR(ctx, durationSec, decay) {
      const rate = ctx.sampleRate;
      const len = Math.floor(rate * durationSec);
      const buf = ctx.createBuffer(2, len, rate);
      for (let ch = 0; ch < 2; ch++) {
        const data = buf.getChannelData(ch);
        let lp = 0;
        for (let i = 0; i < len; i++) {
          const t = i / len;
          const env = Math.pow(1 - t, decay);
          const n = (Math.random() * 2 - 1) * env;
          // Gentle low-pass darkening over time (air absorption)
          const alpha = 0.18 + (1 - t) * 0.35;
          lp += alpha * (n - lp);
          data[i] = lp * 0.6;
        }
      }
      return buf;
    }

    _initAmbientWind() {
      if (!this.ctx || this.windStarted) return;
      const ctx = this.ctx;

      const src = ctx.createBufferSource();
      src.buffer = this.pinkBuf;
      src.loop = true;

      // Primary low wind howl
      this.windFilter1 = ctx.createBiquadFilter();
      this.windFilter1.type = 'bandpass';
      this.windFilter1.frequency.value = 260;
      this.windFilter1.Q.value = 1.6;

      // Secondary airy gust whistle
      this.windFilter2 = ctx.createBiquadFilter();
      this.windFilter2.type = 'bandpass';
      this.windFilter2.frequency.value = 680;
      this.windFilter2.Q.value = 2.4;

      // Slow organic gust LFO
      this.windLfo = ctx.createOscillator();
      this.windLfo.type = 'sine';
      this.windLfo.frequency.value = 0.19;
      const lfoGain = ctx.createGain();
      lfoGain.gain.value = 95;
      this.windLfo.connect(lfoGain);
      lfoGain.connect(this.windFilter1.frequency);

      const g1 = ctx.createGain();
      g1.gain.value = 0.75;
      const g2 = ctx.createGain();
      g2.gain.value = 0.32;

      this.windGain = ctx.createGain();
      this.windGain.gain.value = 0.0;

      src.connect(this.windFilter1);
      src.connect(this.windFilter2);
      this.windFilter1.connect(g1);
      this.windFilter2.connect(g2);
      g1.connect(this.windGain);
      g2.connect(this.windGain);
      this.windGain.connect(this.dryGain);

      src.start();
      this.windLfo.start();
      this.windStarted = true;
    }

    unlock() {
      this._initContext();
      if (!this.ctx) return;
      if (this.ctx.state === 'suspended') {
        this.ctx.resume().then(() => {
          this._notify();
        }).catch(() => {});
      } else {
        this._notify();
      }
    }

    setEnabled(flag) {
      this.enabled = !!flag;
      localStorage.setItem(STORAGE_KEY_ENABLED, String(this.enabled));
      if (this.enabled) {
        this.unlock();
      }
      if (this.masterGain && this.ctx) {
        const now = this.ctx.currentTime;
        this.masterGain.gain.setTargetAtTime(this.enabled ? this.volume : 0, now, 0.025);
      }
      if (!this.enabled) {
        this.setWindSpeed(0);
      }
      this._notify();
    }

    toggle() {
      if (this.enabled && !this.isUnlocked()) {
        // First click when enabled-but-locked just unlocks audio instead of muting
        this.unlock();
        return;
      }
      this.setEnabled(!this.enabled);
    }

    setVolume(v) {
      this.volume = clamp(Number(v) || 0, 0, 1);
      localStorage.setItem(STORAGE_KEY_VOLUME, String(this.volume));
      if (this.volume > 0 && !this.enabled) {
        this.enabled = true;
        localStorage.setItem(STORAGE_KEY_ENABLED, 'true');
        this.unlock();
      }
      if (this.masterGain && this.ctx) {
        this.masterGain.gain.setTargetAtTime(this.enabled ? this.volume : 0, this.ctx.currentTime, 0.02);
      }
      this._notify();
    }

    resetState() {
      this.prevFrameTick = -1;
      this.prevBalls.clear();
      this.prevCatapults.clear();
      this.prevGameOver = false;
      this.setWindSpeed(0);
    }

    setPaused(flag) {
      this.paused = !!flag;
      if (this.paused) {
        this.setWindSpeed(0);
        if (this.ctx && this.ctx.state === 'running') {
          this.ctx.suspend().catch(() => {});
        }
      } else {
        if (this.enabled && this.ctx && this.ctx.state === 'suspended') {
          this.ctx.resume().catch(() => {});
        }
      }
    }

    setWindSpeed(speedMs) {
      if (this.paused || !this.ctx || !this.windGain || !this.enabled || !this.isUnlocked()) {
        if (this.windGain && this.ctx) {
          this.windGain.gain.setTargetAtTime(0, this.ctx.currentTime, 0.15);
        }
        return;
      }
      const now = this.ctx.currentTime;
      const norm = clamp((speedMs || 0) / 14.0, 0, 1);
      const targetGain = norm > 0.02 ? (0.015 + Math.pow(norm, 1.35) * 0.11) : 0;
      this.windGain.gain.setTargetAtTime(targetGain, now, 0.25);
      this.windFilter1.frequency.setTargetAtTime(190 + norm * 240, now, 0.25);
      this.windFilter2.frequency.setTargetAtTime(520 + norm * 620, now, 0.25);
    }

    _canPlay(key, minGapMs) {
      if (this.paused || !this.enabled || !this.isUnlocked()) return false;
      const now = performance.now();
      const prev = this.lastPlayed[key] || 0;
      if (now - prev < minGapMs) return false;
      this.lastPlayed[key] = now;
      return true;
    }

    // Create a spatial output node (pan + distance attenuation + subtle far lowpass)
    _createSpatialBus(spatial, wetAmount) {
      const ctx = this.ctx;
      const pan = clamp(spatial && Number.isFinite(spatial.pan) ? spatial.pan : 0, -0.92, 0.92);
      const distGain = clamp(spatial && Number.isFinite(spatial.gain) ? spatial.gain : 1.0, 0.12, 1.0);

      const input = ctx.createGain();
      input.gain.value = distGain;

      let tail = input;
      // Subtle air absorption for distant sounds
      if (distGain < 0.78) {
        const airLP = ctx.createBiquadFilter();
        airLP.type = 'lowpass';
        airLP.frequency.value = 2600 + distGain * 14000;
        input.connect(airLP);
        tail = airLP;
      }

      if (typeof ctx.createStereoPanner === 'function') {
        const panner = ctx.createStereoPanner();
        panner.pan.value = pan;
        tail.connect(panner);
        tail = panner;
      }

      tail.connect(this.dryGain);
      if (wetAmount && wetAmount > 0) {
        const send = ctx.createGain();
        send.gain.value = wetAmount;
        tail.connect(send);
        send.connect(this.wetGain);
      }
      return input;
    }

    _playNoise(bus, buffer, opts) {
      const ctx = this.ctx;
      const t = opts.startTime || ctx.currentTime;
      const dur = opts.duration || 0.2;

      const src = ctx.createBufferSource();
      src.buffer = buffer;
      src.playbackRate.value = opts.rate || 1.0;

      let node = src;
      if (opts.filterType) {
        const flt = ctx.createBiquadFilter();
        flt.type = opts.filterType;
        flt.frequency.setValueAtTime(opts.freqStart || 1000, t);
        if (opts.freqEnd && opts.freqEnd !== opts.freqStart) {
          flt.frequency.exponentialRampToValueAtTime(Math.max(20, opts.freqEnd), t + dur);
        }
        if (opts.Q) flt.Q.value = opts.Q;
        node.connect(flt);
        node = flt;
      }

      const g = ctx.createGain();
      const atk = opts.attack || 0.004;
      const peak = opts.gain || 0.3;
      g.gain.setValueAtTime(0.0001, t);
      g.gain.linearRampToValueAtTime(peak, t + atk);
      g.gain.exponentialRampToValueAtTime(0.0001, t + dur);

      node.connect(g);
      g.connect(bus);

      const maxOffset = Math.max(0, buffer.duration - dur - 0.05);
      const offset = maxOffset > 0 ? Math.random() * maxOffset : 0;
      src.start(t, offset, dur + 0.04);
    }

    _playOsc(bus, opts) {
      const ctx = this.ctx;
      const t = opts.startTime || ctx.currentTime;
      const dur = opts.duration || 0.15;

      const osc = ctx.createOscillator();
      osc.type = opts.type || 'sine';
      osc.frequency.setValueAtTime(opts.freqStart || 220, t);
      if (opts.freqEnd && opts.freqEnd !== opts.freqStart) {
        osc.frequency.exponentialRampToValueAtTime(Math.max(15, opts.freqEnd), t + dur);
      }

      let node = osc;
      if (opts.filterFreq) {
        const flt = ctx.createBiquadFilter();
        flt.type = opts.filterType || 'lowpass';
        flt.frequency.setValueAtTime(opts.filterFreq, t);
        node.connect(flt);
        node = flt;
      }

      const g = ctx.createGain();
      const atk = opts.attack || 0.003;
      const peak = opts.gain || 0.25;
      g.gain.setValueAtTime(0.0001, t);
      g.gain.linearRampToValueAtTime(peak, t + atk);
      g.gain.exponentialRampToValueAtTime(0.0001, t + dur);

      node.connect(g);
      g.connect(bus);
      osc.start(t);
      osc.stop(t + dur + 0.03);
    }

    // 1. Catapult Launch (timber slam + sling whip + projectile whoosh)
    playFire(material, spatial) {
      if (!this._canPlay('fire', 55)) return;
      const t = this.ctx.currentTime;
      const isPb = material === 'plumbum';
      const pitch = randRange(0.92, 1.09);
      const bus = this._createSpatialBus(spatial, 0.35);

      // Layer A: Heavy wooden throwing arm slamming the crossbar
      this._playOsc(bus, {
        type: 'triangle',
        freqStart: (isPb ? 128 : 148) * pitch,
        freqEnd: 42 * pitch,
        duration: 0.11,
        attack: 0.002,
        gain: 0.36,
        startTime: t,
      });
      this._playNoise(bus, this.pinkBuf, {
        filterType: 'bandpass',
        freqStart: 920 * pitch,
        freqEnd: 340 * pitch,
        Q: 1.8,
        duration: 0.095,
        attack: 0.002,
        gain: 0.42,
        startTime: t,
      });

      // Layer B: Rope & sling whip transient
      this._playNoise(bus, this.whiteBuf, {
        filterType: 'bandpass',
        freqStart: 480 * pitch,
        freqEnd: 2200 * pitch,
        Q: 2.2,
        duration: 0.13,
        attack: 0.015,
        gain: 0.16,
        startTime: t + 0.01,
      });

      // Layer C: Projectile air departure whoosh
      this._playNoise(bus, this.pinkBuf, {
        filterType: 'bandpass',
        freqStart: (isPb ? 620 : 940) * pitch,
        freqEnd: (isPb ? 180 : 280) * pitch,
        Q: 1.3,
        duration: isPb ? 0.28 : 0.23,
        attack: 0.025,
        gain: isPb ? 0.26 : 0.22,
        startTime: t + 0.02,
      });
    }

    // 2. Projectile Hit Catapult (kinetic punch + armor crunch + material signature)
    playHit(material, damage, spatial) {
      if (!this._canPlay('hit', 45)) return;
      const t = this.ctx.currentTime;
      const isPb = material === 'plumbum';
      const intensity = clamp(0.58 + (damage || 20) / 48, 0.55, 1.35);
      const pitch = randRange(0.9, 1.1);
      const bus = this._createSpatialBus(spatial, 0.55);

      // Sub kinetic punch
      this._playOsc(bus, {
        type: 'sine',
        freqStart: 135 * pitch,
        freqEnd: 28,
        duration: 0.22,
        attack: 0.002,
        gain: 0.52 * intensity,
        startTime: t,
      });

      // Armor/timber crunch burst
      this._playNoise(bus, this.brownBuf, {
        filterType: 'lowpass',
        freqStart: 1800 * pitch,
        freqEnd: 220,
        duration: 0.24,
        attack: 0.002,
        gain: 0.48 * intensity,
        startTime: t,
      });
      this._playNoise(bus, this.whiteBuf, {
        filterType: 'bandpass',
        freqStart: 2200 * pitch,
        freqEnd: 650,
        Q: 1.1,
        duration: 0.12,
        attack: 0.002,
        gain: 0.28 * intensity,
        startTime: t,
      });

      if (isPb) {
        // Metallic iron armor clang partials
        const freqs = [285, 472, 820, 1290];
        freqs.forEach((f, idx) => {
          this._playOsc(bus, {
            type: idx % 2 === 0 ? 'triangle' : 'sine',
            freqStart: f * pitch,
            freqEnd: f * pitch * 0.94,
            duration: 0.28 - idx * 0.04,
            attack: 0.002,
            gain: (0.14 / (idx + 1)) * intensity,
            startTime: t,
          });
        });
      } else {
        // Stone impact fracture + debris ticks
        for (let i = 0; i < 4; i++) {
          const dt = 0.03 + i * randRange(0.025, 0.048);
          this._playNoise(bus, this.whiteBuf, {
            filterType: 'bandpass',
            freqStart: randRange(1800, 4200),
            freqEnd: randRange(900, 1800),
            Q: 3.0,
            duration: 0.035,
            attack: 0.001,
            gain: 0.14 * intensity * (1 - i * 0.18),
            startTime: t + dt,
          });
        }
      }
    }

    // 3. Catapult Destroyed (massive boom + splintering wood + collapsing wreckage)
    playDestroy(spatial) {
      if (!this._canPlay('destroy', 120)) return;
      const t = this.ctx.currentTime;
      const pitch = randRange(0.92, 1.06);
      const bus = this._createSpatialBus(spatial, 0.85);

      // Deep shockwave sub drop
      this._playOsc(bus, {
        type: 'sine',
        freqStart: 112 * pitch,
        freqEnd: 20,
        duration: 0.62,
        attack: 0.004,
        gain: 0.72,
        startTime: t,
      });

      // Explosive roar (brown + pink noise)
      this._playNoise(bus, this.brownBuf, {
        filterType: 'lowpass',
        freqStart: 620,
        freqEnd: 65,
        duration: 0.95,
        attack: 0.006,
        gain: 0.78,
        startTime: t,
      });
      this._playNoise(bus, this.pinkBuf, {
        filterType: 'bandpass',
        freqStart: 1450,
        freqEnd: 180,
        Q: 0.8,
        duration: 0.55,
        attack: 0.004,
        gain: 0.45,
        startTime: t,
      });

      // Splintering timber cracks & tumbling debris
      for (let i = 0; i < 6; i++) {
        const dt = 0.04 + i * randRange(0.055, 0.095);
        this._playNoise(bus, this.whiteBuf, {
          filterType: 'bandpass',
          freqStart: randRange(1100, 3200),
          freqEnd: randRange(400, 1100),
          Q: 2.4,
          duration: randRange(0.04, 0.085),
          attack: 0.002,
          gain: randRange(0.12, 0.24) * (1 - i * 0.1),
          startTime: t + dt,
        });
      }

      // Metallic wreckage clang
      [215, 368, 610].forEach((f, idx) => {
        this._playOsc(bus, {
          type: 'triangle',
          freqStart: f * pitch,
          freqEnd: f * pitch * 0.88,
          duration: 0.42,
          attack: 0.004,
          gain: 0.11 / (idx + 1),
          startTime: t + 0.06,
        });
      });
    }

    // 4. Mid-air Stone Shatter (stone vs stone / plumbum shattering stone)
    playShatter(detail, spatial) {
      if (!this._canPlay('shatter', 50)) return;
      const t = this.ctx.currentTime;
      const pitch = randRange(0.9, 1.12);
      const bus = this._createSpatialBus(spatial, 0.48);

      // Sharp rock fracture crack
      this._playNoise(bus, this.whiteBuf, {
        filterType: 'highpass',
        freqStart: 1200 * pitch,
        freqEnd: 2400 * pitch,
        duration: 0.065,
        attack: 0.001,
        gain: 0.38,
        startTime: t,
      });
      this._playOsc(bus, {
        type: 'triangle',
        freqStart: 920 * pitch,
        freqEnd: 260 * pitch,
        duration: 0.06,
        attack: 0.001,
        gain: 0.22,
        startTime: t,
      });

      // If plumbum shattered stone, add metallic deflection ping
      if (detail && detail.includes('plumbum')) {
        this._playOsc(bus, {
          type: 'sine',
          freqStart: 1480 * pitch,
          freqEnd: 920 * pitch,
          duration: 0.18,
          attack: 0.002,
          gain: 0.16,
          startTime: t,
        });
      }

      // Cascading stone shards
      for (let i = 0; i < 6; i++) {
        const dt = 0.025 + i * randRange(0.02, 0.042);
        this._playNoise(bus, this.whiteBuf, {
          filterType: 'bandpass',
          freqStart: randRange(2400, 5600),
          freqEnd: randRange(1200, 2600),
          Q: 3.5,
          duration: 0.026,
          attack: 0.001,
          gain: 0.15 * (1 - i * 0.12),
          startTime: t + dt,
        });
      }
    }

    // 5. Mid-air Plumbum vs Plumbum Elastic Bounce (heavy steel/lead clang + ricochet)
    playBounce(spatial) {
      if (!this._canPlay('bounce', 50)) return;
      const t = this.ctx.currentTime;
      const pitch = randRange(0.93, 1.08);
      const bus = this._createSpatialBus(spatial, 0.5);

      // Anvil-like inharmonic metallic partials
      const partials = [760, 1340, 2180, 3450];
      partials.forEach((f, idx) => {
        this._playOsc(bus, {
          type: idx === 0 ? 'triangle' : 'sine',
          freqStart: f * pitch,
          freqEnd: f * pitch * 0.985,
          duration: 0.34 - idx * 0.05,
          attack: 0.001,
          gain: 0.20 / (idx + 1),
          startTime: t,
        });
      });

      // Crisp metallic impact transient
      this._playNoise(bus, this.whiteBuf, {
        filterType: 'bandpass',
        freqStart: 3600 * pitch,
        freqEnd: 1600,
        Q: 2.0,
        duration: 0.035,
        attack: 0.001,
        gain: 0.24,
        startTime: t,
      });

      // Subtle ricochet whine
      this._playOsc(bus, {
        type: 'sine',
        freqStart: 1950 * pitch,
        freqEnd: 880 * pitch,
        duration: 0.22,
        attack: 0.008,
        gain: 0.08,
        startTime: t + 0.01,
      });
    }

    // 6. Ground Impact (ball landing on dirt/hills)
    playGroundImpact(material, spatial) {
      if (!this._canPlay('ground_impact', 65)) return;
      const t = this.ctx.currentTime;
      const isPb = material === 'plumbum';
      const pitch = randRange(0.88, 1.12);
      const bus = this._createSpatialBus(spatial, 0.22);

      // Dull earth thud
      this._playOsc(bus, {
        type: 'sine',
        freqStart: (isPb ? 78 : 96) * pitch,
        freqEnd: 26,
        duration: isPb ? 0.15 : 0.11,
        attack: 0.003,
        gain: isPb ? 0.26 : 0.18,
        startTime: t,
      });
      this._playNoise(bus, this.brownBuf, {
        filterType: 'lowpass',
        freqStart: isPb ? 310 : 480,
        freqEnd: 65,
        duration: isPb ? 0.16 : 0.12,
        attack: 0.003,
        gain: isPb ? 0.28 : 0.21,
        startTime: t,
      });

      if (!isPb) {
        // Pebble skitter for stone
        this._playNoise(bus, this.pinkBuf, {
          filterType: 'bandpass',
          freqStart: 2200,
          freqEnd: 900,
          Q: 2.2,
          duration: 0.06,
          attack: 0.005,
          gain: 0.09,
          startTime: t + 0.03,
        });
      }
    }

    // 7. Energy Pack Pickup (warm harmonic power surge)
    playPickupEnergy(spatial) {
      if (!this._canPlay('pickup_energy', 80)) return;
      const t = this.ctx.currentTime;
      const bus = this._createSpatialBus(spatial, 0.42);

      const notes = [440, 554.37, 659.25, 880]; // A major warm arpeggio
      notes.forEach((f, idx) => {
        this._playOsc(bus, {
          type: 'sine',
          freqStart: f,
          freqEnd: f * 1.01,
          duration: 0.24,
          attack: 0.008,
          gain: 0.11,
          startTime: t + idx * 0.045,
        });
      });
    }

    // 7b. Ammo Pack Pickup (crisp metallic crate clink + bright confirmation chime)
    playPickupAmmo(spatial) {
      if (!this._canPlay('pickup_ammo', 80)) return;
      const t = this.ctx.currentTime;
      const bus = this._createSpatialBus(spatial, 0.44);

      const notes = [392.0, 523.25, 659.25]; // G-C-E crisp tactical triad
      notes.forEach((f, idx) => {
        this._playOsc(bus, {
          type: 'triangle',
          freqStart: f,
          freqEnd: f * 1.005,
          duration: 0.18,
          attack: 0.005,
          gain: 0.14,
          startTime: t + idx * 0.04,
        });
      });
    }

    // 8. Mechanical Reload (subtle wooden winch ratchet + ball clunk)
    playReload(spatial) {
      if (!this._canPlay('reload', 160)) return;
      const t = this.ctx.currentTime;
      const pitch = randRange(0.92, 1.08);
      const bus = this._createSpatialBus(spatial, 0.12);

      // Two soft wooden ratchet clicks
      for (let i = 0; i < 2; i++) {
        this._playNoise(bus, this.pinkBuf, {
          filterType: 'bandpass',
          freqStart: 1350 * pitch,
          freqEnd: 700,
          Q: 4.0,
          duration: 0.022,
          attack: 0.001,
          gain: 0.09,
          startTime: t + i * 0.042,
        });
      }
      // Ball seating thump
      this._playOsc(bus, {
        type: 'triangle',
        freqStart: 155 * pitch,
        freqEnd: 72,
        duration: 0.055,
        attack: 0.002,
        gain: 0.08,
        startTime: t + 0.09,
      });
    }

    // 9. Catapult Repair (subtle metallic hammer taps)
    playRepair(spatial) {
      if (!this._canPlay('repair', 240)) return;
      const t = this.ctx.currentTime;
      const bus = this._createSpatialBus(spatial, 0.2);

      for (let i = 0; i < 2; i++) {
        const dt = i * 0.09;
        this._playOsc(bus, {
          type: 'triangle',
          freqStart: (680 + i * 90),
          freqEnd: (640 + i * 90),
          duration: 0.08,
          attack: 0.001,
          gain: 0.08,
          startTime: t + dt,
        });
        this._playOsc(bus, {
          type: 'sine',
          freqStart: 1420 + i * 130,
          freqEnd: 1360 + i * 130,
          duration: 0.06,
          attack: 0.001,
          gain: 0.045,
          startTime: t + dt,
        });
      }
    }

    // 10. Victory / Match Over Brass War Horn
    playVictory() {
      if (!this._canPlay('victory', 1000)) return;
      const t = this.ctx.currentTime;
      const bus = this._createSpatialBus({ pan: 0, gain: 0.95 }, 0.7);

      // Resonant medieval brass fifth chord (D3 + A3 + D4)
      const freqs = [146.83, 220.0, 293.66];
      freqs.forEach((f, idx) => {
        this._playOsc(bus, {
          type: idx === 0 ? 'sawtooth' : 'triangle',
          freqStart: f * 0.99,
          freqEnd: f,
          filterType: 'lowpass',
          filterFreq: 680 + idx * 240,
          duration: 1.45,
          attack: 0.14,
          gain: idx === 0 ? 0.16 : 0.11,
          startTime: t,
        });
      });
    }

    // Process one newly advanced simulation frame
    // spatialFn(pos) -> { pan: -1..1, gain: 0..1 }
    processFrame(frame, opts) {
      if (!frame) return;
      const playing = opts && opts.playing !== undefined ? opts.playing : true;
      const speed = opts && opts.speed ? opts.speed : 1;
      const spatialFn = (opts && typeof opts.spatialFn === 'function')
        ? opts.spatialFn
        : (pos) => {
            const half = frame.arena_half_size || 100;
            return { pan: clamp((pos && pos.x ? pos.x : 0) / half, -0.85, 0.85), gain: 1.0 };
          };

      // Update ambient wind smoothly
      if (playing && !frame.game_over && frame.wind) {
        const ws = Math.hypot(frame.wind.x || 0, frame.wind.y || 0);
        this.setWindSpeed(ws);
      } else {
        this.setWindSpeed(0);
      }

      // Detect sequential forward progression (avoid playing audio flood during scrubber jumps)
      const isSequential = this.prevFrameTick >= 0 &&
        frame.tick > this.prevFrameTick &&
        (frame.tick - this.prevFrameTick) <= Math.max(3, Math.ceil(speed * 2));

      if (isSequential && playing && speed <= 4 && this.enabled && this.isUnlocked()) {
        const hitPositions = [];
        let hasLandEvent = false;

        // Explicit frame events
        for (const ev of frame.events || []) {
          const sp = spatialFn(ev.pos);
          switch (ev.type) {
            case 'fire':
              this.playFire(ev.detail, sp);
              break;
            case 'hit':
              hitPositions.push(ev.pos);
              this.playHit(ev.detail, ev.damage, sp);
              break;
            case 'destroy':
              this.playDestroy(sp);
              break;
            case 'shatter':
              this.playShatter(ev.detail, sp);
              break;
            case 'bounce':
              this.playBounce(sp);
              break;
            case 'land':
              hasLandEvent = true;
              this.playGroundImpact(ev.detail, sp);
              break;
            case 'pickup_energy':
              this.playPickupEnergy(sp);
              break;
            case 'pickup_ammo':
              this.playPickupAmmo(sp);
              break;
            default:
              break;
          }
        }

        // Inferred event 1 (fallback for older recordings without explicit 'land' events)
        if (!hasLandEvent) {
          for (const b of frame.balls || []) {
            const prevB = this.prevBalls.get(b.id);
            if (prevB && prevB.in_flight && !b.in_flight) {
              const nearHit = hitPositions.some((hp) =>
                hp && Math.hypot((hp.x || 0) - (b.pos.x || 0), (hp.y || 0) - (b.pos.y || 0)) < 4.5
              );
              if (!nearHit) {
                this.playGroundImpact(b.material, spatialFn(b.pos));
              }
            }
          }
        }

        // Inferred event 2 & 3: Catapult reload / repair
        for (const c of frame.catapults || []) {
          const prevC = this.prevCatapults.get(c.name);
          if (!prevC || !c.alive) continue;
          if (!prevC.loaded && c.loaded) {
            this.playReload(spatialFn(c.pos));
          }
          if (c.life > prevC.life) {
            this.playRepair(spatialFn(c.pos));
          }
        }

        // Inferred event 4: Match over brass horn
        if (!this.prevGameOver && frame.game_over) {
          this.playVictory();
        }
      }

      // Snapshot current state for next tick diffing
      this.prevFrameTick = frame.tick;
      this.prevGameOver = !!frame.game_over;

      this.prevBalls.clear();
      for (const b of frame.balls || []) {
        this.prevBalls.set(b.id, { in_flight: !!b.in_flight, material: b.material });
      }
      this.prevCatapults.clear();
      for (const c of frame.catapults || []) {
        this.prevCatapults.set(c.name, { alive: !!c.alive, life: c.life, loaded: !!c.loaded });
      }
    }

    // Helper to bind standard header toggle button + volume slider
    bindUI(btnEl, sliderEl) {
      const syncUI = () => {
        if (btnEl) {
          if (!this.enabled || this.volume === 0) {
            btnEl.textContent = '🔇 静音';
            btnEl.classList.remove('sfx-active');
            btnEl.title = '点击开启对战音效';
          } else if (!this.isUnlocked()) {
            btnEl.textContent = '🔊 开启音效';
            btnEl.classList.remove('sfx-active');
            btnEl.title = '点击激活浏览器音频播放';
          } else {
            btnEl.textContent = '🔊 音效';
            btnEl.classList.add('sfx-active');
            btnEl.title = '点击静音 (快捷键 M)';
          }
        }
        if (sliderEl) {
          sliderEl.value = String(Math.round(this.volume * 100));
        }
      };

      this.onStateChange = syncUI;
      syncUI();

      if (btnEl) {
        btnEl.addEventListener('click', (e) => {
          e.stopPropagation();
          this.toggle();
        });
      }
      if (sliderEl) {
        sliderEl.addEventListener('input', (e) => {
          this.setVolume(parseFloat(e.target.value) / 100);
        });
      }
    }
  }

  global.SlingoAudio = SlingoAudio;
})(window);
