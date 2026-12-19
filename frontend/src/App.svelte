<script lang="ts">
 import {onMount,tick} from 'svelte'
 import Frame from './Frame.svelte'
 import {call,center,eligible,needsAdjustment,message,onChronology,rotate,shortcut,type Photo,type Mode,type Progress} from './model'
 let strip=false,offerHTML=false,includeHTML=false
 let photos:Photo[]=[],index=0,mode:Mode='grid',previous:Mode='grid'
 let selected:number[]=[],dir='',error='',busy=false,total=0,stop=false
 let progress:Progress|undefined,confirmAction:(()=>void)|undefined,prompt='',report=false
 const formats=['10x15','13:18','5:7','3:4','4:5','1:1','16:9','source']
 const states:Record<string,string>={new:'Do edycji',approved:'Gotowe',skipped:'Pominięte'}
 $: p=photos[index]
 $: approved=photos.filter(q=>q.Status==='approved')
 $: pending=photos.filter(q=>eligible(q)&&!needsAdjustment(q,strip))
 $: adjust=photos.filter(q=>needsAdjustment(q,strip)&&q.Status!=='skipped')
 $: failed=progress?.Results.filter(r=>r.Error)??[]
 $: locked=busy||!!confirmAction||report
 $: cards=mode==='grid'?photos:p?[p]:[]
 function ask(text:string,fn:()=>void,offer=false){prompt=text;offerHTML=offer;includeHTML=false;confirmAction=fn}
 function execute(){const fn=confirmAction;confirmAction=undefined;fn?.()}
 async function task(fn:()=>Promise<void>){
  if(busy)return
  busy=true;error=''
  try{await flush();await fn()}catch(e){error=message(e)}finally{busy=false}
 }
 function open(folder:boolean){
  const read=()=>task(async()=>{
   const count=await call<number>('Open',folder)
   if(!count)return
   selected=[];photos=[];index=0;mode='grid';progress=undefined;total=count;stop=false
   try{for(let i=0;i<count&&!stop;i++){const q=await call<Photo>('Load',i);photos=[...photos,q]}}finally{total=0}
  })
  if(photos.length)ask('Wczytać nową serię? Bieżące ustawienia kadrów zostaną utracone.',read)
  else read()
 }
 function replace(items:Photo[]){
  const updates=new Map(items.map(q=>[q.ID,q]))
  photos=photos.map(q=>updates.get(q.ID)??q)
 }
 let nextEdit:unknown[]|undefined,editing:Promise<void>|undefined
 async function drain(){
  try{while(nextEdit){
   const args=nextEdit;nextEdit=undefined
   replace([await call<Photo>('Edit',...args)])
  }}catch(e){error=message(e)}finally{editing=undefined}
 }
 async function flush(){if(editing)await editing}
 function edit(q:Photo,args:number[],format=q.Format,orientation=q.Orientation){
  if(locked||q.Error||mode==='proof')return
  nextEdit=[q.ID,format,orientation,...args]
  if(!editing)editing=drain()
 }
 function reset(format=p.Format,orientation=p.Orientation){edit(p,[.5,.5,1],format,orientation)}
 async function go(to:number){
  if(to<0||to>=photos.length)return
  index=to
  await tick()
  document.getElementById('photo-'+photos[to]?.ID)?.scrollIntoView({block:'nearest'})
 }
 function proof(){
  if(mode==='proof'){mode=previous;go(index)}
  else{previous=mode;mode='proof'}
 }
 function fitPrivate(){
  mode='detail'
  error=''
  edit(p,[...center(p),p.FitScale])
 }
 function mark(status:string){
  if(status==='approved'&&needsAdjustment(p,strip)){mode='detail';return}
  const q=p
  const run=()=>task(async()=>{
   replace(await call<Photo[]>('Mark',[q.ID],status,status==='approved'))
   if(status!=='new')go(index+1)
  })
  if(status==='approved'&&q.Deviation)ask('Dokładna proporcja jest niemożliwa. Odstępstwo '+q.Deviation.toFixed(3)+'%. Zatwierdzić '+q.CW+' × '+q.CH+' px?',run)
  else run()
 }
 function approveAll(){
  ask('Zatwierdzić '+pending.length+' kadrów? Pominięte zdjęcia, błędy i odstępstwa pozostaną bez zmian.',()=>task(async()=>{
   replace(await call<Photo[]>('Mark',photos.filter(q=>eligible(q)&&!needsAdjustment(q,strip)).map(q=>q.ID),'approved',false))
  }))
 }
 async function destination(){dir=await call<string>('Destination')}
 async function waitForExport(){
  do{
   progress=await call<Progress>('Progress')
   if(progress.Running)await new Promise(r=>setTimeout(r,150))
  }while(progress.Running)
  report=true
 }
 function runExport(picked:boolean){
  const marked=new Set(selected)
  const ids=(picked?photos.filter(q=>marked.has(q.ID)):approved).map(q=>q.ID)
  const title=picked?'Wyeksportować zaznaczone zdjęcia ('+ids.length+'), także bez zatwierdzenia kadru?'
   :'Wyeksportować gotowe zdjęcia ('+ids.length+')?'
  ask(title,()=>task(async()=>{
   if(!dir)await destination()
   if(!dir)return
   try{await call('Export',ids,picked,strip,includeHTML)}
   catch(e){
    const blocked=photos.findIndex(q=>ids.includes(q.ID)&&needsAdjustment(q,strip)&&message(e).startsWith(q.Name+' — '))
    if(blocked>=0){mode='detail';await go(blocked)}
    throw e
   }
   await waitForExport()
  }),true)
 }
 onMount(()=>onChronology(()=>{
  if(locked)return
  if(!photos.length){error='Wczytaj oryginały JPEG przed zapisaniem zestawienia.';return}
  void task(async()=>{
   if(!dir)await destination()
   if(!dir)return
   await call('Chronology')
   await waitForExport()
  })
 }))
 const mac=/Mac/.test(navigator.platform)
 function key(e:KeyboardEvent){
  const el=e.target as HTMLElement
  if(e.key==='Escape'){
   if(confirmAction)confirmAction=undefined
   else if(report)report=false
   else if(mode==='proof')proof()
   else {mode='grid';go(index)}
   return
  }
  if(locked||e.altKey||(mac?e.ctrlKey:e.metaKey))return
  const k=shortcut(e.key,mac?e.metaKey:e.ctrlKey,el.tagName,el.isContentEditable)
  if(k==='open'){e.preventDefault();open(false);return}
  if(!p)return
  const commands:Record<string,()=>void>={a:()=>go(index-1),d:()=>p.Error?go(index+1):mark('skipped'),
   ' ':()=>mark('approved'),r:()=>reset(p.Format,rotate(p)),f:()=>reset(),p:proof}
  const dx=Number(k==='arrowright')-Number(k==='arrowleft')
  const dy=Number(k==='arrowdown')-Number(k==='arrowup')
  if(dx||dy){e.preventDefault();edit(p,[...center(p,dx*p.StepX/p.W,dy*p.StepY/p.H),p.Scale])}
  else if(commands[k]){e.preventDefault();if(!e.repeat&&(!p.Error||k==='a'||k==='d'))commands[k]()}
 }
