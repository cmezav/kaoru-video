'use strict';
const $=id=>document.getElementById(id), video=$('video');
let state={videos:[],bookmarks:[],output:''}, currentId='', currentPage='player';
const enc=encodeURIComponent, apiPath=(p)=>'api/'+p;
async function api(p,body){const opts=body===undefined?{}:{method:'POST',body:body instanceof FormData||body instanceof Blob?body:JSON.stringify(body)};if(body!==undefined&&!(body instanceof FormData)&&!(body instanceof Blob))opts.headers={'Content-Type':'application/json'};const r=await fetch(apiPath(p),opts);if(!r.ok){let msg;try{msg=(await r.json()).error}catch{}throw new Error(msg||`Error ${r.status}`)}return r.json()}
let toastTimer;function toast(text){const t=$('toast');t.textContent=text;t.style.display='block';clearTimeout(toastTimer);toastTimer=setTimeout(()=>t.style.display='none',4500)}
function guard(fn){return async(...args)=>{try{await fn(...args)}catch(e){toast(e.message||String(e))}}}
const pad=(n,len=2)=>String(n).padStart(len,'0');function formatTime(t){if(!Number.isFinite(t))t=0;let m=Math.max(0,Math.round(t*1000));return `${pad(Math.floor(m/3600000))}:${pad(Math.floor(m/60000)%60)}:${pad(Math.floor(m/1000)%60)}.${pad(m%1000,3)}`}
function el(tag,cls,text){const x=document.createElement(tag);if(cls)x.className=cls;if(text!==undefined)x.textContent=text;return x}
function btn(text,fn){const x=el('button','',text);x.onclick=guard(fn);return x}
function requireVideo(){if(!currentId||!video.videoWidth||video.readyState<2)throw new Error('Abre un video y espera a que cargue.')}
function activeVideo(){return state.videos.find(v=>v.id===currentId)}
function page(name){currentPage=name;for(const x of document.querySelectorAll('.page'))x.hidden=x.id!==name;for(const x of document.querySelectorAll('.nav'))x.classList.toggle('active',x.dataset.page===name);const names={player:'Reproductor',bookmarks:'Bookmarks',settings:'Configuración'};$('pageTitle').textContent=names[name];$('crumb').textContent=names[name].toUpperCase();if(name!=='player'){video.pause();cancelCrop()}if(name==='bookmarks')renderBookmarks();if(name==='settings')$('output').value=state.output}
async function refresh(){state=await api('state');renderLibrary();renderBookmarks();renderRecent();$('badge').textContent=state.bookmarks.length;$('output').value=state.output}
