'use strict';
const assert=require('node:assert/strict'),{AirMotion:m}=require('../web/sculpt/motion.js');
const p={gain:1},zero={x:0,y:0},rate=(a,b=0,c=0)=>({alpha:a,beta:b,gamma:c});
const s=(r,dt=.016,prev=zero,prefs=p)=>m.step(r,dt,prev,prefs);
assert.equal(s(rate(3.5,2,1)).dx,0);
let last=zero;for(let i=0;i<100;i++)last=s(rate(20),.016,last);assert.ok(Math.abs(last.x-20)<.001);assert.equal(s(rate(0),.016,last).dx,0);
assert.deepEqual(s(rate(20),1),s(rate(20),.05));assert.equal(s(rate(30),-1).dx,0);
for(const v of [null,{alpha:null,beta:0,gamma:0},rate(NaN),rate(0,Infinity),rate(0,0,NaN)]){assert.deepEqual(s(v),{x:0,y:0,dx:0,dy:0});}
const r=rate(40,20,10),portrait=s(r),land=s(r,.016,zero,{gain:1,landscape:true});
assert.ok(portrait.dx>portrait.dy&&land.dx>0&&land.dy<0);assert.equal(s(r,.016,zero,{gain:1,invert:true}).dy,-portrait.dy);
assert.equal(s(r,.016,zero,{gain:100}).dx,s(r,.016,zero,{gain:2.5}).dx);
assert.equal(s(rate(1e9),1).dx,150);assert.equal(s(rate(-1e9),1).dx,-150);
const rest={x:0,y:0};for(let i=0;i<3;i++)m.accumulate(rest,{dx:.25,dy:-.25});assert.ok(Math.abs(m.take(rest).dx)===0);m.accumulate(rest,{dx:.3,dy:-.3});assert.deepEqual(m.take(rest),{dx:1,dy:-1});for(let i=0;i<100;i++)m.accumulate(rest,{dx:10,dy:-10});assert.deepEqual(m.take(rest),{dx:150,dy:-150});
console.log('PASS: deadzone, convergence, finite samples, timestep and dispatch bounds, orientation, inversion, gain, fractional accumulator.');
