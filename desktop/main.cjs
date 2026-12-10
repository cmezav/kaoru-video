'use strict';
const {app,BrowserWindow,dialog,Menu}=require('electron');
const {spawn}=require('node:child_process');
const path=require('node:path');
const readline=require('node:readline');
const APP_ID='com.cmezav.kaoruvideo';
app.setAppUserModelId(APP_ID);
app.setName('Kaoru Video');
let win=null,backend=null,quitting=false,baseURL=null;
function stopBackend(){if(!backend)return;const p=backend;backend=null;p.stdin?.end();if(p.exitCode===null)p.kill();}
function startBackend(){return new Promise((resolve,reject)=>{
 const exe=app.isPackaged?path.join(process.resourcesPath,'KaoruBackend.exe'):path.join(__dirname,'..','build-bin','KaoruBackend.exe');
 const child=spawn(exe,[],{windowsHide:true,stdio:['pipe','pipe','pipe'],env:{...process.env,KAORU_DESKTOP:'1',KAORU_NO_BROWSER:'1'}});backend=child;
 let settled=false,errors='';const lines=readline.createInterface({input:child.stdout});
 const timeout=setTimeout(()=>fail(new Error('El servicio local no respondió.')),15000);
 function fail(e){if(settled)return;settled=true;clearTimeout(timeout);reject(e);}
 child.stderr.on('data',b=>{errors=(errors+b.toString()).slice(-4000)});child.stdin.on('error',()=>{});
 child.on('error',fail);child.on('exit',(code)=>{if(!settled){fail(new Error(errors.trim()||`El servicio local terminó (${code}). Cierra la versión anterior de Kaoru Video si sigue abierta.`));return;}if(!quitting&&backend===child){backend=null;if(code!==0)dialog.showErrorBox('Kaoru Video',errors.trim()||'El servicio local se cerró inesperadamente.');app.quit();}});
 lines.on('line',line=>{if(settled)return;const value=line.trim();if(/^http:\/\/127\.0\.0\.1:\d+\/[a-f0-9]{32}\/$/.test(value)){settled=true;clearTimeout(timeout);resolve(value);}});
 });}
async function open(){baseURL=await startBackend();Menu.setApplicationMenu(null);win=new BrowserWindow({width:1380,height:900,minWidth:760,minHeight:520,show:false,backgroundColor:'#110f18',title:'Kaoru Video',icon:path.join(__dirname,'..','assets','kaoru.ico'),autoHideMenuBar:true,webPreferences:{nodeIntegration:false,contextIsolation:true,sandbox:true,webSecurity:true,backgroundThrottling:false}});
 const allowed=url=>url.startsWith(baseURL);
 win.webContents.setWindowOpenHandler(()=>({action:'deny'}));
 win.webContents.on('will-navigate',(event,url)=>{if(!allowed(url))event.preventDefault()});
 win.webContents.on('will-redirect',(event,url)=>{if(!allowed(url))event.preventDefault()});
 win.webContents.session.setPermissionRequestHandler((_wc,_permission,callback)=>callback(false));
 win.webContents.on('page-title-updated',e=>e.preventDefault());
 win.once('ready-to-show',()=>win?.show());win.on('closed',()=>{win=null});
 await win.loadURL(baseURL);
}
if(!app.requestSingleInstanceLock()){app.quit();}else{
 app.on('second-instance',()=>{if(win){if(win.isMinimized())win.restore();win.show();win.focus()}});
 app.on('before-quit',()=>{quitting=true;stopBackend()});app.on('window-all-closed',()=>app.quit());
 app.whenReady().then(open).catch(e=>{dialog.showErrorBox('No se pudo iniciar Kaoru Video',e.message);app.quit()});
}
