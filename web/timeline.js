'use strict';
// Independent decoder: never changes the main video while the slider is dragged.
let timelineDragging=false;
function timelinePosition(rect,ratio,thumb=16){return rect.left+thumb/2+Math.max(0,rect.width-thumb)*Math.max(0,Math.min(1,ratio))}
function bindTimeline(){
  const slider=$('timeline'), popup=$('seekPreview'), canvas=$('seekPreviewCanvas'), label=$('seekPreviewTime'), status=$('seekPreviewStatus');
  const decoder=document.createElement('video'); decoder.muted=true;decoder.preload='auto';decoder.playsInline=true;
  let source='',pending=null,busy=false,visible=false,epoch=0,activePointer=null,timer=null;
  const context=canvas.getContext('2d');
  function hide(){visible=false;popup.hidden=true;pending=null;}
  function reset(){epoch++;source='';pending=null;busy=false;clearTimeout(timer);decoder.onseeked=null;decoder.onloadeddata=null;decoder.onerror=null;decoder.removeAttribute('src');decoder.load();context.clearRect(0,0,canvas.width,canvas.height);hide();}
  function position(t){const r=slider.getBoundingClientRect(),ratio=t/Math.max(.001,Number(slider.max));const x=timelinePosition(r,ratio);const w=popup.offsetWidth;const left=Math.max(6,Math.min(window.innerWidth-w-6,x-w/2));popup.style.left=left+'px';popup.style.top=Math.max(6,r.top-popup.offsetHeight-10)+'px';popup.style.setProperty('--arrow-x',Math.max(8,Math.min(w-8,x-left))+'px');}
  function draw(t,version){if(version!==epoch||!visible)return;try{const w=decoder.videoWidth,h=decoder.videoHeight;if(!w||!h||decoder.readyState<2)return;canvas.width=240;canvas.height=Math.max(1,Math.min(180,Math.round(240*h/w)));context.fillStyle='#09070d';context.fillRect(0,0,canvas.width,canvas.height);const scale=Math.min(canvas.width/w,canvas.height/h);context.drawImage(decoder,(canvas.width-w*scale)/2,(canvas.height-h*scale)/2,w*scale,h*scale);status.textContent=pending!==null?'Buscando…':'';label.textContent=formatTime(t);position(pending??t);}catch{status.textContent='Vista previa no disponible';}}
  function pump(){if(busy||pending===null||!visible||decoder.readyState<2)return;const t=pending;pending=null;const target=Math.min(Math.max(0,t),Math.max(0,decoder.duration-.001));if(!Number.isFinite(target))return;const version=epoch;busy=true;
    function finish(ok){if(version!==epoch)return;clearTimeout(timer);decoder.onseeked=null;busy=false;if(ok)draw(target,version);else if(visible)status.textContent='Buscando fotograma…';if(pending!==null)pump();}
    if(Math.abs(decoder.currentTime-target)<.0005&&!decoder.seeking){finish(true);return;}
    decoder.onseeked=()=>finish(true);timer=setTimeout(()=>finish(false),5000);try{decoder.currentTime=target}catch{finish(false)}
  }
  function ensureSource(){if(!currentId||!Number.isFinite(video.duration)||video.duration<=0)return false;const src=video.currentSrc||video.src;if(!src)return false;if(source!==src){reset();source=src;const version=epoch;decoder.onloadeddata=()=>{if(version===epoch)pump()};decoder.onerror=()=>{if(version===epoch&&visible)status.textContent='Vista previa no disponible'};decoder.src=src;decoder.load();}return true;}
  function show(t){if(!ensureSource())return;
    const first=!visible;visible=true;popup.hidden=false;if(first){context.clearRect(0,0,canvas.width,canvas.height);label.textContent=formatTime(t);}status.textContent='Buscando…';pending=t;position(t);pump();}
  function hover(e){const r=slider.getBoundingClientRect();const f=Math.max(0,Math.min(1,(e.clientX-r.left-8)/Math.max(1,r.width-16)));show(f*Number(slider.max));}
  function begin(e){if(e.button!==0||!currentId||!Number.isFinite(video.duration))return;activePointer=e.pointerId;timelineDragging=true;stopSlow();video.pause();show(Number(slider.value));}
  function commit(){const t=Number(slider.value);timelineDragging=false;activePointer=null;hide();stopSlow();return seek(t);}
  slider.addEventListener('pointerdown',begin);
  slider.addEventListener('pointermove',e=>{if(!timelineDragging&&e.pointerType==='mouse')hover(e);});
  slider.addEventListener('pointerleave',()=>{if(!timelineDragging)hide()});
  slider.addEventListener('input',()=>{$('current').textContent=formatTime(Number(slider.value));show(Number(slider.value));});
  slider.addEventListener('change',guard(async()=>{if(!timelineDragging)await commit()}));
  window.addEventListener('pointerup',e=>{if(activePointer===e.pointerId){setTimeout(guard(async()=>{if(timelineDragging&&activePointer===e.pointerId)await commit()}),0);}});
  function cancel(){timelineDragging=false;activePointer=null;hide();updateTime();}
  window.addEventListener('pointercancel',e=>{if(activePointer===e.pointerId)cancel()});window.addEventListener('blur',cancel);
  window.addEventListener('resize',()=>{if(visible)position(Number(slider.value))});window.addEventListener('scroll',()=>{if(visible)position(Number(slider.value))},true);
  video.addEventListener('loadedmetadata',ensureSource);video.addEventListener('emptied',()=>{cancel();reset()});video.addEventListener('loadstart',()=>{cancel();reset()});
  for(const nav of document.querySelectorAll('.nav'))nav.addEventListener('click',cancel);
}
