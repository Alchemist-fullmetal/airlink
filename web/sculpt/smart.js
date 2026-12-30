/* Scoped controls. Neither motion samples nor foreground metadata enter diagnostics. */
(function(g){
 'use strict';
 const {h,GlassButton:B}=AirGlass,{group,note,select,Command}=AirUI,R=React;
 const storage={get(key,fallback){try{return JSON.parse(localStorage.getItem('airlink.smart.'+key))??fallback;}catch(_){return fallback;}},
 put(key,value){try{localStorage.setItem('airlink.smart.'+key,JSON.stringify(value));}catch(_){}}};
 const decks={
   presentation:[['Start show','F5'],['Previous slide','Left'],['Next slide','Right'],['Black screen','B'],['End show','Escape']],
   media:[['Play / pause','play'],['Previous track','previous'],['Next track','next'],['Mute','mute'],['Volume −','volumedown'],['Volume +','volumeup']],
   editor:[['Save','S','Ctrl'],['Undo','Z','Ctrl'],['Redo','Y','Ctrl'],['Comment','slash','Ctrl'],['Run','F5']],
   terminal:[['Interrupt','C','Ctrl'],['Previous command','Up'],['Enter','Enter']],
   explorer:[['Back','Left','Alt'],['Refresh','F5'],['Copy','C','Ctrl'],['Paste','V','Ctrl']]
 };
 const category=x=>Object.hasOwnProperty.call(decks,x)?x:'other';
 class Deck extends R.Component{
   constructor(p){super(p);this.state={cat:'other',observed:false,pinned:category(storage.get('deck','other'))};this.active=new Set();this.down=e=>{if(this.el&&this.el.contains(e.target))this.active.add(e.pointerId);};this.up=e=>this.release(e);this.ref=el=>{this.el=el;};}
   eligible(){const d=AirBackend.snapshot();return !document.hidden&&d.connected&&d.permissions.includes('context')&&!!g.AirLinkClient;}
   componentDidMount(){this.alive=true;this.generation=0;this.onChange=()=>{const e=this.eligible();if(this.armed===e)return;this.armed=e;this.cancel();if(e){this.tick();this.timer=setInterval(()=>this.tick(),1800);}else this.setState({cat:'other',observed:false});};
     document.addEventListener('pointerdown',this.down,true);window.addEventListener('pointerup',this.up,true);window.addEventListener('pointercancel',this.up,true);this.off=AirBackend.subscribe(this.onChange);document.addEventListener('visibilitychange',this.onChange);this.onChange();}
   cancel(){this.generation++;clearInterval(this.timer);this.ctrl?.abort();this.ctrl=null;this.next=null;this.active.clear();clearTimeout(this.releaseTimer);}
   componentWillUnmount(){this.alive=false;this.cancel();document.removeEventListener('pointerdown',this.down,true);window.removeEventListener('pointerup',this.up,true);window.removeEventListener('pointercancel',this.up,true);this.off();document.removeEventListener('visibilitychange',this.onChange);}
   async tick(){if(!this.eligible()||this.ctrl)return;const gen=this.generation,ctrl=new AbortController();this.ctrl=ctrl;
     const timer=setTimeout(()=>ctrl.abort(),1600);let cat='other',observed=false;try{cat=category(await g.AirLinkClient.readContext(ctrl.signal));observed=true;}catch(_){}
     finally{clearTimeout(timer);if(this.ctrl===ctrl)this.ctrl=null;}
     if(!this.alive||gen!==this.generation||!this.eligible())return;
     if(!observed){this.next=null;this.setState({cat:'other',observed:false});return;}if(this.active.size)this.next=cat;else if(this.state.cat!==cat||!this.state.observed)this.setState({cat,observed:true});}
   release(e){if(!this.active.delete(e.pointerId))return;clearTimeout(this.releaseTimer);this.releaseTimer=setTimeout(()=>{if(!this.active.size&&this.next!==null&&this.next!==undefined){const cat=this.next;this.next=null;this.setState({cat});}},0);}
   render(){if(!this.eligible()||!this.state.observed)return null;const p=this.state.pinned,cat=p==='other'?this.state.cat:p;if(!decks[cat])return null;
     return h('section',{className:'smart-card',ref:this.ref},
       h('div',{className:'section-head'},h('strong',null,'Smart deck · '+cat),h(B,{actionId:'smart.pin',active:p!=='other',onClick:()=>{const pinned=p==='other'?cat:'other';storage.put('deck',pinned);this.setState({pinned});}},p==='other'?'Pin deck':'Unpin deck')),
       h('div',{className:'button-grid'},decks[cat].map(([label,key,mod])=>h(Command,{key:label,app:this.props.app,id:cat==='media'?'smart.media-key':'key',label,payload:{key,mods:mod?[mod]:[]}}))));}
 }
 class Gyro extends R.Component{
   constructor(p){super(p);const opt=storage.get('motion',{})||{};
     this.state={armed:false,msg:'Off. Touchpad works independently.',gain:Math.max(.5,Math.min(2.5,Number(opt.gain)||1)),landscape:opt.landscape===true,invert:opt.invert===true};this.epoch=0;
     // The bundled ReactDOM 16.0 predates synthetic pointer events. Native DOM
     // listeners are required for real capture/cancel dispatch on that release.
     this.down=e=>this.begin(e);this.up=e=>this.release(e);
     this.bind=el=>{if(this.el===el)return;const events=['pointerup','pointercancel','lostpointercapture'];
       if(this.el){this.el.removeEventListener('pointerdown',this.down);events.forEach(k=>this.el.removeEventListener(k,this.up));}
       this.el=el;if(el){el.addEventListener('pointerdown',this.down);events.forEach(k=>el.addEventListener(k,this.up));}};}
   usable(){return !document.hidden&&AirBackend.availability('move')==='available'&&!!g.AirLinkClient;}
   componentDidMount(){this.alive=true;this.stop=()=>this.disarm('Off. Tap to enable again.');
     this.vis=()=>{if(document.hidden)this.stop();};this.off=AirBackend.subscribe(()=>{if(!this.usable()&&(this.armed||this.asking))this.stop();});
     document.addEventListener('visibilitychange',this.vis);window.addEventListener('blur',this.stop);window.addEventListener('pagehide',this.stop);}
   componentWillUnmount(){this.alive=false;this.disarm();this.off();document.removeEventListener('visibilitychange',this.vis);window.removeEventListener('blur',this.stop);window.removeEventListener('pagehide',this.stop);}
   disarm(msg){this.epoch++;this.asking=false;this.armed=false;this.release();if(this.alive)this.setState({armed:false,msg});}
   async toggle(){if(this.armed||this.asking){this.disarm('Off.');return;}
     if(!this.usable())return this.setState({msg:'Pair with mouse permission first.'});
     const D=g.DeviceMotionEvent;if(!D)return this.setState({msg:'Motion is unavailable in this browser. Use the touchpad.'});
     const epoch=++this.epoch;this.asking=true;try{
       // MUST remain in the user click call stack before the first await.
       const granted=typeof D.requestPermission!=='function'||await D.requestPermission()==='granted';
       if(!this.alive||epoch!==this.epoch||!this.usable())return;
       this.armed=granted;this.setState({armed:granted,msg:granted?'Ready. Hold Aim while moving your phone.':'Motion permission denied. The touchpad still works.'});
     }catch(_){if(this.alive&&epoch===this.epoch)this.setState({msg:'Motion permission unavailable. Use HTTPS and try Safari.'});}
     finally{if(epoch===this.epoch)this.asking=false;}}
   begin(e){if(!this.armed||!this.usable()||this.pointer!=null||e.button!==0)return;e.preventDefault();
     try{e.currentTarget.setPointerCapture(e.pointerId);}catch(_){return;}
     this.pointer=e.pointerId;this.rest={x:0,y:0};this.filtered={x:0,y:0};this.at=performance.now();const ticket=++this.epoch;
     this.sample=ev=>{if(!this.armed||!this.usable()||ticket!==this.epoch)return this.release();const now=performance.now();this.filtered=AirMotion.step(ev.rotationRate,(now-this.at)/1000,this.filtered,this.state);this.at=now;AirMotion.accumulate(this.rest,this.filtered);};
     // Capture motion only while held. At most one dispatch waits on the existing
     // bounded input queue. An invalidated ticket is checked again at transport send.
     let busy=false;const valid=()=>this.alive&&this.armed&&this.pointer!=null&&this.epoch===ticket&&this.usable();
     this.timer=setInterval(()=>{if(!valid())return this.release();if(busy)return;const d=AirMotion.take(this.rest);if(!d.dx&&!d.dy)return;busy=true;g.AirLinkClient.gyroMove(d,valid).catch(()=>{}).finally(()=>{busy=false;});},16);
     window.addEventListener('devicemotion',this.sample);this.setState({msg:'Aiming. Release to stop.'});}
   release(e){if(e&&e.pointerId!==this.pointer)return;const held=this.pointer!=null;this.pointer=null;if(held)this.epoch++;
     clearInterval(this.timer);if(this.sample)window.removeEventListener('devicemotion',this.sample);this.sample=null;this.rest={x:0,y:0};this.filtered={x:0,y:0};
     if(held&&this.alive&&this.armed)this.setState({msg:'Ready. Hold Aim while moving your phone.'});}
   option(patch){this.release();this.setState(patch,()=>{const {gain,landscape,invert}=this.state;storage.put('motion',{gain,landscape,invert});});}
   render(){const s=this.state;return group(h('div',{className:'section-head'},h('strong',null,'Air Mouse'),h(B,{actionId:'gyro.enable',active:s.armed,onClick:()=>this.toggle()},s.armed?'Turn off':'Enable motion')),
    note(s.msg),s.armed&&h('div',{className:'contents'},h('button',{type:'button',className:'gyro-clutch','data-action':'gyro.aim',ref:this.bind,onContextMenu:e=>e.preventDefault()},'Hold to aim'),
    select('gyro.gain','Motion sensitivity',s.gain,[.5,1,1.5,2,2.5],v=>this.option({gain:Number(v)})),
    select('gyro.orientation','Orientation',s.landscape?'landscape':'portrait',[['portrait','Portrait'],['landscape','Landscape']],v=>this.option({landscape:v==='landscape'})),
    h(B,{actionId:'gyro.invert',active:s.invert,onClick:()=>this.option({invert:!s.invert})},'Invert Y')));}
 }
 g.AirSmart={Deck,Gyro};
})(window);