</script>
<svelte:window on:keydown={key}/>
<header>
 <div class="brand"><svg width="26" height="26" viewBox="0 0 26 26" fill="none" stroke="currentColor" stroke-width="2.6"><path d="M6 1v19h19M1 6h19v19"/><path d="M10 16l6-6"/></svg>PrintCrop</div>
 <button disabled={locked} on:click={()=>open(false)}>＋ Pliki <kbd>{mac?'⌘O':'Ctrl+O'}</kbd></button>
 <button disabled={locked} on:click={()=>open(true)}>Otwórz folder</button>
 {#if p}
 <div class="switch">
 {#each ['Siatka','Zdjęcie','Podgląd'] as label,i}
 <button class:active={mode===['grid','detail','proof'][i]} disabled={locked} on:click={()=>{if(i===2){if(mode!=='proof')proof()}else{mode=i?'detail':'grid';go(index)}}}>{label}</button>
 {/each}
 </div>
 <div class="count">{approved.length} / {photos.length} gotowych<div class="meter"><div style:width={100*approved.length/photos.length+'%'}></div></div></div>
 {/if}
</header>

{#if error}<div class="alert">{error}<button on:click={()=>error=''}>Zamknij</button></div>{/if}
{#if !p}
 <main class="empty">
 <div class="intro">
 <svg viewBox="0 0 220 140" width="220" height="140" aria-hidden="true">
 <g transform="rotate(-12 105 75)"><rect x="36" y="23" width="138" height="96" rx="6" fill="#80918d"/></g>
 <rect x="49" y="20" width="140" height="100" rx="6" fill="#e1e9e3"/>
 <path d="M56 27H182V110H56Z" fill="#9ad7c1"/><circle cx="150" cy="50" r="13" fill="#fff0bc"/>
 <path d="M56 83L94 48L140 95L182 75V110H56Z" fill="#41786c"/><path d="M56 107Q120 97 182 63V110H56Z" fill="#1e4942"/>
 <path d="M71 54V38H88 M150 38H167V54 M71 83V99H88 M150 99H167V83" stroke="white" fill="none" stroke-width="3"/>
 </svg>
 <h1>Przygotuj zdjęcia do druku</h1>
 <p>Wybierz zdjęcia JPEG i dopasuj kadry do odbitek 10 × 15 cm.<br/>Oryginały pozostaną bez zmian.</p>
 <div class="row"><button class="primary" disabled={busy} on:click={()=>open(true)}>Otwórz folder</button><button disabled={busy} on:click={()=>open(false)}>Wybierz zdjęcia</button></div>
 </div>
 </main>
{:else}
 <main class="workspace">
 <section class:grid={mode==='grid'} class:single={mode!=='grid'}>
 {#each cards as q,i (q.ID)}
 {@const pos=mode==='grid'?i:index}
 <article id={'photo-'+q.ID} class:current={q.ID===p.ID} class:approved={q.Status==='approved'}>
 <Frame {strip} photo={q} {mode} disabled={locked} activate={()=>index=pos} focus={()=>{if(mode!=='proof'){index=pos;mode=mode==='grid'?'detail':'grid';go(pos)}}} {edit}/>
 <div class="caption">
 <input title="Zaznacz do osobnego eksportu. Aby zatwierdzić kadr, naciśnij spację." aria-label={'Zaznacz do eksportu '+q.Name} type="checkbox" disabled={locked||!!q.Error} bind:group={selected} value={q.ID} on:change={e=>e.currentTarget.blur()}/>
 <button class="name" disabled={locked} title={q.Name} on:click={()=>index=pos}>{q.Name}</button>
 <small>{q.Error?'Błąd':q.CW+' × '+q.CH}</small>
 <span class="dot" title={q.Error||states[q.Status]}>{q.Error?'!':q.Status==='approved'?'✓':q.Status==='skipped'?'–':'○'}</span>
 </div>
 </article>
 {/each}
 </section>
 <aside>
 <div class="row between"><button disabled={locked||index===0} on:click={()=>go(index-1)}>←</button><b>{index+1} z {photos.length}</b><button disabled={locked||index===photos.length-1} on:click={()=>go(index+1)}>→</button></div>
 <h2 title={p.Name}>{p.Name}</h2>
 <div class="muted">{p.Error?'Błąd odczytu':p.W+' × '+p.H+' px · '+states[p.Status]}</div>
 <hr/>
 {#if !p.Error}
 <fieldset disabled={locked||mode==='proof'}>
 <label>Format odbitki
 <select value={p.Format} on:change={e=>{reset(e.currentTarget.value);e.currentTarget.blur()}}>
 {#each formats as f}<option value={f}>{f==='source'?'Proporcje źródłowe':f==='10x15'?'10 × 15 cm':f}</option>{/each}
 </select></label>
 <div class="row orientations">{#each ['auto','portrait','landscape'] as o,i}<button class:active={p.Orientation===o} on:click={()=>reset(p.Format,o)}>{['Auto','Pion','Poziom'][i]}</button>{/each}</div>
 <label>Rozmiar kadru <b>{Math.round(p.Scale*100)}%</b>
 <input type="range" min="1" max="100" value={p.Scale*100} on:input={e=>edit(p,[...center(p),Number(e.currentTarget.value)/100])} on:change={e=>e.currentTarget.blur()}/></label>
 <div class="row"><button on:click={()=>reset(p.Format,rotate(p))}>↻ Obróć <kbd>R</kbd></button><button on:click={()=>reset()}>Reset <kbd>F</kbd></button></div>
 </fieldset>
 <div class="result"><span>{mode==='proof'?'Podgląd odbitki':'Po wykadrowaniu'}</span><strong>{p.CW} × {p.CH} px</strong></div>
 {#if p.Deviation}<p class="warning">Odstępstwo od proporcji {p.Deviation.toFixed(3)}%</p>{/if}
 {#if needsAdjustment(p,strip)}
 <p class="warning">Usunięcie EXIF wymaga obrotu. Ten kadr nie pozwala obrócić wszystkich bloków JPEG bez strat.</p>
 {#if p.FitScale}
 <button class="primary wide" disabled={locked} on:click={fitPrivate}>Dopasuj kadr · {p.FitW} × {p.FitH}</button>
 {:else}<p class="warning">Wybierz inne proporcje.</p>{/if}
 {:else}
 <button class="primary wide" disabled={locked} on:click={()=>mark('approved')}>Zatwierdź i dalej <kbd>Spacja</kbd></button>
 {/if}
 <div class="row"><button disabled={locked} on:click={()=>mark('skipped')}>Pomiń <kbd>D</kbd></button><button disabled={locked||p.Status==='new'} on:click={()=>mark('new')}>Cofnij status</button></div>
 {:else}<p class="warning">{message(p.Error)}</p>{/if}
 <hr/>
 <button class="wide" disabled={locked||!pending.length} on:click={approveAll}>Zatwierdź wszystkie ({pending.length})</button>
 <p class="tips">A poprzednie · P podgląd · ↑ ↓ ← → przesuń<br/>Przeciągnij kadr lub jego dolny narożnik.</p>
 </aside>
 </main>
 <div class="privacy" class:enabled={strip}>
 <label><input type="checkbox" role="switch" disabled={locked} bind:checked={strip} on:change={e=>e.currentTarget.blur()}/>Usuń dane prywatne</label>
 {#if strip}
 <span>Usuwamy EXIF, GPS, IPTC i dane prywatne z XMP. Zachowujemy nazwę pliku, osadzony profil ICC oraz obsługiwaną mapę HDR i jej parametry. Jeśli warstw nie da się zachować, sprawdź podgląd po wyłączeniu tej opcji.</span>
 {#if adjust.length}<button disabled={locked} on:click={()=>{mode='detail';go(photos.indexOf(adjust[0]))}}>Do dopasowania ({adjust.length})</button>{/if}
 {:else}<span>Eksport zachowuje metadane, w tym lokalizację GPS, jeśli jest zapisana.</span>{/if}
 </div>
 <footer>
 <button disabled={locked} on:click={()=>task(destination)}>Folder docelowy</button><span class="path" title={dir}>{dir||'Wybierz osobny folder'}</span>
 {#if progress&&!progress.Running}<button disabled={locked} on:click={()=>report=true}>Raport</button>{/if}
 <button disabled={locked||!selected.length} on:click={()=>runExport(true)}>Eksportuj zaznaczone ({selected.length})</button>
 <button class="primary" disabled={locked||!approved.length} on:click={()=>runExport(false)}>Eksportuj gotowe ({approved.length})</button>
 </footer>
{/if}
{#if confirmAction||report||total||progress?.Running}
 <div class="backdrop"><div class="modal" role="dialog" aria-modal="true" aria-label="PrintCrop">
 {#if confirmAction}
 <h2>{prompt}</h2>
 {#if offerHTML}
 <p><label><input type="checkbox" bind:checked={includeHTML}/> Zapisz też zestawienie chronologiczne (HTML)</label></p>
 <p class="muted">HTML zawiera miniatury całych oryginałów oraz daty i godziny wykonania.</p>
 {/if}
 <div class="row"><button on:click={()=>confirmAction=undefined}>Anuluj</button><button class="primary" on:click={execute}>Potwierdź</button></div>
 {:else if total}
 <h2>Wczytywanie zdjęć · {photos.length} / {total}</h2><progress max={total} value={photos.length}></progress><button on:click={()=>stop=true}>Zatrzymaj import</button>
 {:else if progress?.Running}
 {#if progress.WritingHTML}
 <h2>Zapisywanie zestawienia chronologicznego</h2><progress aria-label="Zapisywanie HTML"></progress>
 {:else}
 <h2>Eksport · {progress.Done} / {progress.Total}</h2><progress max={progress.Total||1} value={progress.Done}></progress>
 {/if}
 <button on:click={()=>call('Cancel')}>Anuluj operację</button>
 {:else if progress}
 <h2>{progress.Cancelled?'Operacja anulowana':'Raport zapisu'}</h2>
 {#if progress.HTML}
 <h3>Zestawienie chronologiczne (HTML)</h3>
 {#if progress.HTML.Error}
 <p class="warning">{message(progress.HTML.Error)}</p>
 {:else}
 <p>Zapisano {progress.HTML.Name}. Zdjęcia w zestawieniu: {progress.HTML.Included}. Pominięto bez EXIF: {progress.HTML.NoEXIF}. Błędy odczytu: {progress.HTML.Unreadable}.</p>
 {/if}
 {/if}
 {#if progress.JPEG}
 <h3>Eksport zdjęć (JPEG)</h3>
 {#if progress.Total}
 <p>{progress.Stripped?'Tryb prywatny.':'Eksport z metadanymi.'} Zapisano {progress.Done-failed.length} z {progress.Total} zdjęć. Błędy: {failed.length}.</p>
 {:else}<p>Brak nowych zdjęć do zapisania.</p>{/if}
 {#if progress.Skipped}<p>Pominięto już zapisane zdjęcia: {progress.Skipped}.</p>{/if}
 {#each failed as r}<p class="warning">{r.Name} — {message(r.Error)}</p>{/each}
 {/if}
 <button class="primary wide" on:click={()=>report=false}>Zamknij</button>
 {/if}
 </div></div>
{/if}
