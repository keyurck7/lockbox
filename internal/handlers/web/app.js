'use strict';
const $ = id => document.getElementById(id);
const profiles = {alice:{name:'Alice',sub:'user-1'},bob:{name:'Bob',sub:'user-2'}};
let active = 'alice', notes = [], editing = null, connected = false, busy = false, generation = 0;
const buttons = [...document.querySelectorAll('[data-user]')];
function status(message, error=false) {
  $('status').textContent = message;
  $('status').classList.toggle('error', error);
}
function controls() {
  for (const id of ['newSide','newNote','refresh','search','probeButton','save']) $(id).disabled = !connected || busy;
  $('disconnect').disabled = !connected || busy;
  $('connect').disabled = busy;
  $('connectForm').hidden=connected;
  $('loginHeading').textContent=connected?'Signed in as '+profiles[active].name:'Sign in to Lockbox';
  $('sessionState').textContent=connected?'Verified session':'Not connected';
  for(const button of buttons) button.disabled=busy || connected;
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
async function request(method,path,body,token='') {
  const started = generation;
  const headers = {'X-Lockbox-Request':'1'};
  if(token) headers.Authorization='Bearer '+token;
  if(path==='/auth/login'||path.startsWith('/notes')) headers['X-Lockbox-Subject']=profiles[active].sub;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  let response;
  try {
    response = await fetch(path,{method,headers,credentials:'same-origin',body:body===undefined?undefined:JSON.stringify(body),cache:'no-store'});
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
    empty.textContent = !connected ? 'Sign in to see your notes.' : query ? 'No matching notes.' : 'No notes yet. Give your thoughts a home.';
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
async function run(action) {
  if(busy) return;
  const started=generation;
  busy=true; controls(); render(); status('');
  try { await action(started); }
  catch(e) { if(started===generation) { if(e.code===401){connected=false;notes=[];resetEditor();} status(e.message,true); } }
  finally { if(started===generation){busy=false;controls();render();} }
}
async function load(started) {
  const data=await request('GET','/notes');
  if(started===generation){notes=data;connected=true;render();}
}
function select(user) {
  active=user;
  $('heading').textContent=profiles[user].name+"'s notes";
  $('profileLabel').textContent=profiles[user].name;
  buttons.forEach(b=>{const selected=b.dataset.user===user;b.classList.toggle('active',selected);b.setAttribute('aria-pressed',String(selected));});
  $('token').value='';$('search').value='';resetEditor();
  controls();render();
}
async function restore(started) {
  try {
    const user=await request('GET','/auth/me');
    if(started!==generation)return;
    const profile=Object.keys(profiles).find(key=>profiles[key].sub===user.sub);
    if(!profile)throw new Error('Unregistered user');
    select(profile);
    await load(started);
    if(started===generation)status('Session restored.');
  } catch(e) {
    if(e.code!==401)throw e;
    if(started===generation){connected=false;notes=[];trace('—','—','',null);}
  }
}
buttons.forEach(b=>b.addEventListener('click',()=>{
  if(connected||busy)return;
  select(b.dataset.user);status('');
}));
$('connectForm').addEventListener('submit',e=>{
  e.preventDefault();
  const token=$('token').value.trim().replace(/^Bearer\s+/i,'').replace(/\s/g,'');
  if(!/^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/.test(token)){
    status('Paste the complete JWT (three dot-separated parts), not the signing secret or the full JSON output.',true);
    return;
  }
  run(async started=>{
    const user=await request('POST','/auth/login',undefined,token);
    if(started!==generation)return;
    if(user.sub!==profiles[active].sub)throw new Error('Token does not belong to the selected user.');
    $('token').value='';
    await load(started);
    if(started===generation)status('Verified. Welcome, '+profiles[active].name+'!');
  });
});
$('disconnect').addEventListener('click',()=>run(async started=>{
  await request('POST','/auth/logout');
  if(started!==generation)return;
  connected=false;notes=[];select(active);status('Signed out. Select a user to sign in again.');
}));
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
select('alice');run(restore);
