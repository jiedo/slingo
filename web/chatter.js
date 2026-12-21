// Slingo Battlefield Radio & Tank Chatter Plugin (Pure Frontend Observer + Interactive Comms)
// Zero intrusion into core simulation; consumes FrameSnapshots & optional /api/comms/* proxy.
(function (global) {
  'use strict';

  const STORAGE_MODE = 'slingo_chatter_mode';
  const STORAGE_LANG = 'slingo_chatter_lang';
  const STORAGE_OPEN = 'slingo_chatter_panel_open';
  const MODES = ['voice', 'text', 'off'];
  const LANGS = ['en', 'zh'];
  const MODE_LABELS = { voice: '📻 电台: 语音', text: '💬 电台: 字幕', off: '🔇 电台: 关' };

  const PRIORITY = {
    live: 4,
    death: 3,
    victory: 3,
    lava: 3,
    intercept: 3,
    bounce: 3,
    hit: 2,
    hurt: 2,
    lowhp: 2,
    energy: 2,
    repair: 2,
    nearmiss: 2,
    buddyDeath: 1,
    fire: 1,
    taunt: 1,
  };

  const BUNKER_PRIORITY = {
    bunker_destroyed: 4,
    core_critical: 3,
    core_warn: 3,
    breach: 3,
    kill: 3,
    intruder: 2,
    turret_lost: 2,
    laser: 2,
    online: 2,
    mortar: 1,
    intercept: 1,
    fire: 1,
    under_attack: 1,
    ambient: 1,
  };

  function clamp(v, lo, hi) {
    return Math.max(lo, Math.min(hi, v));
  }

  function escapeHtml(s) {
    return String(s ?? '').replace(/[&<>"']/g, (c) => (
      { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]
    ));
  }

  function injectStyles() {
    if (document.getElementById('slingo-chatter-css')) return;
    const style = document.createElement('style');
    style.id = 'slingo-chatter-css';
    style.textContent = `
      .slingo-talk-layer {
        position: absolute;
        inset: 0;
        pointer-events: none;
        z-index: 42;
        overflow: hidden;
      }
      .slingo-subtitle-bar {
        position: absolute;
        left: 50%;
        bottom: 26px;
        transform: translateX(-50%);
        max-width: min(1040px, calc(100% - 48px));
        pointer-events: none;
        z-index: 45;
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 10px;
      }
      .slingo-sub-item {
        padding: 12px 24px;
        border-radius: 14px;
        background: rgba(15, 23, 42, 0.88);
        border: 1px solid rgba(148, 163, 184, 0.38);
        box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
        color: #f8fafc;
        font-size: 24px;
        font-weight: 500;
        line-height: 1.45;
        text-align: center;
        text-shadow: 0 1px 3px rgba(0, 0, 0, 0.65);
        backdrop-filter: blur(8px);
        transition: opacity 0.25s ease;
      }
      :fullscreen .slingo-sub-item,
      :-webkit-full-screen .slingo-sub-item,
      .pseudo-fullscreen .slingo-sub-item {
        font-size: 28px;
        padding: 14px 28px;
      }
      .slingo-sub-item.live {
        border-color: rgba(56, 189, 248, 0.78);
      }
      .slingo-sub-item.bunker {
        border-color: rgba(239, 68, 68, 0.72);
        background: rgba(30, 15, 22, 0.90);
      }
      .slingo-sub-item b {
        margin-right: 10px;
        font-weight: 700;
      }
      .slingo-talk-bubble {
        position: absolute;
        left: 0;
        top: 0;
        max-width: 380px;
        padding: 10px 15px;
        border-radius: 12px;
        background: rgba(15, 23, 42, 0.90);
        border: 1px solid rgba(148, 163, 184, 0.4);
        box-shadow: 0 8px 22px rgba(0, 0, 0, 0.48);
        color: #f8fafc;
        font-size: 18px;
        line-height: 1.45;
        backdrop-filter: blur(6px);
        will-change: transform, opacity;
        transition: opacity 0.12s linear;
      }
      :fullscreen .slingo-talk-bubble,
      :-webkit-full-screen .slingo-talk-bubble,
      .pseudo-fullscreen .slingo-talk-bubble {
        max-width: 440px;
        font-size: 20px;
        padding: 11px 17px;
      }
      .slingo-talk-bubble.live {
        border-color: rgba(56, 189, 248, 0.78);
        box-shadow: 0 8px 24px rgba(56, 189, 248, 0.28);
        background: rgba(15, 23, 42, 0.95);
      }
      .slingo-talk-bubble.bunker {
        border-color: rgba(239, 68, 68, 0.72);
        box-shadow: 0 8px 24px rgba(239, 68, 68, 0.22);
        background: rgba(30, 15, 22, 0.92);
      }
      .slingo-talk-bubble .stb-badge.bunker {
        background: rgba(239, 68, 68, 0.22);
        color: #fca5a5;
      }
      .slingo-talk-bubble.offscreen {
        opacity: 0.82;
        border-style: dashed;
      }
      .slingo-talk-bubble .stb-head {
        display: flex;
        align-items: center;
        gap: 7px;
        font-size: 15px;
        font-weight: 700;
        margin-bottom: 4px;
        letter-spacing: 0.02em;
      }
      :fullscreen .slingo-talk-bubble .stb-head,
      :-webkit-full-screen .slingo-talk-bubble .stb-head,
      .pseudo-fullscreen .slingo-talk-bubble .stb-head {
        font-size: 17px;
      }
      .slingo-talk-bubble .stb-badge {
        font-size: 13px;
        padding: 1px 6px;
        border-radius: 4px;
        background: rgba(56, 189, 248, 0.18);
        color: #7dd3fc;
        font-weight: 600;
      }
      .slingo-talk-bubble .stb-text {
        display: block;
        word-break: break-word;
      }

      .slingo-radio-panel {
        position: absolute;
        left: 14px;
        bottom: 18px;
        width: 390px;
        max-width: calc(100% - 28px);
        background: rgba(15, 23, 42, 0.90);
        border: 1px solid rgba(56, 189, 248, 0.32);
        border-radius: 12px;
        box-shadow: 0 12px 32px rgba(0, 0, 0, 0.48);
        color: #e2e8f0;
        font-size: 14.5px;
        backdrop-filter: blur(10px);
        z-index: 48;
        display: flex;
        flex-direction: column;
        overflow: hidden;
      }
      .slingo-radio-panel.collapsed {
        display: none;
      }
      .srp-header {
        display: flex;
        align-items: center;
        justify-content: space-between;
        padding: 9px 12px;
        background: rgba(30, 41, 59, 0.78);
        border-bottom: 1px solid rgba(148, 163, 184, 0.18);
        gap: 8px;
      }
      .srp-title {
        display: flex;
        align-items: center;
        gap: 7px;
        font-weight: 700;
        font-size: 15px;
        color: #e2e8f0;
      }
      .srp-dots {
        display: flex;
        align-items: center;
        gap: 7px;
        font-size: 12px;
        color: #94a3b8;
      }
      .srp-dot {
        display: inline-flex;
        align-items: center;
        gap: 4px;
      }
      .srp-dot i {
        width: 7px;
        height: 7px;
        border-radius: 50%;
        background: #64748b;
        display: inline-block;
      }
      .srp-dot.ok i { background: #22c55e; box-shadow: 0 0 6px #22c55e; }
      .srp-dot.warn i { background: #f59e0b; }
      .srp-close {
        background: transparent;
        border: 1px solid rgba(148, 163, 184, 0.25);
        color: #cbd5e1;
        border-radius: 6px;
        padding: 3px 9px;
        cursor: pointer;
        font-size: 13.5px;
      }
      .srp-close:hover { background: rgba(148, 163, 184, 0.18); }
      .srp-header-actions {
        display: flex;
        align-items: center;
        gap: 6px;
      }
      .srp-lang {
        background: rgba(56, 189, 248, 0.14);
        border: 1px solid rgba(56, 189, 248, 0.38);
        color: #7dd3fc;
        border-radius: 6px;
        padding: 3px 9px;
        cursor: pointer;
        font-size: 13.5px;
        font-weight: 700;
      }
      .srp-lang:hover { background: rgba(56, 189, 248, 0.26); }

      .srp-target-bar {
        display: flex;
        align-items: center;
        gap: 7px;
        padding: 7px 12px;
        background: rgba(15, 23, 42, 0.55);
        border-bottom: 1px solid rgba(148, 163, 184, 0.14);
      }
      .srp-target-label {
        font-size: 13.5px;
        color: #94a3b8;
        white-space: nowrap;
      }
      .srp-target-select {
        flex: 1;
        min-width: 0;
        background: rgba(30, 41, 59, 0.9);
        color: #e2e8f0;
        border: 1px solid rgba(148, 163, 184, 0.28);
        border-radius: 6px;
        padding: 4px 8px;
        font-size: 14px;
      }
      .srp-target-select.locked {
        border-color: rgba(56, 189, 248, 0.7);
        color: #7dd3fc;
      }
      .srp-unlock {
        background: rgba(56, 189, 248, 0.16);
        border: 1px solid rgba(56, 189, 248, 0.4);
        color: #7dd3fc;
        border-radius: 6px;
        padding: 3px 9px;
        font-size: 13.5px;
        cursor: pointer;
        white-space: nowrap;
      }
      .srp-unlock:hover { background: rgba(56, 189, 248, 0.28); }
      .srp-unlock.hidden { display: none; }

      .srp-log {
        height: 180px;
        overflow-y: auto;
        padding: 10px 12px;
        display: flex;
        flex-direction: column;
        gap: 7px;
        scrollbar-width: thin;
      }
      .srp-msg {
        font-size: 15.5px;
        line-height: 1.5;
        word-break: break-word;
      }
      .srp-msg.sys {
        font-size: 13px;
        color: #94a3b8;
        font-style: italic;
      }
      .srp-msg.err {
        font-size: 13px;
        color: #fca5a5;
      }
      .srp-speaker {
        font-weight: 700;
        margin-right: 6px;
        cursor: pointer;
      }
      .srp-speaker:hover { text-decoration: underline; }
      .srp-msg.player .srp-speaker {
        color: #38bdf8;
        cursor: default;
      }
      .srp-msg.player .srp-speaker:hover { text-decoration: none; }

      .srp-input-row {
        display: flex;
        align-items: center;
        gap: 7px;
        padding: 8px 10px;
        border-top: 1px solid rgba(148, 163, 184, 0.16);
        background: rgba(30, 41, 59, 0.65);
      }
      .srp-input {
        flex: 1;
        min-width: 0;
        background: rgba(15, 23, 42, 0.9);
        border: 1px solid rgba(148, 163, 184, 0.28);
        border-radius: 7px;
        color: #f8fafc;
        padding: 7px 10px;
        font-size: 14px;
        outline: none;
      }
      .srp-input:focus {
        border-color: #38bdf8;
        box-shadow: 0 0 0 2px rgba(56, 189, 248, 0.18);
      }
      .srp-input.ptt-active {
        border-color: #ef4444;
        box-shadow: 0 0 0 2px rgba(239, 68, 68, 0.32);
        background: rgba(69, 10, 10, 0.55);
      }
      .srp-btn {
        background: rgba(56, 189, 248, 0.18);
        border: 1px solid rgba(56, 189, 248, 0.45);
        color: #e0f2fe;
        border-radius: 7px;
        padding: 6px 12px;
        font-size: 14px;
        cursor: pointer;
        white-space: nowrap;
      }
      .srp-btn:hover:not(:disabled) { background: rgba(56, 189, 248, 0.32); }
      .srp-btn:disabled { opacity: 0.45; cursor: not-allowed; }
      .srp-mic {
        background: rgba(148, 163, 184, 0.14);
        border: 1px solid rgba(148, 163, 184, 0.3);
        color: #cbd5e1;
        border-radius: 7px;
        padding: 6px 10px;
        cursor: pointer;
        font-size: 14px;
      }
      .srp-mic.listening {
        background: rgba(239, 68, 68, 0.28);
        border-color: #ef4444;
        color: #fecaca;
      }
    `;
    document.head.appendChild(style);
  }

  class SlingoChatter {
    constructor(opts = {}) {
      injectStyles();
      this.sfx = opts.sfx || null;
      this.view = opts.view || '3d'; // '3d' | '2d'
      this.getPlayerName = typeof opts.getPlayerName === 'function' ? opts.getPlayerName : () => '';
      this.onLockChange = typeof opts.onLockChange === 'function' ? opts.onLockChange : null;

      const data = global.SLINGO_CHATTER_DATA || { VOICES: {}, LINES: {}, LINES_EN: {}, detectArchetype: () => 'ibot' };
      this.voices = data.VOICES;
      this.lines = data.LINES;
      this.linesEn = data.LINES_EN || {};
      this.detectArchetype = data.detectArchetype;

      // Mode & Language persistence (default to English per radio preference)
      let savedMode = null;
      try { savedMode = localStorage.getItem(STORAGE_MODE); } catch {}
      this.mode = MODES.includes(savedMode) ? savedMode : 'voice';

      let savedLang = null;
      try { savedLang = localStorage.getItem(STORAGE_LANG); } catch {}
      this.lang = LANGS.includes(savedLang) ? savedLang : 'en';

      let savedOpen = null;
      try { savedOpen = localStorage.getItem(STORAGE_OPEN); } catch {}
      this.panelOpen = savedOpen === null ? false : savedOpen === 'true';

      // Audio & TTS state
      this.ctx = null;
      this.radioBus = null;
      this.manifest = {};
      this.audioBuffers = new Map();
      this.ttsBlobCache = new Map();
      this.speechUtterance = null;
      this.liveQueue = [];
      this.livePlaying = null;
      this.currentChatter = null;
      this.globalGap = 0;
      this.ambientTimer = 6;
      this.bunkerAmbientTimer = 5;
      this.bunkerGlobalUntil = 0;
      this.bunkerAnnouncedOnline = false;
      this.bunkerCooldown = new Map();
      this.bunkerCoreMilestones = new Map();
      this.bunkerIntruderUntil = new Map();
      this.simTime = 0;

      // Status from /api/comms/status
      this.status = {
        llmReady: false,
        ttsReady: false,
        pregenReady: false,
        model: '',
      };

      // Battlefield observer state
      this.lastFrame = null;
      this.prevTick = -1;
      this.prevCatapults = new Map();
      this.prevGameOver = false;
      this.tankCooldown = new Map();
      this.bags = new Map();
      this.lastText = '';
      this.recentEvents = [];
      this.chatHistory = [];
      this.lockedTarget = '';
      this.sending = false;
      this.knownTankKey = '';
      this.spatialFn = null;

      // Middle-mouse Push-to-Talk state for system voice-to-text IME (e.g. gamepad D-pad Left -> middle click)
      this.pttHolding = false;
      this.pttComposing = false;
      this.pttReleasedUntil = 0;
      this.pttSendAt = 0;
      this.pttAutoOpened = false;

      // UI mounted inside #dropZone so bubbles, subtitles, and radio panel stay visible in Fullscreen mode
      this.container = opts.container || document.getElementById('dropZone') || document.body;
      this.btnMode = null;
      this.btnPanel = null;
      this.bubbles = [];
      this.subtitles = [];
      this.layer = document.createElement('div');
      this.layer.className = 'slingo-talk-layer';
      this.subtitleBar = document.createElement('div');
      this.subtitleBar.className = 'slingo-subtitle-bar';
      if (this.container === document.body) {
        this.layer.style.position = 'fixed';
        this.subtitleBar.style.position = 'fixed';
      }
      this.container.appendChild(this.layer);
      this.container.appendChild(this.subtitleBar);

      this._buildRadioPanel();
      this._fetchStatus();
      this._fetchManifest();
    }

    // ---------- Setup & Status ----------

    _fetchStatus() {
      fetch('/api/comms/status')
        .then((r) => (r.ok ? r.json() : null))
        .then((s) => {
          if (!s) return;
          this.status.llmReady = !!(s.llm && s.llm.ready);
          this.status.ttsReady = !!(s.tts && s.tts.ready);
          this.status.pregenReady = !!(s.tts && s.tts.pregenReady);
          this.status.model = (s.llm && s.llm.model) || '';
          this._renderStatusDots();
        })
        .catch(() => {});
    }

    _fetchManifest() {
      fetch('/voices/manifest.json')
        .then((r) => (r.ok ? r.json() : null))
        .then((m) => {
          if (m && m.voices) this.manifest = m.voices;
        })
        .catch(() => {});
    }

    _ensureAudio() {
      if (this.ctx && this.radioBus) {
        if (this.ctx.state === 'suspended') this.ctx.resume().catch(() => {});
        return this.ctx;
      }
      if (this.sfx && this.sfx.ctx) {
        this.ctx = this.sfx.ctx;
      } else {
        const AC = global.AudioContext || global.webkitAudioContext;
        if (!AC) return null;
        this.ctx = new AC();
      }
      if (this.ctx.state === 'suspended') this.ctx.resume().catch(() => {});

      // Subtle tactical-radio filter chain: gentle bandpass + compressor so Doubao TTS stays clear
      const hp = this.ctx.createBiquadFilter();
      hp.type = 'highpass';
      hp.frequency.value = 260;

      const lp = this.ctx.createBiquadFilter();
      lp.type = 'lowpass';
      lp.frequency.value = 3800;

      const peak = this.ctx.createBiquadFilter();
      peak.type = 'peaking';
      peak.frequency.value = 1650;
      peak.Q.value = 0.9;
      peak.gain.value = 3.2;

      const gain = this.ctx.createGain();
      gain.gain.value = 1.1;

      hp.connect(lp);
      lp.connect(peak);
      peak.connect(gain);
      gain.connect(this.ctx.destination);

      this.radioBus = hp;
      return this.ctx;
    }

    _playRadioClick(pitch = 920) {
      if (this.mode !== 'voice') return;
      const ctx = this._ensureAudio();
      if (!ctx || ctx.state !== 'running') return;
      const now = ctx.currentTime;
      const osc = ctx.createOscillator();
      const g = ctx.createGain();
      osc.type = 'sine';
      osc.frequency.setValueAtTime(pitch, now);
      osc.frequency.exponentialRampToValueAtTime(pitch * 1.18, now + 0.045);
      g.gain.setValueAtTime(0.0001, now);
      g.gain.linearRampToValueAtTime(0.045, now + 0.008);
      g.gain.exponentialRampToValueAtTime(0.0001, now + 0.065);
      osc.connect(g);
      g.connect(this.radioBus);
      osc.start(now);
      osc.stop(now + 0.07);
    }

    _playPAChime(urgent = false) {
      if (this.mode !== 'voice') return;
      const ctx = this._ensureAudio();
      if (!ctx || ctx.state !== 'running') return;
      const now = ctx.currentTime;
      const notes = urgent ? [880, 660] : [660, 880];
      notes.forEach((freq, idx) => {
        const t0 = now + idx * 0.095;
        const osc = ctx.createOscillator();
        const g = ctx.createGain();
        osc.type = 'triangle';
        osc.frequency.setValueAtTime(freq, t0);
        g.gain.setValueAtTime(0.0001, t0);
        g.gain.linearRampToValueAtTime(0.038, t0 + 0.012);
        g.gain.exponentialRampToValueAtTime(0.0001, t0 + 0.11);
        osc.connect(g);
        g.connect(this.radioBus);
        osc.start(t0);
        osc.stop(t0 + 0.12);
      });
    }

    // ---------- Radio Panel UI ----------

    _buildRadioPanel() {
      const panel = document.createElement('div');
      panel.className = 'slingo-radio-panel' + (this.panelOpen ? '' : ' collapsed');
      panel.innerHTML = `
        <div class="srp-header">
          <div class="srp-title">
            <span>📻 战场加密电台</span>
            <span class="srp-dots">
              <span class="srp-dot" data-dot="llm" title="DeepSeek 实时对话状态"><i></i>LLM</span>
              <span class="srp-dot" data-dot="tts" title="豆包实时语音状态"><i></i>TTS</span>
            </span>
          </div>
          <div class="srp-header-actions">
            <button class="srp-lang" type="button" title="切换中/英文电台语音与回复 (EN / 中文)">🌐 EN</button>
            <button class="srp-close" type="button" title="收起电台面板">收起</button>
          </div>
        </div>
        <div class="srp-target-bar">
          <span class="srp-target-label">频道:</span>
          <select class="srp-target-select" title="选择锁定敌方单聊，或全频道开放喊话">
            <option value="">📡 全频道广播（谁爱回谁回）</option>
          </select>
          <button class="srp-unlock hidden" type="button" title="解除锁定，回到全频道广播">解锁</button>
        </div>
        <div class="srp-log"></div>
        <div class="srp-input-row">
          <input class="srp-input" type="text" maxlength="160" placeholder="全频道喊话，或锁定敌方单聊… (Enter发送)" />
          <button class="srp-mic" type="button" title="语音输入（浏览器语音识别）">🎙</button>
          <button class="srp-btn" type="button">发送</button>
        </div>
      `;
      if (this.container === document.body) {
        panel.style.position = 'fixed';
        panel.style.bottom = '66px';
      }
      this.container.appendChild(panel);

      this.panel = panel;
      this.dotLLM = panel.querySelector('[data-dot="llm"]');
      this.dotTTS = panel.querySelector('[data-dot="tts"]');
      this.btnLang = panel.querySelector('.srp-lang');
      this.selTarget = panel.querySelector('.srp-target-select');
      this.btnUnlock = panel.querySelector('.srp-unlock');
      this.logEl = panel.querySelector('.srp-log');
      this.inputEl = panel.querySelector('.srp-input');
      this.btnMic = panel.querySelector('.srp-mic');
      this.btnSend = panel.querySelector('.srp-btn');

      panel.querySelector('.srp-close').addEventListener('click', () => this.togglePanel(false));
      this.btnLang.addEventListener('click', () => this.toggleLang());

      this.selTarget.addEventListener('change', () => {
        this.setLockedTarget(this.selTarget.value, { notify: true });
      });
      this.btnUnlock.addEventListener('click', () => {
        this.setLockedTarget('', { notify: true });
      });

      this.btnSend.addEventListener('click', () => this._submitInput());

      // Prevent typing in the radio box from driving the camera or tank
      const stopKey = (e) => {
        e.stopPropagation();
        if (e.type === 'keydown') {
          if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            this._submitInput();
          } else if (e.key === 'Escape') {
            e.preventDefault();
            this.inputEl.blur();
          }
        }
      };
      this.inputEl.addEventListener('keydown', stopKey);
      this.inputEl.addEventListener('keyup', stopKey);
      this.inputEl.addEventListener('keypress', stopKey);

      // Track voice-IME text insertion for middle-mouse Push-to-Talk auto-send
      this.inputEl.addEventListener('compositionstart', () => {
        this.pttComposing = true;
        this.pttSendAt = 0;
      });
      this.inputEl.addEventListener('compositionend', () => {
        this.pttComposing = false;
        this._onPttInput();
      });
      this.inputEl.addEventListener('input', () => {
        this._onPttInput();
      });

      this._setupMiddleClickPTT();
      this._setupSpeechRecognition();
      this._syncLangUI();
      this._appendSystem(this.lang === 'en'
        ? 'Radio online (EN mode). All tank voices and replies are strictly in English.'
        : '已接入加密无线电。未锁定时为全频道广播，锁定某台敌车即可单聊。');
    }

    toggleLang(forceLang) {
      const next = LANGS.includes(forceLang) ? forceLang : (this.lang === 'en' ? 'zh' : 'en');
      if (next === this.lang) return;
      this.lang = next;
      try { localStorage.setItem(STORAGE_LANG, this.lang); } catch {}
      this.stopAllAudio();
      this.clearBubbles();
      this.bags.clear();
      this.knownTankKey = '';
      this._syncLangUI();
      if (this.lastFrame) this._syncTargetOptions(this.lastFrame);
      this._appendSystem(this.lang === 'en'
        ? 'Switched to English-only radio. Tanks will reply strictly in English.'
        : '已切换为中文电台模式。');
    }

    _syncLangUI() {
      if (this.btnLang) {
        this.btnLang.textContent = this.lang === 'en' ? '🌐 EN' : '🌐 中文';
      }
      if (this.inputEl) {
        if (this.lang === 'en') {
          this.inputEl.placeholder = this.lockedTarget
            ? `Message ${this.lockedTarget} (English reply)…`
            : 'Broadcast to all tanks (Chinese or English input → English reply)…';
        } else {
          this.inputEl.placeholder = this.lockedTarget
            ? `向 ${this.lockedTarget} 单独喊话… (Enter发送)`
            : '全频道喊话，或锁定敌方单聊… (Enter发送)';
        }
      }
    }

    _setupMiddleClickPTT() {
      const startPtt = (e) => {
        if (e.button !== 1) return;
        e.preventDefault();
        e.stopPropagation();
        this._ensureAudio();
        if (!this.panelOpen) {
          this.pttAutoOpened = true;
          this.togglePanel(true);
        }
        this.pttHolding = true;
        this.pttSendAt = 0;
        global.__slingoPttActive = true;
        this.inputEl.classList.add('ptt-active');
        this.inputEl.focus({ preventScroll: true });
        this._playRadioClick(1020);
      };

      const endPtt = (e) => {
        if (e && e.button !== undefined && e.button !== 1) return;
        if (!this.pttHolding) return;
        if (e) {
          e.preventDefault();
          e.stopPropagation();
        }
        this.pttHolding = false;
        global.__slingoPttActive = false;
        this.inputEl.classList.remove('ptt-active');
        this.pttReleasedUntil = this.simTime + 10.0;
        this._onPttInput();
      };

      // Capture phase so middle-click never triggers browser autoscroll or 3D camera drag
      global.addEventListener('pointerdown', startPtt, true);
      global.addEventListener('mousedown', (e) => {
        if (e.button === 1) { e.preventDefault(); e.stopPropagation(); }
      }, true);
      global.addEventListener('pointerup', endPtt, true);
      global.addEventListener('mouseup', endPtt, true);
      global.addEventListener('auxclick', (e) => {
        if (e.button === 1) { e.preventDefault(); e.stopPropagation(); }
      }, true);
      global.addEventListener('blur', () => endPtt(null));
    }

    _onPttInput() {
      if (this.pttComposing || this.pttHolding) {
        this.pttSendAt = 0;
        return;
      }
      if (this.simTime < this.pttReleasedUntil && this.inputEl.value.trim()) {
        // Wait 0.5s after release/commit so multi-chunk IME output finishes cleanly before sending
        this.pttSendAt = this.simTime + 0.5;
      }
    }

    _setupSpeechRecognition() {
      const SR = global.SpeechRecognition || global.webkitSpeechRecognition;
      if (!SR) {
        this.btnMic.style.display = 'none';
        return;
      }
      let rec = null;
      let listening = false;
      this.btnMic.addEventListener('click', () => {
        if (listening && rec) {
          rec.stop();
          return;
        }
        rec = new SR();
        rec.lang = 'zh-CN';
        rec.interimResults = false;
        rec.maxAlternatives = 1;
        listening = true;
        this.btnMic.classList.add('listening');
        rec.onresult = (ev) => {
          const text = ev.results?.[0]?.[0]?.transcript?.trim();
          if (text) {
            this.inputEl.value = text;
            this._submitInput();
          }
        };
        rec.onerror = () => {
          listening = false;
          this.btnMic.classList.remove('listening');
        };
        rec.onend = () => {
          listening = false;
          this.btnMic.classList.remove('listening');
        };
        try { rec.start(); } catch {
          listening = false;
          this.btnMic.classList.remove('listening');
        }
      });
    }

    _renderStatusDots() {
      if (this.dotLLM) {
        this.dotLLM.className = 'srp-dot ' + (this.status.llmReady ? 'ok' : 'warn');
        this.dotLLM.title = this.status.llmReady
          ? `DeepSeek 已就绪 (${this.status.model})`
          : '未配置 DeepSeek Key（配置 comms.config.json 开启实时对话）';
      }
      if (this.dotTTS) {
        this.dotTTS.className = 'srp-dot ' + (this.status.ttsReady ? 'ok' : 'warn');
        this.dotTTS.title = this.status.ttsReady
          ? '豆包实时语音已就绪'
          : '未配置豆包 TTS Key（当前仅显示气泡字幕）';
      }
    }

    bindUI(btnMode, btnPanel) {
      this.btnMode = btnMode || null;
      this.btnPanel = btnPanel || null;
      if (this.btnMode) {
        this.btnMode.addEventListener('click', () => this.cycleMode());
      }
      if (this.btnPanel) {
        this.btnPanel.addEventListener('click', () => this.togglePanel());
      }
      this._syncButtons();
    }

    _syncButtons() {
      if (this.btnMode) {
        this.btnMode.textContent = MODE_LABELS[this.mode] || MODE_LABELS.voice;
        this.btnMode.classList.toggle('muted', this.mode === 'off');
      }
      if (this.btnPanel) {
        this.btnPanel.classList.toggle('active', this.panelOpen);
      }
    }

    cycleMode() {
      const idx = (MODES.indexOf(this.mode) + 1) % MODES.length;
      this.mode = MODES[idx];
      try { localStorage.setItem(STORAGE_MODE, this.mode); } catch {}
      if (this.mode === 'off') {
        this.stopAllAudio();
        this.clearBubbles();
      } else if (this.mode === 'text') {
        this.stopAllAudio();
      }
      this._syncButtons();
    }

    togglePanel(force) {
      this.panelOpen = typeof force === 'boolean' ? force : !this.panelOpen;
      try { localStorage.setItem(STORAGE_OPEN, String(this.panelOpen)); } catch {}
      this.panel.classList.toggle('collapsed', !this.panelOpen);
      this._syncButtons();
    }

    focusInput() {
      if (!this.panelOpen) this.togglePanel(true);
      this.inputEl.focus();
    }

    setLockedTarget(tankName, opts = {}) {
      const clean = String(tankName || '').trim();
      if (clean && clean === this.getPlayerName()) return; // never lock onto own human tank
      if (this.lockedTarget === clean && !opts.force) return;
      this.lockedTarget = clean;
      if (this.selTarget) {
        // Ensure option exists
        if (clean && !Array.from(this.selTarget.options).some((o) => o.value === clean)) {
          const opt = document.createElement('option');
          opt.value = clean;
          opt.textContent = `🎯 锁定: ${clean}`;
          this.selTarget.appendChild(opt);
        }
        this.selTarget.value = clean;
        this.selTarget.classList.toggle('locked', !!clean);
      }
      if (this.btnUnlock) {
        this.btnUnlock.classList.toggle('hidden', !clean);
      }
      if (this.inputEl) {
        this._syncLangUI();
      }
      if (opts.notify && this.onLockChange) {
        this.onLockChange(clean);
      }
    }

    _syncTargetOptions(frame) {
      if (!frame || !frame.catapults || !this.selTarget) return;
      const aiTanks = frame.catapults.filter((c) => c.controller !== 'human');
      const bunkers = frame.bunkers || [];
      const key = aiTanks.map((c) => `${c.name}:${c.alive ? 1 : 0}`).join('|')
        + '||' + bunkers.map((b) => `${b.name}:${b.destroyed ? 0 : 1}`).join('|');
      if (key === this.knownTankKey) return;
      this.knownTankKey = key;

      const cur = this.lockedTarget;
      const isEn = this.lang === 'en';
      this.selTarget.innerHTML = isEn
        ? '<option value="">📡 Open Channel (Anyone replies)</option>'
        : '<option value="">📡 全频道广播（谁爱回谁回）</option>';
      for (const c of aiTanks) {
        const arch = this.detectArchetype(c.name, c.controller);
        const meta = this.voices[arch] || { label: arch, enLabel: arch };
        const opt = document.createElement('option');
        opt.value = c.name;
        const roleName = isEn ? (meta.enLabel || arch) : (meta.label || arch);
        const deadTag = c.alive ? '' : (isEn ? ' (Wreck)' : ' (残骸)');
        opt.textContent = `🎯 ${c.name} · ${roleName}${deadTag}`;
        this.selTarget.appendChild(opt);
      }
      for (const b of bunkers) {
        const meta = this.voices.bunker || { label: '地堡防卫系统', enLabel: 'Citadel PA' };
        const opt = document.createElement('option');
        opt.value = b.name;
        const roleName = isEn ? (meta.enLabel || 'Citadel PA') : (meta.label || '地堡防卫系统');
        const deadTag = b.destroyed ? (isEn ? ' (Offline)' : ' (已离线)') : '';
        opt.textContent = `🏰 ${b.name} · ${roleName}${deadTag}`;
        this.selTarget.appendChild(opt);
      }
      if (cur && (aiTanks.some((c) => c.name === cur) || bunkers.some((b) => b.name === cur))) {
        this.selTarget.value = cur;
      } else if (cur) {
        this.setLockedTarget('', { notify: false });
      }
    }

    _appendSystem(text, isErr = false) {
      const div = document.createElement('div');
      div.className = 'srp-msg ' + (isErr ? 'err' : 'sys');
      div.textContent = text;
      this.logEl.appendChild(div);
      this._trimLog();
    }

    _appendChat(speaker, text, opts = {}) {
      const div = document.createElement('div');
      div.className = 'srp-msg' + (opts.isPlayer ? ' player' : '');
      const sp = document.createElement('span');
      sp.className = 'srp-speaker';
      if (opts.color) sp.style.color = opts.color;
      sp.textContent = opts.label || speaker;
      if (!opts.isPlayer && speaker) {
        sp.title = `点击锁定 ${speaker} 单聊`;
        sp.addEventListener('click', () => this.setLockedTarget(speaker, { notify: true }));
      }
      const txt = document.createElement('span');
      txt.textContent = text;
      div.appendChild(sp);
      div.appendChild(txt);
      this.logEl.appendChild(div);
      this._trimLog();
    }

    _trimLog() {
      while (this.logEl.children.length > 40) {
        this.logEl.firstChild.remove();
      }
      this.logEl.scrollTop = this.logEl.scrollHeight;
    }

    // ---------- Interactive DeepSeek Chat ----------

    async _submitInput() {
      const msg = this.inputEl.value.trim();
      if (!msg || this.sending) return;
      this.inputEl.value = '';
      this._ensureAudio();

      const myName = this.getPlayerName();
      const targetLabel = this.lockedTarget
        ? `→ ${this.lockedTarget}`
        : (this.lang === 'en' ? '→ ALL' : '→ 全频道');
      this._appendChat('player', msg, {
        isPlayer: true,
        label: this.lang === 'en' ? `[You ${targetLabel}]` : `[我 ${targetLabel}]`,
      });
      this.chatHistory.push({ speaker: 'player', text: msg });
      if (this.chatHistory.length > 16) this.chatHistory.shift();

      if (!this.lastFrame || !this.lastFrame.catapults || !this.lastFrame.catapults.length) {
        this._appendSystem(this.lang === 'en' ? 'No tanks on the battlefield yet. Start a match first.' : '当前战场上还没有战车，请先开始一场对局。', true);
        return;
      }

      this.sending = true;
      this.btnSend.disabled = true;
      this._playRadioClick(1080);

      try {
        const frame = this.lastFrame;
        const tanks = frame.catapults.map((c) => {
          const sp = c.speed || { x: 0, y: 0, z: 0 };
          return {
            name: c.name,
            archetype: this.detectArchetype(c.name, c.controller),
            controller: c.controller || 'ai',
            alive: !!c.alive,
            life: c.life || 0,
            maxLife: c.max_life || 100,
            energy: c.energy || 0,
            maxEnergy: c.capacity_energy || 100,
            stone: c.stone_count || 0,
            plumbum: c.plumbum_count || 0,
            speed: Math.round(Math.hypot(sp.x || 0, sp.y || 0)),
          };
        });
        const bunkers = (frame.bunkers || []).map((b) => {
          const turretsAlive = (b.turrets || []).filter((t) => t.alive).length;
          return {
            name: b.name,
            destroyed: !!b.destroyed,
            coreHP: b.core_hp || 0,
            coreMaxHP: b.core_max_hp || 0,
            turretsAlive,
            turretsTotal: (b.turrets || []).length,
          };
        });
        const wind = frame.wind || { x: 0, y: 0, z: 0 };
        const windSpeed = Math.hypot(wind.x || 0, wind.y || 0, wind.z || 0);

        const res = await fetch('/api/comms/chat', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            message: msg,
            target: this.lockedTarget,
            lang: this.lang,
            senderName: myName,
            senderIsTank: !!myName,
            windSpeed: Number(windSpeed.toFixed(1)),
            tick: frame.tick || 0,
            gameOver: !!frame.game_over,
            winner: frame.winner || '',
            tanks,
            bunkers,
            recentEvents: this.recentEvents.slice(-8),
            history: this.chatHistory.slice(-8),
          }),
        });

        const data = await res.json().catch(() => ({}));
        if (!res.ok) {
          this._appendSystem(data.error || `电台请求失败 (${res.status})`, true);
          return;
        }

        const replies = Array.isArray(data.replies) ? data.replies : [];
        if (!replies.length) {
          this._appendSystem('频道一阵静电沙沙声，没人接茬……');
          return;
        }

        // Interrupt any autonomous pre-gen chatter so live replies take center stage
        this._stopChatterAudio();

        for (const rep of replies) {
          const tankName = rep.tank;
          const text = String(rep.text || '').trim();
          if (!tankName || !text) continue;
          const cat = frame.catapults.find((c) => c.name === tankName);
          const bnk = !cat ? (frame.bunkers || []).find((b) => b.name === tankName) : null;
          const arch = bnk ? 'bunker' : this.detectArchetype(tankName, cat?.controller);
          const meta = this.voices[arch] || { label: arch, color: '#38bdf8', pitch: 1.0 };

          this._appendChat(tankName, text, {
            color: meta.color,
            label: `[${tankName}]`,
          });
          this.chatHistory.push({ speaker: tankName, text });
          if (this.chatHistory.length > 16) this.chatHistory.shift();

          // Show bubble immediately (live replies also enqueue sequential Doubao TTS)
          const readDur = this.lang === 'en'
            ? Math.max(3.6, text.split(/\s+/).length * 0.42 + 1.4)
            : Math.max(3.6, text.length * 0.24 + 1.6);
          const speakerPos = cat
            ? { ...cat.pos }
            : (bnk ? { x: bnk.center.x, y: bnk.center.y, z: (bnk.center.z || 0) + 10 } : { x: 0, y: 0, z: 0 });
          this._showBubble({
            tankName,
            arch,
            label: tankName,
            color: meta.color,
            text,
            pos: speakerPos,
            live: true,
            isBunker: arch === 'bunker',
            duration: readDur,
          });

          if (this.mode === 'voice' && this.status.ttsReady) {
            this._enqueueLiveTTS({ tankName, arch, text, meta });
          } else if (this.mode === 'voice') {
            this._playRadioClick(760);
          }
        }
      } catch (e) {
        this._appendSystem(`电台连接异常: ${e.message || e}`, true);
      } finally {
        this.sending = false;
        this.btnSend.disabled = false;
      }
    }

    _enqueueLiveTTS(item) {
      const lang = this.lang;
      const speakerHint = lang === 'en' ? (item.meta.enSpeaker || item.meta.speaker || '') : (item.meta.speaker || '');
      const rateHint = lang === 'en' ? (item.meta.enSpeechRate ?? item.meta.speechRate) : item.meta.speechRate;
      const audioPromise = fetch('/api/comms/tts', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          text: item.text,
          archetype: item.arch,
          lang,
          speaker: speakerHint,
          speechRate: rateHint,
        }),
      })
        .then((r) => (r.ok ? r.arrayBuffer() : null))
        .then((buf) => {
          if (!buf) return null;
          const ctx = this._ensureAudio();
          return ctx ? ctx.decodeAudioData(buf) : null;
        })
        .catch(() => null);

      this.liveQueue.push({ ...item, audioPromise });
      this._pumpLiveQueue();
    }

    async _pumpLiveQueue() {
      if (this.livePlaying || !this.liveQueue.length) return;
      const item = this.liveQueue.shift();
      this.livePlaying = item;
      const buf = await item.audioPromise;
      if (this.livePlaying !== item) return;
      if (!buf || this.mode !== 'voice') {
        this.livePlaying = null;
        this._pumpLiveQueue();
        return;
      }
      const ctx = this._ensureAudio();
      if (!ctx) {
        this.livePlaying = null;
        this._pumpLiveQueue();
        return;
      }
      this._playRadioClick(980);
      const src = ctx.createBufferSource();
      src.buffer = buf;
      const gain = ctx.createGain();
      const pan = ctx.createStereoPanner ? ctx.createStereoPanner() : null;
      src.connect(gain);
      (pan ? gain.connect(pan) : gain).connect(this.radioBus);

      item.audio = { src, gain, pan };
      this._spatializeNode(item.tankName, gain, pan, true);

      // Keep matching bubble & subtitle alive for the full duration of the spoken audio
      const matchBubble = this.bubbles.find((b) => b.tankName === item.tankName && b.text === item.text);
      if (matchBubble) {
        matchBubble.until = Math.max(matchBubble.until, this.simTime + buf.duration + 0.6);
      }
      const matchSub = this.subtitles.find((s) => s.tankName === item.tankName && s.text === item.text);
      if (matchSub) {
        matchSub.until = Math.max(matchSub.until, this.simTime + buf.duration + 0.6);
      }

      src.onended = () => {
        if (this.livePlaying === item) {
          this.livePlaying = null;
          this._playRadioClick(680);
          this._pumpLiveQueue();
        }
      };
      src.start();
    }

    // ---------- Autonomous Event Observer (Pre-generated / Lean Chatter) ----------

    resetState() {
      this.prevTick = -1;
      this.prevCatapults.clear();
      this.prevGameOver = false;
      this.tankCooldown.clear();
      this.bunkerCooldown.clear();
      this.bunkerCoreMilestones.clear();
      this.bunkerIntruderUntil.clear();
      this.bunkerGlobalUntil = 0;
      this.bunkerAnnouncedOnline = false;
      this.bunkerAmbientTimer = 5;
      this.recentEvents.length = 0;
      this.chatHistory.length = 0;
      this.knownTankKey = '';
      this.stopAllAudio();
      this.clearBubbles();
    }

    processFrame(frame, opts = {}) {
      if (!frame) return;
      this.lastFrame = frame;
      if (typeof opts.spatialFn === 'function') this.spatialFn = opts.spatialFn;
      this._syncTargetOptions(frame);

      if (frame.tick < this.prevTick || this.prevTick < 0) {
        this.prevCatapults.clear();
        this.prevGameOver = false;
        this.prevTick = frame.tick;
        this._snapshotPrev(frame);
        return;
      }
      this.prevTick = frame.tick;

      const playing = opts.playing !== false;
      const speed = opts.speed || 1;
      const byName = new Map();
      for (const c of frame.catapults || []) byName.set(c.name, c);
      const bunkersByName = new Map();
      for (const b of frame.bunkers || []) bunkersByName.set(b.name, b);

      // Record battle events for DeepSeek context & trigger lean autonomous chatter
      for (const ev of frame.events || []) {
        this._recordEventSummary(ev);
        if (!playing || speed > 2.5 || this.mode === 'off') continue;

        if (ev.type === 'destroy' && ev.target) {
          const victim = byName.get(ev.target);
          if (victim && victim.controller !== 'human') {
            this.sayEvent(victim, 'death', 0.92);
          }
          // Survivor loves commenting when someone else dies
          const surv = (frame.catapults || []).find(
            (c) => c.alive && c.name !== ev.target && c.controller !== 'human' && this.detectArchetype(c.name, c.controller) === 'survivor'
          );
          if (surv) this.sayEvent(surv, 'buddyDeath', 0.45);
          // Bunker PA confirms kill when bunker mortar or laser eliminates a tank
          if (ev.actor === 'bunker-mortar' || bunkersByName.has(ev.actor)) {
            const killerBunker = bunkersByName.get(ev.actor)
              || this._nearestActiveBunker(frame, ev.pos);
            if (killerBunker && !killerBunker.destroyed) {
              this.sayBunkerEvent(killerBunker, 'kill', 0.95);
            }
          }
        } else if (ev.type === 'bunker_destroyed' && ev.target) {
          const b = bunkersByName.get(ev.target);
          if (b) this.sayBunkerEvent(b, 'bunker_destroyed', 1.0);
        } else if (ev.type === 'bunker_breach' && ev.target) {
          const b = bunkersByName.get(ev.target);
          if (b && !b.destroyed) this.sayBunkerEvent(b, 'breach', 1.0);
        } else if (ev.type === 'bunker_turret_destroy' && ev.target) {
          const bName = String(ev.target).split(':')[0];
          const b = bunkersByName.get(bName);
          if (b && !b.destroyed) this.sayBunkerEvent(b, 'turret_lost', 0.95);
        } else if (ev.type === 'bunker_laser' && ev.actor) {
          const b = bunkersByName.get(ev.actor);
          if (b && !b.destroyed) this.sayBunkerEvent(b, 'laser', 0.75);
        } else if (ev.type === 'bunker_fire' && ev.actor) {
          const b = bunkersByName.get(ev.actor);
          if (b && !b.destroyed) {
            if (ev.detail === 'mortar') {
              this.sayBunkerEvent(b, 'mortar', 0.65);
            } else if (ev.detail === 'interceptor') {
              this.sayBunkerEvent(b, 'intercept', 0.7);
            } else {
              this.sayBunkerEvent(b, 'fire', 0.48);
            }
          }
        } else if (ev.type === 'bunker_hit' && ev.target) {
          const bName = String(ev.target).split(':')[0];
          const b = bunkersByName.get(bName);
          if (b && !b.destroyed) this.sayBunkerEvent(b, 'under_attack', 0.5);
        } else if (ev.type === 'lava_damage' && ev.target) {
          const victim = byName.get(ev.target);
          if (victim && victim.alive && victim.controller !== 'human') {
            this.sayEvent(victim, 'lava', 0.65);
          }
        } else if (ev.type === 'shatter') {
          const ic = this._nearestAI(frame, ev.pos, 'interceptor', 140);
          if (ic) this.sayEvent(ic, 'intercept', 0.75);
        } else if (ev.type === 'bounce') {
          const ic = this._nearestAI(frame, ev.pos, 'interceptor', 140);
          if (ic) this.sayEvent(ic, 'bounce', 0.65);
        } else if (ev.type === 'pickup_energy' && ev.actor) {
          const actor = byName.get(ev.actor);
          if (actor && actor.controller !== 'human') {
            this.sayEvent(actor, 'energy', 0.65);
          }
        } else if (ev.type === 'hit' && ev.target) {
          const victim = byName.get(ev.target);
          if (victim && victim.alive && victim.controller !== 'human') {
            if (victim.max_life > 0 && victim.life / victim.max_life < 0.3) {
              this.sayEvent(victim, 'lowhp', 0.7);
            } else {
              this.sayEvent(victim, 'hurt', 0.38);
            }
          }
        } else if (ev.type === 'fire' && ev.actor) {
          const actor = byName.get(ev.actor);
          if (actor && actor.controller !== 'human') {
            this.sayEvent(actor, 'fire', 0.14);
          }
        }
      }

      // Derived state transitions (repair, victory)
      if (playing && speed <= 2.5 && this.mode !== 'off') {
        for (const c of frame.catapults || []) {
          if (c.controller === 'human' || !c.alive) continue;
          const prev = this.prevCatapults.get(c.name);
          if (prev && c.life > prev.life + 1) {
            this.sayEvent(c, 'repair', 0.55);
          }
        }

        // Near-miss detection for dodger
        for (const c of frame.catapults || []) {
          if (!c.alive || c.controller === 'human') continue;
          if (this.detectArchetype(c.name, c.controller) !== 'dodger') continue;
          for (const b of frame.balls || []) {
            if (!b.in_flight) continue;
            const d = Math.hypot((b.pos.x - c.pos.x), (b.pos.y - c.pos.y));
            if (d > (c.radius || 3.5) + 1.2 && d < (c.radius || 3.5) + 7.5 && Math.abs((b.pos.z || 0) - (c.pos.z || 0)) < 6) {
              this.sayEvent(c, 'nearmiss', 0.25);
              break;
            }
          }
        }

        if (frame.game_over && !this.prevGameOver && frame.winner) {
          const win = byName.get(frame.winner);
          if (win && win.controller !== 'human') {
            this.sayEvent(win, 'victory', 1.0);
          }
        }

        // Bunker derived alerts: startup online PA, core HP thresholds, and perimeter intrusion
        const activeBunkers = (frame.bunkers || []).filter((b) => b && !b.destroyed);
        if (activeBunkers.length && !frame.game_over) {
          if (!this.bunkerAnnouncedOnline && frame.tick >= 6) {
            this.bunkerAnnouncedOnline = true;
            this.sayBunkerEvent(activeBunkers[0], 'online', 1.0);
          }
          for (const b of activeBunkers) {
            // Core HP milestones (<=55% and <=25%)
            if (b.core_max_hp > 0) {
              const ratio = b.core_hp / b.core_max_hp;
              const seen = this.bunkerCoreMilestones.get(b.name) || { half: false, crit: false };
              if (ratio <= 0.25 && !seen.crit) {
                seen.crit = true;
                seen.half = true;
                this.bunkerCoreMilestones.set(b.name, seen);
                this.sayBunkerEvent(b, 'core_critical', 1.0);
              } else if (ratio <= 0.55 && !seen.half) {
                seen.half = true;
                this.bunkerCoreMilestones.set(b.name, seen);
                this.sayBunkerEvent(b, 'core_warn', 1.0);
              }
            }

            // Perimeter intrusion check
            const intrUntil = this.bunkerIntruderUntil.get(b.name) || 0;
            if (this.simTime >= intrUntil && b.center && b.half_size > 4) {
              const innerLimit = b.half_size - 2.0;
              const intruder = (frame.catapults || []).find((c) => (
                c.alive
                && c.pos
                && Math.abs(c.pos.x - b.center.x) < innerLimit
                && Math.abs(c.pos.y - b.center.y) < innerLimit
              ));
              if (intruder) {
                this.bunkerIntruderUntil.set(b.name, this.simTime + 8.0);
                this.sayBunkerEvent(b, 'intruder', 0.95);
              }
            }
          }
        }
      }

      this._snapshotPrev(frame);
    }

    _snapshotPrev(frame) {
      this.prevGameOver = !!frame.game_over;
      this.prevCatapults.clear();
      for (const c of frame.catapults || []) {
        this.prevCatapults.set(c.name, { alive: c.alive, life: c.life, energy: c.energy });
      }
    }

    _recordEventSummary(ev) {
      const isEn = this.lang === 'en';
      let s = '';
      if (ev.type === 'destroy' && ev.target) {
        s = isEn
          ? (ev.detail === 'lava' ? `${ev.target} fell into lava and was destroyed` : `${ev.target} was destroyed`)
          : (ev.detail === 'lava' ? `${ev.target} 掉进岩浆阵亡` : `${ev.target} 被击毁阵亡`);
      } else if (ev.type === 'hit' && ev.target) {
        s = isEn
          ? `${ev.target} took a ${ev.detail === 'plumbum' ? 'lead' : 'stone'} hit (${ev.damage || 0} dmg)`
          : `${ev.target} 被${ev.detail === 'plumbum' ? '铅弹' : '石弹'}命中（伤${ev.damage || 0}）`;
      } else if (ev.type === 'shatter') {
        s = isEn ? 'Mid-air stone shell intercept shatter' : `空中炮弹拦截碎裂（${ev.detail || '石弹'}）`;
      } else if (ev.type === 'bounce') {
        s = isEn ? 'Two lead shells collided and bounced mid-air' : '两颗铅弹在空中猛烈弹飞';
      } else if (ev.type === 'pickup_energy' && ev.actor) {
        s = isEn ? `${ev.actor} grabbed an energy pack` : `${ev.actor} 抢到了能量包`;
      } else if (ev.type === 'pickup_ammo' && ev.actor) {
        s = isEn ? `${ev.actor} refilled full ammo from an ammo pack` : `${ev.actor} 拾取弹药包补满弹药`;
      } else if (ev.type === 'lava_damage' && ev.target) {
        s = isEn ? `${ev.target} took lava burn damage` : `${ev.target} 踩进岩浆烫伤`;
      } else if (ev.type === 'bunker_breach' && ev.target) {
        s = isEn
          ? `${ev.actor || 'A tank'} breached ${ev.target}'s ${ev.detail || 'wall'}`
          : `${ev.actor || '战车'} 击穿了 ${ev.target} 的${ev.detail || '城墙'}`;
      } else if (ev.type === 'bunker_turret_destroy' && ev.target) {
        s = isEn
          ? `${ev.actor || 'A tank'} destroyed a ${ev.detail || 'defense'} turret on ${ev.target}`
          : `${ev.actor || '战车'} 摧毁了 ${ev.target} 的一座炮塔`;
      } else if (ev.type === 'bunker_destroyed' && ev.target) {
        s = isEn
          ? `${ev.actor || 'A tank'} destroyed ${ev.target}'s reactor core!`
          : `${ev.actor || '战车'} 摧毁了 ${ev.target} 的核心！`;
      } else if (ev.type === 'bunker_laser' && ev.actor && ev.target) {
        s = isEn
          ? `${ev.actor}'s inner laser hit ${ev.target}`
          : `${ev.actor} 的内防激光击中了 ${ev.target}`;
      }
      if (!s) return;
      this.recentEvents.push(s);
      if (this.recentEvents.length > 16) this.recentEvents.shift();
    }

    _nearestAI(frame, pos, archetype, maxDist) {
      let best = null;
      let bestD = maxDist;
      for (const c of frame.catapults || []) {
        if (!c.alive || c.controller === 'human') continue;
        if (archetype && this.detectArchetype(c.name, c.controller) !== archetype) continue;
        const d = Math.hypot((c.pos.x - pos.x), (c.pos.y - pos.y));
        if (d < bestD) {
          bestD = d;
          best = c;
        }
      }
      return best;
    }

    _nearestActiveBunker(frame, pos) {
      const list = (frame?.bunkers || []).filter((b) => b && !b.destroyed);
      if (!list.length) return null;
      if (!pos) return list[0];
      let best = list[0];
      let bestD = Infinity;
      for (const b of list) {
        const d = Math.hypot((b.center.x - pos.x), (b.center.y - pos.y));
        if (d < bestD) {
          bestD = d;
          best = b;
        }
      }
      return best;
    }

    sayBunkerEvent(bunker, event, chance = 1) {
      if (this.mode === 'off' || !bunker) return false;
      if (this.livePlaying || this.liveQueue.length) return false;
      const prio = BUNKER_PRIORITY[event] ?? 1;
      if (Math.random() > chance) return false;

      const now = this.simTime;
      const cd = this.bunkerCooldown.get(bunker.name) || 0;
      // Critical events (core critical, core destroyed) bypass routine cooldowns
      if (prio < 3 && (cd > now || this.bunkerGlobalUntil > now)) return false;

      if (this.currentChatter) {
        if (prio <= this.currentChatter.prio) return false;
        this._stopChatterAudio();
      } else if (prio < 2 && this.globalGap > 0.8) {
        return false;
      }

      const text = this._pickLine('bunker', event);
      if (!text) return false;

      const meta = this.voices.bunker || { label: '地堡防卫系统', enLabel: 'Citadel PA', color: '#ef4444', pitch: 1.04 };
      const perCd = prio >= 3 ? 1.8 : (prio === 2 ? 3.0 : 4.2);
      const globalCd = prio >= 3 ? 1.5 : (prio === 2 ? 2.5 : 3.5);
      this.bunkerCooldown.set(bunker.name, now + perCd);
      this.bunkerGlobalUntil = now + globalCd;

      const duration = this.lang === 'en'
        ? Math.max(2.2, text.split(/\s+/).length * 0.34 + 0.9)
        : Math.max(2.0, text.length * 0.19 + 0.8);
      const pos = bunker.center
        ? { x: bunker.center.x, y: bunker.center.y, z: (bunker.center.z || 0) + 10 }
        : { x: 0, y: 0, z: 10 };
      const bubble = this._showBubble({
        tankName: bunker.name,
        arch: 'bunker',
        label: bunker.name,
        color: meta.color,
        text,
        pos,
        live: false,
        isBunker: true,
        duration,
      });

      const u = {
        tankName: bunker.name,
        arch: 'bunker',
        text,
        prio,
        until: now + duration,
        bubble,
        audio: null,
        isBunker: true,
      };
      this.currentChatter = u;

      if (this.mode === 'voice') {
        this._playBunkerVoice(u, meta, prio);
      }
      return true;
    }

    _playBunkerVoice(u, meta, prio) {
      this._playPAChime(prio >= 3);

      // 1. Pre-generated MP3 (fastest, zero API calls)
      const file = this.manifest[u.arch]?.[u.text];
      if (file) {
        this._playPregenClip(u, meta);
        return;
      }

      // 2. Cached Doubao TTS endpoint (synthesizes once per line, disk-cached in data/tts-cache)
      if (this.status.ttsReady) {
        const ctx = this._ensureAudio();
        if (!ctx) return;
        const lang = this.lang;
        const speakerHint = lang === 'en' ? (meta.enSpeaker || meta.speaker || '') : (meta.speaker || '');
        const rateHint = lang === 'en' ? (meta.enSpeechRate ?? meta.speechRate) : meta.speechRate;
        const cacheKey = `${lang}|${u.arch}|${u.text}`;
        if (!this.ttsBlobCache.has(cacheKey)) {
          const p = fetch('/api/comms/tts', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({
              text: u.text,
              archetype: u.arch,
              lang,
              speaker: speakerHint,
              speechRate: rateHint,
            }),
          })
            .then((r) => (r.ok ? r.arrayBuffer() : null))
            .then((ab) => (ab ? ctx.decodeAudioData(ab) : null))
            .catch(() => null);
          this.ttsBlobCache.set(cacheKey, p);
        }
        const asked = this.simTime;
        this.ttsBlobCache.get(cacheKey).then((buf) => {
          if (!buf) {
            this.ttsBlobCache.delete(cacheKey);
            if (this.currentChatter === u && this.mode === 'voice') {
              this._speakWebSpeech(u);
            }
            return;
          }
          if (this.currentChatter !== u || this.mode !== 'voice' || this.simTime - asked > 4.0) return;
          const src = ctx.createBufferSource();
          src.buffer = buf;
          const rate = meta.pitch || 1.04;
          src.playbackRate.value = rate;
          const gain = ctx.createGain();
          const pan = ctx.createStereoPanner ? ctx.createStereoPanner() : null;
          src.connect(gain);
          (pan ? gain.connect(pan) : gain).connect(this.radioBus);
          u.audio = { src, gain, pan };
          this._spatializeNode(u.tankName, gain, pan, false);
          src.start();
          const endT = this.simTime + buf.duration / rate + 0.45;
          u.until = Math.max(u.until, endT);
          if (u.bubble) u.bubble.until = Math.max(u.bubble.until, endT);
          if (u.bubble && u.bubble.sub) u.bubble.sub.until = Math.max(u.bubble.sub.until, endT);
          src.onended = () => {
            if (u.audio && u.audio.src === src) u.audio = null;
          };
        });
        return;
      }

      // 3. Zero-config browser Web Speech API fallback so bunkers still speak English out of the box
      this._speakWebSpeech(u);
    }

    _speakWebSpeech(u) {
      const synth = global.speechSynthesis;
      if (!synth || typeof global.SpeechSynthesisUtterance !== 'function') return;
      try {
        synth.cancel();
        const utter = new global.SpeechSynthesisUtterance(u.text);
        utter.lang = this.lang === 'en' ? 'en-US' : 'zh-CN';
        utter.rate = this.lang === 'en' ? 1.18 : 1.2;
        utter.pitch = 1.0;
        utter.volume = 0.85;
        const voices = synth.getVoices ? synth.getVoices() : [];
        if (voices.length) {
          const prefix = this.lang === 'en' ? 'en' : 'zh';
          const preferred = voices.find((v) => v.lang && v.lang.toLowerCase().startsWith(prefix) && /samantha|daniel|alex|google us|aria|guy/i.test(v.name))
            || voices.find((v) => v.lang && v.lang.toLowerCase().startsWith(prefix));
          if (preferred) utter.voice = preferred;
        }
        this.speechUtterance = utter;
        utter.onend = () => {
          if (this.speechUtterance === utter) this.speechUtterance = null;
        };
        utter.onerror = () => {
          if (this.speechUtterance === utter) this.speechUtterance = null;
        };
        synth.speak(utter);
      } catch {}
    }

    sayEvent(cat, event, chance = 1) {
      if (this.mode === 'off' || !cat) return false;
      if (this.livePlaying || this.liveQueue.length) return false; // Live DeepSeek dialogue has top priority
      const arch = this.detectArchetype(cat.name, cat.controller);
      const prio = PRIORITY[event] ?? 1;
      if (Math.random() > chance) return false;

      const now = this.simTime;
      const cd = this.tankCooldown.get(cat.name) || 0;
      if (prio < 3 && cd > now) return false;

      if (this.currentChatter) {
        if (prio <= this.currentChatter.prio) return false;
        this._stopChatterAudio();
      } else if (prio < 2 && this.globalGap > 0) {
        return false;
      }

      const text = this._pickLine(arch, event);
      if (!text) return false;

      const meta = this.voices[arch] || { label: arch, color: '#94a3b8', pitch: 1.0 };
      this.tankCooldown.set(cat.name, now + 8.5);
      const duration = this.lang === 'en'
        ? Math.max(2.2, text.split(/\s+/).length * 0.42 + 1.1)
        : Math.max(2.0, text.length * 0.22 + 0.9);
      const bubble = this._showBubble({
        tankName: cat.name,
        arch,
        label: cat.name,
        color: meta.color,
        text,
        pos: { ...cat.pos },
        live: false,
        duration,
      });

      const u = {
        tankName: cat.name,
        arch,
        text,
        prio,
        until: now + duration,
        bubble,
        audio: null,
      };
      this.currentChatter = u;

      if (this.mode === 'voice') {
        this._playPregenClip(u, meta);
      }
      return true;
    }

    _pickLine(arch, event) {
      const table = this.lang === 'en' ? this.linesEn : this.lines;
      const list = table[arch]?.[event];
      if (!list || !list.length) return null;
      const key = `${this.lang}|${arch}|${event}`;
      let bag = this.bags.get(key);
      if (!bag || !bag.length) {
        bag = list.slice().sort(() => Math.random() - 0.5);
        if (bag.length > 1 && bag[bag.length - 1] === this.lastText) {
          bag.unshift(bag.pop());
        }
        this.bags.set(key, bag);
      }
      const line = bag.pop();
      this.lastText = line;
      return line;
    }

    _playPregenClip(u, meta) {
      const file = this.manifest[u.arch]?.[u.text];
      if (!file) {
        // No pre-generated MP3 yet: play subtle radio click so bubble feels alive without burning TTS quota
        this._playRadioClick(820);
        return;
      }
      const ctx = this._ensureAudio();
      if (!ctx) return;

      if (!this.audioBuffers.has(file)) {
        const p = fetch('/voices/' + encodeURIComponent(file))
          .then((r) => (r.ok ? r.arrayBuffer() : null))
          .then((ab) => (ab ? ctx.decodeAudioData(ab) : null))
          .catch(() => null);
        this.audioBuffers.set(file, p);
      }
      const asked = this.simTime;
      this.audioBuffers.get(file).then((buf) => {
        if (!buf || this.currentChatter !== u || this.mode !== 'voice' || this.simTime - asked > 1.2) return;
        const src = ctx.createBufferSource();
        src.buffer = buf;
        const rate = meta.pitch || 1.0;
        src.playbackRate.value = rate;
        const gain = ctx.createGain();
        const pan = ctx.createStereoPanner ? ctx.createStereoPanner() : null;
        src.connect(gain);
        (pan ? gain.connect(pan) : gain).connect(this.radioBus);
        u.audio = { src, gain, pan };
        this._spatializeNode(u.tankName, gain, pan, false);
        src.start();
        const endT = this.simTime + buf.duration / rate + 0.4;
        u.until = Math.max(u.until, endT);
        if (u.bubble) u.bubble.until = Math.max(u.bubble.until, endT);
        if (u.bubble && u.bubble.sub) u.bubble.sub.until = Math.max(u.bubble.sub.until, endT);
        src.onended = () => {
          if (u.audio && u.audio.src === src) u.audio = null;
        };
      });
    }

    _spatializeNode(tankName, gainNode, panNode, isLive) {
      if (!gainNode) return;
      const cat = this.lastFrame?.catapults?.find((c) => c.name === tankName);
      const bnk = !cat ? this.lastFrame?.bunkers?.find((b) => b.name === tankName) : null;
      const pos = cat ? cat.pos : (bnk ? bnk.center : null);
      if (pos && typeof this.spatialFn === 'function') {
        const sp = this.spatialFn(pos);
        if (sp) {
          const minGain = isLive ? 0.55 : (bnk ? 0.42 : 0.22);
          gainNode.gain.value = clamp(Math.max(minGain, sp.gain), 0.15, 1.0);
          if (panNode && Number.isFinite(sp.pan)) {
            panNode.pan.value = clamp(sp.pan * (isLive ? 0.55 : (bnk ? 0.65 : 0.85)), -0.85, 0.85);
          }
          return;
        }
      }
      gainNode.gain.value = isLive ? 0.95 : (bnk ? 0.82 : 0.72);
      if (panNode) panNode.pan.value = 0;
    }

    _stopChatterAudio() {
      const a = this.currentChatter?.audio;
      if (a) {
        try { a.src.stop(); } catch {}
        this.currentChatter.audio = null;
      }
      if (this.speechUtterance && global.speechSynthesis) {
        try { global.speechSynthesis.cancel(); } catch {}
        this.speechUtterance = null;
      }
      if (this.currentChatter?.bubble) {
        this.currentChatter.bubble.fade = this.currentChatter.bubble.fade || 0.25;
      }
      this.currentChatter = null;
    }

    stopAllAudio() {
      this._stopChatterAudio();
      this.liveQueue.length = 0;
      if (this.livePlaying?.audio) {
        try { this.livePlaying.audio.src.stop(); } catch {}
      }
      this.livePlaying = null;
    }

    // ---------- Speech Bubbles & Per-Frame Update ----------

    _showBubble(spec) {
      const el = document.createElement('div');
      const kindCls = spec.live ? ' live' : (spec.isBunker ? ' bunker' : '');
      el.className = 'slingo-talk-bubble' + kindCls;
      const badge = spec.live
        ? '<span class="stb-badge">LIVE</span>'
        : (spec.isBunker ? '<span class="stb-badge bunker">PA</span>' : '');
      const displayLabel = spec.isBunker ? `📢 ${spec.label}` : spec.label;
      el.innerHTML = `<div class="stb-head"><span style="color:${spec.color}">${escapeHtml(displayLabel)}</span>${badge}</div><span class="stb-text">${escapeHtml(spec.text)}</span>`;
      this.layer.appendChild(el);

      // Replace older bubble from the same tank
      for (const o of this.bubbles) {
        if (o.tankName === spec.tankName) o.fade = Math.min(o.fade || 0.2, 0.2);
      }

      const b = {
        el,
        tankName: spec.tankName,
        text: spec.text,
        pos: spec.pos,
        until: this.simTime + spec.duration,
        fade: 0,
        sub: null,
      };
      this.bubbles.push(b);

      // Also render in bottom-center subtitle strip so speech is always readable in fullscreen
      const subEl = document.createElement('div');
      subEl.className = 'slingo-sub-item' + kindCls;
      subEl.innerHTML = `<b style="color:${spec.color}">${escapeHtml(displayLabel)}</b><span>${escapeHtml(spec.text)}</span>`;
      this.subtitleBar.appendChild(subEl);
      const sub = {
        el: subEl,
        tankName: spec.tankName,
        text: spec.text,
        until: this.simTime + spec.duration,
        fade: 0,
      };
      this.subtitles.push(sub);
      b.sub = sub;
      while (this.subtitles.length > 2) {
        const old = this.subtitles.shift();
        old.el.remove();
      }
      return b;
    }

    clearBubbles() {
      for (const b of this.bubbles) b.el.remove();
      this.bubbles.length = 0;
      for (const s of this.subtitles) s.el.remove();
      this.subtitles.length = 0;
    }

    update(dt, projectFn) {
      const safeDt = Math.min(Math.max(dt || 0, 0), 0.1);
      this.simTime += safeDt;

      // Auto-send voice-IME text shortly after middle-mouse Push-to-Talk release
      if (this.pttSendAt > 0 && !this.pttHolding && !this.pttComposing && this.simTime >= this.pttSendAt) {
        this.pttSendAt = 0;
        this.pttReleasedUntil = 0;
        if (this.inputEl.value.trim()) {
          this._submitInput();
          this.inputEl.blur();
        }
      }

      // Update active autonomous chatter
      if (this.currentChatter) {
        const u = this.currentChatter;
        if (u.audio) this._spatializeNode(u.tankName, u.audio.gain, u.audio.pan, false);
        if (this.simTime > u.until && !u.audio) {
          if (u.bubble) u.bubble.fade = u.bubble.fade || 0.35;
          this.currentChatter = null;
          this.globalGap = u.isBunker ? (0.7 + Math.random() * 0.8) : (2.8 + Math.random() * 2.5);
        }
      } else if (this.globalGap > 0) {
        this.globalGap -= safeDt;
      }

      // Update spatialization for active live TTS
      if (this.livePlaying && this.livePlaying.audio) {
        this._spatializeNode(this.livePlaying.tankName, this.livePlaying.audio.gain, this.livePlaying.audio.pan, true);
      }

      // Occasional ambient taunt if battle is quiet
      if (this.mode !== 'off' && this.lastFrame && !this.lastFrame.game_over && !this.livePlaying && !this.currentChatter) {
        this.ambientTimer -= safeDt;
        if (this.ambientTimer <= 0) {
          this.ambientTimer = 11 + Math.random() * 9;
          const aliveAI = (this.lastFrame.catapults || []).filter((c) => c.alive && c.controller !== 'human');
          if (aliveAI.length) {
            const pick = aliveAI[(Math.random() * aliveAI.length) | 0];
            this.sayEvent(pick, 'taunt', 0.55);
          }
        }

        // High-frequency chatty bunker PA broadcast when bunkers are active
        const activeBunkers = (this.lastFrame.bunkers || []).filter((b) => b && !b.destroyed);
        if (activeBunkers.length) {
          this.bunkerAmbientTimer -= safeDt;
          if (this.bunkerAmbientTimer <= 0) {
            this.bunkerAmbientTimer = 5.5 + Math.random() * 4.5;
            const pickB = activeBunkers[(Math.random() * activeBunkers.length) | 0];
            this.sayBunkerEvent(pickB, 'ambient', 0.92);
          }
        }
      }

      // Position and fade bubbles (pinned to top of viewport, horizontally tracking each tank)
      const byName = new Map();
      for (const c of this.lastFrame?.catapults || []) byName.set(c.name, c);
      const bunkersByName = new Map();
      for (const b of this.lastFrame?.bunkers || []) bunkersByName.set(b.name, b);
      const cRect = this.container === document.body
        ? { left: 0, top: 0, width: global.innerWidth, height: global.innerHeight }
        : this.container.getBoundingClientRect();

      for (let i = this.bubbles.length - 1; i >= 0; i--) {
        const b = this.bubbles[i];
        const liveCat = byName.get(b.tankName);
        if (liveCat && liveCat.pos) {
          b.pos = liveCat.pos;
        } else {
          const liveBnk = bunkersByName.get(b.tankName);
          if (liveBnk && liveBnk.center) {
            b.pos = { x: liveBnk.center.x, y: liveBnk.center.y, z: (liveBnk.center.z || 0) + 10 };
          }
        }

        if (this.simTime > b.until && !b.fade) {
          b.fade = 0.35;
        }
        if (b.fade > 0) {
          b.fade -= safeDt;
          b.el.style.opacity = clamp(b.fade / 0.35, 0, 1).toFixed(2);
          if (b.fade <= 0) {
            b.el.remove();
            this.bubbles.splice(i, 1);
          }
        }
      }

      if (typeof projectFn === 'function' && cRect.width > 0 && cRect.height > 0) {
        const topY = 14;
        const gap = 8;
        const placed = [];
        for (const b of this.bubbles) {
          if (!b.pos) continue;
          const p = projectFn(b.pos);
          if (!p) continue;
          let x = p.x - cRect.left;
          const projY = p.y - cRect.top;
          const behind = !!p.behind;
          if (behind) {
            x = cRect.width - x;
          }
          const w = b.el.offsetWidth || 200;
          const h = b.el.offsetHeight || 56;
          const padX = Math.min(w * 0.5 + 12, cRect.width * 0.45);
          const off = behind || x < padX || x > cRect.width - padX || projY < 0 || projY > cRect.height;
          x = clamp(x, padX, cRect.width - padX);

          const left = x - w * 0.5;
          const right = x + w * 0.5;
          let y = topY;
          let moved = true;
          while (moved) {
            moved = false;
            for (const o of placed) {
              if (left < o.right + gap && right > o.left - gap && y < o.bottom + gap && y + h > o.top - gap) {
                y = o.bottom + gap;
                moved = true;
              }
            }
          }
          placed.push({ left, right, top: y, bottom: y + h });

          b.el.classList.toggle('offscreen', off);
          b.el.style.transform = `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px) translate(-50%, 0)`;
        }
      }

      // Fade and clean up bottom-center subtitles
      for (let i = this.subtitles.length - 1; i >= 0; i--) {
        const s = this.subtitles[i];
        if (this.simTime > s.until && !s.fade) {
          s.fade = 0.35;
        }
        if (s.fade > 0) {
          s.fade -= safeDt;
          s.el.style.opacity = clamp(s.fade / 0.35, 0, 1).toFixed(2);
          if (s.fade <= 0) {
            s.el.remove();
            this.subtitles.splice(i, 1);
          }
        }
      }
    }
  }

  global.SlingoChatter = SlingoChatter;
})(window);
