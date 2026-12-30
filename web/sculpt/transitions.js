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
const to=rect(target);if(to.width<1||to.height<1){if(done)done();return ()=>{};}const viewport=rect(screen),layer=document.createElement('div');layer.className='shared-layer';const theme=getComputedStyle(screen);for(const k of ['--ess-base','--ess-surface','--ess-accent','--ess-light','--ess-rgb'])layer.style.setProperty(k,theme.getPropertyValue(k));layer.setAttribute('aria-hidden','true');layer.style.clipPath=`inset(${Math.max(0,viewport.top)}px ${Math.max(0,innerWidth-viewport.left-viewport.width)}px ${Math.max(0,innerHeight-viewport.top-viewport.height)}px ${Math.max(0,viewport.left)}px round ${getComputedStyle(screen).borderTopLeftRadius})`;
const surface=document.createElement('div');surface.className='shared-surface';surface.style.background='linear-gradient(145deg, rgba(var(--ess-rgb),.55), var(--ess-surface))';surface.style.borderColor='var(--ess-accent)';Object.assign(surface.style,frame(from.r));const glyph=document.createElement('div');glyph.className='shared-glyph';if(icon)glyph.appendChild(icon.cloneNode(true));const title=document.createElement('span');title.textContent=label||'';glyph.appendChild(title);layer.append(surface,glyph);document.body.appendChild(layer);
const animations=[],duration=reverse?380:480,ease='cubic-bezier(.22,.77,.16,1)';let finished=false,timer=0;
function animate(el,frames,opts){const a=el.animate(frames,Object.assign({duration,easing:ease,fill:'both'},opts));animations.push(a);return a;}
function clean(){if(finished)return;finished=true;clearTimeout(timer);animations.forEach(a=>a.cancel());layer.remove();window.removeEventListener('resize',clean);if(done)done();}
try{const sx=to.width/from.r.width,sy=to.height/from.r.height,dx=to.left-from.r.left,dy=to.top-from.r.top;surface.style.transformOrigin='0 0';surface.style.willChange='transform,opacity';animate(surface,[{transform:'translate3d(0,0,0) scale(1)',opacity:1},{transform:`translate3d(${dx}px,${dy}px,0) scale(${sx},${sy})`,opacity:.9,offset:.78},{transform:`translate3d(${dx}px,${dy}px,0) scale(${sx},${sy})`,opacity:0}]);Object.assign(glyph.style,center(from.r));animate(glyph,[{transform:'translate(-50%,-50%) scale(.85)',opacity:1},{transform:`translate(calc(-50% + ${to.left+to.width/2-from.r.left-from.r.width/2}px),calc(-50% + ${to.top+to.height/2-from.r.top-from.r.height/2}px)) scale(1.08)`,opacity:0}]);const a=animate(target,[{opacity:0},{opacity:0,offset:.34},{opacity:1,offset:.87},{opacity:1}],{});a.onfinish=clean;timer=setTimeout(clean,duration+150);window.addEventListener('resize',clean,{once:true});}catch(e){clean();}return clean;}
global.AirTransitions={capture,morph};
})(window);
