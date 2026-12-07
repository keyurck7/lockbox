'use strict';
const $ = id => document.getElementById(id);
const profiles = {alice:{name:'Alice',sub:'user-1'},bob:{name:'Bob',sub:'user-2'}};
const buttons = [...document.querySelectorAll('[data-user]')];
let active = 'alice', notes = [], editing = null, connected = false, busy = false;

function status(message, error=false) {
  $('status').textContent = message;
  $('status').classList.toggle('error', error);
}

function controls() {
  for (const id of ['newNote','refresh','search','probeButton','save','title','content','cancel','probeID','disconnect']) $(id).disabled = !connected || busy;
  $('connect').disabled = $('token').disabled = busy;
  $('connectForm').hidden = connected;
  $('loginHeading').textContent = connected ? 'Signed in as '+profiles[active].name : 'Sign in to Lockbox';
  $('sessionState').textContent = connected ? 'Verified session' : 'Not connected';
  for (const button of buttons) button.disabled = busy || connected;
  for (const button of $('notes').querySelectorAll('button')) button.disabled = busy || !connected;
}

function trace(method, path, code, body) {
  $('traceRequest').textContent = method+' '+path;
  $('traceStatus').textContent = String(code);
  $('traceBody').textContent = body===null ? '(no response body)' : JSON.stringify(body,null,2);
}

// All API calls use the same cookie, error handling and inspector.
async function request(method, path, body, token='') {
  const headers = {'X-Lockbox-Request':'1'};
  if (token) headers.Authorization = 'Bearer '+token;
  if (path==='/auth/login' || path.startsWith('/notes')) headers['X-Lockbox-Subject'] = profiles[active].sub;
  if (body!==undefined) headers['Content-Type'] = 'application/json';
  let response;
  try {
    response = await fetch(path,{method,headers,credentials:'same-origin',cache:'no-store',body:JSON.stringify(body)});
  } catch {
    trace(method,path,'Network error',{error:'Cannot reach API'});
    throw new Error('Cannot reach Lockbox API.');
  }
  const data = response.status===204 ? null : await response.json().catch(()=>({error:'Unexpected response'}));
  trace(method,path,response.status,data);
  if (!response.ok) {
    const error = new Error(response.status+' · '+(data?.error || response.statusText));
    error.code = response.status;
    throw error;
  }
  return data;
}

function render() {
  const root = $('notes'), query = $('search').value.toLowerCase();
  root.replaceChildren();
  $('count').textContent = connected ? '('+notes.length+')' : '';
  const shown = connected ? notes.filter(n=>(n.title+' '+n.content).toLowerCase().includes(query)) : [];
  if (!shown.length) {
    const empty = document.createElement('div');
    empty.className = 'empty';
    empty.textContent = !connected ? 'Sign in to see your notes.' : query ? 'No matching notes.' : 'No notes yet. Give your thoughts a home.';
    root.append(empty);
  }
  for (const note of shown) {
    const row = $('noteTemplate').content.firstElementChild.cloneNode(true);
    row.querySelector('.note-title').textContent = note.title;
    row.querySelector('.note-content').textContent = note.content;
    row.querySelector('.note-meta').textContent = '#'+note.id+' · '+new Date(note.updated_at).toLocaleString();
    row.querySelector('.edit').onclick = ()=>openEditor(note);
    row.querySelector('.danger').onclick = ()=>remove(note);
    root.append(row);
  }
}

function resetEditor() {
  editing = null;
  $('editor').reset();
  $('editor').hidden = true;
}

function clearSession() {
  connected = false;
  notes = [];
  resetEditor();
}

// Only one action can run at a time; no parallel UI state machine is needed.
async function run(action) {
  if (busy) return;
  busy = true;
  controls();
  status('');
  try { await action(); }
  catch(e) { if(e.code===401) clearSession(); status(e.message,true); }
  finally { busy=false; render(); controls(); }
}

function select(user) {
  active = user;
  $('heading').textContent = profiles[user].name+"'s notes";
  $('profileLabel').textContent = profiles[user].name;
  for (const button of buttons) {
    const selected = button.dataset.user===user;
    button.classList.toggle('active',selected);
    button.setAttribute('aria-pressed',String(selected));
  }
  $('token').value = $('search').value = '';
  resetEditor();
  render();
  controls();
}

async function load() {
  const data = await request('GET','/notes');
  if (!Array.isArray(data)) throw new Error('Expected a list of notes.');
  notes = data;
  connected = true;
}

async function restore() {
  let user;
  try { user = await request('GET','/auth/me'); }
  catch(e) { if(e.code!==401) throw e; trace('—','—','',null); return; }
  const profile = Object.keys(profiles).find(key=>profiles[key].sub===user.sub);
  if (!profile) throw new Error('Unregistered user');
  select(profile);
  await load();
  status('Session restored.');
}

for (const button of buttons) button.onclick = ()=>{
  if(!connected && !busy) { select(button.dataset.user); status(''); }
};

$('connectForm').onsubmit = e=>{
  e.preventDefault();
  const token = $('token').value.trim().replace(/^Bearer\s+/i,'').replace(/\s/g,'');
  if (!/^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/.test(token)) {
    status('Paste the complete three-part JWT, not the signing secret.',true);
    return;
  }
  run(async ()=>{
    await request('POST','/auth/login',undefined,token);
    $('token').value = '';
    await load();
    status('Verified. Welcome, '+profiles[active].name+'!');
  });
};

$('disconnect').onclick = ()=>run(async ()=>{
  await request('POST','/auth/logout');
  clearSession();
  select(active);
  status('Signed out.');
});
$('refresh').onclick = ()=>run(load);
$('search').oninput = ()=>{ render(); controls(); };

function openEditor(note=null) {
  if(!connected || busy) return;
  editing = note?.id ?? null;
  $('editorHeading').textContent = note ? 'Edit note' : 'New note';
  $('title').value = note?.title ?? '';
  $('content').value = note?.content ?? '';
  $('editor').hidden = false;
  $('title').focus();
}

$('newNote').onclick = ()=>openEditor();
$('cancel').onclick = resetEditor;
$('editor').onsubmit = e=>{
  e.preventDefault();
  if(!connected) return;
  const id = editing, data = {title:$('title').value,content:$('content').value};
  run(async ()=>{
    const saved = await request(id===null?'POST':'PUT',id===null?'/notes':'/notes/'+id,data);
    notes = [saved,...notes.filter(n=>n.id!==saved.id)];
    resetEditor();
    status(id===null?'Note created.':'Note updated.');
  });
};

function remove(note) {
  if (!connected || busy || !confirm('Delete this note permanently?')) return;
  run(async ()=>{
    await request('DELETE','/notes/'+note.id);
    notes = notes.filter(n=>n.id!==note.id);
    if(editing===note.id) resetEditor();
    status('Note deleted.');
  });
}

$('probeForm').onsubmit = e=>{
  e.preventDefault();
  const id = $('probeID').value;
  if(!connected || !/^[1-9][0-9]*$/.test(id)) return;
  run(async ()=>{ await request('GET','/notes/'+id); status('Note retrieved.'); });
};

fetch('/health',{cache:'no-store'}).then(r=>{
  if(!r.ok) throw Error();
  $('health').textContent='API online';
  $('health').classList.remove('off');
}).catch(()=>$('health').textContent='API offline');
select('alice');
run(restore);
