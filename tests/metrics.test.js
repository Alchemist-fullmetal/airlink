const fs=require('fs'),vm=require('vm'),assert=require('node:assert/strict');
const code=fs.readFileSync(require('path').join(__dirname,'../web/app.js'),'utf8').split('class App extends')[0];
const ctx={React:{createElement:()=>{}},console};vm.createContext(ctx);vm.runInContext(code+'\nthis.stats=stats;this.quality=quality;',ctx);
const point=(t,rtt,segment=0)=>({t,rtt,segment,zone:'Unmarked',distance:null});
let s=ctx.stats([point(0,50),point(1000,60),point(2000,null),point(3000,null),point(4000,70),point(5000,80),point(20000,90),point(21000,100,1)]);
assert.equal(s.ok,6);assert.equal(s.n,8);assert.equal(s.reliability,75);assert.equal(s.longest,1000);assert.equal(s.up,2000);assert.equal(s.down,1000);assert.equal(s.reconnect,1);assert.equal(s.lossEvents,1);assert.equal(s.avg,75);assert.equal(s.p95,100);assert.equal(s.jitter,10);
assert.equal(ctx.stats([]).reliability,null);assert.equal(ctx.quality(ctx.stats([point(0,null)])),'Disconnected');assert.equal(ctx.stats([point(0,10),point(1000,10,1)]).longest,0);console.log('PASS: sample counts, reliability, latency, p95, variation, observed spans, gaps, segment breaks, reconnects and empty data');
vm.runInContext('this.takeDelta=takeDelta;',ctx);
for(const sign of [1,-1]){let rem=0,travel=0;for(let i=0;i<10;i++){rem+=sign*.3;const d=ctx.takeDelta(rem,150);rem-=d;travel+=d}assert.equal(travel,sign*3);assert.ok(Math.abs(rem)<1e-8)}
let rem=350.25,travel=0;for(let i=0;i<3;i++){const d=ctx.takeDelta(rem,150);rem-=d;travel+=d}assert.equal(travel,350);assert.equal(rem,.25);console.log('PASS: signed fractional accumulation and clamped remainder');
