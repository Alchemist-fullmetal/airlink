(function(g){'use strict';const R=React,{h,Icon,GlassButton:B,Toggle,GlassRange}=AirGlass,{local,seg,section,row,note,group,select,Command}=AirUI;
function stageRect(el){const b=el.getBoundingClientRect(),left=b.left+el.clientLeft,top=b.top+el.clientTop,width=el.clientWidth,height=el.clientHeight;return {left,top,width,height,right:left+width,bottom:top+height};}
// Independent geometry. Rotation is clockwise; input is normalized in native video coordinates.
function mapPoint(x,y,rect,w,h,rotation,zoom,pan){if(![x,y,w,h,rect.left,rect.top,rect.width,rect.height,zoom,pan.x,pan.y].every(Number.isFinite)||w<=0||h<=0||rect.width<=0||rect.height<=0||zoom<=0)return null;const swap=rotation%180!==0,rw=swap?h:w,rh=swap?w:h,scale=Math.min(rect.width/rw,rect.height/rh)*zoom;let a=(x-rect.left-rect.width/2-pan.x)/scale,b=(y-rect.top-rect.height/2-pan.y)/scale;let u,v;switch(rotation%360){case 90:u=b;v=-a;break;case 180:u=-a;v=-b;break;case 270:u=-b;v=a;break;default:u=a;v=b;}u=u/w+.5;v=v/h+.5;return u>=0&&u<=1&&v>=0&&v<=1?{x:u,y:v}:null;}
class Desktop extends R.Component{constructor(p){super(p);this.state={monitors:[],monitor:'',resolution:'Auto',fps:'Auto',quality:'Balanced',audio:false,mode:'direct',zoom:1,rotation:0,full:false,toolbar:true,keyboard:false,stats:null,session:false,drag:false};this.stageRef=e=>this.wire(e);this.layout=()=>{const v=window.visualViewport,root=document.documentElement.style;for(const [k,n] of Object.entries({w:v?v.width:innerWidth,h:v?v.height:innerHeight,x:v?v.offsetLeft:0,y:v?v.offsetTop:0}))root.setProperty('--ds-'+k,n+'px');this.geometry();};this.pan={x:0,y:0};this.points=new Map();this.frameEpoch=0;this.pending=null;this.raf=0;}

componentDidMount(){this.mounted=true;for(const [target,event] of [[window,'resize'],[window,'orientationchange'],[window.visualViewport,'resize'],[window.visualViewport,'scroll']])target?.addEventListener(event,this.layout);this.layout();this.onHidden=()=>{if(document.hidden)this.releaseDrag()};document.addEventListener('visibilitychange',this.onHidden);this.off=AirBackend.subscribe(s=>{if(!s.connected||!s.permissions.includes('desktop')||!s.capabilities.includes('desktop.start'))this.detach();else if(!this.state.monitors.length&&!this.loadingMonitors)this.loadMonitors();});this.loadMonitors();this.timer=setInterval(async()=>{if(this.state.session&&AirBackend.availability('desktop.getStats')==='available'){const r=await this.props.app.quiet('desktop.getStats',{});if(r&&this.mounted)this.setState({stats:r.data||null});}},1500);}

componentWillUnmount(){this.mounted=false;for(const [target,event] of [[window,'resize'],[window,'orientationchange'],[window.visualViewport,'resize'],[window.visualViewport,'scroll']])target?.removeEventListener(event,this.layout);this.ro?.disconnect();this.releaseDrag();document.removeEventListener('visibilitychange',this.onHidden);this.off();clearInterval(this.timer);cancelAnimationFrame(this.raf);if(this.state.session)this.props.app.quiet('desktop.stop',{},true);this.stopFrames();}

releaseDrag(){clearInterval(this.dragLease);this.dragLease=null;if(this.dragHeld){this.dragHeld=false;this.props.app.quiet('drag-end',{});if(this.mounted)this.setState({drag:false});}}

async toggleDrag(){if(this.dragHeld){this.releaseDrag();return;}const r=await this.props.app.run('drag-start',{},'Start drag');if(r){if(!this.mounted||!this.state.session){this.props.app.quiet('drag-end',{});return;}this.dragHeld=true;this.setState({drag:true});this.dragLease=setInterval(async()=>{if(!await this.props.app.quiet('drag-keep',{}))this.releaseDrag()},400);}}

async loadMonitors(){if(this.loadingMonitors||AirBackend.availability('desktop.getMonitors')!=='available')return;this.loadingMonitors=true;let r=await this.props.app.quiet('desktop.getMonitors',{});this.loadingMonitors=false;if(r&&this.mounted){let m=Array.isArray(r.data)?r.data:[];this.setState({monitors:m,monitor:m[0]?String(m[0].id):''},()=>{if(m.length&&!this.previewStarted&&this.props.app.state.device.preview&&(window.__AIRLINK_PREVIEW||{}).autoDesktop){this.previewStarted=true;this.start();}});}}

detach(){this.releaseDrag();this.stopFrames();this.points.clear();this.pending=null;this.stream=null;if(this.mounted)this.setState({session:false,stats:null,full:false});}

async start(){const s=this.state,r=await this.props.app.run('desktop.start',{monitor:s.monitor,resolution:s.resolution,frameRate:s.fps,quality:s.quality,audio:s.audio},'Start desktop session');if(!r)return;if(!this.mounted){this.props.app.quiet('desktop.stop',{},true);return;}if(!r.frameSource){this.props.app.notice('Backend did not return a frame source');return;}this.failures=0;this.setState({session:true},()=>this.startFrames());}

stopFrames(){
  window.AirLinkClient?.cancelFrame?.();
  ++this.frameEpoch;
  clearTimeout(this.frameTimer);
  if(this.video) this.video.removeAttribute('src');
  if(this.frameURL) URL.revokeObjectURL(this.frameURL);
  this.frameURL=null; this.layoutKey=null;
}
startFrames(){
  const epoch=++this.frameEpoch;
  const active=()=>this.mounted && this.state.session && epoch===this.frameEpoch;
  let due=performance.now();
  const loop=async()=>{
    if(!active()) return;
    const begin=performance.now();
    try {
      const blob=await window.AirLinkClient.frame();
      if(!active() || !this.video) return;
      this.idleFrames=blob?0:(this.idleFrames||0)+1;
      if(blob){
        const previous=this.frameURL;
        this.frameURL=URL.createObjectURL(blob);
        this.video.src=this.frameURL;
        if(previous) URL.revokeObjectURL(previous);
      }
      this.failures=0;
    } catch(e){
      if(!active()) return;
      if((e.status===429 || e.status===503) && this.failures<3){
        due=performance.now(); this.frameTimer=setTimeout(loop,100*++this.failures);return;
      }
      this.props.app.notice('Desktop stream stopped: '+e.message);
      this.props.app.quiet('desktop.stop',{},true);this.detach();return;
    }
    const cap=window.AirLinkClient.captureFPS?.()||10;
    const fps=Math.max(1,Math.min(cap,Number(this.state.fps)||cap));
    const period=Math.max(1000/fps,this.idleFrames>=6?100:0);
    // Never catch up with a burst. Bound timer drift without requesting early
    // enough to violate the host's minimum acquisition interval.
    const now=performance.now();
    due=Math.max(due+period,begin+period*0.95,now+10);
    this.frameTimer=setTimeout(loop,Math.max(10,due-now));
  };
  loop();
}
presented(){
  const el=this.video;if(!el || !el.naturalWidth) return;
  const active=window.AirLinkClient?.recordingStatus().active;
  const key=[el.naturalWidth,el.naturalHeight,!!active].join(':');
  if(this.layoutKey!==key){this.layoutKey=key;this.geometry();}
  if(active) window.AirLinkClient.recordEvent('desktop-presented',{width:el.naturalWidth,height:el.naturalHeight});
}
geometry(){if(!this.video||!this.stage)return;const w=this.video.naturalWidth,h=this.video.naturalHeight;if(!w||!h)return;const r=stageRect(this.stage),s=this.state,swap=s.rotation%180!==0,k=Math.min(r.width/(swap?h:w),r.height/(swap?w:h));const bx=Math.max(0,((swap?h:w)*k*s.zoom-r.width)/2),by=Math.max(0,((swap?w:h)*k*s.zoom-r.height)/2);this.pan.x=Math.max(-bx,Math.min(bx,this.pan.x));this.pan.y=Math.max(-by,Math.min(by,this.pan.y));this.video.style.width=w*k+'px';this.video.style.height=h*k+'px';const active=window.AirLinkClient?.recordingStatus().active;if(active){const geom={stageW:Math.round(r.width),stageH:Math.round(r.height),stageX:Math.round(r.left),stageY:Math.round(r.top),frameW:w,frameH:h,displayW:Math.round(w*k),displayH:Math.round(h*k),zoom:Math.round(s.zoom*100)/100,rotation:s.rotation,panX:Math.round(this.pan.x),panY:Math.round(this.pan.y),full:s.full,toolbar:s.toolbar,mode:s.mode,viewportW:innerWidth,viewportH:innerHeight,visibleW:Math.max(0,Math.round(Math.min(r.right,innerWidth)-Math.max(r.left,0))),visibleH:Math.max(0,Math.round(Math.min(r.bottom,innerHeight)-Math.max(r.top,0)))};const sig=JSON.stringify(geom);if(sig!==this.lastDiagGeometry){this.lastDiagGeometry=sig;window.AirLinkClient?.recordEvent('desktop-geometry',geom);}}else this.lastDiagGeometry=null;this.video.style.transform=`translate(-50%,-50%) translate(${this.pan.x}px,${this.pan.y}px) rotate(${s.rotation}deg) scale(${s.zoom})`;}

componentDidUpdate(){this.geometry();}

wire(el){if(el===this.stage)return;this.layoutKey=null;this.ro?.disconnect();this.stage=el;this.points.clear();this.pending=null;if(!el)return;if(window.ResizeObserver){this.ro=new ResizeObserver(()=>this.geometry());this.ro.observe(el);}const dist=()=>{let [a,b]=[...this.points.values()];return a&&b?Math.hypot(a.x-b.x,a.y-b.y):0;};el.addEventListener('pointerdown',e=>{if(!this.state.session)return;window.AirLinkClient?.recordPointer(e,'desktop');e.preventDefault();el.setPointerCapture(e.pointerId);this.points.set(e.pointerId,{x:e.clientX,y:e.clientY});this.lastDist=dist();if(this.points.size===1){this.origin={x:e.clientX,y:e.clientY};this.moved=false;this.multi=false;}else this.multi=true;el.closest('.screen')?.classList.add('desktop-input');});el.addEventListener('pointermove',e=>{let old=this.points.get(e.pointerId);if(!old)return;window.AirLinkClient?.recordPointer(e,'desktop');let dx=e.clientX-old.x,dy=e.clientY-old.y;this.moved=this.moved||!this.origin||Math.hypot(e.clientX-this.origin.x,e.clientY-this.origin.y)>3;this.points.set(e.pointerId,{x:e.clientX,y:e.clientY});const s=this.state;if(this.points.size>1){let d=dist();if(this.lastDist>0&&d>0){let z=Math.max(1,Math.min(4,s.zoom*d/this.lastDist));this.pan.x+=dx/2;this.pan.y+=dy/2;this.setState({zoom:z});}this.lastDist=d;return;}if(s.mode==='trackpad'){const p=this.pending&&this.pending.id==='move'?this.pending.payload:{dx:0,dy:0};this.pending={id:'move',payload:{dx:p.dx+dx,dy:p.dy+dy}};}else{let p=mapPoint(e.clientX,e.clientY,stageRect(el),this.video.naturalWidth,this.video.naturalHeight,s.rotation,s.zoom,this.pan);if(p)this.pending={id:'desktop.pointerAbsolute',payload:p};}if(!this.raf)this.raf=requestAnimationFrame(()=>{this.raf=0;this.flush();});});const up=e=>{if(!this.points.has(e.pointerId))return;window.AirLinkClient?.recordPointer(e,'desktop');this.points.delete(e.pointerId);if(this.points.size)return;el.closest('.screen')?.classList.remove('desktop-input');if(e.type==='pointerup'&&!this.moved&&!this.multi&&!this.dragHeld){if(this.state.mode==='direct'){let p=mapPoint(e.clientX,e.clientY,stageRect(el),this.video.naturalWidth,this.video.naturalHeight,this.state.rotation,this.state.zoom,this.pan);const epoch=this.frameEpoch;if(p)this.props.app.quiet('desktop.pointerAbsolute',p).then(r=>{if(r&&this.mounted&&this.state.session&&epoch===this.frameEpoch)this.props.app.run('left',{},'Desktop click')});}else this.props.app.run('left',{},'Desktop click');}else if(e.type==='pointerup'){this.flush();}else{cancelAnimationFrame(this.raf);this.raf=0;this.pending=null;this.releaseDrag();}};['pointerup','pointercancel','lostpointercapture'].forEach(n=>el.addEventListener(n,up));}

flush(){let p=this.pending;this.pending=null;if(p)this.props.app.fast(p.id,p.payload);}

config(key,value){if(!this.state.session){this.setState({[key]:value});return;}let id=key==='fps'?'desktop.setFrameRate':key==='monitor'?'desktop.selectMonitor':key==='audio'?'desktop.setAudio':'desktop.setQuality';this.props.app.run(id,{[key]:value},key).then(r=>{if(r&&this.mounted)this.setState({[key]:value})});}

render(){const s=this.state,a=this.props.app;const config=()=>group(select('desktop.selectMonitor','Monitor',s.monitor,[['','Select a monitor'],...s.monitors.map(m=>[String(m.id),m.name||String(m.id)])],v=>this.config('monitor',v)),local('desktop.getMonitors','Refresh monitors',()=>this.loadMonitors(),{disabled:AirBackend.availability('desktop.getMonitors')!=='available'}),select('desktop.setQuality','Resolution',s.resolution,['Auto','720p','1080p'],v=>this.config('resolution',v)),select('desktop.setFrameRate','Frame rate',s.fps,['Auto','5','10','30'],v=>this.config('fps',v)),select('desktop.setQuality','Quality',s.quality,['Economy','Balanced','Smooth','High Detail'],v=>this.config('quality',v)));const view=h('div',{className:'contents v8-desktop '+(s.full?'desktop-full':'')},h('div',{className:'v8-inline'},h('span',{className:'eyebrow'},'REMOTE DESKTOP'),local('desktop.fullscreen',s.full?'Exit fullscreen':'Fullscreen',()=>this.setState({full:!s.full}),{icon:'expand'})),h('div',{className:'desktop-stage',ref:this.stageRef,'data-action':'desktop.pointerAbsolute'},h('img',{ref:e=>{this.video=e;if(e&&this.frameURL&&e.getAttribute('src')!==this.frameURL)e.src=this.frameURL},className:'desktop-frame',onLoad:()=>this.presented(),alt:'Remote desktop frame',draggable:false}),!s.session&&h('div',{className:'desktop-empty'},h(Icon,{name:'monitor',size:46}),h('strong',null,'No desktop stream'),h('small',null,a.state.device.preview?'Start a local sample video to try the desktop controls.':'Grant Desktop viewing (7) on the Windows host.')),s.session&&h('span',{className:'desktop-session-tag'},a.state.device.preview?'Local sample stream':'Session connected')),s.session?h('div',{className:'desktop-tools glass'},local('desktop.toolbar',s.toolbar?'Collapse controls':'Show controls',()=>this.setState({toolbar:!s.toolbar}),{icon:'more'}),s.toolbar&&h('div',{className:'contents'},seg('desktop.input',[['direct','Direct touch'],['trackpad','Trackpad']],s.mode,v=>this.setState({mode:v})),h('div',{className:'button-grid'},local('desktop.keyboard','Keyboard',()=>this.setState({keyboard:!s.keyboard}),{icon:'keyboard'}),h(Command,{app:a,id:'left',label:'Left click'}),h(Command,{app:a,id:'right',label:'Right click'}),h(B,{actionId:'drag-start',active:s.drag,disabled:AirBackend.availability('drag-start')!=='available',onClick:()=>this.toggleDrag()},s.drag?'Release drag':'Drag lock'),h(Command,{app:a,id:'scroll',label:'Scroll up',payload:{dx:0,dy:2}}),h(Command,{app:a,id:'scroll',label:'Scroll down',payload:{dx:0,dy:-2}}),local('desktop.rotate','Rotate',()=>this.setState({rotation:(s.rotation+90)%360})),local('desktop.resetZoom','Fit / reset',()=>{this.pan={x:0,y:0};this.setState({zoom:1})}),local('desktop.info','Session info',()=>this.setState({info:!s.info})),local('desktop.config','Stream settings',()=>this.setState({config:!s.config})),h(Command,{app:a,id:'desktop.stop',label:'End session',onResult:()=>this.detach()})),h(GlassRange,{actionId:'desktop.zoom',label:'Zoom',min:100,max:400,value:Math.round(s.zoom*100),suffix:'%',onChange:v=>this.setState({zoom:v/100})}),s.keyboard&&h(AirRemote.Keyboard,{app:a}),s.config&&config(),s.info&&note('HTTPS JPEG · primary display. GDI is capped at 10 FPS; opt-in DXGI targets up to 30. Audio and WebRTC are not enabled.'))):h('div',{className:'contents'},h('div',{className:'v8-action'},h(B,{actionId:'desktop.start',variant:'primary',disabled:AirBackend.availability('desktop.start')!=='available'||!s.monitor||a.actionState('desktop.start')==='pending',onClick:()=>this.start()},'Start desktop session'),note(AirUI.statusText[a.actionState('desktop.start')])),config()),h('div',{className:'desktop-stats'},...['latency','fps','bitrate','droppedFrames'].map((k,i)=>h('div',{key:k},h('small',null,['Frame time','Received FPS','Frame bitrate','Dropped'][i]),h('strong',null,s.stats&&s.stats[k]!=null?String(s.stats[k]):'—')))));return s.full?ReactDOM.createPortal(view,document.body):view;}}
g.AirDesktop={Desktop,mapPoint};})(window);
