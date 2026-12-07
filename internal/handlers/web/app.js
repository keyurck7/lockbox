'use strict';
const $ = id => document.getElementById(id);
const profiles = {account:{name:'My account'},alice:{name:'Alice',sub:'user-1'},bob:{name:'Bob',sub:'user-2'}};
const tokens = {alice:'',bob:''};
let accountEmail = '';
let active = 'account', notes = [], editing = null, connected = false, busy = false, generation = 0;
const buttons = [...document.querySelectorAll('[data-user]')];
function status(message, error=false) {
  $('status').textContent = message;
  $('status').classList.toggle('error', error);
}
function controls() {
  for (const id of ['newSide','newNote','refresh','search','probeButton','save']) $(id).disabled = !connected || busy;
  $('disconnect').disabled = !tokens[active] || busy;
  for(const button of buttons) button.disabled=busy;
  for(const id of ['login','signup','logout']) $(id).disabled=busy;
  $('accountPanel').hidden=active!=='account';
  $('demoPanel').hidden=active==='account';
  $('accountForm').hidden=!!accountEmail;
  $('logout').hidden=!accountEmail;
  $('accountHeading').textContent=accountEmail?'Signed in':'Welcome to Lockbox';
  $('accountState').textContent=accountEmail?'Signed in as '+accountEmail+' · private browser session':'Passwords are hashed. Your browser session lasts up to 24 hours.';
  $('accountLabel').textContent=accountEmail||'Sign in or create account';
  $('connect').disabled = busy;
  $('sessionState').textContent = connected ? 'Connected as '+profiles[active].name : 'Not connected';
}
function resetEditor() {
  editing = null;
  $('editor').reset();
  $('editor').hidden = true;
}
function trace(method,path,code,body) {
  $('traceRequest').textContent = method+' '+path;
  $('traceStatus').textContent = String(code);
  $('traceBody').textContent = body === null ? '(no response body)' : JSON.stringify(body,null,2);
}
async function request(method,path,body,token=tokens[active]) {
  const started = generation;
  const headers = {'X-Lockbox-Request':'1'};
  if(token) headers.Authorization='Bearer '+token;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  let response;
  try {
    response = await fetch(path,{method,headers,credentials:active==='account'?'same-origin':'omit',body:body===undefined?undefined:JSON.stringify(body),cache:'no-store'});
  } catch {
    if(started===generation) trace(method,path,'Network error',{error:'Cannot reach API'});
    throw new Error('Cannot reach Lockbox API.');
  }
  const raw = await response.text();
  let data = null;
  if(raw) { try { data = JSON.parse(raw); } catch { data = {error:'Unexpected response'}; } }
  if(started===generation) trace(method,path,response.status,data);
  if(!response.ok) {
    const error=new Error(response.status+' · '+(data?.error || response.statusText));
    error.code=response.status; throw error;
  }
  return data;
}
function render() {
  const root = $('notes');
  root.replaceChildren();
  $('count').textContent = connected ? '('+notes.length+')' : '';
  const query = $('search').value.toLowerCase();
  const shown = notes.filter(n=>(n.title+' '+n.content).toLowerCase().includes(query));
  if(!connected || !shown.length) {
    const empty = document.createElement('div');
    empty.className = 'empty';
    empty.textContent = !connected ? (active==='account'?'Sign in to see your notes.':'Connect a token to see your notes.') : query ? 'No matching notes.' : 'No notes yet. Give your thoughts a home.';
    root.append(empty); return;
  }
  for(const note of shown) {
    const row = document.createElement('article'); row.className='note';
    const icon = document.createElement('span'); icon.className='note-icon'; icon.textContent='≡'; icon.setAttribute('aria-hidden','true');
    const body = document.createElement('div'); body.className='note-body';
    const title = document.createElement('div'); title.className='note-title'; title.textContent=note.title;
    const content = document.createElement('p'); content.className='note-content'; content.textContent=note.content;
    const meta = document.createElement('div'); meta.className='note-meta'; meta.textContent='#'+note.id+' · '+new Date(note.updated_at).toLocaleString();
    body.append(title,content,meta);
    const actions = document.createElement('div'); actions.className='actions';
    for(const [label,action] of [['Edit',()=>openEditor(note)],['Delete',()=>remove(note)]]) {
      const button = document.createElement('button'); button.textContent=label; button.type='button';
      if(label==='Delete') button.className='danger';
      button.disabled=busy; button.addEventListener('click',action); actions.append(button);
    }
    row.append(icon,body,actions); root.append(row);
  }
}
// Decode only to avoid mixing the demo identities. The API verifies the signature.
function matchesProfile(token) {
  try {
    const part=token.split('.')[1].replace(/-/g,'+').replace(/_/g,'/');
    const claims=JSON.parse(atob(part));
    return claims.sub===profiles[active].sub;
  } catch { return false; }
}
async function run(action) {
  if(busy) return;
  const started=generation;
  busy=true; controls(); render(); status('');
  try { await action(started); }
  catch(e) { if(started===generation) { if(e.code===401&&active==='account'){accountEmail='';connected=false;notes=[];resetEditor();$('heading').textContent='Your notes';} status(e.message,true); } }
  finally { if(started===generation){busy=false;controls();render();} }
}
async function load(started) {
  const data=await request('GET','/notes');
  if(started===generation){notes=data;connected=true;render();}
}
function select(user) {
  generation++; active=user; connected=false; busy=false; notes=[];
  $('token').value=''; $('search').value=''; resetEditor();
  $('heading').textContent=user==='account'?'Your notes':profiles[user].name+"'s notes";
  $('profileLabel').textContent=profiles[user].name;
  buttons.forEach(b=>{const selected=b.dataset.user===user;b.classList.toggle('active',selected);b.setAttribute('aria-pressed',String(selected));});
  trace('—','—','',null); status(''); controls(); render();
  if(user==='account'){run(restoreAccount);return;}
  if(tokens[user]) run(async started=>{await load(started);if(started===generation)status('Session restored.');});
}
async function restoreAccount(started) {
  try {
    const data=await request('GET','/auth/me');
    if(started!==generation)return;
    accountEmail=data.email;
    await load(started);
    if(started===generation)$('heading').textContent='Your notes';
  } catch(e) {
    if(e.code!==401)throw e;
    if(started===generation){accountEmail='';connected=false;notes=[];trace('—','—','',null);}
  }
}
$('accountForm').addEventListener('submit',e=>{
  e.preventDefault();
  const signup=e.submitter?.id==='signup';
  const data={email:$('email').value,password:$('password').value};
  $('password').value='';
  run(async started=>{
    const account=await request('POST',signup?'/auth/signup':'/auth/login',data);
    if(started!==generation)return;
    accountEmail=account.email;
    await load(started);
    if(started===generation){$('heading').textContent='Your notes';status(signup?'Account created. Welcome to Lockbox!':'Welcome back.');}
  });
});
$('logout').addEventListener('click',()=>run(async started=>{
  await request('POST','/auth/logout');
  if(started!==generation)return;
  accountEmail='';connected=false;notes=[];resetEditor();$('accountForm').reset();$('heading').textContent='Your notes';status('Signed out.');
}));
buttons.forEach(b=>b.addEventListener('click',()=>select(b.dataset.user)));
$('connectForm').addEventListener('submit',e=>{
  e.preventDefault();
  const token=$('token').value.trim().replace(/^Bearer\s+/i,'');
  if(!matchesProfile(token)){status('Paste a JWT for '+profiles[active].sub+'.',true);return;}
  const user=active;
  generation++; connected=false;busy=false;notes=[];tokens[user]='';resetEditor();
  run(async started=>{
    const data=await request('GET','/notes',undefined,token);
    if(started!==generation)return;
    tokens[user]=token;notes=data;connected=true;$('token').value='';
    status('Connected. Your notes are loaded.');
  });
});
$('disconnect').addEventListener('click',()=>{tokens[active]='';select(active);status('Disconnected.');});
$('refresh').addEventListener('click',()=>run(load));
$('search').addEventListener('input',render);
function openEditor(note=null) {
  if(!connected||busy)return;
  editing=note?.id??null;
  $('editorHeading').textContent=note?'Edit note':'New note';
  $('title').value=note?.title??'';$('content').value=note?.content??'';
  $('editor').hidden=false;$('title').focus();
}
$('newNote').addEventListener('click',()=>openEditor());
$('newSide').addEventListener('click',()=>openEditor());
$('cancel').addEventListener('click',resetEditor);
$('editor').addEventListener('submit',e=>{
  e.preventDefault();if(!connected)return;
  const id=editing, data={title:$('title').value,content:$('content').value};
  run(async started=>{
    const saved=await request(id===null?'POST':'PUT',id===null?'/notes':'/notes/'+id,data);
    if(started!==generation)return;
    notes=[saved,...notes.filter(n=>n.id!==saved.id)];
    resetEditor();status(id===null?'Note created.':'Note updated.');
  });
});
function remove(note) {
  if(!connected||!confirm('Delete this note permanently?'))return;
  run(async started=>{
    await request('DELETE','/notes/'+note.id);
    if(started!==generation)return;
    notes=notes.filter(n=>n.id!==note.id);if(editing===note.id)resetEditor();status('Note deleted.');
  });
}
$('probeForm').addEventListener('submit',e=>{
  e.preventDefault();if(!connected)return;
  const id=$('probeID').value;
  if(!/^[1-9][0-9]*$/.test(id)){status('Enter a positive integer.',true);return;}
  run(async started=>{await request('GET','/notes/'+id);if(started===generation)status('Note retrieved.');});
});
fetch('/health',{cache:'no-store'}).then(r=>{if(!r.ok)throw Error();$('health').textContent='API online';$('health').classList.remove('off');}).catch(()=>{$('health').textContent='API offline';});
select('account');
