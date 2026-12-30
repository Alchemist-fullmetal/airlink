/* Pure motion math. No sensor access, transmission or storage. */
(function(g){
 'use strict';
 const clamp=(n,a,b)=>Math.max(a,Math.min(b,n));
 function step(rate,dt,prev,prefs){
   if(!rate||![rate.alpha,rate.beta,rate.gamma,dt].every(Number.isFinite))
     return {x:0,y:0,dx:0,dy:0};
   const seconds=clamp(dt,0,.05),gain=clamp(Number(prefs.gain)||1,.5,2.5);
   // Portrait: yaw about screen normal, pitch about short edge. Landscape:
   // yaw becomes vertical and roll replaces pitch for the horizontal axis.
   const rawX=prefs.landscape?rate.gamma:rate.alpha;
   const rawY=(prefs.landscape?-rate.alpha:rate.beta)*(prefs.invert?-1:1);
   const filter=(v,last)=>Math.abs(v)<=3.5?0:.35*v+.65*(Number.isFinite(last)?last:0);
   const x=filter(rawX,prev.x),y=filter(rawY,prev.y);
   return {x,y,dx:clamp(x*seconds*gain*7,-150,150),dy:clamp(y*seconds*gain*7,-150,150)};
 }
 // Retain subpixel remainders; discard excess backlog rather than drifting later.
 function accumulate(rest,step){rest.x=clamp(rest.x+step.dx,-150,150);rest.y=clamp(rest.y+step.dy,-150,150);}
 function take(rest){const dx=Math.trunc(rest.x),dy=Math.trunc(rest.y);rest.x-=dx;rest.y-=dy;return {dx,dy};}
 g.AirMotion={step,accumulate,take};
})(typeof window!=='undefined'?window:module.exports);
