const test=require('node:test');const assert=require('node:assert/strict');const fs=require('node:fs');const vm=require('node:vm');
const ctx=vm.createContext({});vm.runInContext(fs.readFileSync('web/timeline.js','utf8'),ctx);
test('preview arrow follows center of slider thumb including endpoints',()=>{const r={left:100,width:300};assert.equal(ctx.timelinePosition(r,0),108);assert.equal(ctx.timelinePosition(r,.5),250);assert.equal(ctx.timelinePosition(r,1),392);assert.equal(ctx.timelinePosition(r,2),392);assert.equal(ctx.timelinePosition(r,-1),108)});

test('drag previews with independent decoder and commits only on release', async()=>{
 class Element {constructor(){this.events={};this.style={setProperty(){}};this.offsetWidth=252;this.offsetHeight=170;this.value='0';this.max='10';this.hidden=true;} addEventListener(k,f){(this.events[k]??=[]).push(f)} emit(k,e={}){for(const f of this.events[k]||[])f(e)} getBoundingClientRect(){return {left:100,top:400,width:300}} }
 const items=Object.fromEntries(['timeline','seekPreview','seekPreviewCanvas','seekPreviewTime','seekPreviewStatus','current'].map(k=>[k,new Element()]));let draws=0;items.seekPreviewCanvas.getContext=()=>({clearRect(){},fillRect(){},drawImage(){draws++}});
 const main=new Element();main.duration=10;main.currentTime=2;main.src='http://127.0.0.1/video';main.pause=()=>{};
 const decoder={duration:10,currentTime:0,readyState:2,videoWidth:320,videoHeight:240,seeking:false,removeAttribute(){},load(){this.onloadeddata?.()}};
 const win=new Element();win.innerWidth=1200;const commits=[];
 const c=vm.createContext({$:k=>items[k],video:main,currentId:'abc',document:{createElement:()=>decoder,querySelectorAll:()=>[]},window:win,stopSlow(){},updateTime(){},seek:t=>{commits.push(t);main.currentTime=t},guard:f=>f,formatTime:t=>String(t),setTimeout,clearTimeout});
 vm.runInContext(fs.readFileSync('web/timeline.js','utf8')+'\nbindTimeline();',c);
 const range=items.timeline;range.emit('pointerdown',{button:0,pointerId:1});range.value='4.5';range.emit('input');decoder.onseeked();assert.equal(draws,2);assert.equal(items.seekPreview.hidden,false);assert.equal(items.seekPreviewTime.textContent,'4.5');assert.equal(main.currentTime,2);assert.equal(commits.length,0);
 range.emit('change');win.emit('pointerup',{pointerId:1});await new Promise(r=>setTimeout(r,10));assert.deepEqual(commits,[4.5]);assert.equal(items.seekPreview.hidden,true);
});
