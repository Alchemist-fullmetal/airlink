(function(){
'use strict';
const h = React.createElement, KEY = 'airlink-walk-v4', MAX = 3600;
const modes = { bluetooth: 'Bluetooth PAN', 'wifi-hotspot': 'Wi-Fi · iPhone hotspot', 'wifi-router': 'Wi-Fi · shared router', wifi: 'Wi-Fi · unspecified', vpn: 'Private VPN · Tailscale', other: 'Other / unknown' };
const zones = ['Unmarked', 'Same room', 'Outside room', 'Same floor', 'Different floor', 'Outdoors'];
const fmt = v => v == null ? '—' : Math.round(v) + ' ms';
const dur = v => {
    let s = Math.max(0, Math.floor(v / 1000));
    return [Math.floor(s / 3600), Math.floor(s / 60) % 60, s % 60].map(x => String(x).padStart(2, '0')).join(':').replace(/^00:/, '');
};
const icons = {
    mute:'M3 9h4l5-4v14l-5-4H3z M16 9l6 6 M22 9l-6 6',
    volumeDown:'M3 9h4l5-4v14l-5-4H3z M16 12h6',
    volumeUp:'M3 9h4l5-4v14l-5-4H3z M16 12h6 M19 9v6',
    home: 'M3 10.5 12 3l9 7.5V21h-6v-7H9v7H3z',
    grid: 'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z',
    folder: 'M3 6h7l2 2h9v12H3z',
    copy: 'M8 8h12v12H8z M4 16V4h12',
    paste: 'M8 5H5v16h14V5h-3 M8 3h8v5H8z',
    cut: 'M6 15a3 3 0 1 0 0 6 3 3 0 0 0 0-6 M6 3a3 3 0 1 0 0 6 3 3 0 0 0 0-6 M8 8l13 13 M8 16L21 3',
    undo: 'M4 10l5-5 M4 10l5 5 M4 10h11a5 5 0 0 1 0 10',
    redo: 'M20 10l-5-5 M20 10l-5 5 M20 10H9a5 5 0 0 0 0 10',
    select: 'M3 8V3h5 M16 3h5v5 M21 16v5h-5 M8 21H3v-5 M8 8h8v8H8z',
    switch: 'M3 7h17l-4-4 M21 17H4l4 4',
    close: 'M5 5l14 14M19 5L5 19',
    camera: 'M3 6h4l2-3h6l2 3h4v15H3z M12 9a4 4 0 1 0 0 8 4 4 0 0 0 0-8',
    bolt: 'M13 2L4 14h7l-1 8 10-12h-7z',
    file: 'M6 3h8l4 4v14H6z M14 3v5h5',
    upload: 'M12 16V3m-5 5 5-5 5 5M4 16v5h16v-5',
    download: 'M12 3v13m-5-5 5 5 5-5M4 16v5h16v-5',
    mouseLeft: 'M8 4h8a4 4 0 0 1 4 4v8a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V8a4 4 0 0 1 4-4 M12 4v7 M5 11h14 M7 7h3 M7 9h3',
    mouseRight: 'M8 4h8a4 4 0 0 1 4 4v8a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V8a4 4 0 0 1 4-4 M12 4v7 M5 11h14 M14 7h3 M14 9h3',
    mouse: 'M8 4h8a4 4 0 0 1 4 4v8a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4V8a4 4 0 0 1 4-4 M12 4v7',
    keyboard: 'M3 6h18v12H3z M6 9h1m3 0h1m3 0h1m3 0h1 M6 12h1m3 0h1m3 0h1m3 0h1 M7 15h10',
    media: 'M5 8v8m4-12v16m4-14v12m4-9v6m4-5v4',
    lock: 'M5 11h14v10H5z M8 11V7a4 4 0 0 1 8 0v4',
    monitor: 'M3 4h18v13H3z M8 21h8m-4-4v4',
    link: 'M10 13a4 4 0 0 0 6 0l4-4a4 4 0 0 0-6-6l-2 2 M14 11a4 4 0 0 0-6 0l-4 4a4 4 0 0 0 6 6l2-2',
    arrow: 'M4 12h15m-6-6 6 6-6 6',
    back: 'm14 5-7 7 7 7',
    plus: 'M12 5v14M5 12h14',
    info: 'M12 11v6m0-10v.1 M12 2a10 10 0 1 0 0 20 10 10 0 0 0 0-20',
    refresh: 'M20 7v5h-5 M4 17v-5h5 M5 9a8 8 0 0 1 13-4l2 3 M19 15a8 8 0 0 1-13 4l-2-3',
    chart: 'M5 19v-6m7 6V5m7 14V9'
};
function brandLogo() {
    return h('svg', {viewBox:'0 0 40 40', className:'air-mark', 'aria-hidden':true},
        h('defs', null, h('linearGradient',{id:'mark-gradient',x1:'0',y1:'0',x2:'1',y2:'1'},h('stop',{stopColor:'#f5e9ff'}),h('stop',{offset:'.44',stopColor:'#ba90ff'}),h('stop',{offset:'1',stopColor:'#6140cb'}))),
        h('path',{d:'M7 30 16.5 10 Q20 3 24 10 L34 30 Q36 35 30 34 L20 29 10 34 Q4 36 7 30Z',fill:'url(#mark-gradient)'}),
        h('path',{d:'M13 28 20 15 25 25 20 23Z',fill:'#20162e'}),
        h('path',{d:'M8 29 16 11 Q20 4 23 10',fill:'none',stroke:'#f6e8ff',strokeOpacity:'.65',strokeWidth:'.8'}));
}
// Fluid v2 optical paths. Animate only decorative, non-input artwork.
function KitRibbon(p) {
    const id = 'wave-' + p.id;
    const paths = [
        'M-30 278 C 48 234 62 184 153 164 S 309 134 365 -18',
        'M-30 278 C 74 256 65 158 161 155 S 316 115 365 -18',
        'M-30 278 C 43 213 103 207 178 169 S 282 104 365 -18'
    ];
    const morph = closed => p.hero && !fluidReduced() ? h('animate', {
        attributeName: 'd', dur: '10s', repeatCount: 'indefinite',
        values: paths.concat(paths[0]).map(x => x + (closed ? ' L 365 280 Z' : '')).join(';'),
        keyTimes: '0;.33;.66;1', calcMode: 'spline', keySplines: '.42 0 .58 1;.42 0 .58 1;.42 0 .58 1'
    }) : null;
    return h('svg', {className:'kit-wave '+(p.hero?'kit-hero-wave':''), viewBox:'0 0 340 250', preserveAspectRatio:'none','aria-hidden':true},
        h('defs',null,
            h('linearGradient',{id,x1:'10%',y1:'100%',x2:'90%',y2:'0%'},h('stop',{stopColor:'#151022',stopOpacity:'.05'}),h('stop',{offset:'.38',stopColor:'#68489d',stopOpacity:'.34'}),h('stop',{offset:'.68',stopColor:'#af86ee',stopOpacity:'.62'}),h('stop',{offset:'1',stopColor:'#d5baff',stopOpacity:'.05'})),
            h('linearGradient',{id:id+'-edge',x1:'0%',y1:'100%',x2:'100%',y2:'0%'},h('stop',{stopColor:'#a475e7',stopOpacity:0}),h('stop',{offset:'.36',stopColor:'#b78cfb',stopOpacity:'.7'}),h('stop',{offset:'.6',stopColor:'#f0ddff',stopOpacity:'.98'}),h('stop',{offset:'1',stopColor:'#be9bf7',stopOpacity:'.1'})),
            h('filter',{id:id+'-blur',x:'-35%',y:'-35%',width:'170%',height:'170%'},h('feGaussianBlur',{stdDeviation:5}))),
        h('path',{d:paths[0]+' L 365 280 Z',fill:'url(#'+id+')'},morph(true)),
        h('path',{d:paths[0],stroke:'url(#'+id+'-edge)',strokeWidth:12,fill:'none',filter:'url(#'+id+'-blur)'},morph(false)),
        h('path',{d:paths[0],stroke:'url(#'+id+'-edge)',strokeWidth:1.8,fill:'none'},morph(false)));
}

function folderArt(){return h('span',{className:'kit-folder-art','aria-hidden':true});}
function laptopArt() {
    return h('svg',{viewBox:'0 0 104 76',className:'laptop-art','aria-hidden':true},
        h('defs',null,h('linearGradient',{id:'laptop-screen',x1:'0',y1:'1',x2:'1',y2:'0'},h('stop',{stopColor:'#1b143a'}),h('stop',{offset:'.65',stopColor:'#7753c9'}),h('stop',{offset:'1',stopColor:'#e1baff'}))),
        h('rect',{x:10,y:5,width:84,height:59,rx:5,fill:'#15151c',stroke:'#92909f'}),
        h('rect',{x:14,y:9,width:76,height:50,rx:2,fill:'url(#laptop-screen)'}),
        h('path',{d:'M14 51 Q38 12 57 35 T90 14 L90 59H14Z',fill:'#b194fc',opacity:'.6'}),
        h('path',{d:'M14 52 Q44 64 90 22 V59H14Z',fill:'#221745',opacity:'.85'}),
        h('path',{d:'M9 64H95L103 69Q101 73 94 73H10Q2 73 1 69Z',fill:'#b4b3bf'}),h('path',{d:'M43 64h18l-2 3H45Z',fill:'#595867'}));
}
function icon(n) {
    return h('svg', { viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', strokeWidth: 1.65, strokeLinecap: 'round', strokeLinejoin: 'round', 'aria-hidden': true }, h('path', { d: icons[n] }));
}
// Fluid v2 spring motion is decorative only: no command dispatch, pointer capture,
// or geometry changes on the touchpad or hold-to-drag button.
const fluidMedia = typeof window !== 'undefined' && window.matchMedia ? window.matchMedia('(prefers-reduced-motion: reduce)') : {matches:true};
function fluidReduced() { return fluidMedia.matches; }
const fluidSprings = new WeakMap(), fluidHeld = new Map();
function fluidSpring(el, target) {
    if (!el || fluidReduced()) return;
    let m = fluidSprings.get(el);
    if (!m) { m = {x:1,v:0,target:1,raf:0,t:0}; fluidSprings.set(el,m); }
    m.target = target;
    if (m.raf) return;
    m.t = performance.now();
    function tick(now) {
        if (!document.documentElement.contains(el) || document.hidden || fluidReduced()) {
            m.raf=0; m.x=1; m.v=0; el.style.removeProperty('--press'); return;
        }
        const dt=Math.min(.032,Math.max(.001,(now-m.t)/1000));
        m.t=now; m.v+=(m.target-m.x)*240*dt; m.v*=Math.exp(-19*dt); m.x+=m.v*dt;
        if (Math.abs(m.target-m.x)<.0008 && Math.abs(m.v)<.008) {
            m.x=m.target; m.v=0; m.raf=0; el.style.setProperty('--press',m.x); return;
        }
        el.style.setProperty('--press',m.x.toFixed(4)); m.raf=requestAnimationFrame(tick);
    }
    m.raf=requestAnimationFrame(tick);
}
function glassPress(e) {
    const el=e.currentTarget;
    if (!el || el.disabled) return;
    const rect=el.getBoundingClientRect(), point=e.touches&&e.touches.length?e.touches[0]:e;
    if (!rect.width || !rect.height || !Number.isFinite(point.clientX) || !Number.isFinite(point.clientY)) return;
    const x=Math.max(0,Math.min(1,(point.clientX-rect.left)/rect.width)),y=Math.max(0,Math.min(1,(point.clientY-rect.top)/rect.height));
    el.style.setProperty('--mx',x*100+'%'); el.style.setProperty('--my',y*100+'%');
    el.style.setProperty('--rx',((.5-y)*2.5).toFixed(2)+'deg'); el.style.setProperty('--ry',((x-.5)*3).toFixed(2)+'deg');
}
function fluidRelease(id) {
    const el=fluidHeld.get(id); if (!el) return;
    fluidHeld.delete(id); el.removeAttribute('data-fluid-down');
    el.style.setProperty('--rx','0deg'); el.style.setProperty('--ry','0deg'); fluidSpring(el,1);
}
function fluidReset() { for (const id of fluidHeld.keys()) fluidRelease(id); }
// Native events work with React 16 without changing any action handlers.
if (typeof document !== 'undefined') {
document.addEventListener('pointerdown',e=>{
    const el=e.target.closest && e.target.closest('button.fluid-button');
    if (!el || el.disabled || e.button!==0 || fluidReduced()) return;
    fluidRelease(e.pointerId); glassPress({currentTarget:el,clientX:e.clientX,clientY:e.clientY});
    fluidHeld.set(e.pointerId,el); el.setAttribute('data-fluid-down',''); fluidSpring(el,.95);
},true);
for (const event of ['pointerup','pointercancel','lostpointercapture']) document.addEventListener(event,e=>fluidRelease(e.pointerId),true);
window.addEventListener('blur',fluidReset);
document.addEventListener('visibilitychange',()=>{if(document.hidden)fluidReset();});
function fluidMotionPreference() {
    if (fluidReduced()) fluidReset();
    document.querySelectorAll('.kit-hero-wave').forEach(svg=>{
        if (fluidReduced() && svg.pauseAnimations) { svg.setCurrentTime(0); svg.pauseAnimations(); }
        else if (svg.unpauseAnimations) svg.unpauseAnimations();
    });
}
if (fluidMedia.addEventListener) fluidMedia.addEventListener('change',fluidMotionPreference);
else if (fluidMedia.addListener) fluidMedia.addListener(fluidMotionPreference);
}
const btn = (text, fn, cls = 'pill', extra = {}) => h('button', Object.assign({ className: cls + (extra.ref || cls.includes('file-name-action') ? '' : ' fluid-button'), type:'button', onClick:fn, onMouseDown:glassPress, onTouchStart:glassPress },extra),text);
// Lens uses the actual selected item; it never participates in hit testing.
function fluidLens(index, count, tab = false) {
    return h('span',{className:'fluid-lens'+(tab?' fluid-tab-lens':''),'aria-hidden':true,key:'fluid-lens',style:{'--fluid-index':index,'--fluid-count':count}});
}

const orb = () => h('div', { className: 'orb', 'aria-hidden': true }, h('i'), h('b'));
const arc = () => h('svg', { viewBox: '0 0 150 46', className: 'arc', 'aria-hidden': true }, h('path', { d: 'M6 37 Q75 -9 144 37', stroke: '#758091', strokeWidth: 1.5, strokeDasharray: '3 4', fill: 'none' }), h('circle', { cx: 6, cy: 37, r: 3, fill: '#586678' }), h('circle', { cx: 144, cy: 37, r: 3, fill: '#a8b2c3' }));
function stats(a) {
    const ok = a.filter(x => x.rtt !== null), v = ok.map(x => x.rtt).sort((x, y) => x - y);
    let longest = 0, streak = 0, up = 0, down = 0, reconnect = 0, lossEvents = 0, j = [], prev = null;
    for (const x of a) {
        if (prev && x.segment === prev.segment && x.t >= prev.t && x.t - prev.t <= 6000) {
            const dt = x.t - prev.t;
            if (prev.rtt !== null && x.rtt !== null) {
                up += dt;
                streak += dt;
                j.push(Math.abs(x.rtt - prev.rtt));
            }
            else {
                streak = 0;
                if (prev.rtt === null && x.rtt === null)
                    down += dt;
                if (prev.rtt === null && x.rtt !== null)
                    reconnect++;
                if (prev.rtt !== null && x.rtt === null)
                    lossEvents++;
            }
        }
        else {
            streak = 0;
        }
        longest = Math.max(longest, streak);
        prev = x;
    }
    const mean = x => x.length ? x.reduce((a, b) => a + b, 0) / x.length : null;
    return { n: a.length, ok: ok.length, reliability: a.length ? 100 * ok.length / a.length : null, avg: mean(v), p95: v.length ? v[Math.ceil(v.length * .95) - 1] : null, jitter: mean(j), longest, up, down, reconnect, lossEvents };
}
function quality(s) {
    if (!s.n)
        return 'Measuring';
    if (!s.ok)
        return 'Disconnected';
    if (s.reliability < 90 || s.p95 > 250)
        return 'Poor';
    if (s.reliability < 98 || s.p95 > 150)
        return 'Fair';
    if (s.p95 > 60)
        return 'Good';
    return 'Excellent';
}
function graph(samples) {
    const a = samples.slice(-60), max = Math.max(100, ...a.map(x => x.rtt || 0));
    let d = '', prev = null;
    const pts = a.map((v, i) => ({ v, x: 5 + i * 310 / Math.max(1, a.length - 1), y: v.rtt === null ? 86 : 78 - v.rtt / max * 65 }));
    for (const p of pts) {
        if (p.v.rtt === null) {
            prev = null;
            continue;
        }
        d += (prev && p.v.segment === prev.v.segment && p.v.t - prev.v.t <= 6000 ? 'L' : 'M') + p.x + ' ' + p.y + ' ';
        prev = p;
    }
    return h('svg', { className: 'chart', viewBox: '0 0 320 92', role: 'img', 'aria-label': 'Last 60 probe latencies; red points are failed requests' }, h('path', { d: 'M5 18H315 M5 48H315 M5 78H315', stroke: '#78869a', strokeOpacity: .25, strokeDasharray: '3 5' }), h('path', { d, fill: 'none', stroke: '#5869a4', strokeWidth: 2 }), pts.map((p, i) => h('circle', { key: i, cx: p.x, cy: p.y, r: 2.5, fill: p.v.rtt === null ? '#be6263' : '#6576b0' })));
}
function readLocal(key, fallback, limit) {
    try {
        const value = JSON.parse(localStorage.getItem(key));
        return limit ? (Array.isArray(value) ? value.slice(0, limit) : fallback) : (value ?? fallback);
    }
    catch {
        return fallback;
    }
}
function writeLocal(key, value) {
    try {
        localStorage.setItem(key, JSON.stringify(value));
    }
    catch { }
}
function readStore() {
    try {
        return JSON.parse(localStorage.getItem(KEY) || '[]').filter(valid).slice(0, 40);
    }
    catch {
        return [];
    }
}
function valid(r) {
    return r && typeof r.id === 'string' && Object.prototype.hasOwnProperty.call(modes, r.mode) && typeof r.date === 'string' && Number.isFinite(r.start) && Number.isFinite(r.end) && r.end >= r.start && Array.isArray(r.samples) && r.samples.length <= MAX && r.samples.every((x, i) => x && Number.isFinite(x.t) && x.t >= r.start && x.t <= r.end && (!i || x.t >= r.samples[i - 1].t) && Number.isInteger(x.segment) && zones.includes(x.zone) && (x.rtt === null || (Number.isFinite(x.rtt) && x.rtt >= 0 && x.rtt <= 10000)) && (x.distance == null || (Number.isFinite(x.distance) && x.distance >= 0 && x.distance <= 10000)));
}
function download(name, body, type) {
    const url = URL.createObjectURL(new Blob([body], { type })), a = document.createElement('a');
    a.href = url;
    a.download = name;
    document.body.appendChild(a);
    a.click();
    a.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1500);
}
const csv = x => '"' + String(x == null ? '' : x).replace(/"/g, '""') + '"';
// A single floating point accumulator preserves fractions across dispatch and clicks.
const takeDelta = (v, max) => Math.max(-max, Math.min(max, Math.trunc(v + Math.sign(v) * 1e-9)));
class App extends React.Component {
    constructor(p) {
        super(p);
        this.state = {
            page: 'home',
            mode: null,
            adapter: '',
            status: 'checking',
            rtt: null,
            replies: 0,
            history: [],
            records: readStore(),
            baseline: [],
            zone: 'Unmarked',
            distance: '',
            running: false,
            paused: false,
            samples: [],
            message: '',
            result: null,
            now: Date.now()
        };
        this.live = null;
        this.endpoints = [{ url: new URL('./', location.href).href, mode: null }];
        this.activeURL = this.endpoints[0].url;
        this.session = '';
        this.seq = 0;
        this.inputBusy = false;
        this.ws = null;
        this.wsReady = false;
        this.wsPending = new Map();
        this.wsRetry = 0;
        this.wsOpening = false;
        this.transportEpoch = 0;
        this.state.transport = 'HTTPS';
        this.motionWindow = 3;
        this.motionRTT = 0;
        this.lastDiagSave = 0;
        this.state.keyboardMode = 'shortcuts';
        this.state.shortcuts = readLocal('airlink-shortcuts-v1', [], 24).filter(x => Array.isArray(x) && typeof x[0] === 'string' && typeof x[1] === 'string' && Array.isArray(x[2]) && x[2].every(m => ['ctrl', 'alt', 'shift', 'win'].includes(m)));
        this.state.shortcutEditor = false;
        this.state.shortcutName = '';
        this.state.shortcutKey = 'a';
        this.state.shortcutMods = [];
        this.dx = 0;
        this.dy = 0;
        this.state.menuIndex = 0;
        this.state.pairCode = '';
        this.state.text = '';
        this.state.controlMessage = '';
        this.state.authorized = false;
        this.state.controls = false;
        this.state.remoteTab = 'mouse';
        this.state.mods = [];
        this.state.scrollMode = false;
        this.keyQueue = [];
        this.keyDraining = false;
        this.scrollX = 0;
        this.scrollY = 0;
        this.points = new Map();
        this.gesture = null;
        this.tap = null;
        this.state.sounds = window.AirSound.enabled;
        this.state.soundLevel = window.AirSound.level;
        this.state.soundStyle = window.AirSound.style;
        this.state.orbitCategory = '';
        this.navigationEpoch = 0;
        this.state.padFullscreen = false;
        this.state.orbitFavourites = readLocal('airlink-orbit-favourites', ['mute','down','up','explorer','desktop'], 8).filter(x => ['mute','down','up','explorer','desktop','lock','screenshot','switch'].includes(x));
        this.state.more = false;
        this.state.adaptive = true;
        this.state.sensitivity = 1;
        this.state.dragging = false;
        this.dragPress = null;
        this.dragHeld = false;
        this.dragAck = false;
        this.dragEpoch = 0;
        this.state.audio = {};
        this.state.playback = {};
        this.state.levels = [];
        this.state.mediaNote = '';
        this.state.diagOn = false;
        this.state.diagCount = 0;
        this.state.diagSavePC = readLocal('airlink-recordings-autosave', false);
        this.state.diagSaving = false;
        this.state.diagSaveNote = '';
        this.transferHistory = readLocal('airlink-transfer-history', [], 50);
        this.transferSerial = 0;
        this.diag = [];
        this.diagTruncated = false;
        try {
            const d = JSON.parse(localStorage.getItem('airlink-diagnostics-056') || localStorage.getItem('airlink-diagnostics-055') || 'null');
            if (d && Array.isArray(d.events)) {
                this.diag = d.events.slice(0, 20000);
                this.diagStart = d.start;
                this.diagMeta = d.meta;
                this.diagTruncated = !!d.truncated;
                this.state.diagCount = this.diag.length;
            }
        }
        catch { }
        this.gen = 0;
        this.busy = false;
        this.alive = true;
        this.bindPad = this.bindPad.bind(this);
        this.bindDragButton = this.bindDragButton.bind(this);
        this.bindSeek = this.bindSeek.bind(this);
        this.bindVolume = this.bindVolume.bind(this);
        this.tick = this.tick.bind(this);
        this.visible = this.visible.bind(this);
    }
    componentDidMount() {
        document.addEventListener('visibilitychange', this.visible);
        this.networkChange=()=>{if(!this.alive||document.hidden)return;this.gen++;this.transportEpoch++;if(this.session){this.needsRecovery=true;this.setState({status:'checking',authorized:false});}this.resetGesture();this.closeSocket();this.wsRetry=0;this.keyQueue.splice(0).forEach(x=>x.resolve(false));this.dx=this.dy=0;clearTimeout(this.timer);this.diagEvent('network-transition',{online:navigator.onLine===true});if(!this.busy)this.tick();};window.addEventListener('online',this.networkChange);window.addEventListener('offline',this.networkChange);
        this.clock = setInterval(() => {
            if (this.live)
                this.setState({ now: Date.now() });
        }, 500);
        fetch('baseline.json', { cache: 'no-store' }).then(r => r.json()).then(b => this.setState({ baseline: b })).catch(() => { });
        fetch('endpoints', { cache: 'no-store' }).then(r => r.json()).then(d => {
            if (Array.isArray(d.endpoints) && d.endpoints.length) {
                this.endpoints = d.endpoints;
                this.setState({ controls: d.controls });
            }
        }).catch(() => { });
        this.moveTimer = setInterval(() => this.flushMove(), 16);
        this.audioTimer = setInterval(() => this.pollAudio(), 250);
        this.playbackTimer = setInterval(() => this.pollPlayback(), 5000);
        this.tick();
    }
    componentWillUnmount() {
        this.alive = false;
        clearInterval(this.clock);
        clearInterval(this.moveTimer);
        clearInterval(this.audioTimer);
        clearInterval(this.playbackTimer);
        clearTimeout(this.diagCheckpoint);
        this.resetGesture();
        this.closeSocket();
        clearTimeout(this.timer);
        if (this.ctrl)
            this.ctrl.abort();
        window.removeEventListener('online',this.networkChange);window.removeEventListener('offline',this.networkChange);document.removeEventListener('visibilitychange', this.visible);
    }
    persist(records) {
        try {
            localStorage.setItem(KEY, JSON.stringify(records));
            return true;
        }
        catch {
            return false;
        }
    }
    checkpoint() {
        if (!this.live)
            return;
        try {
            localStorage.setItem(KEY + '-draft', JSON.stringify(Object.assign({}, this.live, { url: undefined, end: Date.now() })));
        }
        catch { }
    }
    visible() {
        this.diagEvent('visibility', { hidden: document.hidden });
        this.saveDiag();
        this.gen++;
        clearTimeout(this.timer);
        if (this.ctrl)
            this.ctrl.abort();
        if (document.hidden) {
            this.hiddenAt = Date.now();
            this.resetGesture();
            this.closeSocket();
            this.transportEpoch++;
            this.keyQueue.splice(0).forEach(x => x.resolve(false));
            this.dx = this.dy = this.scrollX = this.scrollY = 0;
            if (this.live) {
                this.live.segment++;
                this.checkpoint();
            }
            this.setState({ paused: true, status: 'paused', mods: [] });
            // Keep the token in memory only. No background keepalives or input.
            return;
        }
        const generation = this.gen, session = this.session, hiddenFor = Date.now() - (this.hiddenAt || 0);
        this.hiddenAt = 0;
        this.setState({ paused: false, status: 'checking' });
        this.resumePromise = this.resumeVisible(generation, session, hiddenFor);
    }
    async resumeVisible(generation, session, hiddenFor) {
        try {
            if (session) {
                if (hiddenFor >= 15000)
                    throw Error('Background interval exceeded session limit.');
                // The host remains authoritative: STOP, idle expiry, desktop lock and IP checks still apply.
                await this.request('keep', {}, true);
                if (generation !== this.gen || document.hidden || session !== this.session)
                    return false;
                this.lastKeep = Date.now();
                this.wsRetry = 0;
                this.setState({ status: 'online', authorized: true });
            }
            return !!this.session;
        }
        catch (e) {
            if (generation === this.gen && session === this.session) {
                this.session = '';
                this.closeSocket();
                this.setState({ authorized: false, controlMessage: 'Session unavailable after backgrounding. Pair again.' });
            }
            return false;
        }
        finally {
            if (generation === this.gen && !document.hidden) {
                this.resumePromise = null;
                this.tick();
            }
        }
    }
    async readyForFiles() {
        if (document.hidden) {
            await new Promise(resolve => {
                let timer;
                const done = () => {
                    clearTimeout(timer);
                    document.removeEventListener('visibilitychange', changed);
                    resolve();
                };
                const changed = () => {
                    if (!document.hidden)
                        done();
                };
                document.addEventListener('visibilitychange', changed);
                timer = setTimeout(done, 15000);
            });
        }
        if (this.resumePromise)
            await this.resumePromise;
        if (document.hidden || !this.session || !this.state.authorized)
            throw Error('Session expired or stopped. Pair again and select the file again.');
        if (this.state.status !== 'online')
            throw Error('PC is offline. Reconnect before transferring.');
    }
    async probe(ep) {
        const start = performance.now(), c = new AbortController(), timeout = setTimeout(() => c.abort(), 2500);
        try {
            const r = await fetch(ep.url + 'ping', { cache: 'no-store', signal: c.signal });
            if (!r.ok)
                throw Error();
            const data = await r.json();
            if (data.ok !== true || !Object.prototype.hasOwnProperty.call(modes, data.mode))
                throw Error();
            return { ep, data, v: Math.round(performance.now() - start) };
        }
        catch {
            return { ep, data: null, v: null };
        }
        finally {
            clearTimeout(timeout);
        }
    }
    async tick() {
        if (!this.alive || document.hidden)
            return;
        if (this.busy) {
            this.timer = setTimeout(this.tick, 100);
            return;
        }
        this.busy = true;
        const gen = this.gen, run = this.live, zone = this.state.zone, distance = this.state.distance.trim() === '' ? null : Number(this.state.distance), start = performance.now();
        let tests = run ? [this.endpoints.find(e => e.url === run.url) || { url: run.url }] : this.endpoints;
        let results = await Promise.all(tests.map(e => this.probe(e)));
        this.busy = false;
        if (!this.alive)
            return;
        if (gen === this.gen && !document.hidden) {
            const now = Date.now(), good = results.filter(x => x.v !== null).sort((a, b) => a.v - b.v), current = good.find(x => x.ep.url === this.activeURL);
            let best = good[0];
            if (current && best && current.v <= best.v * 1.35 + 15)
                best = current;
            const v = best ? best.v : null, data = best ? best.data : null;
            if (this.lastDiagLink !== (v === null ? 'offline' : 'online')) {
                this.lastDiagLink = v === null ? 'offline' : 'online';
                this.diagEvent('connection', { status: this.lastDiagLink, rtt: v, mode: data ? data.mode : null });
            }
            if (best && !run && best.ep.url !== this.activeURL) {
                this.resetGesture();
                this.closeSocket();
                this.activeURL = best.ep.url;
                this.session = '';
                this.setState({ authorized: false });
                this.wsRetry = 0;
                this.keyQueue.splice(0).forEach(x => x.resolve(false));
                this.dx = this.dy = 0;
                this.setState({ controlMessage: 'Switched to ' + modes[data.mode] });
            }
            if (!best) {
                if(this.session&&!this.needsRecovery){this.needsRecovery=true;this.transportEpoch++;this.setState({authorized:false});}
                this.resetGesture();
                this.closeSocket();
                this.keyQueue.splice(0).forEach(x => x.resolve(false));
                this.dx = this.dy = 0;
            }
            if(best&&this.needsRecovery&&this.session){const token=this.session,endpoint=this.activeURL;this.busy=true;try{const k=await this.request('keep',{},true);if(!this.alive||document.hidden||gen!==this.gen||token!==this.session||endpoint!==this.activeURL)return;if(k?.ok!==true)throw Error('Recovery not confirmed');this.needsRecovery=false;this.lastKeep=now;this.wsRetry=0;this.setState({authorized:true,...(k.permissions?{permissions:k.permissions}:{})});this.diagEvent('session-recovery',{ok:true});}catch{this.diagEvent('session-recovery',{ok:false});}finally{this.busy=false;if(!document.hidden&&this.alive&&gen!==this.gen){clearTimeout(this.timer);this.timer=setTimeout(this.tick,100);}}}if(!this.session)this.needsRecovery=false;
            this.setState(s => ({
                status: v === null ? 'offline' : this.needsRecovery?'checking':'online',
                rtt: v,
                mode: data ? data.mode : s.mode,
                adapter: data ? data.adapter : s.adapter,
                replies: s.replies + (v === null ? 0 : 1),
                history: s.history.concat({ t: now, rtt: v, segment: gen }).slice(-60),
                now
            }));
            if (!this.needsRecovery && this.session && best)
                this.connectSocket();
            if (!this.needsRecovery && !this.heartbeat && this.session && best && now - (this.lastKeep || 0) > 4000) {
                const token=this.session, ep=this.activeURL, beat={}; this.heartbeat=beat;
                const current=()=>this.alive&&!document.hidden&&this.session===token&&this.activeURL===ep&&this.gen===gen;
                this.request('keep',{},true).then(k=>{if(!current())return;if(!k||k.ok!==true)throw Error('Keep not acknowledged');this.lastKeep=Date.now();}).catch(()=>{
                    if(!current())return;this.needsRecovery=true;this.transportEpoch++;this.resetGesture();this.closeSocket();
                    this.setState({authorized:false,status:'checking'});this.diagEvent('heartbeat',{ok:false});
                }).finally(()=>{if(this.heartbeat===beat)this.heartbeat=null;});
            }
            if (run && run === this.live) {
                run.samples.push({ t: now, rtt: v, zone, distance: Number.isFinite(distance) && distance >= 0 && distance <= 10000 ? distance : null, segment: run.segment });
                this.setState({ samples: run.samples.slice() });
                if (run.samples.length % 5 === 0)
                    this.checkpoint();
                if (run.samples.length >= MAX || now - run.start >= 7200000)
                    this.finish('Session limit reached; saved.');
            }
        }
        if (!document.hidden) {
            clearTimeout(this.timer);
            this.timer = setTimeout(this.tick, Math.max(100, 1000 - (performance.now() - start)));
        }
    }
    diagEvent(event, fields = {}) {
        if (!this.state.diagOn || this.diagTruncated)
            return;
        if (this.diag.length >= 20000) {
            this.diagTruncated = true;
            this.saveDiag();
            this.setState({ diagOn: false, diagCount: this.diag.length });
            return;
        }
        this.diag.push({ t: Math.round(performance.now() - this.diagOrigin), event, ...fields });
        if (event === 'stop' || event === 'mark') {
            this.saveDiag();
            this.setState({ diagCount: this.diag.length });
        }
        else if (this.diag.length % 100 === 0) {
            this.setState({ diagCount: this.diag.length });
            if (!this.diagCheckpoint && Date.now() - this.lastDiagSave > 10000) {
                this.diagCheckpoint = setTimeout(() => {
                    this.diagCheckpoint = null;
                    if (!this.points.size && !this.dragHeld && !this.wsPending.size)
                        this.saveDiag();
                }, 1200);
            }
        }
    }
    diagPointer(e) {
        if (!this.state.diagOn)
            return;
        const r = e.currentTarget.getBoundingClientRect();
        this.diagEvent('pointer', {
            type: e.type,
            id: e.pointerId,
            pointer: e.pointerType,
            button: e.button,
            x: Math.round((e.clientX - r.left) * 100) / 100,
            y: Math.round((e.clientY - r.top) * 100) / 100,
            w: Math.round(r.width * 100) / 100,
            h: Math.round(r.height * 100) / 100
        });
    }
    diagData() {
        return { format: 'airlink-replay', schema: 1, version: '0.8.1-hardening', start: this.diagStart, exported: new Date().toISOString(), meta: this.diagMeta, truncated: this.diagTruncated, events: this.diag };
    }
    saveDiag() {
        this.lastDiagSave = Date.now();
        try {
            localStorage.setItem('airlink-diagnostics-056', JSON.stringify(this.diagData()));
        }
        catch { }
    }
    toggleDiag() {
        if (this.state.diagOn) {
            this.diagEvent('stop');
            this.saveDiag();
            this.setState({ diagOn: false, diagCount: this.diag.length }, () => {
                if (this.state.diagSavePC)
                    this.saveDiagPC();
            });
        }
        else {
            if (this.diag.length && this.diagStart) {
                const previous = readLocal('airlink-recording-archive', [], 3).filter(item => item.start !== this.diagStart);
                writeLocal('airlink-recording-archive', [this.diagData(), ...previous].slice(0, 3));
            }
            clearTimeout(this.diagCheckpoint);
            this.diagCheckpoint = null;
            this.diag = [];
            this.diagTruncated = false;
            this.diagStart = new Date().toISOString();
            this.diagOrigin = performance.now();
            this.diagMeta = { traceRevision: 4, build: '0.8.1-hardening', viewport: { w: innerWidth, h: innerHeight }, mode: this.state.mode, tab: this.state.remoteTab };
            this.setState({ diagOn: true, diagCount: 0 }, () => {
                this.diagEvent('start', { mode: this.state.mode, rtt: this.state.rtt, tab: this.state.remoteTab });
                this.saveDiag();
            });
        }
    }
    async saveDiagPC() {
        if (this.state.diagSaving || !this.diag.length)
            return;
        const session = this.session, url = this.activeURL;
        this.setState({ diagSaving: true, diagSaveNote: 'Saving replay to PC…' });
        const ctrl = new AbortController(), timer = setTimeout(() => ctrl.abort(), 30000);
        try {
            if (!session || !this.state.authorized)
                throw Error('Pair first.');
            const headers = { 'Content-Type': 'application/json', 'X-AirLink-Session': session };
            const status = await fetch(url + 'files-status', { method: 'POST', headers, body: '{}', signal: ctrl.signal });
            if (!status.ok)
                throw Error('File access unavailable.');
            const d = await status.json();
            if (!d.enabled)
                throw Error('Type FILES on your laptop first.');
            if (d.upload === false)
                throw Error('Upload permission required.');
            if (this.session !== session || this.activeURL !== url)
                throw Error('Connection changed. Retry after pairing.');
            const name = 'AirLink-' + new Date().toISOString().replace(/[:.]/g, '-') + '.airtrace.json', body = new Blob([JSON.stringify(this.diagData(), null, 2)], { type: 'application/octet-stream' });
            const r = await fetch(url + 'files-upload?' + new URLSearchParams({ target: JSON.stringify({ path: [], generation: d.recordings || d.generation }), name }), { method: 'POST', headers: { ...headers, 'Content-Type': 'application/octet-stream' }, body, signal: ctrl.signal });
            const receipt = await r.json();
            if (!r.ok || receipt.ok !== true || receipt.bytes !== body.size || !receipt.location)
                throw Error(receipt.error || 'No verified save receipt.');
            this.setState({ diagSaveNote: 'Saved on PC: ' + receipt.location });
        }
        catch (e) {
            this.setState({ diagSaveNote: 'Replay not confirmed: ' + (e.name === 'AbortError' ? 'Timed out. Check the PC folder before retrying.' : e.message) + ' Local export remains available.' });
        }
        finally {
            clearTimeout(timer);
            this.setState({ diagSaving: false });
        }
    }
    exportDiag() {
        this.saveDiag();
        download('AirLink-' + (this.diagStart || 'test').replace(/[:.]/g, '-') + '.airtrace.json', JSON.stringify(this.diagData(), null, 2), 'application/json');
        this.setState({ diagCount: this.diag.length });
    }
    diagPanel() {
        return h('div', { className: 'glass diag-box' }, h('div', null, h('strong', null, this.state.diagOn ? '● Recording test' : 'Replay diagnostics'), h('p', null, 'Records touch paths, timing, commands and media state. No typed text, titles, codes or tokens. Starting a new test replaces the old log.')), h('div', { className: 'diag-actions' }, btn(this.state.diagOn ? 'Stop recording' : 'Start recording', () => this.toggleDiag(), 'remote-key'), btn('Export replay', () => this.exportDiag(), 'remote-key', { disabled: !this.diag.length && !this.state.diagOn }), btn('Mark bug', () => this.diagEvent('mark', { tab: this.state.remoteTab }), 'remote-key', { disabled: !this.state.diagOn }), btn('Save replay to PC', () => this.saveDiagPC(), 'remote-key', { disabled: !this.diag.length || this.state.diagSaving })), h('label', { className: 'hint' }, h('input', { type: 'checkbox', checked: this.state.diagSavePC, onChange: e => {
                writeLocal('airlink-recordings-autosave', e.target.checked);
                this.setState({ diagSavePC: e.target.checked });
            } }), ' Save automatically to approved PC folder when stopped'), h('p', { role: 'status' }, this.state.diagSaveNote), ...readLocal('airlink-recording-archive', [], 3).map(item => btn('Export ' + new Date(item.start).toLocaleString(), () => download('AirLink-' + item.start.replace(/[:.]/g, '-') + '.airtrace.json', JSON.stringify(item), 'application/json'), 'remote-key', { key: item.start })), h('small', null, (this.diagTruncated ? 'Limit reached. Export before restarting. ' : '') + this.state.diagCount + ' events saved · max 20,000'), btn('Clear log', () => {
            if (this.state.diagOn)
                return;
            this.diag = [];
            this.diagStart = null;
            this.diagMeta = null;
            this.diagTruncated = false;
            this.saveDiag();
            this.setState({ diagCount: 0 });
        }, 'sound-toggle', { disabled: this.state.diagOn }));
    }
    async request(path, body, auth = true) {
        const requestSession = this.session;
        const c = new AbortController(), t = setTimeout(() => c.abort(), path === 'playback-status' || body.kind === 'seek' || body.kind === 'media-action' ? 7500 : 1500);
        try {
            const headers = { 'Content-Type': 'application/json' };
            if (auth)
                headers['X-AirLink-Session'] = this.session;
            const r = await fetch(this.activeURL + path, { method: 'POST', headers, body: JSON.stringify(body), signal: c.signal, cache: 'no-store' });
            if (r.status === 403 && auth && requestSession === this.session) {
                this.resetGesture();
                this.closeSocket();
                this.session = '';
                this.keyQueue.splice(0).forEach(x => x.resolve(false));
                this.dx = this.dy = 0;
                this.setState({ authorized: false, controlMessage: 'Session expired or stopped. Pair again.' });
            }
            if (!r.ok) {
                const err = Error('Request rejected (' + r.status + ')');
                err.status = r.status;
                throw err;
            }
            return await r.json();
        }
        finally {
            clearTimeout(t);
        }
    }
    async pair() {
        try {
            const data = await this.request('pair', { code: this.state.pairCode.trim().toLowerCase() }, false);
            this.closeSocket();
            this.session = data.session;
            this.seq = 0;
            this.wsRetry = 0;this.needsRecovery=false;
            this.setState({ authorized: true, permissions: data.permissions || null, quickNote: '', pairCode: '', controlMessage: 'Permitted features enabled for this session.' }, () => this.connectSocket());
        }
        catch (e) {
            this.setState({ controlMessage: 'Pairing failed. Check code, link and CMD.' });
        }
    }
    reconnectDelay(){this.wsFailures=Math.min(5,(this.wsFailures||0)+1);return Math.min(10000,300*Math.pow(2,this.wsFailures-1)) + Math.floor(Math.random()*200);}
    connectSocket() {
        if (!this.alive || document.hidden || !this.session || this.ws || this.inputBusy || this.keyDraining || this.keyQueue.length || this.points.size || this.dragPress || this.dragHeld || Date.now() < this.wsRetry || typeof WebSocket === 'undefined')
            return;
        const session = this.session, url = this.activeURL;
        let socket;
        try {
            const u = new URL(url + 'ws');
            if (u.protocol !== 'https:')
                throw Error('Secure WebSocket requires HTTPS.');
            u.protocol = 'wss:';
            socket = new WebSocket(u.href);
        }
        catch {
            this.wsRetry = Date.now() + this.reconnectDelay();
            return;
        }
        this.ws = socket;
        this.wsOpening = false;
        this.wsReady = false;
        this.wsRetry = Date.now() + 10000;
        this.wsTimer = setTimeout(() => {
            if (this.ws === socket && !this.wsReady)
                this.closeSocket();
        }, 2200);
        socket.onopen = () => {
            if (this.ws !== socket || session !== this.session || url !== this.activeURL) {
                socket.close();
                return;
            }
            if (this.inputBusy || this.keyDraining || this.keyQueue.length || this.points.size || this.dragPress || this.dragHeld) {
                this.closeSocket();
                return;
            }
            this.wsOpening = true;
            try {
                socket.send(JSON.stringify({ session, seq: ++this.seq }));
            }
            catch {
                this.closeSocket();
            }
        };
        socket.onmessage = e => {
            if (this.ws !== socket)
                return;
            let m;
            try {
                m = JSON.parse(e.data);
            }
            catch {
                this.closeSocket();
                return;
            }
            if (m.type === 'ready' && this.wsOpening) {
                clearTimeout(this.wsTimer);
                this.wsOpening = false;
                this.wsReady = true;this.wsFailures=0;
                this.setState({ transport: 'WebSocket' });
                this.diagEvent('transport', { mode: 'websocket' });
                return;
            }
            if (m.type !== 'ack' || !Number.isSafeInteger(m.seq) || !Number.isInteger(m.status)) {
                this.closeSocket();
                return;
            }
            const p = this.wsPending.get(m.seq);
            if (!p)
                return;
            this.wsPending.delete(m.seq);
            clearTimeout(p.timer);
            if (m.status === 200)
                p.resolve(true);
            else {
                const err = Error('Request rejected (' + m.status + ')');
                err.status = m.status;
                p.reject(err);
                if (m.status === 403) {
                    this.closeSocket();
                    this.session = '';
                    this.setState({ authorized: false, controlMessage: 'Session expired or stopped. Pair again.' });
                }
            }
        };
        socket.onclose = () => {
            if (this.ws === socket)
                this.closeSocket();
        };
        socket.onerror = () => {
            if (this.ws === socket)
                this.closeSocket();
        };
    }
    closeSocket() {
        const socket = this.ws;
        if (!socket)
            return;
        const wasReady = this.wsReady;
        this.ws = null;
        this.wsReady = false;
        this.wsOpening = false;
        clearTimeout(this.wsTimer);
        this.wsRetry = Date.now() + this.reconnectDelay();
        try {
            socket.close();
        }
        catch { }
        if (!wasReady)
            return;
        this.transportEpoch++;
        for (const p of this.wsPending.values()) {
            clearTimeout(p.timer);
            p.reject(Error('Connection lost; action not retried.'));
        }
        this.wsPending.clear();
        this.keyQueue.splice(0).forEach(x => x.resolve(false));
        this.dx = this.dy = this.scrollX = this.scrollY = 0;
        this.points.clear();
        this.gesture = null;
        if (this.dragPress)
            clearTimeout(this.dragPress.timer);
        this.dragPress = null;
        if (this.dragHeld) {
            this.dragHeld = false;
            this.dragAck = false;
            this.dragEpoch++;
            this.suppressLeftClick = true;
        }
        if (this.alive)
            this.setState({ transport: 'HTTPS', dragging: false });
        this.diagEvent('transport', { mode: 'http' });
    }
    wsSend(c) {
        return new Promise((resolve, reject) => {
            const socket = this.ws;
            if (!this.wsReady || !socket || socket.readyState !== 1 || this.wsPending.size >= 8 || socket.bufferedAmount > 4096) {
                reject(Error('Input channel busy'));
                return;
            }
            const timer = setTimeout(() => {
                if (this.ws === socket)
                    this.closeSocket();
            }, (c.kind === 'media-action' || c.kind === 'seek') ? 6500 : 2200);
            this.wsPending.set(c.seq, { resolve, reject, timer });
            try {
                socket.send(JSON.stringify(c));
            }
            catch {
                this.closeSocket();
            }
        });
    }
    async command(c, privateMotion = false) {
        if (!this.session || this.state.status !== 'online' || document.hidden)
            return false;
        const capability = ['absolute','move', 'scroll', 'left', 'right', 'double', 'double-right', 'drag-start', 'drag-keep', 'drag-end'].includes(c.kind) ? 'mouse' : (c.kind === 'text' || (c.kind === 'key' && ((c.mods || []).length || !['play', 'next', 'previous', 'mute', 'volumeup', 'volumedown'].includes(c.key)))) ? 'keyboard' : 'media';
        if (!this.featureAllowed(capability))
            return false;
        const pointer = c.kind === 'absolute' || c.kind === 'move' || c.kind === 'scroll', stream = this.wsReady && pointer;
        if (this.wsOpening || this.inputBusy || (!stream && this.wsReady && this.wsPending.size >= 8)) {
            if (!pointer)
                this.setState({ controlMessage: 'Previous input still pending; tap again.' });
            return false;
        }
        if (!stream)
            this.inputBusy = true;
        const started = performance.now(), seq = ++this.seq;
        const info = {
            kind: c.kind,
            seq,
            ...(c.kind === 'absolute' ? { dx: c.dx, dy: c.dy } : {}),
            ...(c.kind === 'media-action' ? { action: c.key } : {}),
            ...(c.kind === 'key' && ['play', 'next', 'previous', 'mute', 'volumeup', 'volumedown'].includes(c.key) ? { action: c.key } : {}),
            ...(!privateMotion && ['move', 'scroll', 'volume', 'seek'].includes(c.kind) ? { dx: c.dx || 0, dy: c.dy || 0 } : {})
        };
        const session = this.session;
        try {
            const body = Object.assign({}, c, { seq });
            if (this.wsReady)
                await this.wsSend(body);
            else
                await this.request('input', body);
            const elapsed = performance.now() - started;
            if (stream) {
                this.motionRTT = this.motionRTT ? this.motionRTT * .85 + elapsed * .15 : elapsed;
                this.motionWindow = this.motionRTT > 65 ? 2 : 3;
            }
            this.diagEvent('command', { ...info, transport: stream || this.wsReady ? 'ws' : 'http', ok: true, ms: Math.round(elapsed) });
            return true;
        }
        catch (e) {
            this.diagEvent('command', { ...info, ok: false, status: e.status || 0, ms: Math.round(performance.now() - started) });
            if (session === this.session) {
                this.dx = this.dy = 0;
                this.setState({ controlMessage: 'Input not confirmed. ' + e.message });
            }
            return false;
        }
        finally {
            if (!stream)
                this.inputBusy = false;
        }
    }
    sound(type = 'tap') {
        if (this.state.sounds) window.AirSound.play(type === 'media' ? 'tap' : type);
    }
    configureSound(on, level = this.state.soundLevel, style = this.state.soundStyle) {
        window.AirSound.configure(on, level, style);
        this.setState({ sounds:on, soundLevel:level, soundStyle:style });
    }
    resetGesture() {
        this.finishDrag(true);
        this.points.clear();
        this.gesture = null;
        this.dx = this.dy = this.scrollX = this.scrollY = 0;
        if (this.tap) {
            clearTimeout(this.tap.timer);
            this.tap = null;
        }
    }
    enqueue(c) {
        if (!this.session || this.state.status !== 'online' || !this.inputWorkspace() || this.keyQueue.length >= 20)
            return Promise.resolve(false);
        return new Promise(resolve => {
            this.keyQueue.push({ c, session: this.session, url: this.activeURL, epoch: this.transportEpoch, navigationEpoch: this.navigationEpoch, page: this.state.page, tab: this.state.remoteTab, category: this.state.orbitCategory, time: Date.now(), resolve });
            this.drain();
        });
    }
    async drain() {
        if (this.keyDraining)
            return;
        this.keyDraining = true;
        try {
            while (this.keyQueue.length) {
                const item = this.keyQueue.shift();
                while (this.inputBusy || this.wsOpening || (this.wsReady && (this.wsPending.size >= 8 || this.ws.bufferedAmount > 4096))) {
                    if (item.session !== this.session || Date.now() - item.time > 1800)
                        break;
                    await new Promise(r => setTimeout(r, 12));
                }
                ;
                if (item.session !== this.session || item.url !== this.activeURL || item.epoch !== this.transportEpoch || item.navigationEpoch !== this.navigationEpoch || Date.now() - item.time > 1800 || this.state.status !== 'online' || document.hidden || !this.inputWorkspace() || item.page !== this.state.page || item.tab !== this.state.remoteTab || item.category !== this.state.orbitCategory) {
                    item.resolve(false);
                    continue;
                }
                if (!await this.command(item.c)) {
                    item.resolve(false);
                    this.keyQueue.splice(0).forEach(x => x.resolve(false));
                    break;
                }
                item.resolve(true);
            }
        }
        finally {
            this.keyDraining = false;
        }
    }
    flushMove() {
        if (document.hidden || !this.session || this.state.page !== 'remote' || this.state.status !== 'online' || this.state.remoteTab !== 'mouse') {
            this.dx = this.dy = this.scrollX = this.scrollY = 0;
            return;
        }
        if (this.inputBusy || this.keyDraining || this.wsOpening)
            return;
        if (this.wsReady && (this.wsPending.size >= this.motionWindow || this.ws.bufferedAmount > 2048)) {
            this.dx = Math.max(-150, Math.min(150, this.dx));
            this.dy = Math.max(-150, Math.min(150, this.dy));
            this.scrollX = Math.max(-5, Math.min(5, this.scrollX));
            this.scrollY = Math.max(-5, Math.min(5, this.scrollY));
            return;
        }
        if (!this.wsReady && performance.now() - (this.lastHTTPMove || 0) < 32)
            return;
        if (!this.wsReady)
            this.lastHTTPMove = performance.now();
        if (this.dragHeld && this.dragAck && performance.now() - (this.dragRenew || 0) > 350) {
            this.dragRenew = performance.now();
            const epoch = this.dragEpoch;
            this.command({ kind: 'drag-keep' }).then(ok => {
                if (!ok && epoch === this.dragEpoch)
                    this.finishDrag(true);
            });
            return;
        }
        const clamp = takeDelta;
        if (Math.abs(this.scrollX) >= 1 || Math.abs(this.scrollY) >= 1) {
            const dx = clamp(this.scrollX, 5), dy = clamp(this.scrollY, 5);
            this.scrollX -= dx;
            this.scrollY -= dy;
            this.command({ kind: 'scroll', dx, dy });
            return;
        }
        const dx = clamp(this.dx, 150), dy = clamp(this.dy, 150);
        this.dx -= dx;
        this.dy -= dy;
        if (dx || dy)
            this.command({ kind: 'move', dx, dy });
    }
    pcKey(k) {
        const mods = this.state.mods.slice();
        this.setState({ mods: [] });
        this.sound();
        return this.enqueue({ kind: 'key', key: k, mods });
    }
    queueClick(kind) {
        if (!this.state.authorized || !this.session || this.state.status !== 'online' || this.state.page !== 'remote' || this.state.remoteTab !== 'mouse')
            return Promise.resolve(false);
        const dx = Math.trunc(this.dx + Math.sign(this.dx) * 1e-9), dy = Math.trunc(this.dy + Math.sign(this.dy) * 1e-9);
        if (this.keyQueue.length + Math.max(Math.ceil(Math.abs(dx) / 150), Math.ceil(Math.abs(dy) / 150)) + 1 > 20)
            return Promise.resolve(false);
        this.dx -= dx;
        this.dy -= dy;
        if (dx || dy) {
            let x = dx, y = dy;
            while (x || y) {
                const a = Math.max(-150, Math.min(150, x)), b = Math.max(-150, Math.min(150, y));
                this.enqueue({ kind: 'move', dx: a, dy: b });
                x -= a;
                y -= b;
            }
        }
        return this.enqueue({ kind });
    }
    explicitClick(kind) {
        if (this.dragHeld)
            return Promise.resolve(false);
        this.commitTap();
        this.diagEvent('button', { kind });
        this.sound(kind === 'right' ? 'right' : 'tap');
        return this.queueClick(kind);
    }
    commitTap() {
        const p = this.tap;
        if (!p)
            return;
        clearTimeout(p.timer);
        this.tap = null;
        if (this.session === p.session && this.activeURL === p.url && this.state.remoteTab === 'mouse') {
            this.diagEvent('gesture', { decision: p.side, zone: p.zone });
            this.queueClick(p.side);
        }
    }
    padTap(side, x, y, zone) {
        this.diagEvent('gesture', { decision: 'left', zone });
        const dispatch = this.queueClick('left');
        this.sound('tap');
        return dispatch;
    }
    bindDragButton(el) {
        if (this.dragEl)
            for (const [name, fn] of this.dragEvents)
                this.dragEl.removeEventListener(name, fn);
        this.dragEl = el;
        if (!el)
            return;
        this.dragEvents = [['pointerdown', e => this.startDragPress(e)], ['pointerup', e => this.endDragPress(e)], ['pointercancel', e => this.endDragPress(e, true)], ['lostpointercapture', e => this.endDragPress(e, true)], ['contextmenu', e => e.preventDefault()]];
        for (const [name, fn] of this.dragEvents)
            el.addEventListener(name, fn, { passive: false });
    }
    startDragPress(e) {
        if (!this.state.authorized || this.state.status !== 'online' || this.dragPress || e.button !== 0)
            return;
        this.soundWarm();
        this.suppressLeftClick = false;
        const id = e.pointerId;
        try {
            e.currentTarget.setPointerCapture(id);
        }
        catch { }
        ;
        const press = { id, timer: null };
        this.dragPress = press;
        press.timer = setTimeout(() => {
            if (this.dragPress !== press)
                return;
            this.suppressLeftClick = true;
            this.dragHeld = true;
            this.dragAck = false;
            const epoch = ++this.dragEpoch;
            this.setState({ dragging: true });
            this.sound('tap');
            this.diagEvent('button', { kind: 'drag-start' });
            this.queueClick('drag-start').then(ok => {
                if (epoch !== this.dragEpoch)
                    return;
                if (!ok) {
                    this.finishDrag(true);
                    return;
                }
                this.dragAck = true;
                this.dragRenew = performance.now();
            });
        }, 180);
    }
    endDragPress(e, cancel = false) {
        if (!this.dragPress || e.pointerId !== this.dragPress.id)
            return;
        if (cancel)
            this.suppressLeftClick = true;
        this.finishDrag(cancel);
    }
    finishDrag(cancel = false) {
        const press = this.dragPress;
        if (press)
            clearTimeout(press.timer);
        this.dragPress = null;
        if (!this.dragHeld)
            return;
        this.dragHeld = false;
        this.dragAck = false;
        this.dragEpoch++;
        this.suppressLeftClick = true;
        if (this.alive)
            this.setState({ dragging: false });
        this.diagEvent('button', { kind: 'drag-end', cancel });
        this.queueClick('drag-end');
    }
    leftButtonClick() {
        if (this.suppressLeftClick) {
            this.suppressLeftClick = false;
            return;
        }
        return this.explicitClick('left');
    }
    bindPad(el) {
        if (this.padEl) {
            for (const [name, fn] of this.padEvents)
                this.padEl.removeEventListener(name, fn);
        }
        this.padEl = el;
        if (!el)
            return;
        this.padEvents = [['pointerdown', e => {
                    this.diagPointer(e);
                    this.padDown(e);
                }], ['pointermove', e => {
                    if (this.points.has(e.pointerId))
                        this.diagPointer(e);
                    this.padMove(e);
                }], ['pointerup', e => {
                    this.diagPointer(e);
                    this.padUp(e);
                }], ['pointercancel', e => {
                    this.diagPointer(e);
                    this.padUp(e, true);
                }], ['lostpointercapture', e => {
                    if (this.points.has(e.pointerId)) {
                        this.diagPointer(e);
                        this.padUp(e, true);
                    }
                }], ['contextmenu', e => e.preventDefault()]];
        for (const [name, fn] of this.padEvents)
            el.addEventListener(name, fn, { passive: false });
    }
    bindSeek(el) {
        this.bindRange('seekEl', el, () => {
            const p = this.state.playback;
            if (p.seekable)
                this.mediaSend({ kind: 'seek', dy: Number(el.value), mediaId: p.id });
            this.setState({ seekDraft: null });
        }, () => this.setState({ seekDraft: null }));
    }
    bindVolume(el) {
        this.bindRange('volumeEl', el, () => {
            if (this.state.audio.available)
                this.mediaSend({ kind: 'volume', dy: Number(el.value) });
            this.setState({ volumeDraft: null });
        }, () => this.setState({ volumeDraft: null }));
    }
    bindRange(name, el, up, cancel) {
        if (this[name]) {
            const [a, b] = this[name + 'Events'];
            this[name].removeEventListener('pointerup', a);
            this[name].removeEventListener('pointercancel', b);
        }
        this[name] = el;
        if (el) {
            this[name + 'Events'] = [up, cancel];
            el.addEventListener('pointerup', up);
            el.addEventListener('pointercancel', cancel);
        }
    }
    padDown(e) {
        if (!this.state.authorized || this.state.status !== 'online' || this.state.more)
            return;
        if (this.points.size >= 2) {
            if (this.gesture)
                this.gesture.multi = true;
            return;
        }
        e.preventDefault();
        if (e.pointerType === 'mouse' && e.button !== 0)
            return;
        try {
            e.currentTarget.setPointerCapture(e.pointerId);
        }
        catch { }
        const p = { x: e.clientX, y: e.clientY };
        this.points.set(e.pointerId, p);
        if (this.points.size === 1) {
            this.gesture = { t: performance.now(), x: p.x, y: p.y, last: p, side: 'left', zone: 'surface', moved: false, multi: false, travelOne: 0, prev: p, lastTime: performance.now(), drag: this.dragHeld };
            // Do not construct an AudioContext inside the timed tap window.
            // A cold audio device can take longer than the entire 300 ms gesture threshold.
        }
        else if (this.gesture) {
            this.commitTap();
            this.gesture.multi = true;
            this.gesture.last = this.centroid();
            this.gesture.scrollMoved = false;
        }
    }
    soundWarm() {
        // Unlock audio without emitting a sound during continuous pointer motion.
        if (this.state.sounds) window.AirSound.warm();
    }
    centroid() {
        const a = [...this.points.values()];
        return { x: a.reduce((n, p) => n + p.x, 0) / a.length, y: a.reduce((n, p) => n + p.y, 0) / a.length };
    }
    padMove(e) {
        if (!this.points.has(e.pointerId) || !this.gesture)
            return;
        e.preventDefault();
        const g = this.gesture, p = { x: e.clientX, y: e.clientY };
        this.points.set(e.pointerId, p);
        if (this.points.size === 2) {
            const c = this.centroid();
            const dx = c.x - g.last.x, dy = c.y - g.last.y;
            g.last = c;
            g.travel = (g.travel || 0) + Math.hypot(dx, dy);
            if (g.travel > 5)
                g.scrollMoved = true;
            if (g.scrollMoved) {
                this.scrollX = Math.max(-10, Math.min(10, this.scrollX + dx / 22));
                this.scrollY = Math.max(-10, Math.min(10, this.scrollY - dy / 22));
            }
            return;
        }
        if (g.multi)
            return;
        g.travelOne += Math.hypot(p.x - g.prev.x, p.y - g.prev.y);
        g.prev = p;
        if (!g.moved && Math.hypot(p.x - g.x, p.y - g.y) < 5 && g.travelOne < 9)
            return;
        g.moved = true;
        const now = performance.now(), dt = Math.max(8, now - g.lastTime), speed = Math.hypot(p.x - g.last.x, p.y - g.last.y) / dt, instant = 0.9 + Math.min(1.5, speed * .65), gain = (this.state.adaptive ? (g.gain == null ? instant : g.gain * .65 + instant * .35) : 1.4) * this.state.sensitivity;
        g.gain = gain / this.state.sensitivity;
        this.dx = Math.max(-450, Math.min(450, this.dx + gain * (p.x - g.last.x)));
        this.dy = Math.max(-450, Math.min(450, this.dy + gain * (p.y - g.last.y)));
        g.last = p;
        g.lastTime = now;
    }
    padUp(e, cancel = false) {
        if (!this.points.has(e.pointerId))
            return;
        e.preventDefault();
        this.points.delete(e.pointerId);
        const g = this.gesture;
        if (cancel) {
            this.diagEvent('gesture', { decision: 'cancel' });
            this.resetGesture();
            this.dx = this.dy = 0;
            return;
        }
        if (this.points.size || !g)
            return;
        this.gesture = null;
        const ms = Math.round(performance.now() - g.t), distance = Math.round(Math.hypot(e.clientX - g.x, e.clientY - g.y));
        if (g.multi) {
            this.diagEvent('gesture', { decision: g.scrollMoved ? 'scroll-or-multi-move' : 'multi-no-click', ms });
            return;
        }
        if (g.drag || this.dragHeld || g.moved || distance >= 5 || g.travelOne >= 9 || ms > 300 || !g.side) {
            this.diagEvent('gesture', { decision: g.moved || distance >= 4 ? 'move' : 'no-click', zone: g.zone, ms, distance, travel: Math.round(g.travelOne) });
            return;
        }
        this.diagEvent('gesture-candidate', { zone: g.zone, ms, distance });
        this.padTap(g.side, g.x, g.y, g.zone);
    }
    inputWorkspace() {
        return this.state.page === 'remote' || (this.state.page === 'centre' && this.state.orbitCategory === 'media');
    }
    mediaActive() {
        return this.alive && !document.hidden && this.session && this.state.status === 'online' && this.state.page === 'centre' && this.state.orbitCategory === 'media' && this.state.remoteTab === 'media' && this.featureAllowed('media');
    }
    async pollAudio() {
        if (!this.mediaActive() || this.audioBusy)
            return;
        this.audioBusy = true;
        const session = this.session, url = this.activeURL;
        try {
            const a = await this.request('audio-status', {});
            if (this.mediaActive() && session === this.session && url === this.activeURL)
                this.setState(s => ({ audio: a, levels: a.meter ? s.levels.concat(Math.max(0, Math.min(1, Number(a.peak) || 0))).slice(-48) : [] }));
        }
        catch { }
        finally {
            this.audioBusy = false;
        }
    }
    async pollPlayback() {
        if (!this.mediaActive() || this.playbackBusy)
            return;
        this.playbackBusy = true;
        const mediaRevision=this.mediaRevision;
        const session = this.session, url = this.activeURL;
        try {
            const p = await this.request('playback-status', {});
            if (mediaRevision===this.mediaRevision && this.mediaActive() && session === this.session && url === this.activeURL) {
                this.diagEvent('playback', {
                    available: !!p.available,
                    playing: p.available ? !!p.playing : null,
                    next: !!p.next,
                    previous: !!p.previous,
                    seekable: !!p.seekable,
                    status: ['Playing', 'Paused', 'Stopped', 'Changing', 'Opened', 'Closed'].includes(p.status) ? p.status : null,
                    position: Number(p.position) || 0,
                    duration: Number(p.duration) || 0,
                    canPlay: !!p.canPlay,
                    canPause: !!p.canPause,
                    toggle: !!p.toggle,
                    failed: !!p.error
                });
                this.setState({ playback: p, playbackAt: Date.now() });
            }
        }
        catch {
            this.diagEvent('playback', { available: false, failed: true });
            if (mediaRevision===this.mediaRevision && session===this.session && url===this.activeURL && this.mediaActive())
                this.setState({ playback: {}, mediaNote: 'Playback information unavailable. Basic media keys still work.' });
        }
        finally {
            this.playbackBusy = false;
        }
    }
    async mediaSend(c) {
        this.diagEvent('media-intent', { kind: c.kind, ...(['media-action', 'key'].includes(c.kind) ? { action: c.key } : {}), ...(['seek', 'volume', 'mute-set'].includes(c.kind) ? { value: c.dy } : {}) });
        this.sound('media');
        const ok = await this.enqueue(c);
        if (!this.mediaActive())
            return;
        this.setState({ mediaNote: ok ? '' : 'Action not confirmed by Windows.' });
        if (c.kind === 'seek' || c.kind === 'key' || c.kind === 'media-action') {
            if (ok) {
                this.setState({ seekDraft: null });
                if (c.kind === 'seek')
                    this.setState(st => ({ playback: Object.assign({}, st.playback, { position: c.dy }), playbackAt: Date.now() }));
            }
            this.pollPlayback();
            setTimeout(() => this.pollPlayback(), 900);
        }
        else
            this.pollAudio();
    }
    media(enabled) {
        const s = this.state, a = s.audio, p = s.playback, levels = Array(48).fill(0).concat(s.levels).slice(-48), time = Math.min(p.duration || 0, Math.max(0, (p.position || 0) + (p.playing ? Math.max(0, Date.now() - (s.playbackAt || Date.now())) / 1000 : 0))), pos = s.seekDraft == null ? Math.floor(time) : s.seekDraft, volume = s.volumeDraft == null ? (a.volume || 0) : s.volumeDraft;
        const key = (k) => this.mediaSend({ kind: 'key', key: k });
        const transport = k => p.available ? this.mediaSend({ kind: 'media-action', key: k, mediaId: p.id }) : key('play');
        const seek = (n) => this.mediaSend({ kind: 'seek', dy: Math.max(0, Math.min(p.duration || 0, Math.round(n))), mediaId: p.id });
        const glyph = (label, mark, fn, disabled = false, cls = 'media-btn') => btn(mark, fn, cls, { 'aria-label': label, title: label, disabled: !enabled || disabled });
        const clock = n => dur(Math.max(0, n) * 1000);
        return h('div', { className: 'glass control-card media-player' }, h('div', { className: 'media-top' }, h('small', null, 'NOW PLAYING'), h('span', { className: 'media-live' }, p.available ? (p.playing ? '● Playing' : (p.status || 'Paused')) : 'State unavailable')), h('div', { className: 'media-art' }, h('div', { className: 'media-disc' }, '♫'), h('div', null, h('h2', null, p.title || 'Media Controls'), h('p', null, p.artist || p.source || 'Windows audio & playback'))), h('div', { className: 'wave-head' }, h('small', null, 'LIVE OUTPUT LEVEL'), h('small', null, a.meter ? '48 samples · peak' : 'Unavailable')), h('svg', { className: 'media-wave', viewBox: '0 0 336 84', role: 'img', 'aria-label': 'Live Windows audio peak history' }, levels.map((v, i) => {
            let y = 3 + v * 73;
            return h('rect', { key: i, x: i * 7 + 1, y: 42 - y / 2, width: 4, height: y, rx: 2, fill: i >= 40 ? '#647da7' : '#879fc4', opacity: .4 + .6 * v });
        })), h('div', { className: 'slider-wrap' }, h('input', {
            type: 'range',
            className: 'media-range',
            min: 0,
            max: p.duration || 1,
            value: pos,
            disabled: !enabled || !p.seekable,
            'aria-label': 'Playback position',
            onChange: e => this.setState({ seekDraft: Number(e.target.value) }),
            ref: this.bindSeek,
            onKeyUp: e => {
                if (p.seekable && ['ArrowLeft', 'ArrowRight', 'Home', 'End', 'ArrowUp', 'ArrowDown'].includes(e.key)) {
                    seek(Number(e.currentTarget.value));
                    this.setState({ seekDraft: null });
                }
            }
        }), h('div', { className: 'time-row' }, h('span', null, clock(pos)), h('span', null, p.seekable ? clock(p.duration) : 'Seek unavailable'))), h('div', { className: 'transport' }, glyph('Previous track', '⏮', () => transport('previous'), !p.available || p.previous === false), glyph('Rewind 10 seconds', '↶ 10', () => seek(time - 10), !p.seekable), glyph(p.available ? (p.playing ? 'Pause' : 'Play') : 'Toggle playback (state unknown)', p.available ? (p.playing ? 'Ⅱ' : '▶') : '▶Ⅱ', () => transport(p.playing ? 'pause' : 'play'), p.available && p.toggle === false && (p.playing ? p.canPause === false : p.canPlay === false), 'media-btn main-play'), glyph('Forward 10 seconds', '10 ↷', () => seek(time + 10), !p.seekable), glyph('Next track', '⏭', () => transport('next'), !p.available || p.next === false)), h('div', { className: 'volume-box' }, h('div', { className: 'time-row' }, h('small', null, 'SYSTEM VOLUME'), h('strong', null, a.available ? volume + '%' : '—')), h('div', { className: 'volume-row' }, glyph(a.muted ? 'Unmute' : 'Mute', a.muted ? '♩̸' : '♪', () => a.available ? this.mediaSend({ kind: 'mute-set', dy: a.muted ? 0 : 1 }) : key('mute')), glyph('Volume down', '−', () => key('volumedown')), h('input', {
            type: 'range',
            className: 'media-range',
            min: 0,
            max: 100,
            value: volume,
            disabled: !enabled || !a.available,
            'aria-label': 'System volume',
            onChange: e => this.setState({ volumeDraft: Number(e.target.value) }),
            ref: this.bindVolume,
            onKeyUp: e => {
                if (['ArrowLeft', 'ArrowRight', 'Home', 'End', 'ArrowUp', 'ArrowDown'].includes(e.key)) {
                    this.mediaSend({ kind: 'volume', dy: Number(e.currentTarget.value) });
                    this.setState({ volumeDraft: null });
                }
            }
        }), glyph('Volume up', '+', () => key('volumeup')))), h('p', { className: 'hint' }, s.mediaNote || p.error || (p.available ? 'Next/previous and seeking depend on player support.' : 'Windows has not reported a media session. Toggle sends a system media key; state and skip cannot be verified.') + ' Live bars show audio amplitude.'));
    }
    touchpad(enabled) {
        return h('div', { className: 'precision-workspace' }, h('div', { className: 'touchpad gesture-pad' + (enabled ? '' : ' locked'), role: 'group', 'aria-label': 'Gesture touchpad', ref: this.bindPad }, h(KitRibbon,{id:'control-pad'}), h('div', { className: 'pad-corner' }, h('i'), h('i'), h('i'), h('i')), h('div', { className: 'cursor-art' }, h('svg', { viewBox: '0 0 32 32' }, h('path', { d: 'M7 3L26 20l-10 1-4 8Z', fill: 'currentColor' }))), h('strong', null, this.state.dragging ? 'Dragging' : enabled ? 'Glide to move' : 'Reconnect to use'), h('span', null, 'Tap to click · Double tap to open'), h('div', { className: 'pad-footer' }, h('span', null, 'Two fingers to scroll'), h('span', null, this.state.adaptive ? 'Adaptive precision' : 'Fixed sensitivity'))), h('div', { className: 'click-strip precision-clicks' }, btn(h('span', { className: 'button-copy click-face' }, icon('mouseLeft'), h('span', null, 'Left click'), h('small', null, this.state.dragging ? 'Release to drop' : 'Hold + glide to drag')), () => this.leftButtonClick(), 'remote-key' + (this.state.dragging ? ' selected' : ''), { disabled: !enabled, 'aria-label': 'Left click', ref: this.bindDragButton }), btn(h('span', { className: 'button-copy click-face' }, icon('mouseRight'), h('span', null, 'Right click'), h('small', null, 'Context menu')), () => this.explicitClick('right'), 'remote-key', { disabled: !enabled, 'aria-label': 'Right click' })));
    }
    morePanel() {
        const s = this.state;
        if (!s.more)
            return null;
        return h('div', { className: 'settings-overlay', onClick: () => this.setState({ more: false }) }, h('section', { className: 'glass settings-sheet', role: 'dialog', 'aria-modal': 'true', 'aria-label': 'Remote settings', onClick: e => e.stopPropagation() }, h('div', { className: 'sheet-handle' }), h('div', { className: 'sheet-title' }, h('h2', null, 'Remote settings'), btn('Done', () => this.setState({ more: false }), 'remote-key')), h('div', { className: 'setting-row' }, h('div', null, h('strong', null, 'Adaptive precision'), h('small', null, 'Slow movement is precise; fast movement travels farther.')), btn(s.adaptive ? 'On' : 'Off', () => this.setState({ adaptive: !s.adaptive }), 'remote-key' + (s.adaptive ? ' selected' : ''), { 'aria-pressed': s.adaptive })), h('label', { className: 'sensitivity-label' }, 'Pointer sensitivity · ' + s.sensitivity.toFixed(1) + '×', h('input', { type: 'range', min: .5, max: 2, step: .1, value: s.sensitivity, 'aria-label': 'Pointer sensitivity', onChange: e => this.setState({ sensitivity: Number(e.target.value) }) })), h('div', { className: 'setting-row' }, h('div', null, h('strong', null, 'Interaction sounds'), h('small', null, 'Tactile feedback for clicks and keys.')), btn(s.sounds ? 'On' : 'Off', () => this.configureSound(!s.sounds), 'remote-key' + (s.sounds ? ' selected' : ''), { 'aria-label': 'Interaction sounds', 'aria-pressed': s.sounds })), btn('Open Files', () => this.openModule('files'), 'remote-key', { disabled: !s.authorized || !this.featureAllowed('files') }), this.diagPanel(), h('p', { className: 'hint' }, 'HTTPS/WSS encrypted using your trusted local AirLink CA. Commands run as the logged-in Windows user; use trusted networks and avoid sensitive input. STOP in Windows revokes access.')));
    }
    openMore() {
        this.resetGesture();
        this.setState({ more: true });
    }
    compactRemote(enabled) {
        const s = this.state;
        return h('section', { className: 'page remote remote-new precision-page orbit-remote'+(s.padFullscreen?' orbit-pad-full':'') },
            h('header', { className: 'precision-header orbit-morph-target' },
                btn(icon('back'), () => this.go('home'), 'precision-icon glass', { 'aria-label': 'Home' }),
                h('div', { className: 'precision-brand' }, h('strong', null, 'AirLink'), h('small', null, 'Precision remote')),
                h('div', { className: 'precision-link glass' }, h('i', { className: 'link-light ' + s.status }), h('div', null, h('strong', null, s.status === 'online' ? fmt(s.rtt) : 'Offline'), h('small', null, s.status === 'online' ? s.transport : 'No input'))),
                btn(h(AirGlass.Icon,{name:'expand',size:18}), () => { this.resetGesture(); this.setState({padFullscreen:!s.padFullscreen}); }, 'precision-icon glass', { 'aria-label': s.padFullscreen?'Exit fullscreen touchpad':'Fullscreen touchpad' }),
                btn('···', () => this.openMore(), 'precision-icon glass', { 'aria-label': 'Remote settings' })),
            !s.padFullscreen && this.orbitRemoteTabs(),
            s.diagOn && h('div', { className: 'record-strip' }, h('span', null, '● Recording'), btn('Mark bug', () => this.diagEvent('mark', { tab: s.remoteTab }), 'sound-toggle'), btn('Stop', () => this.toggleDiag(), 'sound-toggle')),
            !enabled && h('p', { className: 'precision-warning', role: 'status' }, s.controlMessage || 'Connection lost. Input disabled.'),
            this.touchpad(enabled), !s.padFullscreen && this.kitNavigation('remote'), this.morePanel());
    }
    keyboard(enabled) {
        const s = this.state, mode = s.keyboardMode, defaults = [['Copy', 'c', ['ctrl']], ['Paste', 'v', ['ctrl']], ['Cut', 'x', ['ctrl']], ['Undo', 'z', ['ctrl']], ['Redo', 'y', ['ctrl']], ['Select all', 'a', ['ctrl']], ['Switch app', 'tab', ['alt']], ['Desktop', 'd', ['win']], ['Explorer', 'e', ['win']], ['Screenshot', 's', ['win', 'shift']], ['Close app', 'f4', ['alt']], ['Lock PC', 'l', ['win']], ['Task manager', 'escape', ['ctrl', 'shift']]];
        const run = (name, key, mods) => {
            if (name === 'Lock PC' || (key === 'l' && mods.length === 1 && mods.includes('win'))) {
                if (!window.confirm('Lock Windows and end this remote session?'))
                    return;
                this.enqueue({ kind: 'key', key, mods }).then(() => {
                    this.closeSocket();
                    this.session = '';
                    this.setState({ authorized: false, controlMessage: 'Lock requested. Unlock locally and pair again.' });
                    this.go('home');
                });
                return;
            }
            this.sound();
            this.setState({ mods: [] });
            this.enqueue({ kind: 'key', key, mods });
        };
        const shortcutIcons = {Copy:'copy',Paste:'paste',Cut:'cut',Undo:'undo',Redo:'redo','Select all':'select','Switch app':'switch',Desktop:'monitor',Explorer:'folder',Screenshot:'camera','Close app':'close','Lock PC':'lock','Task manager':'chart'};
        const tiles = (items, custom = false) => h('div', { className: 'shortcut-grid' }, items.map(([name, key, mods], i) => h('div', { className: 'shortcut-wrap', key: i }, btn(h('span', {className:'shortcut-face'}, icon(custom ? 'bolt' : (shortcutIcons[name] || 'bolt')), h('strong', null, name), h('small', null, [...mods, key].map(x => x.toUpperCase()).join(' + '))), () => run(name, key, mods), 'shortcut-tile', { disabled: !enabled, 'aria-label': name }), custom && btn('×', () => {
            const next = s.shortcuts.filter((_, j) => j !== i);
            writeLocal('airlink-shortcuts-v1', next);
            this.setState({ shortcuts: next });
        }, 'shortcut-remove', { 'aria-label': 'Remove ' + name }))));
        return h('div', { className: 'keyboard-studio' }, h('div', { className: 'glass studio-head orbit-morph-target' }, h('small', { className: 'studio-kicker' }, 'INPUT / WORKSPACE'), h('h2', null, 'Keyboard studio'), h('p', null, 'One touch. One action.'), h('p', { className: 'hint' }, 'HTTPS/WSS with your local CA. Input runs as your Windows user; use trusted networks and avoid passwords.'), h('nav', { className: 'studio-tabs fluid-track' }, fluidLens(['shortcuts','typing','full'].indexOf(mode),3), [['shortcuts', 'Shortcuts'], ['typing', 'Typing'], ['full', 'Full keys']].map(([id, label]) => btn(label, () => this.setState({ keyboardMode: id, mods: [] }), mode === id ? 'selected' : '', { 'aria-pressed': mode === id, key: id })))), mode === 'full' ? this.fullKeyboard(enabled) : mode === 'typing' ? h('div', { className: 'glass control-card' }, h('h3', null, 'Type on Windows'), h('textarea', { className: 'manual studio-text', value: s.text, maxLength: 80, placeholder: 'Type text here', onChange: e => this.setState({ text: e.target.value }) }), btn('Send text', async () => {
            if (await this.enqueue({ kind: 'text', text: s.text }))
                this.setState({ text: '' });
        }, 'primary', { disabled: !enabled || !s.text }), h('div', { className: 'shortcut-grid' }, [['Tab', 'tab'], ['Enter', 'enter'], ['Backspace', 'backspace'], ['Escape', 'escape'], ['Left', 'left'], ['Up', 'up'], ['Down', 'down'], ['Right', 'right']].map(([n, k]) => btn(n, () => this.enqueue({ kind: 'key', key: k, mods: [] }), 'shortcut-tile', { key: k, disabled: !enabled })))) : h('div', { className: 'glass control-card' }, h('h3', null, 'Quick actions'), tiles(defaults.slice(0, 6)), h('h3', null, 'Windows'), tiles(defaults.slice(6)), h('h3', null, 'My shortcuts'), s.shortcuts.length ? tiles(s.shortcuts, true) : h('p', { className: 'hint' }, 'Save your most-used key combinations.'), btn(s.shortcutEditor ? 'Cancel editor' : '+ Add shortcut', () => this.setState({ shortcutEditor: !s.shortcutEditor }), 'remote-key'), s.shortcutEditor && h('div', { className: 'shortcut-editor' }, h('label', null, 'Name', h('input', { className: 'manual', value: s.shortcutName, maxLength: 32, onChange: e => this.setState({ shortcutName: e.target.value }) })), h('div', { className: 'studio-tabs' }, ['ctrl', 'alt', 'shift', 'win'].map(m => btn(m.toUpperCase(), () => this.setState({ shortcutMods: s.shortcutMods.includes(m) ? s.shortcutMods.filter(x => x !== m) : s.shortcutMods.concat(m) }), s.shortcutMods.includes(m) ? 'selected' : '', { key: m, 'aria-pressed': s.shortcutMods.includes(m) }))), h('label', null, 'Key', h('select', { className: 'manual', value: s.shortcutKey, onChange: e => this.setState({ shortcutKey: e.target.value }) }, [...Array.from('abcdefghijklmnopqrstuvwxyz0123456789'), ...Array.from({ length: 12 }, (_, i) => 'f' + (i + 1)), 'escape', 'tab', 'enter', 'space', 'delete', 'backspace', 'left', 'right', 'up', 'down', 'home', 'end', 'pageup', 'pagedown'].map(k => h('option', { key: k, value: k }, k.toUpperCase())))), btn('Save shortcut', () => {
            const next = s.shortcuts.concat([[s.shortcutName.trim(), s.shortcutKey, s.shortcutMods.slice()]]);
            writeLocal('airlink-shortcuts-v1', next);
            this.setState({ shortcuts: next, shortcutEditor: false, shortcutName: '', shortcutMods: [] });
        }, 'primary', { disabled: !s.shortcutName.trim() || s.shortcuts.length >= 24 }))));
    }
    fullKeyboard(enabled) {
        const s = this.state;
        const key = (k, l = k) => btn(l, () => this.pcKey(k), 'pc-key', { disabled: !enabled, key: k, 'aria-label': k });
        const row = arr => h('div', { className: 'key-row' }, arr.map(x => Array.isArray(x) ? key(x[0], x[1]) : key(x, x.toUpperCase())));
        return h('div', { className: 'glass control-card keyboard-card' }, h('h2', null, 'Full PC keyboard'), h('p', null, 'Tap a modifier, then a key. Use landscape for more room.'), h('div', { className: 'key-row modifiers' }, ...['ctrl', 'shift', 'alt', 'win'].map(m => btn(m.toUpperCase(), () => this.setState({ mods: s.mods.includes(m) ? s.mods.filter(x => x !== m) : s.mods.concat(m) }), 'pc-key' + (s.mods.includes(m) ? ' selected' : ''), { disabled: !enabled, key: m, 'aria-pressed': s.mods.includes(m) }))), row(Array.from({ length: 12 }, (_, i) => 'f' + (i + 1))), row([['escape', 'Esc'], ['grave', '`'], ...Array.from('1234567890'), ['minus', '−'], ['equals', '=']]), row([['tab', 'Tab'], ...Array.from('qwertyuiop'), ['lbracket', '['], ['rbracket', ']']]), row([['capslock', 'Caps'], ...Array.from('asdfghjkl'), ['semicolon', ';'], ['quote', "'"], ['enter', '↵']]), row([...Array.from('zxcvbnm'), ['comma', ','], ['period', '.'], ['slash', '/'], ['backslash', '\\'], ['backspace', '⌫']]), row([['space', 'Space'], ['delete', 'Del'], ['insert', 'Ins'], ['home', 'Home'], ['end', 'End']]), row([['pageup', 'PgUp'], ['pagedown', 'PgDn'], ['left', '←'], ['up', '↑'], ['down', '↓'], ['right', '→']]), row([['printscreen', 'PrtSc'], ['scrolllock', 'ScrLk'], ['pause', 'Pause'], ['numlock', 'NumLk'], ['win-key', 'Win'], ['menu', 'Menu']]), h('details', null, h('summary', null, 'Numeric keypad'), row([['num7', '7'], ['num8', '8'], ['num9', '9'], ['numdiv', '/']]), row([['num4', '4'], ['num5', '5'], ['num6', '6'], ['nummul', '×']]), row([['num1', '1'], ['num2', '2'], ['num3', '3'], ['numsub', '−']]), row([['num0', '0'], ['numdecimal', '.'], ['numadd', '+'], ['numenter', '↵']])), h('h3', null, 'iPhone keyboard'), h('p', null, 'Use the native keyboard for comfortable text entry. US-style PC layout; physical keys follow Windows keyboard layout.'), h('input', { className: 'manual', placeholder: 'Type text here', maxLength: 80, value: s.text, onChange: e => this.setState({ text: e.target.value }) }), btn('Send text', async () => {
            if (await this.command({ kind: 'text', text: s.text }))
                this.setState({ text: '' });
        }, 'primary', { disabled: !enabled || !s.text }), h('p', { className: 'hint' }, 'Modifiers apply to the next key only. Do not enter sensitive credentials remotely.'));
    }
    featureAllowed(id) {
        const p = this.state.permissions;
        return !p || (id === 'files' ? p.read === true || p.upload === true : !(['mouse', 'keyboard', 'media'].includes(id)) || p[id] === true);
    }
    selectRemote(id) {
        if (!this.featureAllowed(id)) {
            this.setState({ controlMessage: 'Feature disabled in laptop permissions.' });
            return;
        }
        this.diagEvent('tab', { tab: id });
        this.resetGesture();
        this.navigationEpoch++;
        this.keyQueue.splice(0).forEach(x => x.resolve(false));
        this.dx = this.dy = 0;
        this.setState({ page: id === 'media' ? 'centre' : 'remote', orbitCategory: id === 'media' ? 'media' : '', padFullscreen: false, remoteTab: id, more: false, mods: [], scrollMode: false, seekDraft: null, volumeDraft: null, levels: [], playback: {}, audio: {}, mediaNote: '' }, () => {
            if (id === 'media') {
                this.pollAudio();
                this.pollPlayback();
            }
        });
    }
    openModule(id) {
        if (!this.featureAllowed(id))
            return;
        if (id === 'files') {
            if (this.state.authorized)
                this.go('files');
            return;
        }
        if (['mouse', 'keyboard', 'media'].includes(id)) {
            if (!this.state.authorized)
                return;
            this.go('remote');
            this.selectRemote(id);
        }
        else
            this.go(id);
    }
    orbitRemoteTabs() {
        const s=this.state;
        return h('nav',{className:'glass orbit-subnav fluid-track','aria-label':'Remote modes'},fluidLens(['mouse','keyboard','desktop'].indexOf(s.remoteTab),3),
            [['mouse','Touchpad'],['keyboard','Keyboard'],['desktop','Live Desktop']].map(([id,label])=>btn(label,()=>this.selectRemote(id),'orbit-mode'+(s.remoteTab===id?' selected':''),{key:id,disabled:id!=='desktop'&&(!s.authorized||!this.featureAllowed(id)),'aria-pressed':s.remoteTab===id})));
    }
    remote() {
        const s=this.state, enabled=s.authorized&&s.status==='online'&&this.featureAllowed(s.remoteTab);
        if(s.authorized&&s.remoteTab==='mouse') return this.compactRemote(enabled);
        return h('section',{className:'page orbit-page remote remote-new'},this.orbitHeader('Remote','Computer interaction'),this.orbitRemoteTabs(),
            !s.authorized?h('p',{className:'hint'},'Pair on Home to enable remote control.'):null,
            s.remoteTab==='keyboard'?this.keyboard(enabled):s.remoteTab==='desktop'?this.orbitDesktop():this.touchpad(enabled),
            h('p',{className:'hint',role:'status'},s.controlMessage),this.morePanel(),this.kitNavigation('remote'));
    }
    orbitDesktop() {
        return h(AirGlass.GlassPanel,{className:'orbit-panel'},h('div',{className:'orbit-desktop-placeholder'},h(AirGlass.Icon,{name:'monitor',size:52}),h('strong',null,'Live Desktop'),h('small',null,'Not available in this build')),
            h('p',{className:'hint'},'Screen capture and remote video streaming are not implemented. No preview or monitor list is simulated.'),this.orbitUnavailable(['Start streaming','Fullscreen','Zoom','Switch monitor','Quality']));
    }
    go(page) {
        this.resetGesture();
        this.navigationEpoch++;
        this.keyQueue.splice(0).forEach(x => x.resolve(false));
        this.dx = this.dy = 0;
        this.finger = null;
        this.setState({ page, menuIndex: 0, more: false, padFullscreen: false, orbitCategory: '', mods: [], seekDraft: null, volumeDraft: null });
        window.scrollTo(0, 0);
    }
    start() {
        if (this.live || this.state.status !== 'online' || !this.state.mode)
            return;
        const now = Date.now();
        this.live = { url: this.activeURL, id: now.toString(36) + '-' + Math.random().toString(36).slice(2), mode: this.state.mode, adapter: this.state.adapter, date: new Date(now).toISOString(), start: now, samples: [], segment: 0 };
        this.setState({ running: true, samples: [], page: 'testing', result: null, zone: 'Unmarked', distance: '', now, message: '' });
        this.checkpoint();
        window.scrollTo(0, 0);
    }
    finish(message = 'Walk complete.') {
        if (!this.live)
            return;
        const r = Object.assign({}, this.live, { end: Date.now() });
        delete r.url;
        this.live = null;
        const records = [r, ...this.state.records.filter(x => x.id !== r.id)].slice(0, 40), saved = this.persist(records);
        try {
            if (saved)
                localStorage.removeItem(KEY + '-draft');
        }
        catch { }
        this.setState({ running: false, records, result: r, page: 'result', message: message + (saved ? ' Saved on this browser.' : ' Storage unavailable; export now.') });
        window.scrollTo(0, 0);
    }
    recover() {
        try {
            const r = JSON.parse(localStorage.getItem(KEY + '-draft') || 'null');
            if (valid(r) && !this.state.records.some(x => x.id === r.id)) {
                const records = [r, ...this.state.records].slice(0, 40);
                if (this.persist(records))
                    localStorage.removeItem(KEY + '-draft');
                this.setState({ records, message: 'Recovered interrupted walk up to last saved probe.' });
            }
            else
                this.setState({ message: 'No interrupted walk available.' });
        }
        catch {
            this.setState({ message: 'No recoverable walk.' });
        }
    }
    exportJSON() {
        download('AirLink-walks.json', JSON.stringify({ version: 4, records: this.state.records }, null, 2), 'application/json');
    }
    exportCSV() {
        const rows = [['session_id', 'mode', 'timestamp', 'zone', 'manual_distance_m', 'round_trip_ms', 'success', 'segment']];
        for (const r of this.state.records)
            for (const x of r.samples)
                rows.push([r.id, r.mode, new Date(x.t).toISOString(), x.zone, x.distance, x.rtt, x.rtt !== null, x.segment]);
        download('AirLink-walks.csv', rows.map(r => r.map(csv).join(',')).join('\r\n'), 'text/csv');
    }
    async importJSON(e) {
        const file = e.target.files[0];
        e.target.value = '';
        if (!file)
            return;
        try {
            if (file.size > 30000000)
                throw Error();
            const d = JSON.parse(await file.text());
            if (d.version !== 4 || !Array.isArray(d.records) || d.records.length > 40 || !d.records.every(valid))
                throw Error();
            const map = new Map(this.state.records.map(r => [r.id, r]));
            for (const r of d.records)
                if (!map.has(r.id))
                    map.set(r.id, r);
            const records = Array.from(map.values()).sort((a, b) => b.start - a.start).slice(0, 40);
            const saved = this.persist(records);
            this.setState({ records, message: saved ? 'Walks imported.' : 'Imported in memory; export before leaving.' });
        }
        catch {
            this.setState({ message: 'Invalid AirLink v0.4 JSON file.' });
        }
    }
    label() {
        return modes[this.state.mode] || 'Detecting adapter…';
    }
    status() {
        return h('span', { className: 'status ' + this.state.status }, h('i'), { online: 'Connected', offline: 'Disconnected', checking: 'Checking…', paused: 'Paused' }[this.state.status]);
    }
    mini() {
        return h('div', { className: 'glass link-mini' }, h('div', null, h('small', null, 'LAPTOP'), h('strong', null, fmt(this.state.rtt))), arc(), h('div', null, h('small', null, 'REPLIES'), h('strong', null, this.state.replies)));
    }
    heading(text) {
        return [h('div', { className: 'handle', key: 'handle' }), h('p', { className: 'center-label', key: 'label' }, text), this.mini()];
    }
    metrics(s, elapsed) {
        return h('div', { className: 'metrics' }, [['Walk time', dur(elapsed)], ['Replies', s.reliability === null ? '—' : s.reliability.toFixed(1) + '%'], ['Average latency', fmt(s.avg)], ['95th percentile', fmt(s.p95)], ['Longest reply streak', dur(s.longest)], ['Recoveries', s.reconnect], ['Latency variation', fmt(s.jitter)], ['Failed probes', s.n - s.ok]].map(([k, v]) => h('div', { key: k }, h('small', null, k), h('strong', null, v))));
    }
    menuItems() {
        return [{ id: 'mouse', name: 'Touchpad', desc: 'Move, click and scroll', ico: 'mouse' }, { id: 'keyboard', name: 'Keyboard', desc: 'Shortcuts, typing and full keys', ico: 'keyboard' }, { id: 'media', name: 'Media', desc: 'Playback and volume', ico: 'media' }, { id: 'files', name: 'Files', desc: 'Browse and transfer files', ico: 'folder' }, { id: 'range', name: 'Range test', desc: 'Measure your connection', ico: 'link' }, { id: 'results', name: 'Test history', desc: 'Review and export walks', ico: 'chart' }, { id: 'info', name: 'Connection info', desc: 'About this session', ico: 'info' }];
    }
    menuMove(index) {
        this.setState({ menuIndex: Math.max(0, Math.min(index, this.menuItems().length - 1)) });
    }
    orbitNavigate(id) {
        if(id==='remote') {
            const next=['mouse','keyboard'].find(x=>this.featureAllowed(x))||'desktop';
            this.selectRemote(next);
        } else if(id==='files') this.openModule('files');
        else this.go(id);
    }
    kitNavigation(active, disabled = false) {
        const s=this.state, tabs=[['home','Home','home',true],['remote','Remote','mouse',s.authorized],['centre','Control','grid',s.authorized],['files','Files','folder',s.authorized&&this.featureAllowed('files')]];
        return h('nav',{className:'glass kit-tabbar orbit-primary fluid-track','aria-label':'Workspace navigation'},fluidLens(tabs.findIndex(t=>t[0]===active),4,true),tabs.map(([id,label,ico,allowed])=>btn([icon(ico),h('span',{key:'text'},label)],()=>this.orbitNavigate(id),'kit-tab'+(active===id?' selected':''),{key:id,disabled:disabled||!allowed,'aria-label':'Workspace '+label,'aria-current':active===id?'page':undefined})));
    }
    async homeQuick(c, capability, label) {
        if (this.state.page !== 'home' || !this.state.authorized || this.state.status !== 'online' || !this.featureAllowed(capability) || this.inputBusy || this.keyDraining) return;
        this.sound();
        const session = this.session;
        const ok = await this.command(c);
        if (this.session === session && this.state.page === 'home') this.setState({quickNote: ok ? label + ' · command accepted' : label + ' · not confirmed'});
    }
    quickActions() {
        const s=this.state;
        if (!s.authorized) return null;
        const actions=[
            ['Mute / unmute','mute','media',{kind:'key',key:'mute'}],
            ['Volume down','volumeDown','media',{kind:'key',key:'volumedown'}],
            ['Volume up','volumeUp','media',{kind:'key',key:'volumeup'}],
            ['Explorer','folder','keyboard',{kind:'key',key:'e',mods:['win']}],
            ['Desktop','monitor','keyboard',{kind:'key',key:'d',mods:['win']}]
        ];
        return h('section',{className:'fluid-quick'},h('h2',null,'Quick actions'),h('div',{className:'fluid-quick-row'},actions.map(([label,ico,cap,c])=>btn([icon(ico),h('span',{key:'label'},label)],()=>this.homeQuick(c,cap,label),'fluid-quick-action',{key:label,'aria-label':'Quick '+label,disabled:s.status!=='online'||!this.featureAllowed(cap)}))),s.quickNote&&h('p',{className:'hint',role:'status'},s.quickNote));
    }
    home() {
        if(this.state.authorized) return this.orbitHome();
        const s = this.state, items = this.menuItems(), index = s.menuIndex, item = items[index];
        const available = x => this.featureAllowed(x.id) && (s.authorized || !['mouse', 'keyboard', 'files', 'media'].includes(x.id));
        return h('section', { className: 'page device-home' }, h('header', { className: 'device-brand' }, h('div', { className: 'device-logo' }, brandLogo()), h('strong', null, 'AirLink'), btn(icon('info'), () => this.go('settings'), 'circle glass', { 'aria-label': 'Settings' })), h('div', { className: 'workspace-intro' }, h(KitRibbon,{id:'workspace',hero:true}), h('small', { className: 'workspace-eyebrow' }, s.authorized ? 'YOUR PERSONAL CONNECTION' : 'SECURE DEVICE LINK'), h('h2', null, s.authorized ? 'Your PC, ' : 'A closer ', h('span', null, s.authorized ? 'within reach.' : 'connection.')), h('p', null, s.authorized ? 'Control, type and transfer files across your devices.' : 'Connect your iPhone to your Windows workspace.')), h('div', { className: 'device-hero glass' }, h('div', { className: 'device-glyph', 'aria-hidden': true }, laptopArt()), h('div', null, h('h1', null, s.authorized ? 'Your workspace' : 'Connect to your PC'), h('p', null, s.adapter || 'Windows host'), h('div', { className: 'device-signal' }, this.status(), s.rtt != null && h('span', null, fmt(s.rtt))))), !s.authorized && h('form', { className: 'glass device-pair', onSubmit: e => {
                e.preventDefault();
                if (s.controls && s.status === 'online' && s.pairCode)
                    this.pair();
            } }, h('h2', null, 'Pair this device'), h('p', null, s.controls ? 'Select 1 in the AirLink console and enter the code.' : 'Waiting for a control-enabled Windows host.'), h('div', { className: 'device-pair-fields' }, h('input', {
            className: 'pair-input',
            placeholder: 'One-time code',
            'aria-label': 'One-time code',
            autoCapitalize: 'none',
            autoCorrect: 'off',
            autoComplete: 'off',
            spellCheck: false,
            value: s.pairCode,
            onChange: e => this.setState({ pairCode: e.target.value })
        }), h('button', { className: 'launch-primary fluid-button', type: 'submit', disabled: !s.controls || s.status !== 'online' || !s.pairCode || s.pairing }, s.pairing ? 'Pairing…' : 'Unlock controls')), s.controlMessage && h('p', { role: 'status' }, s.controlMessage), h('details', null, h('summary', null, 'First time connecting?'), h('ol', null, h('li', null, 'Install and trust the public AirLink certificate from your own PC.'), h('li', null, 'Select 2 in the console to grant the features you want.'), h('li', null, 'Select 1 to create a one-time pairing code.')))), h('div', { className: 'device-tools' }, h('h2', null, 'Controls'), h('div', { className: 'device-grid' }, items.slice(0, 4).map((tool, i) => btn([h('span', { className: 'device-tool-icon', key: 'icon' }, icon(tool.ico)), h('span', { key: 'label' }, tool.name), h('small', { key: 'desc' }, tool.desc)], () => this.menuMove(i), 'glass device-tile', { 'aria-label': 'Select ' + tool.name, 'aria-pressed': i === index, key: tool.id, disabled: s.authorized && !this.featureAllowed(tool.id) }))), index < 4 && btn(available(item) ? 'Open ' + item.name : s.authorized ? 'Disabled on PC' : 'Pair to open ' + item.name, () => this.openModule(item.id), 'launch-primary device-open', { disabled: !available(item) })), this.quickActions(), h('p', { className: 'hint' }, 'HTTPS/WSS · Local CA trust · PC approval required. Use trusted networks.'), h('nav', { className: 'glass device-dock', 'aria-label': 'Connection tools' }, items.slice(4).map(tool => btn([icon(tool.ico), tool.name], () => this.openModule(tool.id), 'device-nav', { key: tool.id }))), this.kitNavigation('home'));
    }
    orbitHeader(title, subtitle) {
        const s=this.state;
        return h('header',{className:'orbit-app-header orbit-morph-target'},h('div',{className:'orbit-title'},h(AirGlass.Logo),h('div',null,h('strong',null,title),h('small',null,subtitle))),h('span',{className:'orbit-secure-status'},s.authorized&&s.status==='online'?'● '+s.transport:'○ Offline'),h(AirGlass.IconButton,{icon:'more',label:title==='AirLink'?'Settings':'Remote settings',onClick:()=>title==='AirLink'?this.go('settings'):this.openMore()}));
    }
    orbitMorph(e, action, label, ico) {
        const el=e&&e.currentTarget, screen=document.querySelector('.app'), from=window.AirTransitions.capture(el,screen);
        // The transition only decorates the destination, never the input surface.
        action();
        const epoch=this.navigationEpoch;
        if(from) requestAnimationFrame(()=>{
            const target=document.querySelector('.orbit-morph-target');
            if(epoch===this.navigationEpoch&&target&&screen&&screen.isConnected) {
                if(this.orbitTransition) this.orbitTransition();
                this.orbitTransition=window.AirTransitions.morph(from,target,screen,el.querySelector('svg'),label,false);
            }
        });
    }
    orbitHome() {
        const s=this.state, cards=[['Touchpad','mouse','Move & click',()=>this.openModule('mouse'),'mouse'],['Keyboard','keyboard','Type & shortcuts',()=>this.openModule('keyboard'),'keyboard'],['Live Desktop','monitor','Screen streaming · planned',()=>this.selectRemote('desktop'),null],['Media','play','Playback & sound',()=>this.selectRemote('media'),'media'],['Control Centre','grid','All system controls',()=>this.go('centre'),null],['Files','folder','Browse & transfer',()=>this.openModule('files'),'files']];
        const history=this.transferHistory||[];
        return h('section',{className:'page device-home orbit-page'},this.orbitHeader('AirLink','Personal connection'),
            h('div',{className:'workspace-intro orbit-hero'},h(KitRibbon,{id:'orbit-home',hero:true}),h('small',{className:'workspace-eyebrow'},'YOUR WORKSPACE'),h('h2',null,'Everything, ',h('span',null,'within reach.')),h('p',null,'One connected experience.')),
            h(AirGlass.GlassPanel,{className:'device-hero orbit-device'},h('div',{className:'device-glyph'},laptopArt()),h('div',null,h('h1',null,'Your workspace'),h('p',null,s.adapter||'Windows host'),h('div',{className:'device-signal'},this.status(),h('span',null,fmt(s.rtt)))),h(AirGlass.IconButton,{icon:'chevron',label:'Device details',onClick:()=>this.go('settings')})),
            h('div',{className:'orbit-section-head'},h('h2',null,'Workspaces')),
            h('div',{className:'orbit-tiles'},cards.map(([label,ico,desc,fn,cap])=>h(AirGlass.GlassButton,{key:label,label:'Open '+label,className:'orbit-tile',disabled:!!cap&&!this.featureAllowed(cap),onClick:e=>this.orbitMorph(e,fn,label,ico)},h('span',{className:'orbit-tile-icon'},h(AirGlass.Icon,{name:ico,size:23})),h(AirGlass.Icon,{name:'chevron',size:16,className:'orbit-tile-arrow'}),h('strong',null,label),h('small',null,desc)))),
            h('div',{className:'orbit-section-head'},h('h2',null,'Favourites'),btn('Edit',()=>this.go('settings'),'orbit-text-button')),
            this.orbitFavourites(),h('div',{className:'orbit-section-head'},h('h2',null,'Recent activity')),
            h(AirGlass.GlassPanel,{className:'orbit-panel'},history.length?history.slice(0,2).map((t,i)=>h('div',{className:'orbit-info-row',key:i},h('span',null,t.name),h('small',null,t.error?'Not confirmed':t.direction==='upload'?'Saved on PC':'Download prepared'))):h('p',{className:'hint'},'No transfers recorded in this browser.'),s.quickNote&&h('p',{className:'hint',role:'status'},s.quickNote)),
            h('p',{className:'hint'},'HTTPS/WSS · Local CA trust · PC approval required.'),this.kitNavigation('home'));
    }
    orbitActions() {
        return {mute:['Mute / unmute','mute','media',{kind:'key',key:'mute'}],down:['Volume down','volumeDown','media',{kind:'key',key:'volumedown'}],up:['Volume up','volumeUp','media',{kind:'key',key:'volumeup'}],explorer:['Explorer','folder','keyboard',{kind:'key',key:'e',mods:['win']}],desktop:['Desktop','monitor','keyboard',{kind:'key',key:'d',mods:['win']}],lock:['Lock PC','lock','keyboard',{kind:'key',key:'l',mods:['win']},'Lock Windows? You will need to unlock locally and pair again.'],screenshot:['Snipping tool','camera','keyboard',{kind:'key',key:'s',mods:['win','shift']}],switch:['Switch app','switch','keyboard',{kind:'key',key:'tab',mods:['alt']}]};
    }
    orbitEnabled(cap) { return this.state.authorized&&!!this.session&&this.state.status==='online'&&this.featureAllowed(cap); }
    async orbitAction(label, cap, c, confirmText) {
        if(!this.orbitEnabled(cap)||this.inputBusy||this.keyDraining||this.wsOpening||document.hidden) return;
        if(confirmText&&!window.confirm(confirmText)) return;
        const session=this.session;
        this.sound();
        const ok=await this.command(c);
        if(session!==this.session) return;
        this.setState({quickNote:label+(ok?' · command accepted':' · not confirmed')});
        if(label==='Lock PC') {
            // Never claim Windows locked based on a missing ACK. Require fresh local pairing.
            this.resetGesture();this.closeSocket();this.session='';this.transportEpoch++;
            this.setState({authorized:false,controlMessage:ok?'Lock command accepted. Unlock locally and pair again.':'Lock not confirmed. Check Windows locally and pair again.'});this.go('home');
        }
    }
    orbitFavourites() {
        const actions=this.orbitActions();
        return h('div',{className:'fluid-quick-row orbit-favourites'},this.state.orbitFavourites.map(id=>{
            const [label,ico,cap,c,confirm]=actions[id];return btn([icon(ico),h('span',{key:'label'},label)],()=>this.orbitAction(label,cap,c,confirm),'fluid-quick-action',{key:id,'aria-label':'Quick '+label,disabled:!this.orbitEnabled(cap)});
        }));
    }
    orbitCategories() {return [['media','play','Media','Playback & audio'],['display','sun','Display','Brightness & screens'],['power','power','Power','Lock & sleep'],['network','wifi','Network','Connection diagnostics'],['monitoring','signal','Monitoring','System performance'],['applications','grid','Applications','Windows & apps'],['studio','bolt','Custom Studio','Shortcuts & tools']];}
    orbitCategory(id) {
        if(id==='media'&&this.featureAllowed('media')) {this.selectRemote('media');return;}
        this.resetGesture();this.navigationEpoch++;this.keyQueue.splice(0).forEach(x=>x.resolve(false));
        this.setState({page:'centre',orbitCategory:id,remoteTab:'mouse',more:false,quickNote:'',seekDraft:null,volumeDraft:null});window.scrollTo(0,0);
    }
    orbitUnavailable(labels) {return h('div',{className:'orbit-button-grid'},labels.map(label=>h(AirGlass.GlassButton,{key:label,disabled:true,label:label+' — not available'},h('span',null,label),h('small',null,'Not available'))));}
    orbitKeys(items) {
        return h('div',{className:'orbit-button-grid'},items.map(([label,key,mods,ico,confirmation])=>h(AirGlass.GlassButton,{key:label,label,icon:ico,disabled:!this.orbitEnabled('keyboard'),onClick:()=>this.orbitAction(label,'keyboard',{kind:'key',key,mods},confirmation)},label)));
    }
    orbitControl() {
        const s=this.state, cats=this.orbitCategories(), id=s.orbitCategory, cat=cats.find(x=>x[0]===id);
        let detail;
        if(id==='media') detail=h('div',{className:'orbit-control-detail'},this.media(this.orbitEnabled('media')),this.orbitUnavailable(['Audio output']));
        if(id==='display') detail=h(AirGlass.GlassPanel,{className:'orbit-panel'},this.orbitKeys([['Snipping tool','s',['win','shift'],'display']]),h('p',{className:'hint'},'Opens Windows snipping interface. Image capture and transfer are not implemented.'),this.orbitUnavailable(['Brightness','Night light','Display off']));
        if(id==='power') detail=h(AirGlass.GlassPanel,{className:'orbit-panel'},this.orbitKeys([['Lock PC','l',['win'],'shield','Lock Windows and end this session?']]),h('p',{className:'hint'},'Unlock locally and pair again after locking.'),this.orbitUnavailable(['Sleep','Restart','Shutdown']));
        if(id==='network') detail=h(AirGlass.GlassPanel,{className:'orbit-panel'},this.sessionPanel(),h(AirGlass.GlassButton,{icon:'signal',onClick:()=>this.go('range')},'Run connection test'),h(AirGlass.GlassButton,{icon:'list',onClick:()=>this.go('results')},'Test history'),this.orbitUnavailable(['Wi-Fi toggle','Bluetooth toggle']));
        if(id==='monitoring') detail=h(AirGlass.GlassPanel,{className:'orbit-panel'},h('div',{className:'orbit-info-row'},h('span',null,'Connection RTT'),h('strong',null,fmt(s.rtt))),h('div',{className:'orbit-info-row'},h('span',null,'Successful probes'),h('strong',null,s.replies)),h('p',{className:'hint'},'Only measured connection data is available.'),this.orbitUnavailable(['CPU','RAM','GPU','Battery','Temperature','Storage']));
        if(id==='applications') detail=h(AirGlass.GlassPanel,{className:'orbit-panel'},this.orbitKeys([['Explorer','e',['win'],'folder'],['Desktop','d',['win'],'monitor'],['Switch app','tab',['alt'],'grid'],['Close app','f4',['alt'],'close','Close the active Windows window?'],['Snap left','left',['win'],'back'],['Snap right','right',['win'],'chevron'],['Maximize','up',['win'],'expand'],['Minimize / restore','down',['win'],'monitor']]),h('p',{className:'hint'},'Window shortcuts apply to the active Windows application. No arbitrary process launching.'),this.orbitUnavailable(['Approved app launcher']));
        if(id==='studio') detail=h(AirGlass.GlassPanel,{className:'orbit-panel'},h(AirGlass.GlassButton,{icon:'keyboard',disabled:!this.orbitEnabled('keyboard'),onClick:()=>{this.selectRemote('keyboard');this.setState({keyboardMode:'shortcuts'});}},'Custom keyboard shortcuts'),this.orbitKeys([['Start slideshow','f5',[],'play'],['Previous slide','left',[],'back'],['Next slide','right',[],'chevron'],['Black screen','b',[],'monitor'],['End slideshow','escape',[],'close']]),h('p',{className:'hint'},'Presentation keys target the focused application, e.g. PowerPoint.'),this.orbitUnavailable(['Clipboard read / write','Custom controller builder','Multi-action macros']));
        return h('section',{className:'page orbit-page'},this.orbitHeader('Control Centre','Every control, neatly organised.'),cat?h('div',{className:'orbit-control-detail'},h('div',{className:'orbit-section-head orbit-morph-target'},h('h2',null,cat[2]),btn('All controls',()=>this.orbitCategory(''),'orbit-text-button')),detail,s.quickNote&&h('p',{className:'hint',role:'status'},s.quickNote)):h('div',{className:'orbit-categories'},cats.map(([key,ico,name,desc])=>h(AirGlass.GlassButton,{key,className:'orbit-category-card',label:name,onClick:e=>this.orbitMorph(e,()=>this.orbitCategory(key),name,ico)},h('span',{className:'orbit-tile-icon'},h(AirGlass.Icon,{name:ico,size:23})),h('span',{className:'orbit-category-name'},h('strong',null,name),h('small',null,desc)),h(AirGlass.Icon,{name:'chevron',size:16})))),this.morePanel(),this.kitNavigation('centre'));
    }
    orbitSettings() {
        const s=this.state, actions=this.orbitActions();
        return h('section',{className:'page orbit-page'},h('header',{className:'orbit-app-header'},h(AirGlass.IconButton,{icon:'back',label:'Home',onClick:()=>this.go('home')}),h('div',{className:'orbit-title'},h('strong',null,'Settings'))),this.sessionPanel(),
            h(AirGlass.GlassPanel,{className:'orbit-panel'},h('h2',null,'Sound & feedback'),h('div',{className:'orbit-info-row'},h('span',null,'Interaction sounds'),h(AirGlass.Toggle,{label:'Interaction sounds',value:s.sounds,onChange:v=>this.configureSound(v)})),h('label',null,'Sound texture',h('select',{value:s.soundStyle,onChange:e=>this.configureSound(s.sounds,s.soundLevel,e.target.value)},h('option',{value:'soft'},'Soft touch'),h('option',{value:'crisp'},'Crisp mechanical'))),h('label',null,'Intensity · '+Math.round(s.soundLevel*100)+'%',h('input',{type:'range',min:0,max:100,value:Math.round(s.soundLevel*100),onChange:e=>this.configureSound(s.sounds,+e.target.value/100,s.soundStyle)})),h(AirGlass.GlassButton,{onClick:()=>this.sound('tap'),disabled:!s.sounds},'Test sound')),
            h(AirGlass.GlassPanel,{className:'orbit-panel'},h('h2',null,'Favourites'),Object.entries(actions).map(([id,[label]])=>h('div',{className:'orbit-info-row',key:id},h('span',null,label),h(AirGlass.Toggle,{label:'Favourite '+label,value:s.orbitFavourites.includes(id),onChange:v=>{const list=v?[...s.orbitFavourites,id]:s.orbitFavourites.filter(x=>x!==id);writeLocal('airlink-orbit-favourites',list);this.setState({orbitFavourites:list});}})))),
            h(AirGlass.GlassPanel,{className:'orbit-panel'},h('h2',null,'Diagnostics & storage'),this.diagPanel(),h(AirGlass.GlassButton,{icon:'signal',onClick:()=>this.go('range')},'Range test'),h(AirGlass.GlassButton,{icon:'list',onClick:()=>this.go('results')},'Test history'),h(AirGlass.GlassButton,{icon:'folder',disabled:!s.authorized||!this.featureAllowed('files'),onClick:()=>this.openModule('files')},'Manage approved files'),h('p',{className:'hint'},'Grant folders and permissions locally in the Windows console. STOP revokes access.')),h(AirGlass.GlassButton,{onClick:()=>this.go('info')},'About AirLink'),this.kitNavigation('home'));
    }
    range() {
        return h('section', { className: 'page detail' }, this.heading('Your connection today'), h('div', { className: 'range-center' }, h('div', { className: 'radar-wrap' }, h('span', { className: 'radar-ring' }), h('span', { className: 'radar-ring r2' }), h('span', { className: 'radar-ring r3' }), orb()), h('h1', null, 'How far can we go?'), h('p', null, 'Walk freely. We measure every reply.')), h('div', { className: 'setup glass' }, h('small', null, 'ACTIVE NETWORK'), h('h2', null, this.label()), this.status(), h('p', null, 'Keep Safari visible and your screen awake. No distance entry required. Mark rooms or floors whenever you like.'), btn(['Start range test', icon('arrow')], () => this.start(), 'primary', { disabled: this.state.status !== 'online' || !this.state.mode }), h('p', { className: 'hint' }, 'Each walk stays on its starting network. To compare adapters, open the other printed URL or restart with just that adapter selected.')));
    }
    testing() {
        const s = stats(this.state.samples), last = this.state.samples.slice(-20);
        return h('section', { className: 'page detail testing' }, this.heading('Measuring your connection'), h('div', { className: 'scan-area walk-scan' }, h('div', { className: 'scan-frame' }, [1, 2, 3, 4].map(i => h('span', { key: i })), h('div', { className: 'scan-orb' }, orb())), this.status(), h('h1', null, 'Finding your range'), h('p', null, this.label() + ' · ' + quality(stats(last))), btn('Stop & save walk', () => this.finish(), 'pill glass')), h('div', { className: 'progress-card glass' }, this.metrics(s, this.state.now - this.live.start), graph(this.state.samples), h('small', null, 'Last 60 probes · red = failed HTTP request'), h('label', null, 'Optional location marker'), h('div', { className: 'zone-chips' }, zones.map(z => btn(z, () => this.setState({ zone: z }), 'pill ' + (z === this.state.zone ? 'selected' : ''), { key: z }))), h('label', null, 'Optional known distance (m)'), h('input', { className: 'manual', type: 'number', min: 0, max: 10000, inputMode: 'decimal', placeholder: 'Leave blank if unknown', value: this.state.distance, onChange: e => this.setState({ distance: e.target.value }) }), h('p', { className: 'hint' }, 'Clear or update this value when moving; it is a manual label, not automatic ranging.'), h('p', { className: 'hint' }, 'Hidden Safari pauses sampling. Gaps are not counted as failed requests.')));
    }
    result(r) {
        const s = stats(r.samples);
        return h('section', { className: 'page detail' }, this.heading('Your range test'), h('div', { className: 'result-hero glass' }, h('div', { className: 'result-art' }, h('div', { className: 'result-rings' }), orb(), h('span', { className: 'result-distance' }, modes[r.mode])), h('div', { className: 'result-copy' }, h('small', null, 'WALK COMPLETE'), h('h2', null, quality(s) + ' connection'), h('p', null, s.ok + ' of ' + s.n + ' replies · ' + fmt(s.avg) + ' average'))), h('div', { className: 'glass setup' }, this.metrics(s, r.end - r.start), h('p', { className: 'hint' }, 'Consecutive successful replies span ' + dur(s.up) + '; consecutive failures span ' + dur(s.down) + '. Transition and hidden intervals are uncertain.'), graph(r.samples), ...zones.filter(z => r.samples.some(x => x.zone === z)).map(z => {
            const a = stats(r.samples.filter(x => x.zone === z));
            return h('div', { className: 'zone-result', key: z }, h('span', null, z), h('strong', null, a.ok + '/' + a.n + ' · ' + fmt(a.avg)));
        }), h('p', null, 'Distance: ' + (r.samples.some(x => x.distance !== null && x.rtt !== null) ? 'farthest manually marked successful reply ' + Math.max(...r.samples.filter(x => x.distance !== null && x.rtt !== null).map(x => x.distance)) + ' m' : 'not measured')), btn('All results', () => this.go('results'), 'primary'), btn('Test again', () => this.go('range'))), h('p', { className: 'hint' }, this.state.message));
    }
    results() {
        const records = this.state.records, b = this.state.baseline;
        return h('section', { className: 'page detail' }, h('div', { className: 'handle' }), h('h1', null, 'Your coverage'), h('p', null, 'Compare real walks. Import the other network’s JSON if its address changed.'), ...Object.keys(modes).filter(m => records.some(r => r.mode === m)).map(m => {
            const rs = records.filter(r => r.mode === m), n = rs.reduce((a, r) => a + stats(r.samples).n, 0), ok = rs.reduce((a, r) => a + stats(r.samples).ok, 0);
            return h('div', { className: 'glass setup', key: m }, h('h2', null, modes[m]), h('div', { className: 'pair' }, h('div', null, h('small', null, 'Reply success'), h('strong', null, n ? (100 * ok / n).toFixed(1) + '%' : '—')), h('div', null, h('small', null, 'Best streak'), h('strong', null, dur(Math.max(...rs.map(r => stats(r.samples).longest)))))), h('div', { className: 'pair' }, h('div', null, h('small', null, 'Average latency'), h('strong', null, fmt(stats([].concat(...rs.map(r => r.samples))).avg))), h('div', null, h('small', null, 'Recoveries'), h('strong', null, rs.reduce((a, r) => a + stats(r.samples).reconnect, 0)))), h('small', null, rs.length + ' walks · ' + n + ' probes'));
        }), h('div', { className: 'records' }, ...records.map(r => {
            const s = stats(r.samples);
            return btn(h('div', null, h('h2', null, modes[r.mode]), h('p', null, new Date(r.start).toLocaleString() + ' · ' + s.ok + '/' + s.n + ' replies')), () => {
                this.setState({ result: r });
                this.go('result');
            }, 'glass record', { key: r.id });
        })), h('div', { className: 'glass setup' }, h('h2', null, 'Export & compare'), btn('Export walks (JSON)', () => this.exportJSON(), 'primary'), btn('Export raw probes (CSV)', () => this.exportCSV()), h('label', { className: 'import-label' }, 'Import walks (JSON)', h('input', { type: 'file', accept: '.json,application/json', onChange: e => this.importJSON(e) })), btn('Recover interrupted walk', () => this.recover()), h('p', { className: 'hint' }, this.state.message)), h('div', { className: 'glass setup' }, h('h2', null, 'Original baseline'), h('p', null, b.length ? b.length + ' tests · ' + b.reduce((a, r) => a + Number(r.replies), 0) + '/' + b.reduce((a, r) => a + Number(r.probes), 0) + ' replies. Network and distances not independently verified. Kept separate from continuous walks.' : 'Baseline not loaded.')));
    }
    sessionPanel() {
        const s=this.state,p=s.permissions;
        return h('section',{className:'glass setup fluid-session'},h('small',null,'CURRENT CONNECTION'),h('h2',null,s.authorized?'Paired Windows session':'Not paired'),h('p',null,(s.adapter||'Windows host')+' · '+(s.transport||'HTTPS')+' · '+fmt(s.rtt)),h('p',null,'HTTPS/WSS · locally trusted certificate'),s.authorized&&p&&h('div',{className:'fluid-permissions'},[['mouse','Touchpad'],['keyboard','Keyboard'],['media','Media'],['read','Read files'],['upload','Upload files'],['manage','Create / copy files']].map(([k,label])=>h('div',{key:k},h('span',null,label),h('strong',{className:p[k]?'granted':'denied'},p[k]?'Allowed':'Blocked')))),h('p',{className:'hint'},'Permissions are set on your PC. Use CMD STOP to revoke the session.'));
    }
    info() {
        return h('section', { className: 'page detail' }, h('h1', null, 'About AirLink'), this.sessionPanel(), h('div', { className: 'glass setup' }, h('h2', null, 'Orbit · 0.6.4'), h('p', null, 'Local experimental controls. Selected adapter: ' + (this.state.adapter || 'Waiting for reply')), h('p', null, 'An HTTP probe measures round-trip application latency, not radio signal strength or physical distance. Wi-Fi through a router measures the whole path.'), h('p', null, 'Reply success = successful probes / attempted probes. P95 uses the nearest-rank method. Longest streak is the time between consecutive successful replies; gaps longer than 6 seconds or hidden intervals break a streak.'), h('p', null, 'Keep Safari open. Restart the Windows server if the selected IP changes. Export JSON before changing networks; browser storage belongs to each IP address.'), h('p', null, 'Walk limit: 3,600 probes or two hours. HTTPS/WSS required. Use trusted networks. STOP in CMD revokes controls.')));
    }
    render() {
        const p = this.state.page, content = p === 'home' ? this.home() : p === 'remote' ? this.remote() : p === 'centre' ? this.orbitControl() : p === 'settings' ? this.orbitSettings() : p === 'files' ? h(FileBrowser, { app: this }) : p === 'range' ? this.range() : p === 'testing' && this.live ? this.testing() : p === 'result' && this.state.result ? this.result(this.state.result) : p === 'results' ? this.results() : this.info();
        return h('main', { className: 'app orbit-v5' }, h('div', { className: 'wallpaper' }), h('div', { className: 'content', key: p }, content), !this.state.running && p !== 'remote' && p !== 'home' && p !== 'files' && p !== 'centre' && p !== 'settings' && h('nav', { className: 'dock' }, btn(icon('back'), () => this.go('home'), 'circle glass', { 'aria-label': 'Home', disabled: this.state.running }), btn([icon('chart'), 'Results'], () => this.go('results'), 'pill dock-center glass', { disabled: this.state.running }), btn(icon('plus'), () => this.go('range'), 'circle glass', { 'aria-label': 'New test', disabled: this.state.running })));
    }
}
const fileSize = n => n >= 1048576 ? (n / 1048576).toFixed(1) + ' MB' : n >= 1024 ? (n / 1024).toFixed(1) + ' KB' : n + ' B';
class FileBrowser extends React.Component {
    constructor(p) {
        super(p);
        this.state = {
            view: 'browse',
            pending: [],
            batchBusy: false,
            chooseDestination: false,
            sort: 'name',
            manage: false,
            newFolder: false,
            folderName: '',
            copySource: null,
            operation: false,
            notice: '',
            roots: [],
            selected: [],
            matches: null,
            preview: null,
            path: [],
            entries: [],
            label: '',
            enabled: false,
            read: true,
            upload: true,
            generation: null,
            maxBytes: 134217728,
            loading: true,
            error: '',
            query: '',
            transfer: null,
            completed: p.app.transferHistory.slice(),
            location: '',
            truncated: false
        };
        this.alive = true;
        this.ticket = 0;
        this.visibility = () => {
            if (!document.hidden && this.props.app.resumePromise)
                this.props.app.resumePromise.then(ok => {
                    if (!ok && this.alive)
                        this.cancel();
                });
        };
    }
    componentDidMount() {
        this.props.app.diagEvent('file-view', { stage: 'open' });
        document.addEventListener('visibilitychange', this.visibility);
        this.refresh();
    }
    componentWillUnmount() {
        this.alive = false;
        this.ticket++;
        this.cancel();
        this.closePreview();
        document.removeEventListener('visibilitychange', this.visibility);
    }
    componentDidUpdate() {
        if (!this.props.app.state.authorized) {
            if (this.xhr)
                this.cancel();
            if (this.state.preview)
                this.closePreview();
        }
    }
    patch(v) {
        if (this.alive)
            this.setState(v);
    }
    async api(route, payload) {
        const a = this.props.app;
        await a.readyForFiles();
        if (!a.session)
            throw Error('Pair again on the home screen.');
        const r = await fetch(a.activeURL + route, { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-AirLink-Session': a.session }, body: JSON.stringify(payload), cache: 'no-store' });
        let d;
        try {
            d = await r.json();
        }
        catch {
            throw Error('Invalid server response.');
        }
        this.props.app.diagEvent('file-request', { route, status: r.status, depth: Array.isArray(payload.path) ? payload.path.length : 0, enabled: typeof d.enabled === 'boolean' ? d.enabled : undefined });
        if (!r.ok)
            throw Error(d.error || 'Request failed (' + r.status + ')');
        return d;
    }
    async refresh() {
        if (this.xhr)
            return;
        const t = ++this.ticket, oldGen = this.state.generation, oldPath = this.state.path.slice();
        this.patch({ loading: true, error: '', entries: [], enabled: false });
        try {
            const d = await this.api('files-status', {});
            if (t !== this.ticket)
                return;
            const roots = d.roots || (d.enabled ? [d] : []), root = roots.find(x => x.generation === oldGen) || roots.find(x => x.generation === d.generation) || d;
            this.patch({
                roots,
                enabled: d.enabled,
                read: d.read !== false,
                upload: d.upload !== false,
                manage: d.manage === true,
                label: root.label || '',
                location: root.location || '',
                generation: root.generation,
                maxBytes: d.maxBytes || 134217728,
                path: [],
                query: '',
                matches: null,
                selected: [],
                loading: !!d.enabled && d.read !== false
            });
            if (d.enabled && d.read !== false)
                await this.list(root.generation === oldGen ? oldPath : [], root.generation);
        }
        catch (e) {
            if (t === this.ticket)
                this.patch({ error: e.message, loading: false });
        }
    }
    async list(path, generation = this.state.generation) {
        if (this.xhr || !this.state.read)
            return;
        const t = ++this.ticket;
        this.patch({ loading: true, error: '', entries: [], query: '', matches: null, selected: [] });
        try {
            const d = await this.api('files-list', { path, generation });
            if (t !== this.ticket)
                return;
            this.patch({ path, generation, entries: d.entries || [], label: d.label, location: d.location || this.state.location, loading: false, truncated: d.truncated });
        }
        catch (e) {
            if (t === this.ticket)
                this.patch({ error: e.message, loading: false });
        }
    }
    cancel() {
        if (this.xhr)
            this.xhr.abort();
        this.cancelled = true;
    }
    transfer(direction, name, path, file, size) {
        const a = this.props.app;
        if (!a.session || !a.state.authorized || a.state.status !== 'online')
            return Promise.reject(Error('Pair again or reconnect.'));
        if (size > this.state.maxBytes)
            return Promise.reject(Error('File exceeds the ' + fileSize(this.state.maxBytes) + ' limit.'));
        const generation = this.state.generation;
        const target = { path, generation };
        const xhr = new XMLHttpRequest();
        this.xhr = xhr;
        const started = performance.now(), id = ++a.transferSerial;
        this.patch({ error: '', transfer: { direction, name, loaded: 0, total: size, speed: 0 } });
        a.diagEvent('file-transfer', { direction, stage: 'start', bytes: size, id, depth: path.length });
        return new Promise((resolve, reject) => {
            let finished = false, stallTimer, stallError;
            const arm = () => { clearTimeout(stallTimer); stallTimer = setTimeout(() => { stallError = Error('No transfer progress for 45 seconds. Check the PC folder before retrying.'); xhr.abort(); done(stallError); }, 45000); };
            const done = (err, receipt) => {
                if (finished)
                    return;
                finished = true;
                clearTimeout(stallTimer);
                if (this.xhr === xhr)
                    this.xhr = null;
                this.patch({ transfer: null });
                a.diagEvent('file-transfer', { direction, stage: err ? 'failed' : 'complete', bytes: size, status: xhr.status || 0, id, elapsed: Math.round(performance.now() - started), verified: !!receipt });
                const item = { direction, name, size, location: receipt?.location || '', time: new Date().toISOString(), error: err?.message || '', verified: !!receipt };
                a.transferHistory = [item, ...a.transferHistory].slice(0, 50);
                writeLocal('airlink-transfer-history', a.transferHistory);
                this.patch({ completed: a.transferHistory.slice() });
                if (err)
                    reject(err);
                else
                    resolve();
            };
            const url = a.activeURL + (direction === 'upload' ? 'files-upload?' + new URLSearchParams({ target: JSON.stringify(target), name }) : 'files-download');
            xhr.open('POST', url);
            xhr.setRequestHeader('X-AirLink-Session', a.session);
            xhr.setRequestHeader('Content-Type', direction === 'upload' ? 'application/octet-stream' : 'application/json');
            xhr.responseType = direction === 'download' ? 'blob' : 'text';
            let lastPaint = 0, lastBytes = 0;
            const progress = e => { const now = performance.now(); if (e.loaded > lastBytes) { lastBytes = e.loaded; arm(); } if (now-lastPaint < 100 && e.loaded < size) return; lastPaint=now; this.patch({ transfer: { direction, name, loaded: e.loaded, total: size, speed: e.loaded / Math.max(.1, (now - started) / 1000), finalizing: direction === 'upload' && e.loaded >= size } }); };
            if (direction === 'upload')
                xhr.upload.onprogress = progress;
            else
                xhr.onprogress = progress;
            xhr.timeout = 0; // Watch actual byte progress instead of imposing a two-minute total limit.
            xhr.ontimeout = () => done(Error('Transfer timed out. Check PC folder before retrying.'));
            xhr.onerror = () => done(Error('Connection interrupted. Check PC folder before retrying.'));
            xhr.onabort = () => done(stallError || Error('Transfer cancelled.'));
            xhr.onload = async () => {
                if (xhr.status !== 200) {
                    let msg = 'Transfer failed (' + xhr.status + ')';
                    try {
                        const d = JSON.parse(direction === 'download' ? await xhr.response.text() : xhr.responseText);
                        msg = d.error || msg;
                    }
                    catch { }
                    done(Error(msg));
                    return;
                }
                if (direction === 'download') {
                    if (xhr.response.size !== size) {
                        done(Error('File changed or incomplete. Refresh and retry.'));
                        return;
                    }
                    const url = URL.createObjectURL(xhr.response), link = document.createElement('a');
                    link.href = url;
                    link.download = name;
                    document.body.appendChild(link);
                    link.click();
                    link.remove();
                    setTimeout(() => URL.revokeObjectURL(url), 60000);
                    done();
                    return;
                }
                let receipt;
                try {
                    receipt = JSON.parse(xhr.responseText);
                }
                catch { }
                if (!receipt || receipt.ok !== true || receipt.bytes !== size || typeof receipt.location !== 'string' || !receipt.location) {
                    done(Error('Server did not confirm the saved file. Check PC folder before retrying.'));
                    return;
                }
                done(null, receipt);
            };
            arm();
            try { xhr.send(direction === 'upload' ? file : JSON.stringify(target)); } catch (e) { done(e); }
        });
    }
    uploads(e) {
        const files = Array.from(e.target.files || []);
        e.target.value = '';
        if (!files.length || this.xhr || this.state.batchBusy || !this.state.upload) return;
        const valid = files.filter(f => f.size <= this.state.maxBytes);
        this.patch({ pending: valid, view: 'send', chooseDestination: false, notice: '', error: valid.length !== files.length ? 'Some files exceed the '+fileSize(this.state.maxBytes)+' per-file limit and were not selected.' : '' });
        this.props.app.diagEvent('file-selection', {count: valid.length, bytes: valid.reduce((n,f)=>n+f.size,0), rejected: files.length-valid.length});
    }
    async sendSelected() {
        const s = this.state;
        if (this.sendingBatch || this.xhr || s.operation || s.loading || !s.pending.length || !s.enabled || !s.upload) return;
        this.sendingBatch = true;
        this.patch({batchBusy:true, error:'', notice:''});
        try { await this.props.app.readyForFiles(); }
        catch (err) { this.sendingBatch=false; this.patch({batchBusy:false,error:err.message}); return; }
        if (!this.alive) return;
        this.cancelled = false;
        const path = s.path.slice(), files = s.pending.slice();
        let errors = [], sent = 0;
        for (let i=0; i<files.length; i++) {
            if (this.cancelled || !this.alive || !this.props.app.state.authorized) break;
            const file = files[i];
            this.patch({queuePosition:i+1,queueTotal:files.length});
            try {
                await this.transfer('upload', file.name, path, file, file.size);
                sent++;
                this.setState(prev=>({pending:prev.pending.filter(f=>f!==file)}));
            } catch (err) { errors.push(file.name + ': ' + err.message); if (this.cancelled || !this.props.app.state.authorized || /connection interrupted|timed out|no transfer progress|reconnect|session expired/i.test(err.message)) break; }
        }
        this.sendingBatch=false;
        if (this.alive) {
            if (this.props.app.state.authorized && this.props.app.state.status==='online') await this.list(path,s.generation);
            this.patch({batchBusy:false, queuePosition:0, notice:sent ? sent+' of '+files.length+' files confirmed saved on your PC.' : '', error:errors.join(' • ') || (sent<files.length?'Transfer stopped. Remaining selections were not confirmed.':'')});
        }
    }
    async get(entry) {
        if (this.xhr || !this.state.read)
            return;
        this.cancelled = false;
        try {
            await this.transfer('download', entry.name, this.entryPath(entry), null, entry.size);
        }
        catch (e) {
            this.patch({ error: e.message });
        }
    }
    entryPath(entry) {
        return entry.path || this.state.path.concat(entry.name);
    }
    selectRoot(id) {
        if (this.xhr || this.state.operation)
            return;
        const root = this.state.roots.find(x => x.generation === id);
        if (!root)
            return;
        this.closePreview();
        this.patch({ generation: id, path: [], label: root.label, location: root.location, entries: [], matches: null, selected: [], query: '' });
        if (this.state.read)
            this.list([], id);
    }
    async search(e) {
        e.preventDefault();
        const { query, path, generation } = this.state;
        if (!query.trim())
            return;
        const t = ++this.ticket;
        this.patch({ loading: true, error: '', selected: [] });
        try {
            const data = await this.api('files-search', { query, path, generation });
            if (t === this.ticket)
                this.patch({ matches: data.entries, truncated: data.truncated, loading: false });
        }
        catch (err) {
            if (t === this.ticket)
                this.patch({ loading: false, error: err.message });
        }
    }
    closePreview() {
        if (this.previewRequest)
            this.previewRequest.abort();
        this.previewRequest = null;
        if (this.state.preview?.url)
            URL.revokeObjectURL(this.state.preview.url);
        this.patch({ preview: null, previewLoading: false });
    }
    async preview(entry) {
        this.closePreview();
        const app = this.props.app, session = app.session, c = new AbortController();
        const target = { path: this.entryPath(entry), generation: this.state.generation };
        this.previewRequest = c;
        this.patch({ previewLoading: true, error: '' });
        try {
            const response = await fetch(app.activeURL + 'files-preview', { method: 'POST', headers: { 'Content-Type': 'application/json', 'X-AirLink-Session': session }, body: JSON.stringify(target), signal: c.signal });
            if (!response.ok)
                throw Error((await response.json()).error || 'Preview unavailable.');
            const type = response.headers.get('Content-Type') || '';
            const data = type.startsWith('image/') ? await response.blob() : await response.text();
            if (c.signal.aborted || !this.alive || app.session !== session)
                return;
            this.patch({ preview: { name: entry.name, ...(typeof data === 'string' ? { text: data } : { url: URL.createObjectURL(data) }) } });
        }
        catch (error) {
            if (!c.signal.aborted)
                this.patch({ error: error.message });
        }
        finally {
            if (this.previewRequest === c) {
                this.previewRequest = null;
                this.patch({ previewLoading: false });
            }
        }
    }
    async batch(entries) {
        if (this.xhr || !this.state.read)
            return;
        this.cancelled = false;
        const errors = [];
        for (const entry of entries) {
            if (this.cancelled || !this.alive)
                break;
            try {
                await this.transfer('download', entry.name, this.entryPath(entry), null, entry.size);
            }
            catch (error) {
                errors.push(entry.name + ': ' + error.message);
            }
        }
        if (errors.length)
            this.patch({ error: errors.join(' • ') });
    }
    async createFolder() {
        const s = this.state, name = s.folderName.trim();
        if (!name || !s.manage || s.operation)
            return;
        this.patch({ operation: true, error: '', notice: '' });
        try {
            await this.api('files-mkdir', { path: s.path, generation: s.generation, name });
            this.patch({ newFolder: false, folderName: '', notice: 'Folder created: ' + name });
            await this.list(s.path, s.generation);
        }
        catch (e) {
            this.patch({ error: e.message });
        }
        finally {
            this.patch({ operation: false });
        }
    }
    async copyHere() {
        const s = this.state, src = s.copySource;
        if (!src || !s.manage || s.operation)
            return;
        this.patch({ operation: true, error: '', notice: '' });
        try {
            const d = await this.api('files-copy', { path: src.path, generation: src.generation, name: src.name, destination: s.path, target: s.generation });
            this.patch({ copySource: null, notice: 'Copied to ' + d.location });
            await this.list(s.path, s.generation);
        }
        catch (e) {
            this.patch({ error: e.message });
        }
        finally {
            this.patch({ operation: false });
        }
    }
    render() {
        const a = this.props.app, s = this.state, ready = a.state.authorized, online = ready && a.state.status === 'online', busy = !!s.transfer || s.operation || s.batchBusy; // Keep the native file input mounted across a transient picker hide.
        const shown = (s.matches || s.entries.filter(e => e.name.toLowerCase().includes(s.query.toLowerCase()))).slice().sort((a, b) => Number(b.directory) - Number(a.directory) || (s.sort === 'size' ? b.size - a.size : s.sort === 'recent' ? new Date(b.modified || 0) - new Date(a.modified || 0) : a.name.localeCompare(b.name)));
        const entryKey = e => JSON.stringify(this.entryPath(e));
        const canBrowse = ready && s.enabled && s.read, canSend = ready && s.enabled && s.upload;
        const pick = h('label', {className:'files-upload flow-pick'+(busy||!canSend||s.loading?' disabled':'')}, icon('upload'), h('span',null,s.pending.length?'Choose different files':'Choose files from iPhone'), h('input',{type:'file',multiple:true,disabled:busy||!canSend||s.loading,onChange:e=>this.uploads(e),'aria-label':'Send files to PC'}));
        const folderPicker = h('div',{className:'flow-folder-picker'},h('div',{className:'flow-destination-head'},h('span',{className:'flow-folder-glyph'},folderArt()),h('label',{className:'share-switch'},h('span',null,'Windows folder'),h('select',{value:s.generation||'',disabled:busy||s.loading||!ready,onChange:e=>this.selectRoot(Number(e.target.value))},s.roots.map(root=>h('option',{key:root.generation,value:root.generation},root.label)))),btn(icon('refresh'),()=>this.refresh(),'precision-icon glass',{'aria-label':'Refresh',disabled:busy||!ready||s.loading})),h('nav',{className:'files-breadcrumb','aria-label':'Folder path'},btn('Root',()=>this.list([]),'file-crumb',{disabled:busy||s.loading||!s.read}),s.path.map((part,i)=>h('span',{key:i},' / ',btn(part,()=>this.list(s.path.slice(0,i+1)),'file-crumb',{disabled:busy||s.loading})))),h('small',{className:'file-destination'},s.location));
        const folderActions = s.manage && h('div',{className:'file-actions'},btn('+ New folder',()=>this.patch({newFolder:!s.newFolder,folderName:''}),'remote-key',{disabled:busy||s.loading}),s.newFolder&&h('form',{className:'file-search-row',onSubmit:e=>{e.preventDefault();this.createFolder();}},h('input',{className:'manual',placeholder:'Folder name',value:s.folderName,maxLength:100,onChange:e=>this.patch({folderName:e.target.value})}),h('button',{type:'submit',className:'remote-key',disabled:busy||!s.folderName.trim()},'Create')));
        const copyBanner = s.copySource && h('div',{className:'copy-banner'},h('strong',null,'Copy '+s.copySource.name),h('small',null,'Choose a destination, then copy here.'),h('div',{className:'file-actions'},btn('Copy here',()=>this.copyHere(),'primary',{disabled:busy||s.loading}),btn('Cancel copy',()=>this.patch({copySource:null}),'remote-key',{disabled:busy})));
        const rows = entries => entries.map(e=>{const key=entryKey(e),checked=s.selected.includes(key),previewable=!e.directory&&e.size<=4194304&&/\.(txt|md|log|csv|json|jpe?g|png|gif|webp)$/i.test(e.name);return h('div',{className:'file-row',key},s.view==='browse'&&!e.directory&&h('input',{type:'checkbox',checked,disabled:busy||e.size>s.maxBytes,'aria-label':'Select '+e.name,onChange:()=>this.patch({selected:checked?s.selected.filter(x=>x!==key):s.selected.concat(key)})}),h('div',{className:'file-type'+(e.directory?' kit-folder-type':'')},e.directory?folderArt():icon('file')),h('div',{className:'file-name'},btn(e.name,()=>e.directory?this.list(this.entryPath(e)):previewable?this.preview(e):this.get(e),'file-name-action',{disabled:busy||(!e.directory&&e.size>s.maxBytes),'aria-label':(e.directory?'Browse ':'View ')+e.name}),h('small',null,e.directory?'Folder':fileSize(e.size)),e.path&&h('small',null,e.path.slice(0,-1).join(' / '))),previewable&&btn('Preview',()=>this.preview(e),'remote-key',{'aria-label':'Preview '+e.name,disabled:busy||s.previewLoading}),btn(icon(e.directory?'arrow':'download'),()=>e.directory?this.list(this.entryPath(e)):this.get(e),'precision-icon glass',{'aria-label':(e.directory?'Open ':'Download ')+e.name,disabled:busy||(!e.directory&&e.size>s.maxBytes)}));});
        const history = h('div',{className:'glass files-list flow-history'},h('div',{className:'files-list-title'},h('strong',null,'Recent transfers'),s.completed.length>0&&btn('Clear',()=>{a.transferHistory=[];writeLocal('airlink-transfer-history',[]);this.patch({completed:[]});},'remote-key')),!s.completed.length&&h('p',{className:'files-empty'},'No transfers yet.'),s.completed.map((t,i)=>h('div',{className:'file-row',key:i},h('div',{className:'file-type'},icon(t.direction==='upload'?'upload':'download')),h('div',{className:'file-name'},h('strong',null,t.name),h('small',null,fileSize(t.size)+' · '+(t.error?'Not confirmed':t.direction==='upload'?'Saved on PC':'Download prepared')),t.location&&h('small',{className:'file-destination'},t.location),t.error&&h('small',null,t.error),h('small',null,new Date(t.time).toLocaleString())),h('span',{className:t.error?'flow-failed':'flow-success'},t.error?'!':'✓'))));
        const progress = s.transfer && h('div',{className:'glass files-transfer flow-active',role:'status'},h('div',{className:'files-list-title'},h('strong',null,s.transfer.finalizing?'Verifying save on PC':s.transfer.direction==='upload'?'Sending to PC':'Receiving from PC'),btn('Cancel',()=>this.cancel(),'remote-key')),s.queueTotal>0&&s.batchBusy&&h('small',null,'File '+s.queuePosition+' of '+s.queueTotal),h('p',null,s.transfer.name),h('div',{className:'fluid-transfer-meter'},h('progress',{max:Math.max(1,s.transfer.total),value:s.transfer.loaded,'aria-label':'Transfer progress'})),h('div',{className:'flow-progress-label'},h('strong',null,Math.round(100*s.transfer.loaded/Math.max(1,s.transfer.total))+'%'),h('small',null,fileSize(s.transfer.loaded)+' / '+fileSize(s.transfer.total)+' · '+fileSize(s.transfer.speed)+'/s')),s.transfer.speed>0&&s.transfer.loaded<s.transfer.total&&h('small',null,'Approx. '+Math.ceil((s.transfer.total-s.transfer.loaded)/s.transfer.speed)+' seconds remaining'));
        return h('section',{className:'page files-page flow-files'},
            h('header',{className:'precision-header'},btn(icon('back'),()=>a.go('home'),'precision-icon glass',{'aria-label':'Home',disabled:busy}),h('div',{className:'precision-brand'},h('strong',null,'Files'),h('small',null,'Phone ↔ Windows')),h('div',{className:'precision-link glass'},h('i',{className:'link-light '+a.state.status}),h('div',null,h('strong',null,online?'Connected':ready?'Reconnecting':'Offline'),h('small',null,fmt(a.state.rtt))))),
            h('div',{className:'file-workspace-heading orbit-morph-target'},h('h1',null,s.view==='send'?'Send files':s.view==='history'?'Transfers':'Browse PC'),h('p',null,s.view==='send'?'Choose, review, then send.':s.view==='history'?'Track your files and confirmed saves.':'Explore your approved Windows folders.')),
            h('div',{className:'glass studio-tabs files-tabs fluid-track'},fluidLens(['browse','send','history'].indexOf(s.view),3),[['browse','Browse PC'],['send','Send files'],['history','Transfers']].map(([id,label])=>btn(label,()=>this.patch({view:id}),s.view===id?'selected':'',{key:id,'aria-pressed':s.view===id,disabled:busy}))),
            !ready&&h('div',{className:'glass files-notice'},h('strong',null,'Pair again from Home'),h('p',null,'The secure session ended. No files will be sent without renewed authorization.')),
            ready&&!s.enabled&&!s.loading&&h('div',{className:'glass files-notice'},h('h2',null,'Share a folder'),h('p',null,'Choose 3 in CMD for the AirLink workspace, or 4 for another folder. Then tap Refresh.'),btn('Refresh',()=>this.refresh(),'remote-key')),
            progress,s.notice&&h('div',{className:'flow-notice',role:'status'},s.notice),s.error&&h('div',{className:'flow-error',role:'alert'},s.error),
            ready&&s.enabled&&s.view==='browse'&&h('div',{className:'glass flow-location'},folderPicker,folderActions,copyBanner),
            ready&&s.enabled&&s.view==='send'&&h('div',{className:'glass flow-location'},h('small',{className:'studio-kicker'},'1 · DESTINATION'),h('div',{className:'flow-dest-summary'},folderArt(),h('div',null,h('strong',null,s.path[s.path.length-1]||s.label||'Windows folder'),h('small',null,s.location)),btn(s.chooseDestination?'Done':'Change',()=>this.patch({chooseDestination:!s.chooseDestination,query:'',matches:null}),'remote-key',{disabled:busy||s.loading})),s.chooseDestination&&h('div',{className:'flow-dest-choose'},folderPicker,folderActions,canBrowse&&!s.loading&&rows(shown.filter(e=>e.directory)))),
            // One native input serves both tabs; keep it in the DOM during the picker visibility pause.
            h('div',{className:'flow-selection',hidden:s.view==='history'||!ready||!s.enabled},s.view==='send'&&h('small',{className:'studio-kicker'},'2 · SELECT FILES'),pick,s.view==='send'&&h('small',null,fileSize(s.maxBytes)+' per file · Photos or Files via iOS picker')),
            ready&&s.enabled&&s.view==='send'&&h('div',{className:'glass flow-queue'},h('div',{className:'files-list-title'},h('strong',null,'3 · Review & send'),h('small',null,s.pending.length+' selected')),!s.pending.length&&h('p',{className:'hint'},'Nothing selected yet.'),s.pending.map((f,i)=>h('div',{className:'file-row',key:i},h('div',{className:'file-type'},icon('file')),h('div',{className:'file-name'},h('strong',null,f.name),h('small',null,fileSize(f.size))),btn('Remove',()=>this.patch({pending:s.pending.filter((_,j)=>j!==i)}),'remote-key',{disabled:busy}))),btn(busy?'Sending…':'Send '+s.pending.length+' file'+(s.pending.length===1?'':'s')+' to PC',()=>this.sendSelected(),'primary',{disabled:busy||!online||!canSend||s.loading||!s.pending.length}),h('small',null,'A file is complete only after the PC verifies its save. Keep AirLink open.')),
            ready&&s.enabled&&s.view==='browse'&&s.read&&h('div',{className:'glass files-list flow-browser'},h('form',{className:'file-search-row',onSubmit:e=>this.search(e)},h('input',{className:'manual files-search',type:'search',placeholder:'Search this folder',value:s.query,disabled:busy||s.loading,onChange:e=>this.patch({query:e.target.value,matches:null,selected:[]})}),h('button',{type:'submit',className:'remote-key',disabled:busy||s.loading||!s.query.trim()},'Search subfolders')),h('div',{className:'files-list-title'},h('strong',null,s.matches?'Search results':'Folder contents'),h('small',null,shown.length+' items'),h('select',{className:'sort-select',value:s.sort,'aria-label':'Sort files',onChange:e=>this.patch({sort:e.target.value})},['name','recent','size'].map(v=>h('option',{value:v,key:v},v[0].toUpperCase()+v.slice(1))))),s.selected.length>0&&btn('Download '+s.selected.length+' selected',()=>this.batch(shown.filter(e=>s.selected.includes(entryKey(e)))),'remote-key',{disabled:busy}),s.manage&&s.selected.length===1&&btn('Copy selected',()=>{const e=shown.find(e=>s.selected.includes(entryKey(e)));if(e&&!e.directory)this.patch({copySource:{name:e.name,path:this.entryPath(e),generation:s.generation},selected:[]});},'remote-key',{disabled:busy}),s.truncated&&h('p',null,'Results limited. Narrow the search.'),s.path.length>0&&btn('↑ Parent folder',()=>this.list(s.path.slice(0,-1)),'remote-key',{disabled:busy}),s.loading?h('p',{role:'status'},'Loading folder…'):shown.length?rows(shown):h('p',{className:'files-empty'},s.query?'No matching files':'This folder is empty.')),
            ready&&s.enabled&&s.view==='browse'&&!s.read&&h('p',{className:'hint'},'Upload-only access. Use Send files.'),ready&&s.preview&&h('div',{className:'glass file-preview'},h('div',{className:'files-list-title'},h('strong',null,s.preview.name),btn('Close preview',()=>this.closePreview(),'remote-key')),s.preview.url?h('img',{src:s.preview.url,alt:s.preview.name}):h('pre',null,s.preview.text)),
            s.view==='history'&&history,s.view==='browse'&&s.completed.length>0&&btn('Recent transfers',()=>this.patch({view:'history'}),'remote-key',{disabled:busy}),s.operation&&h('p',{role:'status'},'Working on the PC…'),a.kitNavigation('files',busy));
    }
}

// Orbit v5 reusable components, transitions and sound; no preview adapter.
/* AirLink Glass: standalone React 16 component library. */
(function(global){'use strict';
const R=global.React,h=R.createElement;
const paths={home:'M3 10.5 12 3l9 7.5V21h-6v-7H9v7H3z',grid:'M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z',folder:'M3 5h7l2 3h9v12H3z',monitor:'M3 4h18v13H3z M8 21h8 M12 17v4',keyboard:'M2 5h20v14H2z M5 9h1 M9 9h1 M13 9h1 M17 9h2 M5 13h1 M9 13h1 M13 13h1 M17 13h2 M8 16h8',play:'M8 4l13 8-13 8z',chevron:'m9 5 7 7-7 7',back:'m12 5-7 7 7 7 M5 12h15',bell:'M18 8a6 6 0 0 0-12 0c0 7-3 8-3 9h18c0-1-3-2-3-9 M10 21h4',more:'M5 12h.01 M12 12h.01 M19 12h.01',bolt:'m13 2-9 12h7l-1 8 10-13h-8z',mouse:'M12 2a7 7 0 0 0-7 7v6a7 7 0 0 0 14 0V9a7 7 0 0 0-7-7z M12 2v8 M5 10h14',scroll:'M12 3v18 M8 7l4-4 4 4 M8 17l4 4 4-4',expand:'M3 9V3h6 M15 3h6v6 M21 15v6h-6 M9 21H3v-6',hand:'M8 13V5a2 2 0 0 1 4 0v7-3a2 2 0 0 1 4 0v3-1a2 2 0 0 1 4 0v4c0 5-3 7-6 7h-1c-3 0-4-2-6-5l-3-4a2 2 0 0 1 3-2z',mute:'M3 9h4l5-4v14l-5-4H3z M16 9l6 6 M22 9l-6 6',volume:'M3 9h4l5-4v14l-5-4H3z M16 8q5 4 0 8 M19 5q8 7 0 14',sun:'M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8 M12 2v3 M12 19v3 M2 12h3 M19 12h3 M5 5l2 2 M17 17l2 2 M19 5l-2 2 M7 17l-2 2',display:'M2 5h15v14H2z M17 10l5-3v10l-5-3',power:'M12 2v10 M7 5a9 9 0 1 0 10 0',search:'M10 3a7 7 0 1 0 0 14 7 7 0 0 0 0-14 M15 15l6 6',shield:'M12 2 3 6v6c0 5 5 8 9 10 4-2 9-5 9-10V6z M8 12l3 3 5-6',transfer:'M3 7h18 M17 3l4 4-4 4 M21 17H3 M7 13l-4 4 4 4',upload:'M12 17V3 M7 8l5-5 5 5 M4 21h16',check:'m5 12 4 4L19 6',pause:'M9 5v14 M15 5v14',list:'M8 5h13 M8 12h13 M8 19h13 M3 5h.01 M3 12h.01 M3 19h.01',wifi:'M2 8q10-9 20 0 M5 12q7-6 14 0 M9 16q3-3 6 0 M12 20h.01',signal:'M4 20v-4 M9 20v-8 M14 20V8 M19 20V3',battery:'M2 6h18v12H2z M22 10v4',cursor:'m5 2 15 12-8 1-4 7z',close:'m6 6 12 12 M18 6 6 18'};
function Icon(p){return h('svg',{className:'g-icon '+(p.className||''),width:p.size||22,height:p.size||22,viewBox:'0 0 24 24',fill:p.fill||'none',stroke:'currentColor',strokeWidth:1.65,strokeLinecap:'round',strokeLinejoin:'round','aria-hidden':true},h('path',{d:paths[p.name]||paths.more}));}
function Logo(){return h('svg',{viewBox:'0 0 36 36',className:'brand-mark','aria-hidden':true},h('defs',null,h('linearGradient',{id:'logo-grad',x1:'0',y1:'0',x2:'1',y2:'1'},h('stop',{stopColor:'#e5c7ff'}),h('stop',{offset:'.55',stopColor:'#a375f5'}),h('stop',{offset:'1',stopColor:'#6643b8'}))),h('path',{d:'M13 5c2-4 7-4 9 0l12 20c3 5-2 9-6 7l-10-5-10 5c-5 2-9-2-6-7z',fill:'url(#logo-grad)'}),h('path',{d:'m17 12 7 14-6-3-7 3z',fill:'#32214d',opacity:'.74'}));}
// Pointer-driven optical response and damped spring. No React renders per frame.
const reduce=()=>window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const motion=new WeakMap();
function spring(el,target){if(reduce())return;let m=motion.get(el);if(!m){m={x:1,v:0,target:1,raf:0,t:0};motion.set(el,m);}m.target=target;if(m.raf)return;m.t=performance.now();function tick(now){const dt=Math.min(.032,Math.max(.001,(now-m.t)/1000));m.t=now;m.v+=(m.target-m.x)*240*dt;m.v*=Math.exp(-19*dt);m.x+=m.v*dt;el.style.setProperty('--press',m.x.toFixed(4));if(Math.abs(m.target-m.x)<.0008&&Math.abs(m.v)<.008){m.x=m.target;m.v=0;m.raf=0;el.style.setProperty('--press',m.target);return;}if(!el.isConnected||document.hidden||reduce()){m.raf=0;m.x=1;m.v=0;el.style.setProperty('--press','1');return;}m.raf=requestAnimationFrame(tick);}m.raf=requestAnimationFrame(tick);}
function track(e){const el=e.currentTarget,b=el.getBoundingClientRect();const x=Math.max(0,Math.min(1,(e.clientX-b.left)/b.width)),y=Math.max(0,Math.min(1,(e.clientY-b.top)/b.height));el.style.setProperty('--mx',x*100+'%');el.style.setProperty('--my',y*100+'%');el.style.setProperty('--rx',((.5-y)*4).toFixed(2)+'deg');el.style.setProperty('--ry',((x-.5)*5).toFixed(2)+'deg');}
function down(e){if(e.button!==0)return;const el=e.currentTarget;track(e);spring(el,.94);el.setAttribute('data-pressed','');if(!reduce()){const r=document.createElement('span');r.className='glass-ripple';r.setAttribute('aria-hidden','true');const b=el.getBoundingClientRect();r.style.left=(e.clientX-b.left)+'px';r.style.top=(e.clientY-b.top)+'px';el.appendChild(r);r.addEventListener('animationend',()=>r.remove(),{once:true});setTimeout(()=>r.remove(),950);}}
function up(e){const el=e.currentTarget;el.removeAttribute('data-pressed');spring(el,1);}
function leave(e){up(e);const el=e.currentTarget;el.style.setProperty('--rx','0deg');el.style.setProperty('--ry','0deg');}
const wired=new WeakSet();function wire(el,interactive){if(!el||wired.has(el))return;wired.add(el);el.addEventListener('pointermove',track,{passive:true});if(interactive){el.addEventListener('pointerdown',down);el.addEventListener('pointerup',up);el.addEventListener('pointercancel',leave);el.addEventListener('pointerleave',leave);el.addEventListener('blur',up);}}
function GlassPanel(p){return h(p.as||'div',{className:'glass '+(p.className||''),style:p.style,ref:el=>wire(el,false)},p.children);}
function GlassButton(p){return h('button',{type:'button',className:'glass g-button '+(p.active?'is-active ':'')+(p.variant?'g-'+p.variant+' ':'')+(p.className||''),onClick:p.onClick,'data-shared':p.shared,'data-sound':p.sound,ref:el=>wire(el,true),disabled:p.disabled,'aria-label':p.label||p.title,'aria-pressed':p.active===undefined?undefined:p.active,title:p.title,style:p.style},p.icon&&h(Icon,{name:p.icon,size:p.iconSize}),p.children);}
function IconButton(p){return h(GlassButton,Object.assign({},p,{variant:'icon-btn'}));}
function Segmented(p){const i=Math.max(0,p.items.findIndex(x=>x.id===p.value));return h('div',{className:'segmented liquid-segment',role:'group','aria-label':p.label||'Mode',style:{'--index':i,'--count':p.items.length}},h('span',{className:'segment-lens','aria-hidden':true}),p.items.map(x=>h(GlassButton,{key:x.id,variant:'pill',active:p.value===x.id,icon:x.icon,iconSize:17,onClick:()=>p.onChange(x.id)},x.label)));}
function TabBar(p){const i=Math.max(0,p.items.findIndex(x=>x.id===p.value));return h('nav',{className:'glass tabbar','aria-label':'Main navigation',style:{'--index':i,'--count':p.items.length}},h('span',{className:'tab-lens','aria-hidden':true}),p.items.map(x=>h('button',{type:'button',key:x.id,className:'tab '+(p.value===x.id?'selected':''),'aria-current':p.value===x.id?'page':undefined,ref:el=>wire(el,true),onClick:()=>p.onChange(x.id)},h(Icon,{name:x.icon,size:23}),h('span',null,x.label))));}
function Toggle(p){return h('button',{type:'button',role:'switch','aria-checked':p.value,'aria-label':p.label,className:'glass g-toggle '+(p.value?'on':''),onClick:()=>p.onChange(!p.value)},h('span'));}
function Progress(p){return h('div',{className:'progress',role:'progressbar','aria-valuemin':0,'aria-valuemax':100,'aria-valuenow':p.value},h('i',{style:{width:Math.min(100,Math.max(0,p.value))+'%'}}));}
global.AirGlass={h,Icon,Logo,GlassPanel,GlassButton,IconButton,Segmented,TabBar,Toggle,Progress};
})(window);

/* AirLink shared-element transitions. A measured glass surface and icon bridge
   the old and new React trees; no dependency on View Transitions API. */
(function(global){'use strict';
const reduced=()=>matchMedia('(prefers-reduced-motion: reduce)').matches;
const rect=el=>{const r=el.getBoundingClientRect();return {left:r.left,top:r.top,width:r.width,height:r.height};};
const px=x=>x+'px';
const frame=r=>({left:px(r.left),top:px(r.top),width:px(r.width),height:px(r.height)});
const center=r=>({left:px(r.left+r.width/2),top:px(r.top+r.height/2)});
function capture(el,screen){if(!el||!screen||reduced()||!Element.prototype.animate)return null;const r=rect(el);if(r.width<1||r.height<1)return null;return {r,screen:rect(screen),radius:getComputedStyle(el).borderTopLeftRadius};}
function morph(from,target,screen,icon,label,reverse,done){if(!from||!target||!screen||reduced()||!Element.prototype.animate){if(done)done();return ()=>{};}
const to=rect(target);if(to.width<1||to.height<1){if(done)done();return ()=>{};}const viewport=rect(screen),layer=document.createElement('div');layer.className='shared-layer';layer.setAttribute('aria-hidden','true');layer.style.clipPath=`inset(${Math.max(0,viewport.top)}px ${Math.max(0,innerWidth-viewport.left-viewport.width)}px ${Math.max(0,innerHeight-viewport.top-viewport.height)}px ${Math.max(0,viewport.left)}px round ${getComputedStyle(screen).borderTopLeftRadius})`;
const surface=document.createElement('div');surface.className='shared-surface';Object.assign(surface.style,frame(from.r));const glyph=document.createElement('div');glyph.className='shared-glyph';if(icon)glyph.appendChild(icon.cloneNode(true));const title=document.createElement('span');title.textContent=label||'';glyph.appendChild(title);layer.append(surface,glyph);document.body.appendChild(layer);
const animations=[],duration=reverse?420:560,ease='cubic-bezier(.22,.77,.16,1)';let finished=false,timer=0;
function animate(el,frames,opts){const a=el.animate(frames,Object.assign({duration,easing:ease,fill:'both'},opts));animations.push(a);return a;}
function clean(){if(finished)return;finished=true;clearTimeout(timer);animations.forEach(a=>a.cancel());layer.remove();window.removeEventListener('resize',clean);if(done)done();}
try{animate(surface,[{...frame(from.r),borderRadius:from.radius,opacity:1},{...frame(to),borderRadius:getComputedStyle(target).borderTopLeftRadius,opacity:.92,offset:.78},{...frame(to),borderRadius:getComputedStyle(target).borderTopLeftRadius,opacity:0}]);animate(glyph,[{...center(from.r),transform:'translate(-50%,-50%) scale(.78)',opacity:1},{...center(to),transform:'translate(-50%,-50%) scale(1.18)',opacity:.85,offset:.57},{...center(to),transform:'translate(-50%,-50%) scale(1)',opacity:0,offset:1}]);const a=animate(target,[{opacity:0},{opacity:0,offset:.34},{opacity:1,offset:.87},{opacity:1}],{});a.onfinish=clean;timer=setTimeout(clean,duration+150);window.addEventListener('resize',clean,{once:true});}catch(e){clean();}return clean;}
global.AirTransitions={capture,morph};
})(window);

/* Quiet, non-musical tactile impulses. No oscillators, chimes, or sustained tones. */
(function(g){'use strict';let ctx,master,enabled=true,level=.22,style='soft',voices=new Set(),last=0;const cache={};
try{enabled=localStorage.getItem('airlink.orbit.sound')!=='off';let n=localStorage.getItem('airlink.orbit.level');if(n!==null&&Number.isFinite(+n))level=Math.max(0,Math.min(1,+n));style=localStorage.getItem('airlink.orbit.style')==='crisp'?'crisp':'soft';}catch(e){}
const specs={tap:[.035,.005,.14],key:[.026,.003,.11],mouse:[.037,.005,.25],right:[.042,.007,.19],switch:[.043,.006,.12],tick:[.019,.002,.06],success:[.046,.008,.15],open:[.038,.006,.10],close:[.032,.005,.09]};
function init(){if(ctx)return true;try{const A=g.AudioContext||g.webkitAudioContext;ctx=new A();master=ctx.createGain();master.gain.value=level*.55;const lim=ctx.createDynamicsCompressor();lim.threshold.value=-12;lim.ratio.value=8;master.connect(lim);lim.connect(ctx.destination);return true;}catch(e){return false;}}
function sample(kind,v){let id=kind+style+v;if(cache[id])return cache[id];const [dur,dec,amp]=specs[kind]||specs.tap,r=ctx.sampleRate,b=ctx.createBuffer(1,Math.ceil(r*dur),r),a=b.getChannelData(0);let seed=783+v*41,lp=0,body=0;for(let i=0;i<a.length;i++){const t=i/r;seed=(Math.imul(seed,1664525)+1013904223)>>>0;const n=seed/2147483648-1;lp+=(n-lp)*(style==='crisp'?.31:.15);body+=(lp-body)*.055;const texture=lp*.64+body*.36;const env=Math.min(1,t/.0012)*Math.exp(-t/dec)*Math.min(1,(a.length-i)/(r*.004));a[i]=texture*env*amp*3.3;}return cache[id]=b;}
function play(kind='tap'){if(!enabled||!level||!init())return;const now=performance.now();if(now-last<28)return;last=now;const start=()=>{if(!enabled||ctx.state!=='running')return;try{if(voices.size>=4){const x=voices.values().next().value;x.stop();voices.delete(x);}const x=ctx.createBufferSource();x.buffer=sample(kind,Math.floor(Math.random()*5));x.connect(master);voices.add(x);x.onended=()=>{voices.delete(x);x.disconnect();};x.start();}catch(e){}};if(ctx.state==='running')start();else ctx.resume().then(start).catch(()=>{});}
function configure(on,vol=level,preset=style){enabled=!!on;level=Math.max(0,Math.min(1,vol));style=preset==='crisp'?'crisp':'soft';try{localStorage.setItem('airlink.orbit.sound',enabled?'on':'off');localStorage.setItem('airlink.orbit.level',level);localStorage.setItem('airlink.orbit.style',style);}catch(e){}if(master){master.gain.setTargetAtTime(enabled?level*.55:0,ctx.currentTime,.005);}g.dispatchEvent(new Event('airlink-sound-settings'));}
function install(root){root.addEventListener('click',e=>{const b=e.target.closest('button');if(!b||b.disabled||b.dataset.sound==='none'||b.closest('[data-sound-settings]'))return;play(b.dataset.sound||(b.matches('[role=switch]')?'switch':'tap'));},true);root.addEventListener('input',e=>{if(e.isComposing||e.target.closest('[data-sound-settings]'))return;if(e.target.matches('textarea,input[type=text],input:not([type])'))play('key');},true);}
g.AirSound={play,configure,install,warm(){if(enabled&&init()&&ctx.state!=='running')ctx.resume().catch(()=>{});},get enabled(){return enabled;},get level(){return level;},get style(){return style;}};
})(window);

window.AirLegacyApp = App;

})();
