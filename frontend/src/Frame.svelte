<script lang="ts">
 import {onMount} from 'svelte'
 import {call,drag,message,type Photo,type Mode} from './model'
 export let photo:Photo
 export let mode:Mode
 export let activate:()=>void
 export let focus:()=>void
 export let edit:(p:Photo,args:number[])=>void
 export let disabled=false
 export let strip=false
 let visible=false,src='',error='',host:HTMLDivElement
 let start:{x:number;y:number;photo:Photo;resize:boolean;w:number;h:number}|null=null
 let generation=0
 let request:(Promise<string>&{cancel?:()=>void})|undefined
 function load(id:number,kind:Mode,show:boolean,privateProof:boolean){
  const token=++generation
  request?.cancel?.()
  src='';error=''
  if(!show||photo.Error)return
  request=call<string>('Preview',id,kind,privateProof)
  request.then(value=>{if(token===generation)src=value}).catch(e=>{if(token===generation)error=message(e)})
 }
 $: id=photo.ID
 $: privateProof=mode==='proof'&&strip
 $: load(id,mode,visible,privateProof)
 $: width=mode==='proof'?photo.CW:photo.W
 $: height=mode==='proof'?photo.CH:photo.H
 onMount(()=>{
  const observer=new IntersectionObserver(([entry])=>visible=entry.isIntersecting)
  observer.observe(host)
  return ()=>{observer.disconnect();generation++;request?.cancel?.()}
 })
 function down(e:PointerEvent){
  if(disabled||e.button!==0)return
  activate()
  if(mode==='proof'||!src)return
  const el=e.currentTarget as HTMLElement
  const box=el.getBoundingClientRect()
  el.setPointerCapture(e.pointerId)
  start={x:e.clientX,y:e.clientY,photo,resize:(e.target as Element).classList.contains('handle'),w:box.width,h:box.height}
 }
 function move(e:PointerEvent){
  if(!start||disabled)return
  edit(start.photo,drag(start.photo,(e.clientX-start.x)/start.w,(e.clientY-start.y)/start.h,start.resize))
 }
</script>

<div class="surface" bind:this={host}>
 {#if photo.Error||error}<span class="error">{message(photo.Error||error)}</span>
 {:else if !src}<span class="loader"></span>
 {:else}
 <button class="picture" aria-label={'Kadr '+photo.Name} style:width={'min(100cqw, '+100*width/height+'cqh)'} style:aspect-ratio={width+'/'+height}
 on:pointerdown={down} on:pointermove={move} on:lostpointercapture={()=>start=null} on:dblclick={focus} on:click={activate}>
 <img draggable="false" alt={photo.Name} {src}/>
 {#if mode!=='proof'}
 <svg viewBox={'0 0 '+photo.W+' '+photo.H} preserveAspectRatio="none" aria-hidden="true">
 <path fill="#050807a8" fill-rule="evenodd" d={'M0 0H'+photo.W+'V'+photo.H+'H0Z M'+photo.X+' '+photo.Y+'h'+photo.CW+'v'+photo.CH+'h-'+photo.CW+'Z'}/>
 <rect x={photo.X} y={photo.Y} width={photo.CW} height={photo.CH} fill="none" vector-effect="non-scaling-stroke" stroke="white" stroke-width="2"/>
 </svg>
 <span class="handle" style:left={100*(photo.X+photo.CW)/photo.W+'%'} style:top={100*(photo.Y+photo.CH)/photo.H+'%'}></span>
 {/if}
 </button>
 {/if}
</div>
<style>
.surface{container-type:size;width:100%;height:100%;display:grid;place-items:center;overflow:hidden;background:#111416;border-radius:7px;position:relative}
.picture{position:absolute;display:block;padding:0;border:none;border-radius:0;cursor:move;touch-action:none;background:transparent}
img,svg{position:absolute;inset:0;width:100%;height:100%;pointer-events:none}
.handle{position:absolute;transform:translate(-100%,-100%);width:15px;height:15px;border:3px solid white;box-shadow:0 1px 5px #0006;background:#158767;cursor:nwse-resize;border-radius:3px}
.error{color:#ffa89a;font-size:13px;padding:14px;overflow-wrap:anywhere}
.loader{width:20px;height:20px;border:2px solid #495055;border-top-color:#88e7bd;border-radius:50%;animation:spin .8s linear infinite}
@keyframes spin{to{transform:rotate(360deg)}}
</style>
